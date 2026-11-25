package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/luke-h1/ledger/internal/ledger/model"
	"github.com/luke-h1/ledger/internal/platform/pagination"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type UserBalance struct {
	model.Balance
	UserID uuid.UUID
}

func (g *Gorm) Balance(ctx context.Context, userID uuid.UUID, assetID string, minSequence int64) (model.Balance, bool, error) {
	db, fromReplica := g.reader(ctx, minSequence)
	var bal model.Balance
	err := db.Take(&bal, "account_id = ? AND asset_id = ?", userAccountID(userID, assetID), assetID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Balance{}, fromReplica, ErrNotFound
	}
	return bal, fromReplica, err
}

func (g *Gorm) UserBalances(ctx context.Context, userIDs []uuid.UUID, minSequence int64) ([]UserBalance, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	db, _ := g.reader(ctx, minSequence)
	var rows []UserBalance
	err := db.Table("balances").
		Select("balances.*, accounts.user_id").
		Joins("JOIN accounts ON accounts.id = balances.account_id").
		Where("accounts.kind = ? AND accounts.user_id IN ?", "user", userIDs).
		Order("accounts.user_id, balances.asset_id").
		Scan(&rows).Error
	return rows, err
}

func (g *Gorm) ListEntries(ctx context.Context, userID uuid.UUID, assetID, cursor string, limit int, minSequence int64) ([]model.JournalEntry, string, bool, error) {
	db, _ := g.reader(ctx, minSequence)
	accounts := db.Model(&model.Account{}).Select("id").Where("user_id = ?", userID)
	if assetID != "" {
		accounts = accounts.Where("asset_id = ?", assetID)
	}
	q := db.Where("account_id IN (?)", accounts).Order("sequence DESC, id DESC").Limit(limit + 1)
	if cursor != "" {
		seq, id, err := decodeEntryCursor(cursor)
		if err != nil {
			return nil, "", false, err
		}
		q = q.Where("(sequence, id) < (?, ?)", seq, id)
	}
	var rows []model.JournalEntry
	if err := q.Find(&rows).Error; err != nil {
		return nil, "", false, err
	}
	return keysetPage(rows, limit, func(e model.JournalEntry) []any {
		return []any{e.Sequence, e.ID.String()}
	})
}

func decodeEntryCursor(cursor string) (int64, uuid.UUID, error) {
	parts, err := pagination.DecodeKeyset(cursor)
	if err != nil || len(parts) != 2 {
		return 0, uuid.Nil, pagination.ErrBadCursor
	}
	seq, okSeq := parts[0].(float64)
	idRaw, okID := parts[1].(string)
	if !okSeq || !okID {
		return 0, uuid.Nil, pagination.ErrBadCursor
	}
	id, err := uuid.Parse(idRaw)
	if err != nil {
		return 0, uuid.Nil, pagination.ErrBadCursor
	}
	return int64(seq), id, nil
}

func (g *Gorm) RegisterAsset(ctx context.Context, asset model.Asset) (model.Asset, error) {
	now := time.Now().UTC()
	issuer, external := uuid.New(), uuid.New()
	err := g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&asset).Error; err != nil {
			return err
		}
		accounts := []model.Account{
			{ID: issuer, AssetID: asset.ID, Kind: "issuer", CreatedAt: now},
			{ID: external, AssetID: asset.ID, Kind: "external", CreatedAt: now},
		}
		if err := tx.Create(&accounts).Error; err != nil {
			return err
		}
		balances := []model.Balance{
			{AccountID: issuer, AssetID: asset.ID, Amount: decimal.Zero, AllowNegative: true},
			{AccountID: external, AssetID: asset.ID, Amount: decimal.Zero, AllowNegative: true},
		}
		return tx.Create(&balances).Error
	})
	return asset, err
}

type Violation struct {
	Code   string
	Detail string
}

func (g *Gorm) CheckInvariants(ctx context.Context) ([]Violation, error) {
	db := g.db.WithContext(ctx)
	var unbalanced []struct {
		TransferID uuid.UUID
		Total      decimal.Decimal
	}
	err := db.Model(&model.JournalEntry{}).
		Select("transfer_id, SUM(amount) AS total").
		Group("transfer_id").
		Having("SUM(amount) <> 0").
		Order("transfer_id").
		Scan(&unbalanced).Error
	if err != nil {
		return nil, err
	}
	var drifted []struct {
		AccountID uuid.UUID
		AssetID   string
	}
	err = db.Raw(`SELECT b.account_id, b.asset_id
FROM balances b
LEFT JOIN (
	SELECT account_id, asset_id, SUM(amount) AS amount
	FROM journal_entries
	GROUP BY account_id, asset_id
) j USING (account_id, asset_id)
WHERE NOT b.allow_negative AND b.amount <> COALESCE(j.amount, 0)
ORDER BY b.account_id, b.asset_id`).Scan(&drifted).Error
	if err != nil {
		return nil, err
	}
	out := make([]Violation, 0, len(unbalanced)+len(drifted))
	for _, row := range unbalanced {
		out = append(out, Violation{Code: "unbalanced_transfer", Detail: row.TransferID.String() + " sums to " + row.Total.String()})
	}
	for _, row := range drifted {
		out = append(out, Violation{Code: "balance_drift", Detail: row.AccountID.String() + "|" + row.AssetID})
	}
	return out, nil
}

var errMissingBalance = errors.New("journal entries reference an account with no balance row")

func (g *Gorm) RebuildBalances(ctx context.Context) (int64, bool, error) {
	var result struct {
		Accounts int64
		Tracked  int64
		Fixed    int64
	}
	err := g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("LOCK TABLE journal_entries IN SHARE MODE").Error; err != nil {
			return err
		}
		err := tx.Raw(`WITH sums AS (
	SELECT account_id, asset_id, SUM(amount) AS amount, MAX(sequence) AS sequence
	FROM journal_entries
	GROUP BY account_id, asset_id
), fixed AS (
	UPDATE balances b
	SET amount = s.amount, sequence = s.sequence
	FROM sums s
	WHERE b.account_id = s.account_id AND b.asset_id = s.asset_id AND NOT b.allow_negative
		AND (b.amount <> s.amount OR b.sequence <> s.sequence)
	RETURNING 1
)
SELECT
	(SELECT count(*) FROM sums) AS accounts,
	(SELECT count(*) FROM sums JOIN balances USING (account_id, asset_id)) AS tracked,
	(SELECT count(*) FROM fixed) AS fixed`).Scan(&result).Error
		if err != nil {
			return err
		}
		if result.Tracked != result.Accounts {
			return errMissingBalance
		}
		return nil
	})
	return result.Accounts, result.Fixed == 0, err
}
