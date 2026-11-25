package store

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/luke-h1/ledger/internal/ledger/model"
	"github.com/luke-h1/ledger/internal/platform/pagination"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Gorm struct {
	db, replica *gorm.DB
	system      sync.Map
}

func New(db, replica *gorm.DB) *Gorm {
	return &Gorm{db: db, replica: replica}
}

func (g *Gorm) reader(ctx context.Context, minSequence int64) (*gorm.DB, bool) {
	if minSequence > 0 {
		var visible bool
		err := g.replica.WithContext(ctx).Raw("SELECT EXISTS (SELECT 1 FROM transfers WHERE sequence = ?)", minSequence).Scan(&visible).Error
		if err != nil || !visible {
			return g.db.WithContext(ctx), false
		}
	}
	return g.replica.WithContext(ctx), true
}

func (g *Gorm) ListAssets(ctx context.Context, page, limit int) ([]model.Asset, int64, error) {
	var total int64
	if err := g.db.WithContext(ctx).Model(&model.Asset{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []model.Asset
	err := g.db.WithContext(ctx).Order("id").Limit(limit).Offset((page - 1) * limit).Find(&rows).Error
	return rows, total, err
}

func (g *Gorm) assetIDs(ctx context.Context) ([]string, error) {
	var out []string
	err := g.db.WithContext(ctx).Model(&model.Asset{}).Order("id").Pluck("id", &out).Error
	return out, err
}

func (g *Gorm) EnsureUserAccounts(ctx context.Context, userID uuid.UUID) ([]model.Account, error) {
	assets, err := g.assetIDs(ctx)
	if err != nil || len(assets) == 0 {
		return nil, err
	}
	now := time.Now().UTC()
	accounts := make([]model.Account, 0, len(assets))
	balances := make([]model.Balance, 0, len(assets))
	for _, assetID := range assets {
		id := userAccountID(userID, assetID)
		accounts = append(accounts, model.Account{ID: id, UserID: &userID, AssetID: assetID, Kind: "user", CreatedAt: now})
		balances = append(balances, model.Balance{AccountID: id, AssetID: assetID, Amount: decimal.Zero})
	}
	err = g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&accounts).Error; err != nil {
			return err
		}
		return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&balances).Error
	})
	if err != nil {
		return nil, err
	}
	return accounts, nil
}

func (g *Gorm) ListTransfers(ctx context.Context, userID uuid.UUID, cursor string, limit int) ([]model.Transfer, string, bool, error) {
	q := g.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC, id DESC").Limit(limit + 1)
	if cursor != "" {
		ts, id, err := decodeTransferCursor(cursor)
		if err != nil {
			return nil, "", false, err
		}
		q = q.Where("(created_at, id) < (?, ?)", ts, id)
	}
	var rows []model.Transfer
	if err := q.Find(&rows).Error; err != nil {
		return nil, "", false, err
	}
	return keysetPage(rows, limit, func(t model.Transfer) []any {
		return []any{t.CreatedAt.UTC().Format(time.RFC3339Nano), t.ID.String()}
	})
}

func decodeTransferCursor(cursor string) (time.Time, uuid.UUID, error) {
	parts, err := pagination.DecodeKeyset(cursor)
	if err != nil || len(parts) != 2 {
		return time.Time{}, uuid.Nil, pagination.ErrBadCursor
	}
	tsRaw, okTS := parts[0].(string)
	idRaw, okID := parts[1].(string)
	if !okTS || !okID {
		return time.Time{}, uuid.Nil, pagination.ErrBadCursor
	}
	ts, err := time.Parse(time.RFC3339Nano, tsRaw)
	if err != nil {
		return time.Time{}, uuid.Nil, pagination.ErrBadCursor
	}
	id, err := uuid.Parse(idRaw)
	if err != nil {
		return time.Time{}, uuid.Nil, pagination.ErrBadCursor
	}
	return ts, id, nil
}

func keysetPage[T any](rows []T, limit int, key func(T) []any) ([]T, string, bool, error) {
	if len(rows) <= limit {
		return rows, "", false, nil
	}
	rows = rows[:limit]
	next, err := pagination.EncodeKeyset(key(rows[limit-1])...)
	if err != nil {
		return nil, "", false, err
	}
	return rows, next, true, nil
}
