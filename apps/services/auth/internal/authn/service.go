package authn

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/luke-h1/ledger/apps/services/auth/internal/model"
	"github.com/luke-h1/ledger/apps/services/auth/internal/store"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrBadInput           = errors.New("email and password are required")
	ErrLocked             = errors.New("temporarily locked")
	ErrRefreshReuse       = errors.New("refresh token reuse")
	ErrBadCode            = errors.New("invalid code")
)

type Locker interface {
	IsLocked(ctx context.Context, id string) (bool, error)
	Failure(ctx context.Context, id string) error
	Reset(ctx context.Context, id string) error
}

type Session struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
	User         model.User
	SessionID    string
	RefreshID    string
	StepUpAt     int64
}

type Service struct {
	store      store.Store
	hasher     *Hasher
	tokens     *Issuer
	locker     Locker
	refreshTTL time.Duration
	devCode    string
}

func New(st store.Store, hasher *Hasher, tokens *Issuer, locker Locker, refreshTTL time.Duration, devCode string) *Service {
	return &Service{store: st, hasher: hasher, tokens: tokens, locker: locker, refreshTTL: refreshTTL, devCode: devCode}
}

func (s *Service) SignUp(ctx context.Context, email, password, displayName, clientIP string) (Session, error) {
	email = normalizeEmail(email)
	if !validEmail(email) || len(password) < 8 {
		return Session{}, ErrBadInput
	}
	if displayName == "" {
		displayName = strings.Split(email, "@")[0]
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return Session{}, err
	}
	user := model.User{
		ID:            uuid.New(),
		Email:         email,
		PasswordHash:  hash,
		DisplayName:   displayName,
		Scope:         "user",
		RecoveryCodes: []byte("[]"),
	}
	if err := s.store.CreateUser(ctx, &user); err != nil {
		if errors.Is(err, store.ErrEmailTaken) {
			return Session{}, store.ErrEmailTaken
		}
		return Session{}, err
	}
	return s.issue(ctx, s.store, user, uuid.New(), 0)
}

func (s *Service) Login(ctx context.Context, email, password, clientIP string) (Session, error) {
	email = normalizeEmail(email)
	if err := s.ensureUnlocked(ctx, email, clientIP); err != nil {
		s.hasher.Verify(s.hasher.Dummy(), password)
		return Session{}, err
	}
	user, err := s.store.UserByEmail(ctx, email)
	hash := s.hasher.Dummy()
	if err == nil {
		hash = user.PasswordHash
	} else if !errors.Is(err, store.ErrNotFound) {
		return Session{}, err
	}
	if !s.hasher.Verify(hash, password) || err != nil {
		s.noteFailure(ctx, email, clientIP)
		return Session{}, ErrInvalidCredentials
	}
	s.noteReset(ctx, email, clientIP)
	return s.issue(ctx, s.store, user, uuid.New(), 0)
}

func (s *Service) Refresh(ctx context.Context, rawToken string) (Session, error) {
	if rawToken == "" {
		return Session{}, ErrInvalidCredentials
	}
	sum := hashToken(rawToken)
	var session Session
	err := s.store.Transaction(ctx, func(tx store.Store) error {
		current, err := tx.RefreshByHash(ctx, sum)
		if errors.Is(err, store.ErrNotFound) {
			return ErrInvalidCredentials
		}
		if err != nil {
			return err
		}
		if current.RevokedAt != nil || current.ReplacedBy != nil || time.Now().After(current.ExpiresAt) {
			if current.RevokedAt != nil || current.ReplacedBy != nil {
				_ = tx.RevokeFamily(ctx, current.FamilyID)
				return ErrRefreshReuse
			}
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
		if err := tx.MarkReplaced(ctx, current.ID, uuid.MustParse(next.RefreshID)); err != nil {
			return err
		}
		session = next
		return nil
	})
	return session, err
}

func (s *Service) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	tok, err := s.store.RefreshByHash(ctx, hashToken(rawToken))
	if errors.Is(err, store.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.store.RevokeFamily(ctx, tok.FamilyID)
}

func (s *Service) SetupTOTP(ctx context.Context, userID uuid.UUID) (string, string, []string, error) {
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return "", "", nil, err
	}
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", "", nil, err
	}
	secret := base64.RawStdEncoding.EncodeToString(buf)
	codes := make([]string, 0, 8)
	rawCodes := make([]string, 0, 8)
	for i := 0; i < 8; i++ {
		item := make([]byte, 4)
		if _, err := rand.Read(item); err != nil {
			return "", "", nil, err
		}
		code := hex.EncodeToString(item)
		rawCodes = append(rawCodes, code)
		sum := sha256.Sum256([]byte(code))
		codes = append(codes, hex.EncodeToString(sum[:]))
	}
	encoded, _ := jsonMarshal(codes)
	if err := s.store.UpdateTOTP(ctx, user.ID, &secret, false, encoded); err != nil {
		return "", "", nil, err
	}
	url := "otpauth://totp/Ledger:" + user.Email + "?secret=" + secret + "&issuer=Ledger"
	return secret, url, rawCodes, nil
}

func (s *Service) ConfirmTOTP(ctx context.Context, userID uuid.UUID, code string) error {
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return err
	}
	if !s.acceptCode(code) {
		return ErrBadCode
	}
	secret := user.TotpSecret
	return s.store.UpdateTOTP(ctx, user.ID, secret, true, user.RecoveryCodes)
}

func (s *Service) VerifyStepUp(ctx context.Context, userID uuid.UUID, sessionID, code string) (Session, error) {
	if !s.acceptCode(code) {
		return Session{}, ErrBadCode
	}
	user, err := s.store.UserByID(ctx, userID)
	if err != nil {
		return Session{}, err
	}
	family := uuid.New()
	if sessionID != "" {
		if parsed, err := uuid.Parse(sessionID); err == nil {
			family = parsed
		}
	}
	return s.issue(ctx, s.store, user, family, time.Now().Unix())
}

func (s *Service) acceptCode(code string) bool {
	return s.devCode != "" && code == s.devCode
}

func jsonMarshal(v any) ([]byte, error) {
	return json.Marshal(v)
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
	user := model.User{
		ID:            uuid.New(),
		Email:         email,
		PasswordHash:  hash,
		DisplayName:   displayName,
		Scope:         "admin",
		RecoveryCodes: []byte("[]"),
	}
	err = s.store.CreateUser(ctx, &user)
	if errors.Is(err, store.ErrEmailTaken) {
		return nil
	}
	return err
}

func (s *Service) issue(ctx context.Context, st store.Store, user model.User, familyID uuid.UUID, stepUpAt int64) (Session, error) {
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
		ExpiresIn:    int64(s.tokens.AccessTTL().Seconds()),
		User:         user,
		SessionID:    familyID.String(),
		RefreshID:    tok.ID.String(),
		StepUpAt:     stepUpAt,
	}, nil
}

func (s *Service) noteFailure(ctx context.Context, email, clientIP string) {
	if s.locker == nil {
		return
	}
	_ = s.locker.Failure(ctx, "email:"+email)
	if clientIP != "" {
		_ = s.locker.Failure(ctx, "ip:"+clientIP)
	}
}

func (s *Service) noteReset(ctx context.Context, email, clientIP string) {
	if s.locker == nil {
		return
	}
	_ = s.locker.Reset(ctx, "email:"+email)
	if clientIP != "" {
		_ = s.locker.Reset(ctx, "ip:"+clientIP)
	}
}

func (s *Service) ensureUnlocked(ctx context.Context, email, clientIP string) error {
	if s.locker == nil {
		return nil
	}
	locked, err := s.locker.IsLocked(ctx, "email:"+email)
	if err != nil {
		return err
	}
	if locked {
		return ErrLocked
	}
	if clientIP == "" {
		return nil
	}
	locked, err = s.locker.IsLocked(ctx, "ip:"+clientIP)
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
