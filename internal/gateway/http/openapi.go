package http

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"

	"github.com/swaggest/jsonschema-go"
	"github.com/swaggest/openapi-go"
	"github.com/swaggest/openapi-go/openapi31"
)

const bearerScheme = "bearerAuth"

const scalarPage = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Ledger API</title>
  </head>
  <body>
    <script id="api-reference" data-url="/openapi.json" data-configuration='{"theme":"deepSpace"}'></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>
`

type access int

const (
	public access = iota
	authed
	admin
)

type cursorQuery struct {
	Limit  int    `query:"limit" minimum:"1" maximum:"100" description:"Page size."`
	Cursor string `query:"cursor" description:"Cursor from the previous page."`
}

type pageQuery struct {
	Limit int `query:"limit" minimum:"1" maximum:"100" description:"Page size."`
	Page  int `query:"page" minimum:"1" description:"Page number, starting at 1."`
}

type limitQuery struct {
	Limit int `query:"limit" minimum:"1" maximum:"100" description:"Maximum number of rows."`
}

type assetPath struct {
	Asset string `path:"asset" description:"Asset ID."`
}

type idempotencyHeader struct {
	Key string `header:"Idempotency-Key" required:"true" description:"Unique key per command. Reuse it to retry safely."`
}

type minSequenceHeader struct {
	MinSequence int64 `header:"X-Ledger-Min-Sequence" description:"Read from the primary until this ledger sequence is visible."`
}

type refreshCookie struct {
	Token string `cookie:"refresh_token" description:"Refresh token set by login, signup and refresh."`
}

type ticketQuery struct {
	Ticket string `query:"ticket" required:"true" description:"One-time ticket from POST /v1/events/ticket."`
}

type entriesRequest struct {
	cursorQuery
	minSequenceHeader
	AssetID string `query:"asset_id" description:"Only entries for this asset."`
}

type balancesRequest struct {
	minSequenceHeader
}

type transferRequest struct {
	idempotencyHeader
	transferInput
}

type mintRequest struct {
	idempotencyHeader
	mintInput
}

type withdrawalRequest struct {
	idempotencyHeader
	withdrawalInput
}

type documentRequest struct {
	idempotencyHeader
	documentInput
}

type purgeRequest struct {
	idempotencyHeader
}

type transferCreated struct {
	transferResult
	Sequence int64 `header:"X-Ledger-Sequence" json:"-" description:"Ledger sequence of the transfer. Send it back as X-Ledger-Min-Sequence."`
}

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type graphqlBody struct {
	Query         string         `json:"query"`
	Variables     map[string]any `json:"variables,omitempty"`
	OperationName string         `json:"operationName,omitempty"`
}

type graphqlResult struct {
	Data   map[string]any   `json:"data,omitempty"`
	Errors []map[string]any `json:"errors,omitempty"`
}

type operation struct {
	method  string
	path    string
	tag     string
	summary string
	access  access
	req     any
	res     any
	status  int
	errors  []int
}

var operations = []operation{
	{http.MethodPost, "/v1/auth/signup", "Auth", "Create an account and sign in.", public, new(credentials), new(sessionBody), http.StatusCreated, []int{400, 409}},
	{http.MethodPost, "/v1/auth/login", "Auth", "Sign in with email and password.", public, new(loginInput), new(sessionBody), http.StatusOK, []int{400, 401, 429}},
	{http.MethodPost, "/v1/auth/refresh", "Auth", "Exchange the refresh cookie for a new session.", public, new(refreshCookie), new(sessionBody), http.StatusOK, []int{401}},
	{http.MethodPost, "/v1/auth/logout", "Auth", "Revoke the refresh token and clear the cookie.", public, new(refreshCookie), nil, http.StatusNoContent, nil},
	{http.MethodPost, "/v1/auth/step-up", "Auth", "Raise the session with a TOTP code.", authed, new(codeInput), new(sessionBody), http.StatusOK, []int{400, 401}},
	{http.MethodPost, "/v1/auth/totp/setup", "Auth", "Start TOTP setup.", authed, nil, new(totpSetupResult), http.StatusOK, []int{401}},
	{http.MethodPost, "/v1/auth/totp/confirm", "Auth", "Confirm TOTP setup with a code.", authed, new(codeInput), new(totpConfirmResult), http.StatusOK, []int{400, 401}},
	{http.MethodGet, "/v1/me", "Account", "Get the signed-in user.", authed, nil, new(userBody), http.StatusOK, []int{401}},
	{http.MethodGet, "/v1/assets", "Market", "List assets.", public, new(pageQuery), new(assetsPage), http.StatusOK, []int{400}},
	{http.MethodGet, "/v1/prices", "Market", "List prices.", public, nil, new(priceList), http.StatusOK, nil},
	{http.MethodGet, "/v1/prices/{asset}", "Market", "Get the price of one asset.", public, new(assetPath), new(price), http.StatusOK, []int{404}},
	{http.MethodGet, "/v1/balances", "Ledger", "List your balances.", authed, new(balancesRequest), new(balanceList), http.StatusOK, []int{401}},
	{http.MethodGet, "/v1/entries", "Ledger", "List your journal entries.", authed, new(entriesRequest), new(entryPage), http.StatusOK, []int{400, 401}},
	{http.MethodGet, "/v1/transfers", "Ledger", "List your transfers.", authed, new(cursorQuery), new(transferPage), http.StatusOK, []int{400, 401}},
	{http.MethodPost, "/v1/transfers", "Ledger", "Send an asset to another user.", authed, new(transferRequest), new(transferCreated), http.StatusCreated, []int{400, 401, 409}},
	{http.MethodPost, "/v1/faucet", "Chain", "Request test funds from the chain simulator.", authed, new(faucetInput), new(faucetResult), http.StatusAccepted, []int{400, 401}},
	{http.MethodGet, "/v1/deposits", "Chain", "List your deposits.", authed, new(cursorQuery), new(depositPage), http.StatusOK, []int{400, 401}},
	{http.MethodPost, "/v1/withdrawals", "Chain", "Request a withdrawal.", authed, new(withdrawalRequest), new(withdrawalResult), http.StatusCreated, []int{400, 401, 403, 409}},
	{http.MethodGet, "/v1/withdrawals", "Chain", "List your withdrawals.", authed, new(limitQuery), new(withdrawalList), http.StatusOK, []int{400, 401}},
	{http.MethodGet, "/v1/documents", "Documents", "List your documents.", authed, new(limitQuery), new(documentList), http.StatusOK, []int{400, 401}},
	{http.MethodPost, "/v1/documents", "Documents", "Request a document.", authed, new(documentRequest), new(documentResult), http.StatusCreated, []int{400, 401}},
	{http.MethodPost, "/v1/devices", "Notifications", "Register a push device.", authed, new(deviceInput), new(deviceResult), http.StatusOK, []int{400, 401}},
	{http.MethodGet, "/v1/events", "Notifications", "List your recent events.", authed, new(limitQuery), new(eventList), http.StatusOK, []int{400, 401}},
	{http.MethodPost, "/v1/events/ticket", "Notifications", "Get a one-time ticket for the event stream.", authed, nil, new(ticketResult), http.StatusOK, []int{401}},
	{http.MethodGet, "/v1/events/stream", "Notifications", "Open the event stream as a WebSocket.", public, new(ticketQuery), nil, http.StatusSwitchingProtocols, []int{401}},
	{http.MethodGet, "/v1/graphql", "GraphQL", "Run a GraphQL query from the query string.", public, nil, new(graphqlResult), http.StatusOK, []int{400}},
	{http.MethodPost, "/v1/graphql", "GraphQL", "Run a GraphQL query.", public, new(graphqlBody), new(graphqlResult), http.StatusOK, []int{400}},
	{http.MethodPost, "/v1/admin/mint", "Admin", "Mint an asset to a user.", admin, new(mintRequest), new(transferCreated), http.StatusCreated, []int{400, 401, 403, 409}},
	{http.MethodPost, "/v1/admin/cache/purge", "Admin", "Purge the price cache.", admin, new(purgeRequest), new(purgeResult), http.StatusOK, []int{400, 401, 403}},
}

func schemaName(_ reflect.Type, defaultName string) string {
	for _, prefix := range []string{"Http", "V1", "Pagination"} {
		if name, ok := strings.CutPrefix(defaultName, prefix); ok && name != "" {
			defaultName = name
		}
	}
	if defaultName == "Info" {
		return "Pagination"
	}
	return strings.ToUpper(defaultName[:1]) + defaultName[1:]
}

func nonNullSlices(params jsonschema.InterceptNullabilityParams) {
	if params.NullAdded && params.Type.Kind() == reflect.Slice {
		params.Schema.Type = new(jsonschema.Type).WithSimpleTypes(jsonschema.Array)
	}
}

func requireJSONFields(params jsonschema.InterceptPropParams) error {
	if !params.Processed {
		return nil
	}
	tag, ok := params.Field.Tag.Lookup("json")
	if !ok || tag == "-" || strings.Contains(tag, ",omitempty") {
		return nil
	}
	params.ParentSchema.Required = append(params.ParentSchema.Required, params.Name)
	return nil
}

func OpenAPI(serverURL string) ([]byte, error) {
	reflector := openapi31.NewReflector()
	reflector.DefaultOptions = append(reflector.DefaultOptions,
		jsonschema.InterceptDefName(schemaName),
		jsonschema.InterceptProp(requireJSONFields),
		jsonschema.InterceptNullability(nonNullSlices),
	)
	spec := reflector.SpecEns()
	spec.Info.Title = "Ledger API"
	spec.Info.Version = "1.0.0"
	spec.Info.WithDescription("Public REST and GraphQL API of the ledger gateway.")
	spec.WithServers(openapi31.Server{URL: serverURL})
	spec.SetHTTPBearerTokenSecurity(bearerScheme, "JWT", "Access token from login, signup or refresh.")

	for _, def := range operations {
		oc, err := reflector.NewOperationContext(def.method, def.path)
		if err != nil {
			return nil, err
		}
		oc.SetTags(def.tag)
		oc.SetSummary(def.summary)
		if def.req != nil {
			oc.AddReqStructure(def.req)
		}
		oc.AddRespStructure(def.res, openapi.WithHTTPStatus(def.status))
		for _, code := range def.errors {
			oc.AddRespStructure(new(problem), openapi.WithHTTPStatus(code), openapi.WithContentType("application/problem+json"))
		}
		if def.access != public {
			oc.AddSecurity(bearerScheme)
		}
		if err := reflector.AddOperation(oc); err != nil {
			return nil, err
		}
	}
	return json.MarshalIndent(spec, "", "  ")
}

func (s *Server) openAPI(w http.ResponseWriter, r *http.Request) {
	s.specOnce.Do(func() { s.spec, s.specErr = OpenAPI(s.PublicURL) })
	if s.specErr != nil {
		s.internalError(w, r, s.specErr)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(s.spec)
}

func (s *Server) docs(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(scalarPage))
}
