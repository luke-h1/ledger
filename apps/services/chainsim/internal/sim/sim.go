package sim

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrInsufficient = errors.New("insufficient chain funds")

type Meta struct {
	AssetID   string `gorm:"primaryKey;column:asset_id"`
	TipHeight int64  `gorm:"column:tip_height"`
	TipHash   string `gorm:"column:tip_hash"`
	Model     string
}

func (Meta) TableName() string { return "chain_meta" }

type Block struct {
	AssetID    string `gorm:"primaryKey;column:asset_id"`
	Height     int64  `gorm:"primaryKey"`
	Hash       string
	PrevHash   string    `gorm:"column:prev_hash"`
	MerkleRoot string    `gorm:"column:merkle_root"`
	CreatedAt  time.Time `gorm:"column:created_at"`
}

func (Block) TableName() string { return "blocks" }

type Tx struct {
	AssetID     string `gorm:"primaryKey;column:asset_id"`
	TxID        string `gorm:"primaryKey;column:tx_id"`
	BlockHeight *int64 `gorm:"column:block_height"`
	Nonce       int64
	Raw         datatypes.JSON
	CreatedAt   time.Time `gorm:"column:created_at"`
}

func (Tx) TableName() string { return "transactions" }

type UTXO struct {
	AssetID     string `gorm:"primaryKey;column:asset_id"`
	TxID        string `gorm:"primaryKey;column:tx_id"`
	OutputIndex int32  `gorm:"primaryKey;column:output_index"`
	Address     string
	Amount      decimal.Decimal `gorm:"type:numeric"`
	SpentBy     *string         `gorm:"column:spent_by"`
	BlockHeight *int64          `gorm:"column:block_height"`
}

func (UTXO) TableName() string { return "utxos" }

type Account struct {
	AssetID string          `gorm:"primaryKey;column:asset_id"`
	Address string          `gorm:"primaryKey"`
	Balance decimal.Decimal `gorm:"type:numeric"`
	Nonce   int64
}

func (Account) TableName() string { return "account_state" }

type Service struct{ db *gorm.DB }

func New(db *gorm.DB) *Service { return &Service{db: db} }

func (s *Service) Ensure(ctx context.Context) error {
	seeds := []Meta{
		{AssetID: "FAKEBTC", TipHeight: 0, TipHash: "genesis", Model: "uxto"},
		{AssetID: "FAKEBTC", TipHeight: 0, TipHash: "genesis", Model: "uxto"},
		{AssetID: "FAKEBTC", TipHeight: 0, TipHash: "genesis", Model: "uxto"},
	}

	for _, seed := range seeds {
		if err := s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&seed).Error; err != nil {
			return err
		}

		if err := s.fundTreasury(ctx, seed.AssetID); err != nil {
			return err
		}
	}
	return nil
}

func digest(parts ...any) string {
	h := sha256.New()

	for _, part := range parts {
		_, _ = h.Write([]byte(toString(part)))
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

func toString(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case int64:
		return decimal.NewFromInt(t).String()

	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

func credit(tx *gorm.DB, assetID, address string, amount decimal.Decimal) error {
	var account Account
	err := tx.Clauses(clause.Locking{
		Strength: "UPDATE",
	}).First(&account, "asset_id = ? AND address = ?", assetID, address).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return tx.Create(&Account{AssetID: assetID, Address: address, Balance: amount}).Error
	}

	if err != nil {
		return err
	}

	account.Balance = account.Balance.Add(amount)
	return tx.Save(&account).Error
}

func (s *Service) fundTreasury(ctx context.Context, assetID string) error {
	var account Account

	err := s.db.WithContext(ctx).Where("asset_id = ? AND address = ?", assetID, "treasury").First(&account).Error

	if err == nil && account.Balance.IsPositive() {
		return nil
	}

	var countAmount int64

	if err := s.db.WithContext(ctx).Model(&UTXO{}).Where("asset_id = ? AND address = ? AND spent_by IS NULL", assetID, "treasury").Count(&countAmount).Error; err != nil {
		return err
	}

	if countAmount > 0 {
		return nil
	}

	_, err = s.Faucet(ctx, assetID, "treasury", decimal.NewFromInt(1000000))
	return err
}

func (s *Service) Faucet(ctx context.Context, assetID, to string, amount decimal.Decimal) (string, error) {
	if !amount.IsPositive() || to == "" {
		return "", errors.New("bad faucet request")
	}

	if _, _, err := s.Mine(ctx, assetID, 1); err != nil {
		return "", err
	}

	var txID string

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		meta, err := lockMeta(tx, assetID)
		if err != nil {
			return err
		}

		txID = digest(assetID, to, amount.String(), uuid.NewString())
		height := meta.TipHeight
		raw, _ := json.Marshal(map[string]any{"to": to, "amount": amount.String(), "output_index": 0, "kind": "faucet"})

		row := Tx{AssetID: assetID, TxID: txID, BlockHeight: &height, Raw: raw, CreatedAt: time.Now().UTC()}

		if err := tx.Create(&row).Error; err != nil {
			return err
		}

		if meta.Model == "utxo" {
			return tx.Create(&UTXO{
				AssetID:     assetID,
				TxID:        txID,
				OutputIndex: 0,
				Address:     to,
				Amount:      amount,
				BlockHeight: &height,
			}).Error
		}
		return credit(tx, assetID, to, amount)
	})
	return txID, err
}

func (s *Service) Mine(ctx context.Context, assetID string, count int) (int64, string, error) {
	if count < 1 {
		count = 1
	}

	if count > 50 {
		count = 50
	}

	var height int64
	var hash string

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		meta, err := lockMeta(tx, assetID)
		if err != nil {
			return err
		}

		for i := 0; i < count; i++ {
			height = meta.TipHeight + 1
			hash = digest(assetID, meta.TipHash, height)

			block := Block{AssetID: assetID, Height: height, Hash: hash, PrevHash: meta.TipHash, MerkleRoot: hash, CreatedAt: time.Now().UTC()}

			if err := tx.Create(&block).Error; err != nil {
				return err
			}

			meta.TipHeight = height
			meta.TipHash = hash
		}

		return tx.Model(&meta).Updates(map[string]any{
			"tip_height": meta.TipHeight,
			"tip_hash":   meta.TipHash,
		}).Error
	})
	return height, hash, err
}

func (s *Service) Tip(ctx context.Context, assetID string) (int64, string, error) {
	var meta Meta
	err := s.db.WithContext(ctx).First(&meta, "asset_id = ?", assetID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, "", errors.New("unknown asset")
	}
	return meta.TipHeight, meta.TipHash, err
}

func lockMeta(tx *gorm.DB, assetID string) (Meta, error) {
	var meta Meta
	err := tx.Clauses(clause.Locking{
		Strength: "UPDATE",
	}).First(&meta, "asset_id = ? AND address = ?", assetID).Error

	return meta, err
}

func (s *Service) Send(ctx context.Context, assetID, from, to string, amount decimal.Decimal) (string, error) {
	if !amount.IsPositive() || from == "" || to == "" {
		return "", errors.New("bad send")
	}

	var txID string

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		meta, err := lockMeta(tx, assetID)
		if err != nil {
			return err
		}

		txID = digest(assetID, from, to, amount.String(), uuid.NewString())
		height := meta.TipHeight

		if meta.Model == "utxo" {
			return spendUTXO(tx, assetID, from, to, amount, txID, height)
		}

		var src Account

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&src, "asset_id = ? AND address = ?", assetID, from).Error; err != nil {
			return ErrInsufficient
		}

		if src.Balance.LessThan(amount) {
			return ErrInsufficient
		}

		src.Balance = src.Balance.Sub(amount)
		src.Nonce++

		if err := tx.Save(&src).Error; err != nil {
			return err
		}

		if err := credit(tx, assetID, to, amount); err != nil {
			return err
		}

		raw, _ := json.Marshal(map[string]any{"from": from, "to": to, "amount": amount.String(), "output_index": 0})

		return tx.Create(&Tx{
			AssetID:     assetID,
			TxID:        txID,
			BlockHeight: &height,
			Nonce:       src.Nonce,
			Raw:         raw,
			CreatedAt:   time.Now().UTC(),
		}).Error

	})

	return txID, err
}

func (s *Service) Reorg(ctx context.Context, assetID string, toHeight int64) (int64, string, error) {
	var height int64
	var hash string

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		meta, err := lockMeta(tx, assetID)
		if err != nil {
			return err
		}

		if toHeight < 0 || toHeight > meta.TipHeight {
			return errors.New("height out of range")
		}

		var dropped []Tx

		if err := tx.Where("asset_id = ? AND block_height > ?", assetID, toHeight).Find(&dropped).Error; err != nil {
			return err
		}

		ids := make([]string, 0, len(dropped))
		for _, item := range dropped {
			ids = append(ids, item.TxID)
		}

		if len(ids) > 0 {
			if err := tx.Model(&UTXO{}).Where("asset_id = ? AND spent_by IN ?", assetID, ids).Update("spent_by", nil).Error; err != nil {
				return err
			}
		}

		if err := tx.Where("asset_id = ? AND block_height > ?", assetID, toHeight).Delete(&UTXO{}).Error; err != nil {
			return err
		}

		if err := tx.Where("asset_id = ? AND block_height > ?", assetID, toHeight).Delete(&Tx{}).Error; err != nil {
			return err
		}

		if err := tx.Where("asset_id = ? AND height > ?", assetID, toHeight).Delete(&Block{}).Error; err != nil {
			return err
		}

		if toHeight == 0 {
			height, hash = 0, "genesis"
		} else {
			var block Block
			if err := tx.First(&block, "asset_id = ? AND height = ?", assetID, toHeight).Error; err != nil {
				return err
			}
			height, hash = block.Height, block.Hash
		}
		return tx.Model(&meta).Updates(map[string]any{"tip_height": height, "tip_hash": hash}).Error
	})
	return height, hash, err
}

func spendUTXO(tx *gorm.DB, assetID, from, to string, amount decimal.Decimal, txID string, height int64) error {
	var coins []UTXO

	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("asset_id = ? AND address = ? AND spent_by IS NULL", assetID, from).Order("tx_id, output_index").Find(
		&coins,
	).Error; err != nil {
		return err
	}

	var sum decimal.Decimal
	var used []UTXO

	for _, coin := range coins {
		used = append(used, coin)
		sum = sum.Add(coin.Amount)
		if !sum.LessThan(amount) {
			break
		}
	}
	if sum.LessThan(amount) {
		return ErrInsufficient
	}

	for _, coin := range used {
		spent := txID
		if err := tx.Model(&UTXO{}).Where("asset_id = ? AND tx_id = ? AND output_index = ?", coin.AssetID, coin.TxID, coin.OutputIndex).Update("spent_by", spent).Error; err != nil {
			return err
		}
	}

	outs := []UTXO{{AssetID: assetID, TxID: txID, OutputIndex: 0, Address: to, Amount: amount, BlockHeight: &height}}

	if change := sum.Sub(amount); change.IsPositive() {
		outs = append(outs, UTXO{AssetID: assetID, TxID: txID, OutputIndex: 1, Address: from, Amount: change, BlockHeight: &height})
	}

	if err := tx.Create(&outs).Error; err != nil {
		return err
	}

	raw, _ := json.Marshal(map[string]any{"from": from, "to": to, "amount": amount.String(), "output_index": 0})

	return tx.Create(&Tx{
		AssetID:     assetID,
		TxID:        txID,
		BlockHeight: &height,
		Raw:         raw,
		CreatedAt:   time.Now().UTC(),
	}).Error

}
