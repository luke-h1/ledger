package doc

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/luke-h1/ledger/internal/platform/db"
	"gorm.io/gorm"
)

var (
	ErrNotFound = errors.New("not found")
	ErrBadInput = errors.New("type and period must be 1-32 characters of a-z, 0-9 and -")
)

type Document struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID         uuid.UUID `gorm:"type:uuid;column:user_id"`
	Type           string
	Period         string
	Status         string
	SHA256         string `gorm:"column:sha256"`
	Sequence       int64
	ObjectKey      string    `gorm:"column:object_key"`
	IdempotencyKey *string   `gorm:"column:idempotency_key"`
	CreatedAt      time.Time `gorm:"column:created_at"`
}

func (Document) TableName() string { return "documents" }

type Service struct {
	DB   *gorm.DB
	Blob Blob
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, kind, period, key string) (Document, bool, error) {
	if !pathSafe(kind) || !pathSafe(period) {
		return Document{}, false, ErrBadInput
	}
	if key != "" {
		var existing Document
		err := s.DB.WithContext(ctx).Where("user_id = ? AND idempotency_key = ?", userID, key).Take(&existing).Error
		if err == nil {
			return existing, true, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return Document{}, false, err
		}
	}
	body := []byte("ledger statement\nuser=" + userID.String() + "\ntype=" + kind + "\nperiod=" + period + "\n")
	sum := sha256.Sum256(body)
	digest := hex.EncodeToString(sum[:])
	objectKey := userID.String() + "/" + kind + "/" + period + ".txt"
	if err := s.Blob.Put(ctx, objectKey, body); err != nil {
		return Document{}, false, err
	}
	var idem *string
	if key != "" {
		idem = &key
	}
	var lastErr error
	for range 3 {
		row, replayed, err := s.insert(ctx, userID, kind, period, digest, objectKey, idem)
		if err == nil || !db.IsUniqueViolation(err) {
			return row, replayed, err
		}
		lastErr = err
	}
	return Document{}, false, lastErr
}

const insertSQL = `INSERT INTO documents (id, user_id, type, period, status, sha256, sequence, object_key, idempotency_key, created_at)
SELECT ?::uuid, ?::uuid, ?::text, ?::text, ?::text, ?::text, COALESCE(MAX(sequence), 0) + 1, ?::text, ?::text, ?::timestamptz
FROM documents WHERE user_id = ?::uuid
ON CONFLICT (user_id, idempotency_key) WHERE idempotency_key IS NOT NULL DO NOTHING
RETURNING sequence`

func (s *Service) insert(ctx context.Context, userID uuid.UUID, kind, period, digest, objectKey string, idem *string) (Document, bool, error) {
	row := Document{
		ID: uuid.New(), UserID: userID, Type: kind, Period: period, Status: "ready",
		SHA256: digest, ObjectKey: objectKey, IdempotencyKey: idem, CreatedAt: time.Now().UTC(),
	}
	err := s.DB.WithContext(ctx).Raw(insertSQL,
		row.ID, row.UserID, row.Type, row.Period, row.Status, row.SHA256, row.ObjectKey, row.IdempotencyKey, row.CreatedAt, row.UserID,
	).Row().Scan(&row.Sequence)
	if !errors.Is(err, sql.ErrNoRows) {
		return row, false, err
	}
	var saved Document
	if err := s.DB.WithContext(ctx).Where("user_id = ? AND idempotency_key = ?", userID, *idem).Take(&saved).Error; err != nil {
		return Document{}, false, err
	}
	return saved, true, nil
}

func pathSafe(part string) bool {
	if part == "" || len(part) > 32 {
		return false
	}
	for _, c := range part {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (Document, error) {
	var row Document
	err := s.DB.WithContext(ctx).Where("user_id = ? AND id = ?", userID, id).Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Document{}, ErrNotFound
	}
	return row, err
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, limit int) ([]Document, error) {
	var rows []Document
	err := s.DB.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").Order("id DESC").Limit(limit).Find(&rows).Error
	return rows, err
}
