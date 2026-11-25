package authn

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/luke-h1/ledger/internal/auth/claims"
	"github.com/luke-h1/ledger/internal/auth/model"
)

var (
	amrPassword = []string{"pwd"}
	amrStepUp   = []string{"pwd", "otp"}
)

type Issuer struct {
	priv      ed25519.PrivateKey
	kid       string
	issuer    string
	accessTTL time.Duration
	jwks      []byte
}

func NewIssuer(seedHex, kid, issuer string, accessTTL time.Duration) (*Issuer, error) {
	seed, err := hex.DecodeString(seedHex)
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, errors.New("ed25519 seed must be 32 bytes of hex")
	}
	priv := ed25519.NewKeyFromSeed(seed)
	pub, _ := priv.Public().(ed25519.PublicKey)
	jwks, err := json.Marshal(map[string]any{
		"keys": []map[string]string{{
			"kty": "OKP",
			"crv": "Ed25519",
			"x":   base64.RawURLEncoding.EncodeToString(pub),
			"kid": kid,
			"use": "sig",
			"alg": "EdDSA",
		}},
	})
	if err != nil {
		return nil, err
	}
	return &Issuer{
		priv:      priv,
		kid:       kid,
		issuer:    issuer,
		accessTTL: accessTTL,
		jwks:      jwks,
	}, nil
}

func (i *Issuer) Sign(user model.User, sessionID string, stepUpAt int64) (string, error) {
	now := time.Now()
	claims := claims.Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID.String(),
			Issuer:    i.issuer,
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(i.accessTTL)),
		},
		Scope:    user.Scope,
		SID:      sessionID,
		StepUpAt: stepUpAt,
	}

	if stepUpAt > 0 {
		claims.AMR = amrStepUp
	} else {
		claims.AMR = amrPassword
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	tok.Header["kid"] = i.kid

	return tok.SignedString(i.priv)
}

func (i *Issuer) JWKS() []byte { return i.jwks }
