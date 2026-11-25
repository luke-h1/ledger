package note

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Event struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;column:user_id"`
	Sequence  int64
	Type      string
	Payload   datatypes.JSON `gorm:"type:jsonb"`
	CreatedAt time.Time      `gorm:"column:created_at"`
}

func (Event) TableName() string { return "events" }

type Device struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;column:user_id"`
	Platform  string
	Token     string
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (Device) TableName() string { return "push.devices" }

type Service struct {
	DB *gorm.DB
}

const consumeSQL = `WITH mark AS (
	INSERT INTO processed_events (event_id, processed_at) VALUES (?::uuid, ?::timestamptz)
	ON CONFLICT DO NOTHING
	RETURNING event_id
), seq AS (
	INSERT INTO sequences (user_id, last_sequence) SELECT ?::uuid, 1 FROM mark
	ON CONFLICT (user_id) DO UPDATE SET last_sequence = sequences.last_sequence + 1
	RETURNING last_sequence
), event AS (
	INSERT INTO events (id, user_id, sequence, type, payload, created_at)
	SELECT ?::uuid, ?::uuid, last_sequence, ?::text, ?::jsonb, ?::timestamptz FROM seq
	RETURNING id, user_id, sequence
), fanout AS (
	INSERT INTO push.deliveries (event_id, device_id, sent_at)
	SELECT event.id, devices.id, ?::timestamptz FROM event JOIN push.devices devices ON devices.user_id = event.user_id
	ON CONFLICT DO NOTHING
)
SELECT 1`

func (s *Service) Consume(ctx context.Context, userID uuid.UUID, eventID uuid.UUID, kind string, payload []byte) error {
	now := time.Now().UTC()
	return s.DB.WithContext(ctx).Exec(consumeSQL, eventID, now, userID, uuid.New(), userID, kind, payload, now, now).Error
}

func (s *Service) RegisterDevice(ctx context.Context, userID uuid.UUID, platform, token string) (Device, error) {
	row := Device{ID: uuid.New(), UserID: userID, Platform: platform, Token: token, CreatedAt: time.Now().UTC()}
	err := s.DB.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "token"}},
		DoUpdates: clause.AssignmentColumns([]string{"platform"}),
	}, clause.Returning{}).Create(&row).Error
	if err != nil {
		return Device{}, err
	}
	return row, nil
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, since int64, limit int) ([]Event, error) {
	var rows []Event
	err := s.DB.WithContext(ctx).Where("user_id = ? AND sequence > ?", userID, since).Order("sequence").Limit(limit).Find(&rows).Error
	return rows, err
}

const pruneBatch = 5000

func (s *Service) PruneOlderThan(age time.Duration) func(context.Context) (int64, error) {
	return func(ctx context.Context) (int64, error) {
		before := time.Now().Add(-age)
		processed := s.DB.WithContext(ctx).Exec(
			"DELETE FROM processed_events WHERE event_id IN (SELECT event_id FROM processed_events WHERE processed_at < ? LIMIT ?)",
			before, pruneBatch,
		)
		if processed.Error != nil {
			return 0, processed.Error
		}
		delivered := s.DB.WithContext(ctx).Exec(
			"DELETE FROM push.deliveries WHERE (event_id, device_id) IN (SELECT event_id, device_id FROM push.deliveries WHERE sent_at < ? LIMIT ?)",
			before, pruneBatch,
		)
		return processed.RowsAffected + delivered.RowsAffected, delivered.Error
	}
}
