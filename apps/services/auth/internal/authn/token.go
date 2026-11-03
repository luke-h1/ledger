package authn

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/luke-h1/ledger/apps/services/auth/internal/model"
)

type Claims struct {
	jwt.RegisteredClaims
	Scope    string   `json:"scope"`
	SID      string   `json:"sid"`
	AMR      []string `json:"amr,omitempty"`
	StepUpAt int64    `json:"step_up_at,omitempty"`
}

type Issuer struct {
	priv      ed25519.PrivateKey
	pub       ed25519.PublicKey
	kid       string
	issuer    string
	accessTTL time.Duration
}

func NewIssuer(seedHex, kid, issuer string, accessTTL time.Duration) (*Issuer, error) {
	seed, err := hex.DecodeString(seedHex)
	if err != nil || len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("AUTH_ED25519_SEED must be 32 bytes of hex")
	}
	priv := ed25519.NewKeyFromSeed(seed)
	pub, ok := priv.Public().(ed25519.PublicKey)

	if !ok {
		return nil, fmt.Errorf("ed25519 public key")
	}
	return &Issuer{
		priv:      priv,
		pub:       pub,
		kid:       kid,
		issuer:    issuer,
		accessTTL: accessTTL,
	}, nil
}

func (i *Issuer) AccessTTL() time.Duration { return i.accessTTL }

func (i *Issuer) Sign(user model.User, sessionID string, stepUpAt int64) (string, error) {
	now := time.Now()
	claims := Claims{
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
		claims.AMR = []string{"pwd", "otp"}
	} else {
		claims.AMR = []string{"pwd"}
	}

	tok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	tok.Header["kid"] = i.kid

	return tok.SignedString(i.priv)
}

func (i *Issuer) JWKS() []byte {
	doc := map[string]any{
		"keys": []map[string]string{{
			"kty": "OKP",
			"crv": "Ed25519",
			"x":   base64.RawURLEncoding.EncodeToString(i.pub),
			"kid": i.kid,
			"use": "sig",
			"alg": "EdDSA",
		}},
	}
	b, _ := json.Marshal(doc)
	return b
}
