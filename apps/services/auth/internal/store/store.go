package store

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/luke-h1/ledger/apps/services/auth/internal/model"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email taken")
)

type Store interface {
	Transaction(ctx context.Context, fn func(Store) error) error
	CreateUser(ctx context.Context, user *model.User) error
	UserByEmail(ctx context.Context, email string) (model.User, error)
	UserByID(ctx context.Context, id uuid.UUID) (model.User, error)
	SaveRefresh(ctx context.Context, tok *model.RefreshToken) error
	RefreshByHash(ctx context.Context, hash string) (model.RefreshToken, error)
	MarkReplaced(ctx context.Context, id, replacedBy uuid.UUID) error
	RevokeFamily(ctx context.Context, familyID uuid.UUID) error
	UpdateTOTP(ctx context.Context, id uuid.UUID, secret *string, confirmed bool, recovery []byte) error
}

type Gorm struct{ db *gorm.DB }

func New(db *gorm.DB) *Gorm { return &Gorm{db: db} }

func (g *Gorm) MarkReplaced(ctx context.Context, id, replacedBy uuid.UUID) error {
	return g.db.WithContext(ctx).Model(&model.RefreshToken{}).Where("id = ?", id).Update("replaced_by", replacedBy).Error
}

func (g *Gorm) Transaction(ctx context.Context, fn func(Store) error) error {
	return g.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&Gorm{db: tx})
	})
}

func (g *Gorm) CreateUser(ctx context.Context, user *model.User) error {
	err := g.db.WithContext(ctx).Create(user).Error

	if isUnique(err) {
		return ErrEmailTaken
	}
	return err
}

func (g *Gorm) UserByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User

	err := g.db.WithContext(ctx).Where("email = ?").First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.User{}, ErrNotFound
	}
	return user, err
}

func (g *Gorm) UserByID(ctx context.Context, id uuid.UUID) (model.User, error) {
	var user model.User
	err := g.db.WithContext(ctx).First(&user, "id = ?", id).Error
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
	err := g.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("token_hash = ?", hash).First(&tok).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.RefreshToken{}, ErrNotFound
	}
	return tok, err
}

func (g *Gorm) RevokeFamily(ctx context.Context, familyID uuid.UUID) error {
	now := time.Now()
	return g.db.WithContext(ctx).Model(&model.RefreshToken{}).Where("family_id = ? AND revoked_at IS NULL", familyID).Update("revoked_at", now).Error
}

func (g *Gorm) UpdateTOTP(ctx context.Context, id uuid.UUID, secret *string, confirmed bool, recovery []byte) error {
	return g.db.WithContext(ctx).Model(&model.User{}).Where("id = ?", id).Updates(map[string]any{
		"totp_secret":    secret,
		"totp_confirmed": confirmed,
		"recovery_codes": datatypes.JSON(recovery),
	}).Error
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
