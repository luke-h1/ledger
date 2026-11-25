package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Asset struct {
	ID            string `gorm:"primaryKey"`
	Symbol        string
	Name          string
	Decimals      int32
	Model         string
	SupplyCap     decimal.NullDecimal `gorm:"column:supply_cap;type:numeric"`
	Confirmations int32
	MintedTotal   decimal.Decimal `gorm:"column:minted_total;type:numeric"`
}

func (Asset) TableName() string { return "assets" }

type Account struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	UserID    *uuid.UUID `gorm:"type:uuid;column:user_id"`
	AssetID   string     `gorm:"column:asset_id"`
	Kind      string
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (Account) TableName() string { return "accounts" }

type Balance struct {
	AccountID     uuid.UUID       `gorm:"type:uuid;primaryKey;column:account_id"`
	AssetID       string          `gorm:"primaryKey;column:asset_id"`
	Amount        decimal.Decimal `gorm:"type:numeric"`
	Sequence      int64
	AllowNegative bool `gorm:"column:allow_negative"`
}

func (Balance) TableName() string { return "balances" }

type Transfer struct {
	ID             uuid.UUID       `gorm:"type:uuid;primaryKey" json:"id"`
	UserID         *uuid.UUID      `gorm:"type:uuid;column:user_id" json:"user_id,omitempty"`
	FromAccount    uuid.UUID       `gorm:"type:uuid;column:from_account" json:"from_account_id"`
	ToAccount      uuid.UUID       `gorm:"type:uuid;column:to_account" json:"to_account_id"`
	AssetID        string          `gorm:"column:asset_id" json:"asset_id"`
	Amount         decimal.Decimal `gorm:"type:numeric" json:"amount"`
	Kind           string          `json:"kind"`
	Sequence       int64           `json:"sequence"`
	CreatedAt      time.Time       `gorm:"column:created_at" json:"created_at"`
	IdempotencyKey *string         `gorm:"column:idempotency_key" json:"idempotency_key,omitempty"`
}

func (Transfer) TableName() string { return "transfers" }

type JournalEntry struct {
	ID                 uuid.UUID `gorm:"type:uuid;primaryKey"`
	Sequence           int64
	TransferID         uuid.UUID       `gorm:"type:uuid;column:transfer_id"`
	AccountID          uuid.UUID       `gorm:"type:uuid;column:account_id"`
	AssetID            string          `gorm:"column:asset_id"`
	Amount             decimal.Decimal `gorm:"type:numeric"`
	CounterpartyUserID *uuid.UUID      `gorm:"type:uuid;column:counterparty_user_id"`
	CreatedAt          time.Time       `gorm:"column:created_at"`
}

func (JournalEntry) TableName() string { return "journal_entries" }

type Hold struct {
	ID            uuid.UUID       `gorm:"type:uuid;primaryKey"`
	UserID        uuid.UUID       `gorm:"type:uuid;column:user_id"`
	AccountID     uuid.UUID       `gorm:"type:uuid;column:account_id"`
	HoldAccountID uuid.UUID       `gorm:"type:uuid;column:hold_account_id"`
	AssetID       string          `gorm:"column:asset_id"`
	Amount        decimal.Decimal `gorm:"type:numeric"`
	Status        string
	TransferID    *uuid.UUID `gorm:"type:uuid;column:transfer_id"`
	CreatedAt     time.Time  `gorm:"column:created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at"`
}

func (Hold) TableName() string { return "holds" }
