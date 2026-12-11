package wiring_test

import (
	authsurface "altune/api/auth/authtest"
	"altune/api/platform/auth/authtest"
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/jsoncontract"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

const openAPISpecPath = "../../../openapi.json"

func acquisitionRouter(t *testing.T) *chi.Mux {
	t.Helper()
	cfg := jwksConfig(t)
	cfg.YtDLPEnabled = true
	return productionRouterFor(t, cfg)
}

func TestWire_OpenAPISpec(t *testing.T) {
	t.Parallel()
	r := acquisitionRouter(t)

	spec := buildProductionSpec(t, r)

	jsoncontract.AssertExactFile(t, openAPISpecPath, spec)
}

const authMount = "/auth/v1"

func buildProductionSpec(t *testing.T, r chi.Router) []byte {
	t.Helper()
	surface := chi.NewRouter()
	surface.Mount(authMount, authsurface.SpecRoutes())
	surface.Mount("/", r)
	spec, err := apispec.Build(surface, authtest.ErrorCodes()...)
	if err != nil {
		t.Fatalf("Build the spec of the production router: %v", err)
	}
	return spec
}

type errorCodeEnums struct {
	Components struct {
		Schemas map[string]struct {
			Enum       []string `json:"enum"`
			Properties map[string]struct {
				Enum []string `json:"enum"`
			} `json:"properties"`
		} `json:"schemas"`
	} `json:"components"`
}

func TestWire_EveryErrorCodeTheSpecDeclaresIsInTheCatalog(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(openAPISpecPath)
	if err != nil {
		t.Fatalf("read the spec: %v", err)
	}
	var doc errorCodeEnums
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	spellings := map[string]bool{}
	for _, code := range apierror.Catalog() {
		for _, spelling := range code.Spellings() {
			spellings[spelling] = true
		}
	}
	enums := map[string][]string{
		"Problem.code":     doc.Components.Schemas["Problem"].Properties["code"].Enum,
		"ContentFetchCode": doc.Components.Schemas["ContentFetchCode"].Enum,
	}
	for name, values := range enums {
		if len(values) == 0 {
			t.Errorf("%s lists no code, so this check would pass without checking anything", name)
		}
		for _, value := range values {
			if !spellings[value] {
				t.Errorf("%s lists %q, which is no spelling of a catalog code", name, value)
			}
		}
	}
}

type specDocument struct {
	Paths map[string]map[string]struct {
		Responses map[string]json.RawMessage `json:"responses"`
	} `json:"paths"`
}

var pathParamPattern = regexp.MustCompile(`\{[^}]+\}`)

func TestWire_EveryOperationTheSpecSaysNeedsAuthRefusesARequestWithNoToken(t *testing.T) {
	t.Parallel()
	r := acquisitionRouter(t)
	var doc specDocument
	if err := json.Unmarshal(buildProductionSpec(t, r), &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	checked := 0
	for path, operations := range doc.Paths {
		if strings.HasPrefix(path, authMount+"/") {
			continue
		}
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
	t.Parallel()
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

var closedSetName = regexp.MustCompile(`(^|_)(kind|status|type|stage|state|confidence|provider|reason|role|level|mode|source|code|tier|relationship|quality|sort)$`)

func isUnclosedString(schema map[string]any) bool {
	if _, closed := schema["enum"]; closed {
		return false
	}
	if _, closed := schema["const"]; closed {
		return false
	}
	if _, formatted := schema["format"]; formatted {
		return false
	}
	switch kind := schema["type"].(type) {
	case string:
		return kind == "string"
	case []any:
		return slices.Contains(kind, any("string"))
	}
	return false
}

type specResponseDocument struct {
	Components struct {
		Schemas map[string]json.RawMessage `json:"schemas"`
	} `json:"components"`
	Paths map[string]map[string]struct {
		Responses map[string]struct {
			Content map[string]struct {
				Schema json.RawMessage `json:"schema"`
			} `json:"content"`
		} `json:"responses"`
	} `json:"paths"`
}

func refsOf(t *testing.T, raw json.RawMessage) map[string]bool {
	t.Helper()
	var node any
	if err := json.Unmarshal(raw, &node); err != nil {
		t.Fatalf("decode a schema: %v", err)
	}
	refs := map[string]bool{}
	collectRefs(node, refs)
	return refs
}

func responseRoots(doc specResponseDocument) []json.RawMessage {
	var roots []json.RawMessage
	for _, operations := range doc.Paths {
		for _, op := range operations {
			for _, response := range op.Responses {
				for _, media := range response.Content {
					roots = append(roots, media.Schema)
				}
			}
		}
	}
	return roots
}

func responseSchemaNames(t *testing.T, doc specResponseDocument) map[string]bool {
	t.Helper()
	reached := map[string]bool{}
	var queue []string
	visit := func(raw json.RawMessage) {
		for ref := range refsOf(t, raw) {
			name, found := strings.CutPrefix(ref, "#/components/schemas/")
			if found && !reached[name] {
				reached[name] = true
				queue = append(queue, name)
			}
		}
	}
	for _, root := range responseRoots(doc) {
		visit(root)
	}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		visit(doc.Components.Schemas[name])
	}
	return reached
}

func closedSetCandidates(t *testing.T, spec []byte) map[string]bool {
	t.Helper()
	var doc specResponseDocument
	if err := json.Unmarshal(spec, &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	found := map[string]bool{}
	for name := range responseSchemaNames(t, doc) {
		var schema struct {
			Properties map[string]map[string]any `json:"properties"`
		}
		if err := json.Unmarshal(doc.Components.Schemas[name], &schema); err != nil {
			t.Fatalf("decode schema %s: %v", name, err)
		}
		for field, property := range schema.Properties {
			if closedSetName.MatchString(strings.ToLower(field)) {
				found[name+"."+field] = isUnclosedString(property)
			}
		}
	}
	return found
}

func reportClosedSetFindings(t *testing.T, candidates map[string]bool) {
	t.Helper()
	for name, unclosed := range candidates {
		if unclosed {
			t.Errorf("%s is a response string named like a closed set but the spec gives it neither an enum nor a format: give it a Go string type with constants, or mark open text with a format tag (format:\"text\", or format:\"opaque\" for a token)", name)
		}
	}
}

func TestWire_EveryClosedSetFieldTheSpecHoldsIsAnEnumOrNamedFreeText(t *testing.T) {
	t.Parallel()
	candidates := closedSetCandidates(t, buildProductionSpec(t, acquisitionRouter(t)))
	if len(candidates) == 0 {
		t.Fatal("no field named like a closed set, so this test checked nothing")
	}
	reportClosedSetFindings(t, candidates)
}

func TestClosedSetCandidates_FlagsAPlainStringNamedLikeAClosedSetAndNotATypedOne(t *testing.T) {
	spec := []byte(`{
		"components": {"schemas": {
			"Thing": {"properties": {
				"kind": {"type": "string"},
				"status": {"type": "string", "enum": ["a"]},
				"stage": {"const": "x", "type": "string"},
				"note_type": {"type": "string", "format": "text"},
				"created_at": {"type": "string", "format": "date-time"},
				"title": {"type": "string"},
				"part": {"$ref": "#/components/schemas/Part"}
			}},
			"Part": {"properties": {"mode": {"type": "string"}}},
			"Ask": {"properties": {"kind": {"type": "string"}}}
		}},
		"paths": {"/v1/things": {"post": {
			"parameters": [{"name": "sort", "in": "query", "schema": {"type": "string"}}],
			"requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Ask"}}}},
			"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Thing"}}}}}
		}}}
	}`)

	got := closedSetCandidates(t, spec)

	want := map[string]bool{
		"Thing.kind":      true,
		"Thing.status":    false,
		"Thing.stage":     false,
		"Thing.note_type": false,
		"Part.mode":       true,
	}
	if !maps.Equal(got, want) {
		t.Errorf("candidates = %v, want %v", got, want)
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
