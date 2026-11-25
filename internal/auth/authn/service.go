package authn

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/luke-h1/ledger/internal/auth/claims"
	"github.com/luke-h1/ledger/internal/auth/model"
	"github.com/luke-h1/ledger/internal/auth/store"
)

const recoveryCodes = 8

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrBadInput           = errors.New("email and password are required")
	ErrLocked             = errors.New("temporarily locked")
	ErrRefreshReuse       = errors.New("refresh token reuse")
	ErrBadCode            = errors.New("invalid code")
)

type Locker interface {
	IsLocked(ctx context.Context, ids ...string) (bool, error)
	Failure(ctx context.Context, ids ...string) error
	Reset(ctx context.Context, ids ...string) error
}

type Session struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
	User         model.User
	SessionID    string
	RefreshID    uuid.UUID
	StepUpAt     int64
}

type Service struct {
	store      *store.Gorm
	hasher     *Hasher
	tokens     *Issuer
	locker     Locker
	refreshTTL time.Duration
	devCode    string
}

func New(st *store.Gorm, hasher *Hasher, tokens *Issuer, locker Locker, refreshTTL time.Duration, devCode string) *Service {
	return &Service{store: st, hasher: hasher, tokens: tokens, locker: locker, refreshTTL: refreshTTL, devCode: devCode}
}

func (s *Service) SignUp(ctx context.Context, email, password, displayName string) (Session, error) {
	email = normalizeEmail(email)
	if !validEmail(email) || len(password) < 8 {
		return Session{}, ErrBadInput
	}
	if displayName == "" {
		displayName, _, _ = strings.Cut(email, "@")
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return Session{}, err
	}
	user := newUser(email, hash, displayName, claims.ScopeUser)
	if err := s.store.CreateUser(ctx, &user); err != nil {
		return Session{}, err
	}
	return s.issue(ctx, s.store, user, uuid.New(), 0)
}

func (s *Service) Login(ctx context.Context, email, password, clientIP string) (Session, error) {
	email = normalizeEmail(email)
	lockIDs := lockoutIDs(email, clientIP)
	if err := s.ensureUnlocked(ctx, lockIDs); err != nil {
		s.hasher.Verify(s.hasher.dummy, password)
		return Session{}, err
	}
	user, err := s.store.UserByEmail(ctx, email)
	hash := s.hasher.dummy
	if err == nil {
		hash = user.PasswordHash
	} else if !errors.Is(err, store.ErrNotFound) {
		return Session{}, err
	}
	if !s.hasher.Verify(hash, password) || err != nil {
		s.noteFailure(ctx, lockIDs)
		return Session{}, ErrInvalidCredentials
	}
	s.noteReset(ctx, lockIDs)
	return s.issue(ctx, s.store, user, uuid.New(), 0)
}

func (s *Service) Refresh(ctx context.Context, rawToken string) (Session, error) {
	if rawToken == "" {
		return Session{}, ErrInvalidCredentials
	}
	sum := hashToken(rawToken)
	var session Session
	var reusedFamily uuid.UUID
	err := s.store.Transaction(ctx, func(tx *store.Gorm) error {
		current, err := tx.RefreshByHash(ctx, sum)
		if errors.Is(err, store.ErrNotFound) {
			return ErrInvalidCredentials
		}
		if err != nil {
			return err
		}
		if current.RevokedAt != nil || current.ReplacedBy != nil {
			reusedFamily = current.FamilyID
			return ErrRefreshReuse
		}
		if time.Now().After(current.ExpiresAt) {
			return ErrInvalidCredentials
		}
		user, err := tx.UserByID(ctx, current.UserID)
		if err != nil {
			return err
		}
		next, err := s.issue(ctx, tx, user, current.FamilyID, 0)
		if err != nil {
			return err
		}
		if err := tx.MarkReplaced(ctx, current.ID, next.RefreshID); err != nil {
			return err
		}
		session = next
		return nil
	})
	if errors.Is(err, ErrRefreshReuse) {
		return Session{}, errors.Join(err, s.store.RevokeFamily(ctx, reusedFamily))
	}
	return session, err
}

func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	return s.store.RevokeFamilyOf(ctx, hashToken(rawToken))
}

func (s *Service) SetupTOTP(ctx context.Context, userID uuid.UUID) (string, string, []string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", "", nil, err
	}
	secret := base64.RawStdEncoding.EncodeToString(buf)
	codes := make([]string, 0, recoveryCodes)
	rawCodes := make([]string, 0, recoveryCodes)
	for range recoveryCodes {
		item := make([]byte, 4)
		if _, err := rand.Read(item); err != nil {
			return "", "", nil, err
		}
		code := hex.EncodeToString(item)
		rawCodes = append(rawCodes, code)
		sum := sha256.Sum256([]byte(code))
		codes = append(codes, hex.EncodeToString(sum[:]))
	}
	encoded, err := json.Marshal(codes)
	if err != nil {
		return "", "", nil, err
	}
	email, err := s.store.SetupTOTP(ctx, userID, secret, encoded)
	if err != nil {
		return "", "", nil, err
	}
	url := "otpauth://totp/Ledger:" + email + "?secret=" + secret + "&issuer=Ledger"
	return secret, url, rawCodes, nil
}

func (s *Service) ConfirmTOTP(ctx context.Context, userID uuid.UUID, code string) error {
	if !s.acceptCode(code) {
		return ErrBadCode
	}
	return s.store.ConfirmTOTP(ctx, userID)
}

func (s *Service) VerifyStepUp(ctx context.Context, userID uuid.UUID, sessionID, code string) (Session, error) {
	if !s.acceptCode(code) {
		return Session{}, ErrBadCode
	}
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return Session{}, err
	}
	family, err := uuid.Parse(sessionID)
	if err != nil {
		family = uuid.New()
	}
	return s.issue(ctx, s.store, user, family, time.Now().Unix())
}

func (s *Service) acceptCode(code string) bool {
	return s.devCode != "" && code == s.devCode
}

func (s *Service) EnsureAdmin(ctx context.Context, email, password, displayName string) error {
	email = normalizeEmail(email)
	_, err := s.store.UserByEmail(ctx, email)
	if err == nil {
		return nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return err
	}
	user := newUser(email, hash, displayName, claims.ScopeAdmin)
	err = s.store.CreateUser(ctx, &user)
	if errors.Is(err, store.ErrEmailTaken) {
		return nil
	}
	return err
}

func newUser(email, passwordHash, displayName, scope string) model.User {
	return model.User{
		ID:            uuid.New(),
		Email:         email,
		PasswordHash:  passwordHash,
		DisplayName:   displayName,
		Scope:         scope,
		RecoveryCodes: []byte("[]"),
	}
}

func (s *Service) issue(ctx context.Context, st *store.Gorm, user model.User, familyID uuid.UUID, stepUpAt int64) (Session, error) {
	raw, hash, err := newRefresh()
	if err != nil {
		return Session{}, err
	}
	tok := model.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		FamilyID:  familyID,
		TokenHash: hash,
		ExpiresAt: time.Now().Add(s.refreshTTL),
	}
	if err := st.SaveRefresh(ctx, &tok); err != nil {
		return Session{}, err
	}
	access, err := s.tokens.Sign(user, familyID.String(), stepUpAt)
	if err != nil {
		return Session{}, err
	}
	return Session{
		AccessToken:  access,
		RefreshToken: raw,
		ExpiresIn:    int64(s.tokens.accessTTL.Seconds()),
		User:         user,
		SessionID:    familyID.String(),
		RefreshID:    tok.ID,
		StepUpAt:     stepUpAt,
	}, nil
}

func lockoutIDs(email, clientIP string) []string {
	if clientIP == "" {
		return []string{"email:" + email}
	}
	return []string{"email:" + email, "ip:" + clientIP}
}

func (s *Service) noteFailure(ctx context.Context, ids []string) {
	if err := s.locker.Failure(ctx, ids...); err != nil {
		slog.WarnContext(ctx, "lockout failure count", "err", err.Error())
	}
}

func (s *Service) noteReset(ctx context.Context, ids []string) {
	if err := s.locker.Reset(ctx, ids...); err != nil {
		slog.WarnContext(ctx, "lockout reset", "err", err.Error())
	}
}

func (s *Service) ensureUnlocked(ctx context.Context, ids []string) error {
	locked, err := s.locker.IsLocked(ctx, ids...)
	if err != nil {
		return err
	}
	if locked {
		return ErrLocked
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validEmail(email string) bool {
	at := strings.Index(email, "@")
	return at > 0 && at < len(email)-1 && !strings.Contains(email[at+1:], "@")
}

func newRefresh() (raw, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, hashToken(raw), nil
}

func hashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
