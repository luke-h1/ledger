package relay

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	pollInterval = time.Second
	batchSize    = 500
)

type row struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey"`
	Topic      string
	MessageKey string `gorm:"column:message_key"`
	Payload    []byte
}

func (row) TableName() string { return "outbox" }

func Run(ctx context.Context, db *gorm.DB, brokers []string) {
	if len(brokers) == 0 {
		slog.Warn("outbox relay off: KAFKA_BROKERS is empty, events stay in the outbox")
		return
	}
	w := &kafka.Writer{
		Addr:                   kafka.TCP(brokers...),
		Balancer:               &kafka.Hash{},
		AllowAutoTopicCreation: true,
		RequiredAcks:           kafka.RequireAll,
		BatchSize:              batchSize,
		BatchTimeout:           10 * time.Millisecond,
	}
	defer func() { _ = w.Close() }()

	tick := time.NewTicker(pollInterval)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			drain(ctx, db, w)
		}
	}
}

func drain(ctx context.Context, db *gorm.DB, w *kafka.Writer) {
	for ctx.Err() == nil {
		n, err := relayBatch(ctx, db, w)
		if err != nil {
			slog.Warn("outbox relay", "err", err.Error())
			return
		}
		if n < batchSize {
			return
		}
	}
}

func relayBatch(ctx context.Context, db *gorm.DB, w *kafka.Writer) (int, error) {
	var claimed int
	var writeErr error
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var batch []row
		err := tx.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
			Select("id", "topic", "message_key", "payload").
			Where("published_at IS NULL").
			Order("created_at").
			Limit(batchSize).
			Find(&batch).Error
		if err != nil {
			return err
		}
		claimed = len(batch)
		if claimed == 0 {
			return nil
		}
		msgs := make([]kafka.Message, claimed)
		for i, item := range batch {
			msgs[i] = kafka.Message{Topic: item.Topic, Key: []byte(item.MessageKey), Value: item.Payload}
		}
		writeErr = w.WriteMessages(ctx, msgs...)
		sent := publishedPrefix(claimed, writeErr)
		if sent == 0 {
			return nil
		}
		published := make([]uuid.UUID, sent)
		for i := range published {
			published[i] = batch[i].ID
		}
		return tx.Where("id IN ?", published).Delete(&row{}).Error
	})
	if err != nil {
		return 0, err
	}
	return claimed, writeErr
}

func publishedPrefix(n int, err error) int {
	if err == nil {
		return n
	}
	var partial kafka.WriteErrors
	if !errors.As(err, &partial) {
		return 0
	}
	for i, msgErr := range partial {
		if msgErr != nil {
			return i
		}
	}
	return len(partial)
}
