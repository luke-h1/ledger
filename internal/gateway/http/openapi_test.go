package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

const specFile = "../../../api/openapi.json"

const specServer = "http://localhost:8080"

func TestSpecDocumentsEveryRoute(t *testing.T) {
	raw, err := OpenAPI(specServer)
	require.NoError(t, err)
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	require.NoError(t, json.Unmarshal(raw, &doc))

	documented := map[string]bool{}
	for path, methods := range doc.Paths {
		for method := range methods {
			documented[strings.ToUpper(method)+" "+path] = true
		}
	}

	served := map[string]bool{}
	err = chi.Walk((&Server{}).Router(), func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if route != "/openapi.json" && route != "/docs" {
			served[method+" "+route] = true
		}
		return nil
	})
	require.NoError(t, err)

	require.Equal(t, served, documented)
}

func TestSpecFileIsCurrent(t *testing.T) {
	want, err := OpenAPI(specServer)
	require.NoError(t, err)
	got, err := os.ReadFile(specFile)
	require.NoError(t, err)
	require.Equal(t, string(want)+"\n", string(got), "api/openapi.json is stale, run make openapi")
}

func TestDocsServeScalarAndSpec(t *testing.T) {
	router := (&Server{PublicURL: specServer}).Router()

	docs := httptest.NewRecorder()
	router.ServeHTTP(docs, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/docs", nil))
	require.Equal(t, http.StatusOK, docs.Code)
	require.Contains(t, docs.Body.String(), "@scalar/api-reference")

	spec := httptest.NewRecorder()
	router.ServeHTTP(spec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/openapi.json", nil))
	require.Equal(t, http.StatusOK, spec.Code)
	require.Contains(t, spec.Header().Get("Content-Type"), "application/json")
	require.Contains(t, spec.Body.String(), `"openapi": "3.1.0"`)
}
