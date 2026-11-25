package jwtv

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/luke-h1/ledger/internal/auth/claims"
	"golang.org/x/sync/singleflight"
)

const (
	keyTTL          = 5 * time.Minute
	unknownKidPause = 10 * time.Second
	fetchTimeout    = 3 * time.Second
	maxJWKSBytes    = 1 << 16
)

var (
	errInvalidToken = errors.New("invalid token")
	errUnknownKid   = errors.New("unknown kid")
	errEmptyJWKS    = errors.New("empty jwks")
	errBadJWKSKey   = errors.New("jwks key")
)

type jwks struct {
	Keys []struct {
		X   string `json:"x"`
		Kid string `json:"kid"`
	} `json:"keys"`
}

type keySet struct {
	byKid   map[string]ed25519.PublicKey
	fetched time.Time
}

type Verifier struct {
	url        string
	client     *http.Client
	parser     *jwt.Parser
	sf         singleflight.Group
	set        atomic.Pointer[keySet]
	refreshing atomic.Bool
	lastMiss   atomic.Int64
	now        func() time.Time
}

func New(url, issuer string) *Verifier {
	return &Verifier{
		url:    url,
		client: &http.Client{Timeout: fetchTimeout},
		parser: jwt.NewParser(jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}), jwt.WithIssuer(issuer)),
		now:    time.Now,
	}
}

func (v *Verifier) Parse(ctx context.Context, token string) (*claims.Claims, error) {
	set, err := v.keys(ctx)
	if err != nil {
		return nil, err
	}
	out := &claims.Claims{}
	parsed, err := v.parser.ParseWithClaims(token, out, func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		return v.lookup(ctx, set, kid)
	})
	if err != nil || !parsed.Valid {
		return nil, errInvalidToken
	}
	return out, nil
}

func (v *Verifier) lookup(ctx context.Context, set *keySet, kid string) (ed25519.PublicKey, error) {
	if pub, ok := set.byKid[kid]; ok {
		return pub, nil
	}
	now := v.now()
	last := v.lastMiss.Load()
	if now.UnixNano()-last < int64(unknownKidPause) || !v.lastMiss.CompareAndSwap(last, now.UnixNano()) {
		return nil, errUnknownKid
	}
	fresh, err := v.fetch(context.WithoutCancel(ctx))
	if err != nil {
		return nil, errUnknownKid
	}
	if pub, ok := fresh.byKid[kid]; ok {
		return pub, nil
	}
	return nil, errUnknownKid
}

func (v *Verifier) keys(ctx context.Context) (*keySet, error) {
	if set := v.set.Load(); set != nil {
		if v.now().Sub(set.fetched) >= keyTTL {
			v.refreshAsync()
		}
		return set, nil
	}
	return v.fetch(context.WithoutCancel(ctx))
}

func (v *Verifier) refreshAsync() {
	if !v.refreshing.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer v.refreshing.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
		defer cancel()
		if _, err := v.fetch(ctx); err != nil {
			slog.Warn("jwks refresh, keeping current keys", "err", err.Error())
			v.retryLater()
		}
	}()
}

func (v *Verifier) retryLater() {
	cur := v.set.Load()
	next := *cur
	next.fetched = v.now().Add(unknownKidPause - keyTTL)
	v.set.CompareAndSwap(cur, &next)
}

func (v *Verifier) fetch(ctx context.Context) (*keySet, error) {
	out, err, _ := v.sf.Do("fetch", func() (any, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.url, nil)
		if err != nil {
			return nil, err
		}
		res, err := v.client.Do(req)
		if err != nil {
			return nil, err
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("jwks status %d", res.StatusCode)
		}
		raw, err := io.ReadAll(io.LimitReader(res.Body, maxJWKSBytes))
		if err != nil {
			return nil, err
		}
		return v.apply(raw)
	})
	if err != nil {
		return nil, err
	}
	return out.(*keySet), nil
}

func (v *Verifier) apply(raw []byte) (*keySet, error) {
	var doc jwks
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if len(doc.Keys) == 0 {
		return nil, errEmptyJWKS
	}
	set := &keySet{byKid: make(map[string]ed25519.PublicKey, len(doc.Keys)), fetched: v.now()}
	for _, k := range doc.Keys {
		pub, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil || len(pub) != ed25519.PublicKeySize {
			return nil, errBadJWKSKey
		}
		set.byKid[k.Kid] = pub
	}
	v.set.Store(set)
	return set, nil
}
