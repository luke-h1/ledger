package jwtv

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/luke-h1/ledger/internal/auth/claims"
	"github.com/stretchr/testify/require"
)

const testIssuer = "http://auth.test"

type jwksServer struct {
	mu    sync.Mutex
	keys  map[string]ed25519.PublicKey
	hits  atomic.Int32
	down  atomic.Bool
	inner *httptest.Server
}

func newJWKSServer(t *testing.T) *jwksServer {
	t.Helper()
	s := &jwksServer{keys: map[string]ed25519.PublicKey{}}
	s.inner = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		s.hits.Add(1)
		if s.down.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		var doc struct {
			Keys []map[string]string `json:"keys"`
		}
		for kid, pub := range s.keys {
			doc.Keys = append(doc.Keys, map[string]string{"kid": kid, "x": base64.RawURLEncoding.EncodeToString(pub)})
		}
		_ = json.NewEncoder(w).Encode(doc)
	}))
	t.Cleanup(s.inner.Close)
	return s
}

func (s *jwksServer) add(t *testing.T, kid string) ed25519.PrivateKey {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	s.mu.Lock()
	s.keys[kid] = pub
	s.mu.Unlock()
	return priv
}

func sign(t *testing.T, priv ed25519.PrivateKey, kid string) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, &claims.Claims{RegisteredClaims: jwt.RegisteredClaims{
		Issuer:    testIssuer,
		Subject:   "user",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}})
	tok.Header["kid"] = kid
	out, err := tok.SignedString(priv)
	require.NoError(t, err)
	return out
}

func TestParseCachesKeysInProcess(t *testing.T) {
	srv := newJWKSServer(t)
	priv := srv.add(t, "k1")
	v := New(srv.inner.URL, testIssuer)

	for range 20 {
		claims, err := v.Parse(t.Context(), sign(t, priv, "k1"))
		require.NoError(t, err)
		require.Equal(t, "user", claims.Subject)
	}
	require.Equal(t, int32(1), srv.hits.Load())
}

func TestParseRefetchesOnRotatedKid(t *testing.T) {
	srv := newJWKSServer(t)
	first := srv.add(t, "k1")
	v := New(srv.inner.URL, testIssuer)
	_, err := v.Parse(t.Context(), sign(t, first, "k1"))
	require.NoError(t, err)
	require.Equal(t, int32(1), srv.hits.Load())

	rotated := srv.add(t, "k2")
	_, err = v.Parse(t.Context(), sign(t, rotated, "k2"))
	require.NoError(t, err)
	require.Equal(t, int32(2), srv.hits.Load())
}

func TestParseRejectsOtherIssuer(t *testing.T) {
	srv := newJWKSServer(t)
	priv := srv.add(t, "k1")
	v := New(srv.inner.URL, "http://someone-else")
	_, err := v.Parse(t.Context(), sign(t, priv, "k1"))
	require.Error(t, err)
}

func TestUnknownKidRefetchIsRateLimited(t *testing.T) {
	srv := newJWKSServer(t)
	srv.add(t, "k1")
	v := New(srv.inner.URL, testIssuer)
	_, other, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)

	for range 10 {
		_, err := v.Parse(t.Context(), sign(t, other, "forged"))
		require.Error(t, err)
	}
	require.Equal(t, int32(2), srv.hits.Load())
}

func TestKeepsKeysWhenRefreshFails(t *testing.T) {
	srv := newJWKSServer(t)
	priv := srv.add(t, "k1")
	v := New(srv.inner.URL, testIssuer)
	_, err := v.Parse(t.Context(), sign(t, priv, "k1"))
	require.NoError(t, err)

	srv.down.Store(true)
	v.now = func() time.Time { return time.Now().Add(5*time.Minute + time.Second) }
	for range 5 {
		_, err = v.Parse(t.Context(), sign(t, priv, "k1"))
		require.NoError(t, err)
	}
	require.Eventually(t, func() bool { return srv.hits.Load() >= 2 }, time.Second, 10*time.Millisecond)
}
