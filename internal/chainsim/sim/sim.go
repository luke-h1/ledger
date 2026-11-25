package sim

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrInsufficient = errors.New("insufficient chain funds")
	ErrBadRequest   = errors.New("asset, address and a positive amount are required")
	ErrUnknownAsset = errors.New("unknown asset")
	ErrHeightRange  = errors.New("height out of range")
)

const (
	modelUTXO     = "utxo"
	genesisHash   = "genesis"
	treasury      = "treasury"
	maxMineBlocks = 50
)

type chainMeta struct {
	AssetID   string `gorm:"primaryKey;column:asset_id"`
	TipHeight int64  `gorm:"column:tip_height"`
	TipHash   string `gorm:"column:tip_hash"`
	Model     string
}

func (chainMeta) TableName() string { return "chain_meta" }

type chainBlock struct {
	AssetID    string `gorm:"primaryKey;column:asset_id"`
	Height     int64  `gorm:"primaryKey"`
	Hash       string
	PrevHash   string    `gorm:"column:prev_hash"`
	MerkleRoot string    `gorm:"column:merkle_root"`
	CreatedAt  time.Time `gorm:"column:created_at"`
}

func (chainBlock) TableName() string { return "blocks" }

type chainTx struct {
	AssetID     string `gorm:"primaryKey;column:asset_id"`
	TxID        string `gorm:"primaryKey;column:tx_id"`
	BlockHeight *int64 `gorm:"column:block_height"`
	Nonce       int64
	Raw         datatypes.JSON
	CreatedAt   time.Time `gorm:"column:created_at"`
}

func (chainTx) TableName() string { return "transactions" }

type utxoRow struct {
	AssetID     string `gorm:"primaryKey;column:asset_id"`
	TxID        string `gorm:"primaryKey;column:tx_id"`
	OutputIndex int32  `gorm:"primaryKey;column:output_index"`
	Address     string
	Amount      decimal.Decimal `gorm:"type:numeric"`
	SpentBy     *string         `gorm:"column:spent_by"`
	BlockHeight *int64          `gorm:"column:block_height"`
}

func (utxoRow) TableName() string { return "utxos" }

type accountState struct {
	AssetID string          `gorm:"primaryKey;column:asset_id"`
	Address string          `gorm:"primaryKey"`
	Balance decimal.Decimal `gorm:"type:numeric"`
	Nonce   int64
}

func (accountState) TableName() string { return "account_state" }

type txBody struct {
	From        string `json:"from,omitempty"`
	To          string `json:"to"`
	Amount      string `json:"amount"`
	OutputIndex int32  `json:"output_index"`
	Kind        string `json:"kind,omitempty"`
}

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) Ensure(ctx context.Context) error {
	seeds := []chainMeta{
		{AssetID: "FAKEBTC", TipHeight: 0, TipHash: genesisHash, Model: modelUTXO},
		{AssetID: "FAKEETH", TipHeight: 0, TipHash: genesisHash, Model: "account"},
		{AssetID: "FAKEUSD", TipHeight: 0, TipHash: genesisHash, Model: "account"},
	}
	if err := s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&seeds).Error; err != nil {
		return err
	}
	for _, seed := range seeds {
		if err := s.fundTreasury(ctx, seed); err != nil {
			return err
		}
	}
	return nil
}

func digest(parts ...string) string {
	buf := make([]byte, 0, 256)
	for _, part := range parts {
		buf = append(append(buf, part...), 0)
	}
	sum := sha256.Sum256(buf)
	return hex.EncodeToString(sum[:])
}

func credit(tx *gorm.DB, assetID, address string, amount decimal.Decimal) error {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "asset_id"}, {Name: "address"}},
		DoUpdates: clause.Set{{Column: clause.Column{Name: "balance"}, Value: gorm.Expr("account_state.balance + EXCLUDED.balance")}},
	}).Create(&accountState{AssetID: assetID, Address: address, Balance: amount}).Error
}

func (s *Service) fundTreasury(ctx context.Context, seed chainMeta) error {
	q := s.db.WithContext(ctx)
	var funded bool
	var err error
	if seed.Model == modelUTXO {
		err = q.Raw("SELECT EXISTS (SELECT 1 FROM utxos WHERE asset_id = ? AND address = ? AND spent_by IS NULL)", seed.AssetID, treasury).Scan(&funded).Error
	} else {
		err = q.Raw("SELECT EXISTS (SELECT 1 FROM account_state WHERE asset_id = ? AND address = ? AND balance > 0)", seed.AssetID, treasury).Scan(&funded).Error
	}
	if err != nil || funded {
		return err
	}
	_, err = s.Faucet(ctx, seed.AssetID, treasury, decimal.NewFromInt(1000000))
	return err
}

func (s *Service) Faucet(ctx context.Context, assetID, to string, amount decimal.Decimal) (string, error) {
	if !amount.IsPositive() || to == "" {
		return "", ErrBadRequest
	}
	txID := digest(assetID, to, amount.String(), uuid.NewString())
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		meta, err := lockMeta(tx, assetID)
		if err != nil {
			return err
		}
		if err := mineBlocks(tx, &meta, 1); err != nil {
			return err
		}
		height := meta.TipHeight
		raw, err := json.Marshal(txBody{To: to, Amount: amount.String(), Kind: "faucet"})
		if err != nil {
			return err
		}
		if err := tx.Create(&chainTx{AssetID: assetID, TxID: txID, BlockHeight: &height, Raw: raw, CreatedAt: time.Now().UTC()}).Error; err != nil {
			return err
		}
		if meta.Model == modelUTXO {
			return tx.Create(&utxoRow{AssetID: assetID, TxID: txID, OutputIndex: 0, Address: to, Amount: amount, BlockHeight: &height}).Error
		}
		return credit(tx, assetID, to, amount)
	})
	if err != nil {
		return "", err
	}
	return txID, nil
}

func (s *Service) Mine(ctx context.Context, assetID string, count int) (int64, string, error) {
	count = min(max(count, 1), maxMineBlocks)
	var meta chainMeta
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		if meta, err = lockMeta(tx, assetID); err != nil {
			return err
		}
		return mineBlocks(tx, &meta, count)
	})
	if err != nil {
		return 0, "", err
	}
	return meta.TipHeight, meta.TipHash, nil
}

func mineBlocks(tx *gorm.DB, meta *chainMeta, count int) error {
	now := time.Now().UTC()
	blocks := make([]chainBlock, count)
	for i := range blocks {
		height := meta.TipHeight + 1
		hash := digest(meta.AssetID, meta.TipHash, strconv.FormatInt(height, 10))
		blocks[i] = chainBlock{AssetID: meta.AssetID, Height: height, Hash: hash, PrevHash: meta.TipHash, MerkleRoot: hash, CreatedAt: now}
		meta.TipHeight = height
		meta.TipHash = hash
	}
	if err := tx.Create(&blocks).Error; err != nil {
		return err
	}
	return setTip(tx, meta.AssetID, meta.TipHeight, meta.TipHash)
}

func setTip(tx *gorm.DB, assetID string, height int64, hash string) error {
	return tx.Model(&chainMeta{}).Where("asset_id = ?", assetID).Updates(map[string]any{"tip_height": height, "tip_hash": hash}).Error
}

func (s *Service) Tip(ctx context.Context, assetID string) (int64, string, error) {
	var meta chainMeta
	err := s.db.WithContext(ctx).Take(&meta, "asset_id = ?", assetID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, "", ErrUnknownAsset
	}
	return meta.TipHeight, meta.TipHash, err
}

func lockMeta(tx *gorm.DB, assetID string) (chainMeta, error) {
	var meta chainMeta
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Take(&meta, "asset_id = ?", assetID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return chainMeta{}, ErrUnknownAsset
	}
	return meta, err
}

func (s *Service) Send(ctx context.Context, assetID, from, to string, amount decimal.Decimal) (string, error) {
	if !amount.IsPositive() || from == "" || to == "" {
		return "", ErrBadRequest
	}
	txID := digest(assetID, from, to, amount.String(), uuid.NewString())
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		meta, err := lockMeta(tx, assetID)
		if err != nil {
			return err
		}
		height := meta.TipHeight
		raw, err := json.Marshal(txBody{From: from, To: to, Amount: amount.String()})
		if err != nil {
			return err
		}
		row := chainTx{AssetID: assetID, TxID: txID, BlockHeight: &height, Raw: raw, CreatedAt: time.Now().UTC()}
		if meta.Model == modelUTXO {
			if err := spendUTXO(tx, assetID, from, to, amount, txID, height); err != nil {
				return err
			}
		} else {
			if row.Nonce, err = debit(tx, assetID, from, amount); err != nil {
				return err
			}
			if err := credit(tx, assetID, to, amount); err != nil {
				return err
			}
		}
		return tx.Create(&row).Error
	})
	if err != nil {
		return "", err
	}
	return txID, nil
}

func debit(tx *gorm.DB, assetID, address string, amount decimal.Decimal) (int64, error) {
	var nonce int64
	err := tx.Raw(
		"UPDATE account_state SET balance = balance - ?, nonce = nonce + 1 WHERE asset_id = ? AND address = ? AND balance >= ? RETURNING nonce",
		amount, assetID, address, amount,
	).Row().Scan(&nonce)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrInsufficient
	}
	return nonce, err
}

func (s *Service) Reorg(ctx context.Context, assetID string, toHeight int64) (int64, string, error) {
	height, hash := int64(0), genesisHash
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		meta, err := lockMeta(tx, assetID)
		if err != nil {
			return err
		}
		if toHeight < 0 || toHeight > meta.TipHeight {
			return ErrHeightRange
		}
		dropped := tx.Model(&chainTx{}).Select("tx_id").Where("asset_id = ? AND block_height > ?", assetID, toHeight)
		if err := tx.Model(&utxoRow{}).Where("asset_id = ? AND spent_by IN (?)", assetID, dropped).Update("spent_by", nil).Error; err != nil {
			return err
		}
		if err := tx.Where("asset_id = ? AND block_height > ?", assetID, toHeight).Delete(&utxoRow{}).Error; err != nil {
			return err
		}
		if err := tx.Where("asset_id = ? AND block_height > ?", assetID, toHeight).Delete(&chainTx{}).Error; err != nil {
			return err
		}
		if err := tx.Where("asset_id = ? AND height > ?", assetID, toHeight).Delete(&chainBlock{}).Error; err != nil {
			return err
		}
		if toHeight > 0 {
			var block chainBlock
			if err := tx.Select("height", "hash").Take(&block, "asset_id = ? AND height = ?", assetID, toHeight).Error; err != nil {
				return err
			}
			height, hash = block.Height, block.Hash
		}
		return setTip(tx, assetID, height, hash)
	})
	if err != nil {
		return 0, "", err
	}
	return height, hash, nil
}

func spendUTXO(tx *gorm.DB, assetID, from, to string, amount decimal.Decimal, txID string, height int64) error {
	var coins []utxoRow
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("asset_id = ? AND address = ? AND spent_by IS NULL", assetID, from).
		Order("tx_id, output_index").Find(&coins).Error; err != nil {
		return err
	}
	used, sum := selectCoins(coins, amount)
	if sum.LessThan(amount) {
		return ErrInsufficient
	}
	keys := make([][]any, len(used))
	for i, coin := range used {
		keys[i] = []any{coin.TxID, coin.OutputIndex}
	}
	if err := tx.Model(&utxoRow{}).Where("asset_id = ? AND (tx_id, output_index) IN ?", assetID, keys).Update("spent_by", txID).Error; err != nil {
		return err
	}
	outs := []utxoRow{{AssetID: assetID, TxID: txID, OutputIndex: 0, Address: to, Amount: amount, BlockHeight: &height}}
	if change := sum.Sub(amount); change.IsPositive() {
		outs = append(outs, utxoRow{AssetID: assetID, TxID: txID, OutputIndex: 1, Address: from, Amount: change, BlockHeight: &height})
	}
	return tx.Create(&outs).Error
}

func selectCoins(coins []utxoRow, amount decimal.Decimal) ([]utxoRow, decimal.Decimal) {
	var sum decimal.Decimal
	for i, coin := range coins {
		sum = sum.Add(coin.Amount)
		if !sum.LessThan(amount) {
			return coins[:i+1], sum
		}
	}
	return coins, sum
}
