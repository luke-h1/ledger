package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/luke-h1/ledger/internal/ledger/model"
	"github.com/luke-h1/ledger/internal/platform/ids"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (g *Gorm) CreateHold(ctx context.Context, userID uuid.UUID, assetID string, amount decimal.Decimal, key, hash string) (model.Hold, bool, error) {
	accountID := userAccountID(userID, assetID)
	holdAccountID := ids.HoldAccount(userID.String(), assetID)
	var row model.Hold
	var replayed bool
	err := g.idempotentTx(ctx, key, func(tx *gorm.DB) error {
		if err := ensureHoldAccount(tx, userID, assetID, holdAccountID); err != nil {
			return err
		}
		transfer, replay, err := move(tx, Move{
			UserID: &userID, From: accountID, To: holdAccountID, AssetID: assetID, Amount: amount,
			Kind: "hold", KeyScope: userID.String(), IdempotencyKey: key, RequestHash: hash,
			PositiveParty: &userID, NegativeParty: &userID,
		})
		if err != nil {
			return err
		}
		replayed = replay
		if replay {
			return tx.Take(&row, "transfer_id = ?", transfer.ID).Error
		}
		row = model.Hold{
			ID: uuid.New(), UserID: userID, AccountID: accountID, HoldAccountID: holdAccountID,
			AssetID: assetID, Amount: amount, Status: "held", TransferID: &transfer.ID,
			CreatedAt: transfer.CreatedAt, UpdatedAt: transfer.CreatedAt,
		}
		return tx.Create(&row).Error
	})
	return row, replayed, constraintErr(err)
}

func (g *Gorm) ReleaseHold(ctx context.Context, holdID uuid.UUID) (model.Hold, error) {
	return g.finishHold(ctx, holdID, "released", "release", false)
}

func (g *Gorm) SettleHold(ctx context.Context, holdID uuid.UUID) (model.Hold, error) {
	return g.finishHold(ctx, holdID, "settled", "settle", true)
}

func (g *Gorm) finishHold(ctx context.Context, holdID uuid.UUID, status, kind string, toExternal bool) (model.Hold, error) {
	var row model.Hold
	err := g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&row, "id = ?", holdID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if row.Status == status {
			return nil
		}
		if row.Status != "held" {
			return ErrHoldClosed
		}
		to, system := row.AccountID, uuid.Nil
		if toExternal {
			if to, err = g.systemAccount(tx, row.AssetID, "external"); err != nil {
				return err
			}
			system = to
		}
		if _, _, err := move(tx, Move{
			UserID: &row.UserID, From: row.HoldAccountID, To: to, AssetID: row.AssetID, Amount: row.Amount,
			Kind: kind, PositiveParty: &row.UserID, System: system,
		}); err != nil {
			return err
		}
		row.Status = status
		row.UpdatedAt = time.Now().UTC()
		return tx.Model(&row).Updates(map[string]any{"status": row.Status, "updated_at": row.UpdatedAt}).Error
	})
	return row, constraintErr(err)
}

func ensureHoldAccount(tx *gorm.DB, userID uuid.UUID, assetID string, id uuid.UUID) error {
	acct := model.Account{ID: id, UserID: &userID, AssetID: assetID, Kind: "hold", CreatedAt: time.Now().UTC()}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&acct).Error; err != nil {
		return err
	}
	bal := model.Balance{AccountID: id, AssetID: assetID, Amount: decimal.Zero}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&bal).Error
}
