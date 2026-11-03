package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/luke-h1/ledger-internal/packages/common/ids"
	"github.com/luke-h1/ledger-internal/services/accounts/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrNotFound = errors.New("not found")

type Gorm struct{ db *gorm.DB }

func New(db *gorm.DB) *Gorm { return &Gorm{db: db} }

func (g *Gorm) EnsureProfile(ctx context.Context, userID uuid.UUID, email, displayName, scope string, assetIDs []string) (model.Profile, []model.Wallet, error) {
	profile := model.Profile{UserID: userID, Email: email, DisplayName: displayName, Scope: scope}

	err := g.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"email", "display_name", "scope"}),
	}).Create(&profile).Error

	if err != nil {
		return model.Profile{}, nil, err
	}

	var wallets []model.Wallet

	for _, assetID := range assetIDs {
		w := model.Wallet{
			ID:              ids.WalletID(userID.String(), assetID),
			UserID:          userID,
			AssetID:         assetID,
			Address:         ids.DepositAddress(assetID, userID.String()),
			LedgerAccountID: uuid.UUID(ids.UserAssetAccount(userID.String(), assetID)),
		}

		err := g.db.WithContext(ctx).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}, {Name: "asset_id"}},
			DoNothing: true,
		}).Create(&w).Error

		if isUnique(err) {
			err = nil
		}

		if err != nil {
			return model.Profile{}, nil, err
		}

		if err := g.db.WithContext(ctx).Where("user_id = ? AND asset_id = ?", userID, assetID).First(&w).Error; err != nil {
			return model.Profile{}, nil, err
		}
		wallets = append(wallets, w)
	}
	return profile, wallets, nil
}

func (g *Gorm) Profile(ctx context.Context, userID uuid.UUID) (model.Profile, error) {
	var profile model.Profile

	err := g.db.WithContext(ctx).First(&profile, "user_id = ?", userID).Error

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
	err := g.db.WithContext(ctx).Where("user_id = ? AND asset_id = ?", userID, assetID).First(&row).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Wallet{}, ErrNotFound
	}
	return row, err
}

func isUnique(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}

	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
