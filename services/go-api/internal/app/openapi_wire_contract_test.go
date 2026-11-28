package app_test

import (
	"altune/go-api/internal/shared/apispec"
	"altune/go-api/internal/shared/jsoncontract"
	"net/http"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

const openAPISpecPath = "../../openapi.json"

func acquisitionRouter(t *testing.T) *chi.Mux {
	t.Helper()
	cfg := jwksConfig(t)
	cfg.YtDLPEnabled = true
	return productionRouterFor(t, cfg)
}

func TestWire_OpenAPISpec(t *testing.T) {
	r := acquisitionRouter(t)

	spec, err := apispec.Build(r)
	if err != nil {
		t.Fatalf("Build the spec of the production router: %v", err)
	}

	jsoncontract.AssertExactFile(t, openAPISpecPath, spec)
}

func TestWire_OpenAPISpecFailsWhenAV1RouteSkipsTheHelpers(t *testing.T) {
	r := acquisitionRouter(t)
	r.Get("/v1/unregistered", func(http.ResponseWriter, *http.Request) {})

	_, err := apispec.Build(r)

	if err == nil || !strings.Contains(err.Error(), "GET /v1/unregistered") {
		t.Fatalf("Build error = %v, want it to name GET /v1/unregistered", err)
	}
}
