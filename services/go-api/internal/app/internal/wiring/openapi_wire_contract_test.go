package wiring_test

import (
	"altune/go-api/internal/platform/auth/authtest"
	"altune/go-api/internal/shared/apispec"
	"altune/go-api/internal/shared/jsoncontract"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

const openAPISpecPath = "../../../../openapi.json"

func acquisitionRouter(t *testing.T) *chi.Mux {
	t.Helper()
	cfg := jwksConfig(t)
	cfg.YtDLPEnabled = true
	return productionRouterFor(t, cfg)
}

func TestWire_OpenAPISpec(t *testing.T) {
	r := acquisitionRouter(t)

	spec := buildProductionSpec(t, r)

	jsoncontract.AssertExactFile(t, openAPISpecPath, spec)
}

func buildProductionSpec(t *testing.T, r chi.Routes) []byte {
	t.Helper()
	spec, err := apispec.Build(r, authtest.ErrorCodes()...)
	if err != nil {
		t.Fatalf("Build the spec of the production router: %v", err)
	}
	return spec
}

type specDocument struct {
	Paths map[string]map[string]struct {
		Responses map[string]json.RawMessage `json:"responses"`
	} `json:"paths"`
}

var pathParamPattern = regexp.MustCompile(`\{[^}]+\}`)

func TestWire_EveryOperationTheSpecSaysNeedsAuthRefusesARequestWithNoToken(t *testing.T) {
	r := acquisitionRouter(t)
	var doc specDocument
	if err := json.Unmarshal(buildProductionSpec(t, r), &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	checked := 0
	for path, operations := range doc.Paths {
		for method, op := range operations {
			_, listsAuth := op.Responses["401"]
			target := pathParamPattern.ReplaceAllString(path, "00000000-0000-4000-8000-000000000001")
			rec := httptest.NewRecorder()

			r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), strings.ToUpper(method), target, nil))

			if refused := rec.Code == http.StatusUnauthorized; refused != listsAuth {
				t.Errorf("%s %s: the spec lists a 401 = %v, but a request with no token answered %d", strings.ToUpper(method), path, listsAuth, rec.Code)
			}
			checked++
		}
	}
	if checked == 0 {
		t.Fatal("the spec holds no operation, so this test checked nothing")
	}
}

func collectRefs(node any, refs map[string]bool) {
	switch v := node.(type) {
	case map[string]any:
		for key, child := range v {
			if ref, ok := child.(string); ok && key == "$ref" {
				refs[ref] = true
				continue
			}
			collectRefs(child, refs)
		}
	case []any:
		for _, child := range v {
			collectRefs(child, refs)
		}
	}
}

func TestWire_EveryRefInTheSpecNamesASchemaTheSpecHolds(t *testing.T) {
	var doc struct {
		Components struct {
			Schemas map[string]json.RawMessage `json:"schemas"`
		} `json:"components"`
	}
	raw := buildProductionSpec(t, acquisitionRouter(t))
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	var whole any
	if err := json.Unmarshal(raw, &whole); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	refs := map[string]bool{}
	collectRefs(whole, refs)
	for ref := range refs {
		name, found := strings.CutPrefix(ref, "#/components/schemas/")
		if _, held := doc.Components.Schemas[name]; !found || !held {
			t.Errorf("the spec refers to %q, which it does not hold", ref)
		}
	}
}

func TestWire_OpenAPISpecFailsWhenAV1RouteSkipsTheHelpers(t *testing.T) {
	r := acquisitionRouter(t)
	r.Get("/v1/unregistered", func(http.ResponseWriter, *http.Request) {})

	_, err := apispec.Build(r)

	if err == nil || !strings.Contains(err.Error(), "GET /v1/unregistered") {
		t.Fatalf("Build error = %v, want it to name GET /v1/unregistered", err)
	}
}
