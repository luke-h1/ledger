package model

import (
	"time"

	"github.com/google/uuid"

	"gorm.io/datatypes"
)

type User struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	Email         string    `gorm:"uniqueIndex"`
	PasswordHash  string    `gorm:"column:password_hash"`
	DisplayName   string    `gorm:"column:display_name"`
	Scope         string
	TotpSecret    *string        `gorm:"column:totp_secret"`
	TotpConfirmed bool           `gorm:"column:totp_confirmed"`
	RecoveryCodes datatypes.JSON `gorm:"column:recovery_codes;type:jsonb"`
	CreatedAt     time.Time      `gorm:"column:created_at"`
}

func (User) TableName() string { return "users" }

type RefreshToken struct {
	ID         uuid.UUID  `gorm:"type:uuid;primaryKey"`
	UserID     uuid.UUID  `gorm:"type:uuid;column:user_id"`
	FamilyID   uuid.UUID  `gorm:"type:uuid;column:family_id"`
	TokenHash  string     `gorm:"column:token_hash;uniqueIndex"`
	ExpiresAt  time.Time  `gorm:"column:expires_at"`
	RevokedAt  *time.Time `gorm:"column:revoked_at"`
	ReplacedBy *uuid.UUID `gorm:"type:uuid;column:replaced_by"`
	CreatedAt  time.Time  `gorm:"column:created_at"`
}

func (RefreshToken) TableName() string { return "refresh_tokens" }
