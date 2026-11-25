package consume

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/luke-h1/ledger/internal/notifier/note"
	"github.com/luke-h1/ledger/internal/platform/events"
	"github.com/segmentio/kafka-go"
)

const retryPause = time.Second

func Run(ctx context.Context, svc *note.Service, brokers []string) {
	if len(brokers) == 0 {
		slog.Warn("event consumer off: KAFKA_BROKERS is empty")
		return
	}
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:               brokers,
		GroupID:               "notifier",
		Topic:                 events.Topic,
		MaxWait:               time.Second,
		WatchPartitionChanges: true,
	})
	defer func() {
		if err := reader.Close(); err != nil {
			slog.Warn("consume close", "err", err.Error())
		}
	}()
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Warn("consume read", "err", err.Error())
			if !pause(ctx) {
				return
			}
			continue
		}
		for {
			err := handle(ctx, svc, msg.Value)
			if err == nil {
				break
			}
			slog.Warn("consume", "offset", msg.Offset, "err", err.Error())
			if !pause(ctx) {
				return
			}
		}
		if err := reader.CommitMessages(ctx, msg); err != nil {
			slog.Warn("consume commit", "err", err.Error())
		}
	}
}

func handle(ctx context.Context, svc *note.Service, value []byte) error {
	env, err := events.Decode(value)
	if err != nil {
		slog.Error("consume skip: bad envelope", "err", err.Error())
		return nil
	}
	userID, err := uuid.Parse(env.GetUserId())
	if err != nil {
		slog.Error("consume skip: bad user_id", "event_id", env.GetEventId())
		return nil
	}
	eventID, err := uuid.Parse(env.GetEventId())
	if err != nil {
		slog.Error("consume skip: bad event_id", "event_id", env.GetEventId())
		return nil
	}
	return svc.Consume(ctx, userID, eventID, env.GetType(), []byte(env.GetPayloadJson()))
}

func pause(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(retryPause):
		return true
	}
}
