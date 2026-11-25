package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/gqlerrors"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
	ledgerv1 "github.com/luke-h1/ledger/gen/go/ledger/v1"
)

const (
	maxQueryDepth  = 6
	maxQueryFields = 50
)

var (
	errQueryRequired = errors.New("query is required")
	errBadVariables  = errors.New("variables must be a JSON object")
	errQueryTooDeep  = errors.New("query is too deep")
	errQueryTooWide  = errors.New("query selects too many fields")
)

type graphqlRequest struct {
	Query         string         `json:"query"`
	Variables     map[string]any `json:"variables"`
	OperationName string         `json:"operationName"`
}

func (s *Server) graphql(w http.ResponseWriter, r *http.Request) {
	var body []byte
	if r.Method != http.MethodGet {
		var ok bool
		if body, ok = s.readBody(w, r); !ok {
			return
		}
	}
	req, err := readGraphQLRequest(r, body)
	if err != nil {
		s.problem(w, http.StatusBadRequest, err.Error())
		return
	}

	doc, err := parser.Parse(parser.ParseParams{Source: req.Query})
	if err != nil {
		writeJSON(w, http.StatusOK, &graphql.Result{Errors: gqlerrors.FormatErrors(err)})
		return
	}
	if err := checkLimits(doc); err != nil {
		s.problem(w, http.StatusBadRequest, err.Error())
		return
	}
	if r.Method == http.MethodGet && hasMutation(doc, req.OperationName) {
		s.problem(w, http.StatusMethodNotAllowed, "mutations need POST")
		return
	}

	schema, err := s.schema()
	if err != nil {
		s.internalError(w, r, err)
		return
	}

	ctx := r.Context()
	if token, ok := bearerToken(r); ok {
		if c, err := s.Verifier.Parse(ctx, token); err == nil {
			ctx = context.WithValue(ctx, claimsKey{}, c)
		}
	}
	result := graphql.Do(graphql.Params{
		Schema:         schema,
		RequestString:  req.Query,
		VariableValues: req.Variables,
		OperationName:  req.OperationName,
		Context:        ctx,
	})
	writeJSON(w, http.StatusOK, result)
}

func readGraphQLRequest(r *http.Request, body []byte) (graphqlRequest, error) {
	var req graphqlRequest
	if r.Method == http.MethodGet {
		q := r.URL.Query()
		req.Query = q.Get("query")
		req.OperationName = q.Get("operationName")
		if raw := q.Get("variables"); raw != "" {
			if err := json.Unmarshal([]byte(raw), &req.Variables); err != nil {
				return req, errBadVariables
			}
		}
	} else {
		if err := json.Unmarshal(body, &req); err != nil {
			var typeErr *json.UnmarshalTypeError
			if errors.As(err, &typeErr) && typeErr.Field == "variables" {
				return req, errBadVariables
			}
			return req, fmt.Errorf("invalid JSON body: %w", err)
		}
	}
	if strings.TrimSpace(req.Query) == "" {
		return req, errQueryRequired
	}
	return req, nil
}

func hasMutation(doc *ast.Document, operationName string) bool {
	for _, def := range doc.Definitions {
		op, ok := def.(*ast.OperationDefinition)
		if !ok || op.Operation != ast.OperationTypeMutation {
			continue
		}
		if operationName == "" || (op.Name != nil && op.Name.Value == operationName) {
			return true
		}
	}
	return false
}

func checkLimits(doc *ast.Document) error {
	fragments := map[string]*ast.FragmentDefinition{}
	for _, def := range doc.Definitions {
		if frag, ok := def.(*ast.FragmentDefinition); ok && frag.Name != nil {
			fragments[frag.Name.Value] = frag
		}
	}
	for _, def := range doc.Definitions {
		op, ok := def.(*ast.OperationDefinition)
		if !ok {
			continue
		}
		fields := 0
		if depth := selectionDepth(op.SelectionSet, fragments, map[string]bool{}, &fields); depth > maxQueryDepth {
			return errQueryTooDeep
		}
		if fields > maxQueryFields {
			return errQueryTooWide
		}
	}
	return nil
}

func selectionDepth(set *ast.SelectionSet, fragments map[string]*ast.FragmentDefinition, visiting map[string]bool, fields *int) int {
	if set == nil {
		return 0
	}
	deepest := 0
	for _, sel := range set.Selections {
		switch node := sel.(type) {
		case *ast.Field:
			*fields++
			deepest = max(deepest, 1+selectionDepth(node.SelectionSet, fragments, visiting, fields))
		case *ast.InlineFragment:
			deepest = max(deepest, selectionDepth(node.SelectionSet, fragments, visiting, fields))
		case *ast.FragmentSpread:
			name := node.Name.Value
			frag, ok := fragments[name]
			if !ok || visiting[name] {
				continue
			}
			visiting[name] = true
			deepest = max(deepest, selectionDepth(frag.SelectionSet, fragments, visiting, fields))
			delete(visiting, name)
		}
	}
	return deepest
}

func priceFields(row price) map[string]any {
	return map[string]any{"assetId": row.AssetID, "price": row.Price, "quote": row.Quote}
}

func (s *Server) schema() (graphql.Schema, error) {
	s.schemaOnce.Do(func() {
		s.gqlSchema, s.gqlErr = s.buildSchema()
	})
	return s.gqlSchema, s.gqlErr
}

func (s *Server) buildSchema() (graphql.Schema, error) {
	asset := graphql.NewObject(graphql.ObjectConfig{Name: "Asset", Fields: graphql.Fields{
		"id": &graphql.Field{Type: graphql.String}, "symbol": &graphql.Field{Type: graphql.String}, "name": &graphql.Field{Type: graphql.String},
	}})
	priceType := graphql.NewObject(graphql.ObjectConfig{Name: "Price", Fields: graphql.Fields{
		"assetId": &graphql.Field{Type: graphql.String}, "price": &graphql.Field{Type: graphql.String}, "quote": &graphql.Field{Type: graphql.String},
	}})
	balance := graphql.NewObject(graphql.ObjectConfig{Name: "Balance", Fields: graphql.Fields{
		"assetId": &graphql.Field{Type: graphql.String}, "amount": &graphql.Field{Type: graphql.String}, "sequence": &graphql.Field{Type: graphql.Int},
	}})
	transfer := graphql.NewObject(graphql.ObjectConfig{Name: "Transfer", Fields: graphql.Fields{
		"id": &graphql.Field{Type: graphql.String}, "assetId": &graphql.Field{Type: graphql.String}, "amount": &graphql.Field{Type: graphql.String}, "kind": &graphql.Field{Type: graphql.String},
	}})
	query := graphql.NewObject(graphql.ObjectConfig{Name: "Query", Fields: graphql.Fields{
		"assets": &graphql.Field{Type: graphql.NewList(asset), Resolve: func(p graphql.ResolveParams) (any, error) {
			assets, err := s.allAssets(p.Context)
			if err != nil {
				return nil, err
			}
			out := make([]map[string]any, 0, len(assets))
			for _, row := range assets {
				out = append(out, map[string]any{"id": row.GetId(), "symbol": row.GetSymbol(), "name": row.GetName()})
			}
			return out, nil
		}},
		"prices": &graphql.Field{Type: graphql.NewList(priceType), Resolve: func(p graphql.ResolveParams) (any, error) {
			rows, err := s.prices(p.Context)
			if err != nil {
				return nil, err
			}
			out := make([]map[string]any, 0, len(rows))
			for _, row := range rows {
				out = append(out, priceFields(row))
			}
			return out, nil
		}},
		"balances": &graphql.Field{Type: graphql.NewList(balance), Resolve: func(p graphql.ResolveParams) (any, error) {
			user := claimsFrom(p.Context).Subject
			if user == "" {
				return []map[string]any{}, nil
			}
			res, err := s.Ledger.BatchGetBalances(p.Context, &ledgerv1.BatchGetBalancesRequest{Queries: []*ledgerv1.GetBalanceRequest{{UserId: user}}})
			if err != nil {
				return nil, err
			}
			out := make([]map[string]any, 0, len(res.GetBalances()))
			for _, row := range res.GetBalances() {
				out = append(out, map[string]any{"assetId": row.GetAssetId(), "amount": row.GetAmount(), "sequence": row.GetSequence()})
			}
			return out, nil
		}},
		"price": &graphql.Field{
			Type: priceType,
			Args: graphql.FieldConfigArgument{"assetId": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.String)}},
			Resolve: func(p graphql.ResolveParams) (any, error) {
				assetID, _ := p.Args["assetId"].(string)
				row, err := s.price(p.Context, assetID)
				if err != nil {
					return nil, err
				}
				return priceFields(row), nil
			},
		},
		"transfers": &graphql.Field{Type: graphql.NewList(transfer), Args: graphql.FieldConfigArgument{
			"limit": &graphql.ArgumentConfig{Type: graphql.Int},
		}, Resolve: func(p graphql.ResolveParams) (any, error) {
			user := claimsFrom(p.Context).Subject
			if user == "" {
				return []map[string]any{}, nil
			}
			limit, _ := p.Args["limit"].(int)
			res, err := s.Ledger.ListTransfers(p.Context, &ledgerv1.ListTransfersRequest{UserId: user, Limit: int32(limit)})
			if err != nil {
				return nil, err
			}
			out := make([]map[string]any, 0, len(res.GetTransfers()))
			for _, row := range res.GetTransfers() {
				out = append(out, map[string]any{"id": row.GetId(), "assetId": row.GetAssetId(), "amount": row.GetAmount(), "kind": row.GetKind()})
			}
			return out, nil
		}},
	}})

	return graphql.NewSchema(graphql.SchemaConfig{Query: query})
}
