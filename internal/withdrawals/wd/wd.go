package wd

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/platform/idempotency"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var (
	ErrStepUp     = errors.New("step-up required")
	ErrBadRequest = errors.New("idempotency key, destination and a positive amount are required")
	ErrNotFound   = errors.New("not found")
	ErrInProgress = errors.New("withdrawal with this idempotency key is in progress")
	stepUpLimit   = decimal.NewFromInt(100)
	usdPerBTC     = decimal.NewFromInt(64000)
	usdPerETH     = decimal.NewFromInt(3200)
)

type Withdrawal struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey"`
	UserID         uuid.UUID       `gorm:"type:uuid;column:user_id"`
	AssetID        string          `gorm:"column:asset_id"`
	Amount         decimal.Decimal `gorm:"type:numeric"`
	Fee            decimal.Decimal `gorm:"type:numeric"`
	DestAddress    string          `gorm:"column:dest_address"`
	Status         string
	TxID           *string    `gorm:"column:tx_id"`
	HoldID         *uuid.UUID `gorm:"type:uuid;column:hold_id"`
	IdempotencyKey *string    `gorm:"column:idempotency_key"`
	RequestHash    string     `gorm:"column:request_hash"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

func (Withdrawal) TableName() string { return "withdrawals" }

type Service struct {
	DB     *gorm.DB
	Ledger ledgerv1.LedgerServiceClient
	Chain  ledgerv1.ChainSimServiceClient
}

const (
	statusPending   = "pending"
	statusBroadcast = "broadcast"
	statusSettled   = "settled"
)

const claimSQL = `INSERT INTO withdrawals (id, user_id, asset_id, amount, fee, dest_address, status, idempotency_key, request_hash, created_at, updated_at)
VALUES (?, ?, ?, ?, 0, ?, ?, ?, ?, ?, ?)
ON CONFLICT (user_id, idempotency_key) WHERE idempotency_key IS NOT NULL DO NOTHING`

func (s *Service) Create(ctx context.Context, userID uuid.UUID, asset, dest, key, hash string, amount decimal.Decimal, stepUp bool) (Withdrawal, bool, error) {
	if key == "" || !amount.IsPositive() || dest == "" {
		return Withdrawal{}, false, ErrBadRequest
	}
	if fiat(asset, amount).GreaterThan(stepUpLimit) && !stepUp {
		return Withdrawal{}, false, ErrStepUp
	}

	now := time.Now().UTC()
	row := Withdrawal{
		ID: uuid.New(), UserID: userID, AssetID: asset, Amount: amount, Fee: decimal.Zero,
		DestAddress: dest, Status: statusPending, IdempotencyKey: &key, RequestHash: hash,
		CreatedAt: now, UpdatedAt: now,
	}
	claimed, err := s.claim(ctx, row)
	if err != nil {
		return Withdrawal{}, false, err
	}
	if !claimed {
		return s.replay(ctx, userID, key, hash)
	}

	hold, err := s.Ledger.CreateHold(ctx, &ledgerv1.CreateHoldRequest{
		UserId: userID.String(), AssetId: asset, Amount: amount.String(),
		IdempotencyKey: key, RequestHash: hash,
	})
	if err != nil {
		return Withdrawal{}, false, errors.Join(err, s.unclaim(ctx, row.ID))
	}
	holdID, err := uuid.Parse(hold.GetHold().GetId())
	if err != nil {
		return Withdrawal{}, false, errors.Join(err, s.unclaim(ctx, row.ID))
	}
	sent, err := s.Chain.Send(ctx, &ledgerv1.SendRequest{
		AssetId: asset, FromAddress: "treasury", ToAddress: dest, Amount: amount.String(),
	})
	if err != nil {
		_, releaseErr := s.Ledger.ReleaseHold(context.WithoutCancel(ctx), &ledgerv1.ReleaseHoldRequest{HoldId: holdID.String()})
		return Withdrawal{}, false, errors.Join(err, releaseErr, s.unclaim(ctx, row.ID))
	}

	txID := sent.GetTxId()
	row.TxID, row.HoldID = &txID, &holdID
	row.Status = statusBroadcast
	if _, err := s.Ledger.SettleHold(ctx, &ledgerv1.SettleHoldRequest{HoldId: holdID.String()}); err != nil {
		return Withdrawal{}, false, errors.Join(err, s.update(ctx, &row))
	}
	row.Status = statusSettled
	return row, false, s.update(ctx, &row)
}

func (s *Service) claim(ctx context.Context, row Withdrawal) (bool, error) {
	res := s.DB.WithContext(ctx).Exec(claimSQL,
		row.ID, row.UserID, row.AssetID, row.Amount, row.DestAddress, row.Status, row.IdempotencyKey, row.RequestHash, row.CreatedAt, row.UpdatedAt,
	)
	return res.RowsAffected == 1, res.Error
}

func (s *Service) unclaim(ctx context.Context, id uuid.UUID) error {
	return s.DB.WithContext(context.WithoutCancel(ctx)).Where("id = ? AND status = ?", id, statusPending).Delete(&Withdrawal{}).Error
}

func (s *Service) update(ctx context.Context, row *Withdrawal) error {
	row.UpdatedAt = time.Now().UTC()
	return s.DB.WithContext(context.WithoutCancel(ctx)).Model(&Withdrawal{}).Where("id = ?", row.ID).Updates(map[string]any{
		"status": row.Status, "tx_id": row.TxID, "hold_id": row.HoldID, "updated_at": row.UpdatedAt,
	}).Error
}

func (s *Service) replay(ctx context.Context, userID uuid.UUID, key, hash string) (Withdrawal, bool, error) {
	var existing Withdrawal
	err := s.DB.WithContext(ctx).Take(&existing, "user_id = ? AND idempotency_key = ?", userID, key).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Withdrawal{}, false, ErrInProgress
	}
	if err != nil {
		return Withdrawal{}, false, err
	}
	if existing.RequestHash != hash {
		return Withdrawal{}, false, idempotency.ErrHashMismatch
	}
	if existing.Status != statusSettled {
		return Withdrawal{}, false, ErrInProgress
	}
	return existing, true, nil
}

func (s *Service) Get(ctx context.Context, userID, id uuid.UUID) (Withdrawal, error) {
	var row Withdrawal
	err := s.DB.WithContext(ctx).Take(&row, "user_id = ? AND id = ?", userID, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Withdrawal{}, ErrNotFound
	}
	return row, err
}

func (s *Service) List(ctx context.Context, userID uuid.UUID, limit int) ([]Withdrawal, error) {
	var rows []Withdrawal
	err := s.DB.WithContext(ctx).Where("user_id = ?", userID).Order("updated_at DESC").Order("id DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func fiat(asset string, amount decimal.Decimal) decimal.Decimal {
	switch asset {
	case "FAKEBTC":
		return amount.Mul(usdPerBTC)
	case "FAKEETH":
		return amount.Mul(usdPerETH)
	default:
		return amount
	}
}
