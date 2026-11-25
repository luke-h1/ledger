package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/luke-h1/ledger/internal/accounts/model"
	"github.com/luke-h1/ledger/internal/platform/ids"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrNotFound = errors.New("not found")

type Gorm struct{ db *gorm.DB }

func New(db *gorm.DB) *Gorm { return &Gorm{db: db} }

func (g *Gorm) EnsureProfile(ctx context.Context, userID uuid.UUID, email, displayName, scope string, assetIDs []string) (model.Profile, error) {
	profile := model.Profile{UserID: userID, Email: email, DisplayName: displayName, Scope: scope}
	err := g.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"email", "display_name", "scope"}),
	}).Create(&profile).Error
	if err != nil || len(assetIDs) == 0 {
		return profile, err
	}
	user := userID.String()
	wallets := make([]model.Wallet, len(assetIDs))
	for i, assetID := range assetIDs {
		wallets[i] = model.Wallet{
			ID:              ids.WalletID(user, assetID),
			UserID:          userID,
			AssetID:         assetID,
			Address:         ids.DepositAddress(user, assetID),
			LedgerAccountID: ids.UserAssetAccount(user, assetID),
		}
	}
	err = g.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&wallets).Error
	return profile, err
}

func (g *Gorm) Profile(ctx context.Context, userID uuid.UUID) (model.Profile, error) {
	var profile model.Profile

	err := g.db.WithContext(ctx).Take(&profile, "user_id = ?", userID).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Profile{}, ErrNotFound
	}
	return profile, err
}

func (g *Gorm) Profiles(ctx context.Context, ids []uuid.UUID) ([]model.Profile, error) {
	var rows []model.Profile
	if len(ids) == 0 {
		return rows, nil
	}

	err := g.db.WithContext(ctx).Where("user_id IN ?", ids).Find(&rows).Error
	return rows, err
}

func (g *Gorm) Wallets(ctx context.Context, userID uuid.UUID) ([]model.Wallet, error) {
	var rows []model.Wallet
	err := g.db.WithContext(ctx).Where("user_id = ?", userID).Order("asset_id").Find(&rows).Error
	return rows, err
}

func (g *Gorm) Wallet(ctx context.Context, userID uuid.UUID, assetID string) (model.Wallet, error) {
	var row model.Wallet
	err := g.db.WithContext(ctx).Where("user_id = ? AND asset_id = ?", userID, assetID).Take(&row).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Wallet{}, ErrNotFound
	}
	return row, err
}
