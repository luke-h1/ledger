package http

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/coder/websocket"
	"github.com/golang-jwt/jwt/v5"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/auth/claims"
	"github.com/luke-h1/ledger/internal/gateway/jwtv"
	"github.com/luke-h1/ledger/internal/platform/cache"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

const testIssuer = "http://auth.test"

type quietNotifier struct {
	ledgerv1.NotifierServiceClient
}

func (quietNotifier) ListEvents(context.Context, *ledgerv1.ListEventsRequest, ...grpc.CallOption) (*ledgerv1.ListEventsResponse, error) {
	return &ledgerv1.ListEventsResponse{}, nil
}

func testKV(t *testing.T) (cache.KV, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return cache.NewRedis(client), mr
}

type gateway struct {
	url   string
	token string
	redis *miniredis.Miniredis
}

func startGateway(t *testing.T) gateway {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]string{{"kid": "k1", "x": base64.RawURLEncoding.EncodeToString(pub)}}})
	}))
	t.Cleanup(jwks.Close)

	kv, mr := testKV(t)
	s := &Server{Tickets: kv, Notifier: quietNotifier{}, Verifier: jwtv.New(jwks.URL, testIssuer), CORSOrigin: "http://localhost:3000"}
	api := httptest.NewServer(s.Router())
	t.Cleanup(api.Close)

	c := &claims.Claims{Scope: claims.ScopeUser}
	c.Subject, c.Issuer, c.ExpiresAt = "user-1", testIssuer, jwt.NewNumericDate(time.Now().Add(time.Minute))
	tok := jwt.NewWithClaims(jwt.SigningMethodEdDSA, c)
	tok.Header["kid"] = "k1"
	signed, err := tok.SignedString(priv)
	require.NoError(t, err)
	return gateway{url: api.URL, token: signed, redis: mr}
}

func (g gateway) ticket(t *testing.T) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, g.url+"/v1/events/ticket", nil)
	require.NoError(t, err)
	req.Header.Set("Authorization", "Bearer "+g.token)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var body struct {
		Ticket    string `json:"ticket"`
		ExpiresIn int64  `json:"expires_in"`
	}
	require.NoError(t, json.NewDecoder(res.Body).Decode(&body))
	require.Equal(t, int64(60), body.ExpiresIn)
	return body.Ticket
}

func (g gateway) dial(t *testing.T, ticket string) int {
	t.Helper()
	url := "ws" + strings.TrimPrefix(g.url, "http") + "/v1/events/stream?ticket=" + ticket
	conn, res, err := websocket.Dial(t.Context(), url, nil)
	if res != nil && res.Body != nil {
		_ = res.Body.Close()
	}
	if err != nil {
		require.NotNil(t, res, err)
		return res.StatusCode
	}
	t.Cleanup(func() { _ = conn.Close(websocket.StatusNormalClosure, "") })
	return http.StatusSwitchingProtocols
}

func TestTicketOpensOneStream(t *testing.T) {
	g := startGateway(t)
	ticket := g.ticket(t)

	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := map[int]int{}
	for range 8 {
		wg.Go(func() {
			code := g.dial(t, ticket)
			mu.Lock()
			codes[code]++
			mu.Unlock()
		})
	}
	wg.Wait()
	require.Equal(t, map[int]int{http.StatusSwitchingProtocols: 1, http.StatusUnauthorized: 7}, codes)
}

func TestTicketExpiresAfterAMinute(t *testing.T) {
	g := startGateway(t)
	ticket := g.ticket(t)
	g.redis.FastForward(61 * time.Second)
	require.Equal(t, http.StatusUnauthorized, g.dial(t, ticket))
}

func TestStreamRejectsMissingAndUnknownTicket(t *testing.T) {
	g := startGateway(t)
	for _, ticket := range []string{"", "missing"} {
		require.Equal(t, http.StatusUnauthorized, g.dial(t, ticket), ticket)
	}
}

func TestTicketNeedsBearerToken(t *testing.T) {
	g := startGateway(t)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, g.url+"/v1/events/ticket", nil)
	require.NoError(t, err)
	res, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	_ = res.Body.Close()
	require.Equal(t, http.StatusUnauthorized, res.StatusCode)
}
