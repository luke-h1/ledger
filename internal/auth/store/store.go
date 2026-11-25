package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/luke-h1/ledger/internal/auth/model"
	"github.com/luke-h1/ledger/internal/platform/db"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email taken")
)

type Gorm struct{ db *gorm.DB }

func New(db *gorm.DB) *Gorm { return &Gorm{db: db} }

func (g *Gorm) MarkReplaced(ctx context.Context, id, replacedBy uuid.UUID) error {
	return g.db.WithContext(ctx).Model(&model.RefreshToken{}).Where("id = ?", id).Update("replaced_by", replacedBy).Error
}

func (g *Gorm) Transaction(ctx context.Context, fn func(*Gorm) error) error {
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&Gorm{db: tx})
	})
}

func (g *Gorm) CreateUser(ctx context.Context, user *model.User) error {
	err := g.db.WithContext(ctx).Create(user).Error

	if db.IsUniqueViolation(err) {
		return ErrEmailTaken
	}
	return err
}

func (g *Gorm) UserByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User

	err := g.db.WithContext(ctx).Where("email = ?", email).Take(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, ErrNotFound
	}
	return user, err
}

func (g *Gorm) UserByID(ctx context.Context, id uuid.UUID) (model.User, error) {
	var user model.User
	err := g.db.WithContext(ctx).Take(&user, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, ErrNotFound
	}
	return user, err
}

func (g *Gorm) SaveRefresh(ctx context.Context, tok *model.RefreshToken) error {
	return g.db.WithContext(ctx).Create(tok).Error
}

func (g *Gorm) RefreshByHash(ctx context.Context, hash string) (model.RefreshToken, error) {
	var tok model.RefreshToken
	err := g.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("token_hash = ?", hash).Take(&tok).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.RefreshToken{}, ErrNotFound
	}
	return tok, err
}

func (g *Gorm) RevokeFamily(ctx context.Context, familyID uuid.UUID) error {
	return g.db.WithContext(ctx).Model(&model.RefreshToken{}).Where("family_id = ? AND revoked_at IS NULL", familyID).Update("revoked_at", time.Now()).Error
}

func (g *Gorm) RevokeFamilyOf(ctx context.Context, tokenHash string) error {
	return g.db.WithContext(ctx).Exec(
		"UPDATE refresh_tokens SET revoked_at = ? WHERE family_id = (SELECT family_id FROM refresh_tokens WHERE token_hash = ?) AND revoked_at IS NULL",
		time.Now(), tokenHash,
	).Error
}

func (g *Gorm) SetupTOTP(ctx context.Context, id uuid.UUID, secret string, recovery []byte) (string, error) {
	var email string
	err := g.db.WithContext(ctx).Raw(
		"UPDATE users SET totp_secret = ?, totp_confirmed = FALSE, recovery_codes = ? WHERE id = ? RETURNING email",
		secret, datatypes.JSON(recovery), id,
	).Row().Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return email, err
}

func (g *Gorm) ConfirmTOTP(ctx context.Context, id uuid.UUID) error {
	res := g.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Update("totp_confirmed", true)
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrNotFound
	}
	return res.Error
}

const pruneBatch = 5000

func (g *Gorm) PruneRefresh(ctx context.Context, expiredBefore time.Time) (int64, error) {
	res := g.db.WithContext(ctx).Exec(
		"DELETE FROM refresh_tokens WHERE id IN (SELECT id FROM refresh_tokens WHERE expires_at < ? LIMIT ?)",
		expiredBefore, pruneBatch,
	)
	return res.RowsAffected, res.Error
}
