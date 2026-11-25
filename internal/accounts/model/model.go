package model

import (
	"time"

	"github.com/google/uuid"
)

type Profile struct {
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey;column:user_id"`
	Email       string
	DisplayName string `gorm:"column:display_name"`
	Scope       string
	CreatedAt   time.Time `gorm:"column:created_at"`
}

func (Profile) TableName() string { return "profiles" }

type Wallet struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID          uuid.UUID `gorm:"type:uuid;column:user_id"`
	AssetID         string    `gorm:"column:asset_id"`
	Address         string
	LedgerAccountID uuid.UUID `gorm:"type:uuid;column:ledger_account_id"`
	CreatedAt       time.Time `gorm:"column:created_at"`
}

func (Wallet) TableName() string { return "wallets" }
