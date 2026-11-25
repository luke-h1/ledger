package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
	"github.com/luke-h1/ledger/internal/platform/cache"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
)

type fakePrices struct {
	ledgerv1.PriceServiceClient
	asked []string
}

func (f *fakePrices) GetPrice(_ context.Context, req *ledgerv1.GetPriceRequest, _ ...grpc.CallOption) (*ledgerv1.GetPriceResponse, error) {
	f.asked = append(f.asked, req.GetAssetId())
	return &ledgerv1.GetPriceResponse{Price: &ledgerv1.Price{AssetId: req.GetAssetId(), Price: "1.00", Quote: "USD"}}, nil
}

type fakeLedger struct {
	ledgerv1.LedgerServiceClient
}

func (fakeLedger) ListAssets(context.Context, *ledgerv1.ListAssetsRequest, ...grpc.CallOption) (*ledgerv1.ListAssetsResponse, error) {
	return &ledgerv1.ListAssetsResponse{Assets: []*ledgerv1.Asset{{Id: "FAKEUSD", Symbol: "FAKEUSD", Name: "Fake USD"}}}, nil
}

type gqlResponse struct {
	Data   map[string]any   `json:"data"`
	Errors []map[string]any `json:"errors"`
	Detail string           `json:"detail"`
}

func catalog(t *testing.T) cache.KV {
	kv, _ := testKV(t)
	return kv
}

func doGraphQL(t *testing.T, s *Server, req *http.Request) (int, gqlResponse) {
	t.Helper()
	rec := httptest.NewRecorder()
	s.Router().ServeHTTP(rec, req)
	var out gqlResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out), rec.Body.String())
	return rec.Code, out
}

func postGraphQL(t *testing.T, body string) *http.Request {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/graphql", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func TestGraphQLVariables(t *testing.T) {
	prices := &fakePrices{}
	s := &Server{Prices: prices, Catalog: catalog(t)}
	code, res := doGraphQL(t, s, postGraphQL(t, `{"query":"query P($id: String!) { price(assetId: $id) { assetId price } }","variables":{"id":"FAKEBTC"}}`))
	require.Equal(t, http.StatusOK, code)
	require.Empty(t, res.Errors)
	require.Equal(t, []string{"FAKEBTC"}, prices.asked)
	require.Equal(t, "FAKEBTC", res.Data["price"].(map[string]any)["assetId"])
}

func TestGraphQLNullVariablesAndOperationName(t *testing.T) {
	s := &Server{Ledger: fakeLedger{}, Prices: &fakePrices{}, Catalog: catalog(t)}
	body := `{"query":"query A { assets { id } } query B { price(assetId: \"X\") { price } }","variables":null,"operationName":"A"}`
	code, res := doGraphQL(t, s, postGraphQL(t, body))
	require.Equal(t, http.StatusOK, code)
	require.Empty(t, res.Errors)
	require.Contains(t, res.Data, "assets")
	require.NotContains(t, res.Data, "price")
}

func TestGraphQLGet(t *testing.T) {
	s := &Server{Prices: &fakePrices{}, Catalog: catalog(t)}
	q := url.Values{"query": {"query P($id: String!) { price(assetId: $id) { quote } }"}, "variables": {`{"id":"FAKEETH"}`}}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/graphql?"+q.Encode(), nil)
	code, res := doGraphQL(t, s, req)
	require.Equal(t, http.StatusOK, code)
	require.Empty(t, res.Errors)
	require.Equal(t, "USD", res.Data["price"].(map[string]any)["quote"])
}

func TestGraphQLMalformedBody(t *testing.T) {
	code, res := doGraphQL(t, &Server{}, postGraphQL(t, `{"query":`))
	require.Equal(t, http.StatusBadRequest, code)
	require.Contains(t, res.Detail, "invalid JSON body")
}

func TestGraphQLMissingQuery(t *testing.T) {
	code, res := doGraphQL(t, &Server{}, postGraphQL(t, `{"variables":{}}`))
	require.Equal(t, http.StatusBadRequest, code)
	require.Equal(t, "query is required", res.Detail)
}

func TestGraphQLBadVariables(t *testing.T) {
	code, res := doGraphQL(t, &Server{}, postGraphQL(t, `{"query":"{ assets { id } }","variables":[1]}`))
	require.Equal(t, http.StatusBadRequest, code)
	require.Equal(t, "variables must be a JSON object", res.Detail)
}

func TestGraphQLSyntaxErrorIsSpecError(t *testing.T) {
	code, res := doGraphQL(t, &Server{}, postGraphQL(t, `{"query":"{ assets { "}`))
	require.Equal(t, http.StatusOK, code)
	require.Nil(t, res.Data)
	require.NotEmpty(t, res.Errors)
	require.Contains(t, res.Errors[0]["message"], "Syntax Error")
}

func TestGraphQLDepthLimit(t *testing.T) {
	deep := "{ a { b { c { d { e { f { g } } } } } } }"
	code, res := doGraphQL(t, &Server{}, postGraphQL(t, `{"query":"`+deep+`"}`))
	require.Equal(t, http.StatusBadRequest, code)
	require.Equal(t, "query is too deep", res.Detail)
}

func TestGraphQLDepthLimitFollowsFragments(t *testing.T) {
	q := "query { a { ...F } } fragment F on X { b { c { d { e { f { g } } } } } }"
	code, res := doGraphQL(t, &Server{}, postGraphQL(t, `{"query":"`+q+`"}`))
	require.Equal(t, http.StatusBadRequest, code)
	require.Equal(t, "query is too deep", res.Detail)
}

func TestGraphQLFieldLimit(t *testing.T) {
	q := "{ " + strings.Repeat("assets { id } ", 30) + "}"
	code, res := doGraphQL(t, &Server{}, postGraphQL(t, `{"query":"`+q+`"}`))
	require.Equal(t, http.StatusBadRequest, code)
	require.Equal(t, "query selects too many fields", res.Detail)
}

func TestGraphQLGetRejectsMutation(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/graphql?query="+url.QueryEscape("mutation { x }"), nil)
	code, _ := doGraphQL(t, &Server{}, req)
	require.Equal(t, http.StatusMethodNotAllowed, code)
}
