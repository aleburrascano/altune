package apispec_test

import (
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/events"
	"altune/api/shared/music"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/swaggest/jsonschema-go"
)

type shade string

const (
	shadeDark  shade = "dark"
	shadeLight shade = "light"
	shadeMixed shade = "mixed"
)

const shadeSame shade = "dark"

var _ = []shade{shadeDark, shadeLight, shadeMixed, shadeSame}

type paint struct {
	Name   string   `json:"name"`
	Shade  shade    `json:"shade"`
	Tags   []string `json:"tags"`
	Note   string   `json:"note,omitempty"`
	Parent *paint   `json:"parent"`
}

type paintInput struct {
	Name string `json:"name" required:"true"`
	Note string `json:"note"`
}

type paintQuery struct {
	Limit  int    `query:"limit" default:"20" maximum:"50"`
	Search string `query:"q" required:"true"`
	Skip   *int   `query:"skip"`
}

type wrapped struct{ When string }

func (wrapped) MarshalJSON() ([]byte, error) { return []byte(`"x"`), nil }

type exposed struct{ When string }

func (exposed) MarshalJSON() ([]byte, error) { return []byte(`"x"`), nil }

func (exposed) JSONSchema() (jsonschema.Schema, error) {
	var s jsonschema.Schema
	s.AddType(jsonschema.String)
	return s, nil
}

type holdsWrapped struct {
	Value wrapped `json:"value"`
}

type holdsExposed struct {
	Value exposed `json:"value"`
}

type holdsAny struct {
	Extra any `json:"extra"`
}

type holdsChan struct {
	Feed chan int `json:"feed"`
}

type holdsUnknownTag struct {
	Name string `json:"name" validate:"required"`
}

type holdsUnknownOption struct {
	Name string `json:"name,string"`
}

type holdsUntagged struct {
	Name string
}

func v1(t *testing.T, mount func(r chi.Router)) *chi.Mux {
	t.Helper()
	r := chi.NewRouter()
	r.Route("/v1", mount)
	return r
}

func noop(http.ResponseWriter, *http.Request) {}

var (
	asUser      = apispec.Auth(apispec.AuthUser)
	unthrottled = apispec.Rate(apispec.RateNone)
	natural     = apispec.Write(apispec.WriteNatural)
)

func build(t *testing.T, r chi.Routes) map[string]any {
	t.Helper()
	out, err := apispec.Build(r)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatalf("the document is not JSON: %v", err)
	}
	return doc
}

func at(t *testing.T, doc any, path ...string) any {
	t.Helper()
	cur := doc
	for _, key := range path {
		m, ok := cur.(map[string]any)
		if !ok {
			t.Fatalf("at %v: %q is not under an object", path, key)
		}
		cur, ok = m[key]
		if !ok {
			t.Fatalf("at %v: no %q", path, key)
		}
	}
	return cur
}

func buildErr(t *testing.T, r chi.Routes) string {
	t.Helper()
	_, err := apispec.Build(r)
	if err == nil {
		t.Fatal("Build succeeded, want an error")
	}
	return err.Error()
}

func TestBuild_RecordsMethodPathStatusAndParameters(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r.With(func(h http.Handler) http.Handler { return h }), "/paints/{paintId}", noop, asUser, unthrottled,
			apispec.Query[paintQuery](), apispec.Returns[paint](http.StatusOK))
		apispec.Post(r, "/paints", noop, asUser, unthrottled, natural, apispec.Body[paintInput](),
			apispec.Returns[paint](http.StatusCreated), apispec.Returns[paint](http.StatusOK))
		apispec.Delete(r, "/paints/{paintId}", noop, asUser, unthrottled, natural, apispec.Status(http.StatusNoContent))
	})

	doc := build(t, r)

	get := at(t, doc, "paths", "/v1/paints/{paintId}", "get")
	params := at(t, get, "parameters").([]any)
	var got []string
	for _, p := range params {
		m := p.(map[string]any)
		got = append(got, m["in"].(string)+":"+m["name"].(string)+":"+strconv.FormatBool(m["required"].(bool)))
	}
	want := "path:paintId:true,query:limit:false,query:q:true,query:skip:false"
	if strings.Join(got, ",") != want {
		t.Errorf("parameters = %v, want %s", got, want)
	}
	limit := at(t, params[1], "schema").(map[string]any)
	if limit["default"] != float64(20) || limit["maximum"] != float64(50) || limit["type"] != "integer" {
		t.Errorf("limit schema = %v, want integer, default 20, maximum 50", limit)
	}
	if at(t, doc, "paths", "/v1/paints", "post", "responses", "201") == nil || at(t, doc, "paths", "/v1/paints", "post", "responses", "200") == nil {
		t.Error("post lacks a declared status")
	}
	if at(t, doc, "paths", "/v1/paints", "post", "requestBody", "required") != true {
		t.Error("post body is not required")
	}
	if got := toStrings(at(t, doc, "components", "schemas", "PaintInput", "required")); strings.Join(got, ",") != "name" {
		t.Errorf("request required = %v, want only the field tagged required", got)
	}
}

func TestBuild_DeclaresTheIdempotencyKeyHeaderOfARouteThatReadsIt(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Post(r, "/paints", noop, asUser, unthrottled, apispec.Write(apispec.WriteKey),
			apispec.Body[paintInput](), apispec.IdempotencyKey(200), apispec.Returns[paint](http.StatusCreated))
		apispec.Post(r, "/inks", noop, asUser, unthrottled, natural,
			apispec.Body[paintInput](), apispec.Returns[paint](http.StatusCreated))
	})

	doc := build(t, r)

	params := at(t, doc, "paths", "/v1/paints", "post", "parameters").([]any)
	if len(params) != 1 {
		t.Fatalf("parameters = %v, want only the header", params)
	}
	header := params[0].(map[string]any)
	schema := header["schema"].(map[string]any)
	if header["in"] != "header" || header["name"] != "Idempotency-Key" || header["required"] != false ||
		schema["type"] != "string" || schema["minLength"] != float64(1) || schema["maxLength"] != float64(200) {
		t.Errorf("header = %v, want an optional string header of 1 to 200 characters", header)
	}
	if _, ok := at(t, doc, "paths", "/v1/inks", "post").(map[string]any)["parameters"]; ok {
		t.Error("a route that reads no key declares a header")
	}
}

func TestBuild_DescribesTheShapeTheDTOSends(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/paints", noop, asUser, unthrottled, apispec.Returns[paint](http.StatusOK))
	})

	doc := build(t, r)

	schema := at(t, doc, "components", "schemas", "Paint").(map[string]any)
	if got := toStrings(schema["required"]); strings.Join(got, ",") != "name,shade,tags,parent" {
		t.Errorf("required = %v, want the fields without omitempty in declared order", got)
	}
	props := schema["properties"].(map[string]any)
	if tags := props["tags"].(map[string]any); tags["type"] != "array" {
		t.Errorf("tags type = %v, want array and never null for a slice", tags["type"])
	}
	if _, ok := props["parent"].(map[string]any)["anyOf"]; !ok {
		t.Errorf("parent = %v, want a nullable reference", props["parent"])
	}
	shadeSchema := at(t, doc, "components", "schemas", "Shade").(map[string]any)
	if got := toStrings(shadeSchema["enum"]); strings.Join(got, ",") != "dark,light,mixed" {
		t.Errorf("shade enum = %v, want the const block in declared order", got)
	}
}

type spreadAcrossPackages struct {
	Paint paint                       `json:"paint"`
	State music.AcquisitionStatusName `json:"state"`
	Code  music.FailureCode           `json:"code"`
	Event events.EventType            `json:"event"`
	Stage events.AcquisitionStage     `json:"stage"`
}

func TestBuild_ReadsTheEnumValuesOfTypesFromSeveralPackages(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/spread", noop, asUser, unthrottled, apispec.Returns[spreadAcrossPackages](http.StatusOK))
	})

	doc := build(t, r)

	for _, name := range []string{"AcquisitionStatusName", "FailureCode", "EventType", "AcquisitionStage", "Shade"} {
		schema := at(t, doc, "components", "schemas", name).(map[string]any)
		if len(toStrings(schema["enum"])) == 0 {
			t.Errorf("%s enum is empty, want the const block of its own package", name)
		}
	}
	status := at(t, doc, "components", "schemas", "AcquisitionStatusName").(map[string]any)
	want := []string{string(music.AcquisitionStatusPending), string(music.AcquisitionStatusReady), string(music.AcquisitionStatusFailed)}
	if got := toStrings(status["enum"]); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("acquisition status enum = %v, want %v", got, want)
	}
}

type holdsFormattedText struct {
	Note string `json:"note" format:"text"`
}

func TestBuild_CarriesAFormatTagOntoTheStringSchema(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/notes", noop, asUser, unthrottled, apispec.Returns[holdsFormattedText](http.StatusOK))
	})

	doc := build(t, r)

	props := at(t, doc, "components", "schemas", "HoldsFormattedText", "properties").(map[string]any)
	if got := props["note"].(map[string]any)["format"]; got != "text" {
		t.Errorf("note format = %v, want text", got)
	}
}

func toStrings(v any) []string {
	var out []string
	for _, item := range v.([]any) {
		out = append(out, item.(string))
	}
	return out
}

func TestBuild_ListsTheErrorCodesAsOneProblemSchema(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/paints", noop, asUser, unthrottled, apispec.Returns[paint](http.StatusOK),
			apispec.Errors(apierror.CodeRequestInvalid, apierror.CodeRequestInvalidID, apierror.CodeInternal))
	})

	doc := build(t, r)

	codes := toStrings(at(t, doc, "components", "schemas", "Problem", "properties", "code", "enum"))
	want := 0
	for _, c := range apierror.Catalog() {
		want += len(c.Spellings())
	}
	if len(codes) != want {
		t.Errorf("Problem.code lists %d codes, want the %d spellings of the catalog", len(codes), want)
	}
	allOf := at(t, doc, "paths", "/v1/paints", "get", "responses", "400", "content", "application/problem+json", "schema", "allOf").([]any)
	narrowed := toStrings(at(t, allOf[1], "properties", "code", "enum"))
	if strings.Join(narrowed, ",") != "request.invalid_body,request.invalid_id" {
		t.Errorf("400 codes = %v, want the two invalid codes", narrowed)
	}
	if at(t, doc, "paths", "/v1/paints", "get", "responses", "500") == nil {
		t.Error("no 500 response")
	}
}

func TestBuild_DescribesAStreamByItsMediaType(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Stream(r, "/feed", noop, "text/event-stream", asUser, unthrottled)
	})

	doc := build(t, r)

	schema := at(t, doc, "paths", "/v1/feed", "get", "responses", "200", "content", "text/event-stream", "schema").(map[string]any)
	if schema["format"] != "binary" {
		t.Errorf("stream schema = %v, want binary", schema)
	}
}

func TestBuild_IgnoresRoutesOutsideV1(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/paints", noop, asUser, unthrottled, apispec.Returns[paint](http.StatusOK))
	})
	r.Get("/health", noop)

	doc := build(t, r)

	if paths := at(t, doc, "paths").(map[string]any); len(paths) != 1 {
		t.Errorf("paths = %v, want only /v1/paints", paths)
	}
}

type roundPaint struct {
	Shape string  `json:"shape" const:"round"`
	Width float64 `json:"width"`
}

type squarePaint struct {
	Shape string `json:"shape" const:"square"`
}

type untaggedPaint struct {
	Shape string `json:"shape"`
}

type shapedPaint struct{}

func (shapedPaint) MarshalJSON() ([]byte, error) { return []byte(`{}`), nil }
func (shapedPaint) UnionTag() string             { return "shape" }
func (shapedPaint) JSONSchemaOneOf() []any       { return []any{roundPaint{}, squarePaint{}} }

type looseShapedPaint struct{}

func (looseShapedPaint) MarshalJSON() ([]byte, error) { return []byte(`{}`), nil }
func (looseShapedPaint) UnionTag() string             { return "shape" }
func (looseShapedPaint) JSONSchemaOneOf() []any       { return []any{roundPaint{}, untaggedPaint{}} }

type twinShapedPaint struct{}

func (twinShapedPaint) MarshalJSON() ([]byte, error) { return []byte(`{}`), nil }
func (twinShapedPaint) UnionTag() string             { return "shape" }
func (twinShapedPaint) JSONSchemaOneOf() []any       { return []any{roundPaint{}, roundPaint{}} }

type holdsShapes struct {
	Shape *shapedPaint `json:"shape"`
}

type holdsLooseShapes struct {
	Shape looseShapedPaint `json:"shape"`
}

type holdsTwinShapes struct {
	Shape twinShapedPaint `json:"shape"`
}

func TestBuild_DescribesATaggedUnionAsOneOfWithADiscriminatorMapping(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/shapes", noop, asUser, unthrottled, apispec.Returns[holdsShapes](http.StatusOK))
	})

	doc := build(t, r)

	union := at(t, doc, "components", "schemas", "ShapedPaint").(map[string]any)
	if _, typed := union["type"]; typed {
		t.Errorf("union = %v, want no sibling type next to oneOf", union)
	}
	if got := len(union["oneOf"].([]any)); got != 2 {
		t.Errorf("oneOf has %d members, want 2", got)
	}
	discriminator := union["discriminator"].(map[string]any)
	mapping := discriminator["mapping"].(map[string]any)
	if discriminator["propertyName"] != "shape" || mapping["round"] != "#/components/schemas/RoundPaint" || mapping["square"] != "#/components/schemas/SquarePaint" {
		t.Errorf("discriminator = %v, want property shape mapped to both members", discriminator)
	}
	round := at(t, doc, "components", "schemas", "RoundPaint", "properties", "shape").(map[string]any)
	if round["const"] != "round" {
		t.Errorf("round member shape = %v, want const round", round)
	}
}

func TestBuild_FailsOnAUnionWhoseMemberHasNoConstTagValue(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/shapes", noop, asUser, unthrottled, apispec.Returns[holdsLooseShapes](http.StatusOK))
	})

	if msg := buildErr(t, r); !strings.Contains(msg, "apispec_test.untaggedPaint has no const tag") {
		t.Errorf("error = %q, want it to name the member without a const tag", msg)
	}
}

func TestBuild_FailsOnAUnionWhoseMembersShareATagValue(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/shapes", noop, asUser, unthrottled, apispec.Returns[holdsTwinShapes](http.StatusOK))
	})

	if msg := buildErr(t, r); !strings.Contains(msg, `share the tag value "round"`) {
		t.Errorf("error = %q, want it to name the shared tag value", msg)
	}
}

func TestBuild_FailsOnAV1RouteNotRegisteredThroughTheHelpers(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/paints", noop, asUser, unthrottled, apispec.Status(http.StatusOK))
		r.With(func(h http.Handler) http.Handler { return h }).Delete("/paints/{paintId}", noop)
	})

	msg := buildErr(t, r)

	if !strings.Contains(msg, "DELETE /v1/paints/{paintId}") || strings.Contains(msg, "GET /v1/paints,") {
		t.Errorf("error = %q, want it to name only the unregistered route", msg)
	}
}

func TestBuild_FailsOnAnOperationWithoutAResponse(t *testing.T) {
	r := v1(t, func(r chi.Router) { apispec.Get(r, "/paints", noop) })

	if msg := buildErr(t, r); !strings.Contains(msg, "GET /v1/paints") {
		t.Errorf("error = %q, want it to name the route", msg)
	}
}

func TestBuild_FailsAndNamesTheTypeItCannotDescribe(t *testing.T) {
	get := func(opts ...apispec.Option) func(r chi.Router) {
		return func(r chi.Router) {
			apispec.Get(r, "/a", noop, append([]apispec.Option{asUser, unthrottled}, opts...)...)
		}
	}
	cases := map[string]struct {
		register func(r chi.Router)
		want     string
	}{
		"custom MarshalJSON": {
			get(apispec.Returns[holdsWrapped](http.StatusOK)),
			"apispec_test.wrapped",
		},
		"unknown Go kind interface": {
			get(apispec.Returns[holdsAny](http.StatusOK)),
			"apispec_test.holdsAny.Extra",
		},
		"unknown Go kind chan": {
			get(apispec.Returns[holdsChan](http.StatusOK)),
			"apispec_test.holdsChan.Feed",
		},
		"unknown tag": {
			get(apispec.Returns[holdsUnknownTag](http.StatusOK)),
			`apispec_test.holdsUnknownTag.Name: unknown tag "validate"`,
		},
		"unknown json option": {
			get(apispec.Returns[holdsUnknownOption](http.StatusOK)),
			`unknown json option "string"`,
		},
		"untagged field": {
			get(apispec.Returns[holdsUntagged](http.StatusOK)),
			"apispec_test.holdsUntagged.Name: exported field has no json tag",
		},
		"query that is not a struct": {
			get(apispec.Query[string](), apispec.Status(http.StatusOK)),
			"a query type is a struct",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			msg := buildErr(t, v1(t, tc.register))

			if !strings.Contains(msg, tc.want) {
				t.Errorf("error = %q, want it to contain %q", msg, tc.want)
			}
		})
	}
}

func TestBuild_AcceptsACustomMarshalJSONThatNamesItsSchema(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/a", noop, asUser, unthrottled, apispec.Returns[holdsExposed](http.StatusOK))
	})

	doc := build(t, r)

	value := at(t, doc, "components", "schemas", "HoldsExposed", "properties", "value").(map[string]any)
	if value["type"] != "string" {
		t.Errorf("value = %v, want the explicit string schema", value)
	}
}

func TestBuild_FailsWhenTwoTypesWouldShareASchemaName(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/a", noop, asUser, unthrottled, returnsFirstDup())
		apispec.Get(r, "/b", noop, asUser, unthrottled, returnsSecondDup())
	})

	if msg := buildErr(t, r); !strings.Contains(msg, "share the schema name") {
		t.Errorf("error = %q, want a name clash", msg)
	}
}

func returnsFirstDup() apispec.Option {
	type dup struct {
		A string `json:"a"`
	}
	return apispec.Returns[dup](http.StatusOK)
}

func returnsSecondDup() apispec.Option {
	type dup struct {
		B string `json:"b"`
	}
	return apispec.Returns[dup](http.StatusOK)
}

func TestBuild_FailsOnAWriteThatSaysNothingAboutItsBody(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Post(r, "/paints", noop, asUser, unthrottled, natural, apispec.Status(http.StatusNoContent))
	})

	if msg := buildErr(t, r); !strings.Contains(msg, "POST /v1/paints") || !strings.Contains(msg, "NoBody") {
		t.Errorf("error = %q, want it to name the route and NoBody", msg)
	}
}

func TestBuild_AcceptsAWriteThatDeclaresItTakesNoBody(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Post(r, "/paints/{paintId}/retry", noop, asUser, unthrottled, natural,
			apispec.NoBody(), apispec.Status(http.StatusAccepted))
	})

	doc := build(t, r)

	if _, held := at(t, doc, "paths", "/v1/paints/{paintId}/retry", "post").(map[string]any)["requestBody"]; held {
		t.Error("a route that takes no body lists a request body")
	}
}

func TestBuild_FailsOnASuccessStatusThatCarriesABodyButNoSchema(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusCreated} {
		r := v1(t, func(r chi.Router) { apispec.Get(r, "/paints", noop, asUser, unthrottled, apispec.Status(status)) })

		if msg := buildErr(t, r); !strings.Contains(msg, "GET /v1/paints") || !strings.Contains(msg, "no schema") {
			t.Errorf("status %d: error = %q, want it to name the route and say it has no schema", status, msg)
		}
	}
}

func TestBuild_GivesAPartialContentStreamItsMediaType(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Stream(r, "/clip", noop, "audio/*", asUser, unthrottled, apispec.Status(http.StatusPartialContent))
	})

	doc := build(t, r)

	schema := at(t, doc, "paths", "/v1/clip", "get", "responses", "206", "content", "audio/*", "schema").(map[string]any)
	if schema["format"] != "binary" {
		t.Errorf("206 schema = %v, want binary", schema)
	}
}

func TestBuild_DocumentsAnObserveRouteAndTheTypeOfEachStreamFrame(t *testing.T) {
	r := chi.NewRouter()
	r.Route("/observe", func(r chi.Router) {
		apispec.Stream(r, "/feed", noop, "text/event-stream", apispec.Auth(apispec.AuthOperator), unthrottled,
			apispec.Frame[paint]())
	})

	doc := build(t, r)

	schema := at(t, doc, "paths", "/observe/feed", "get", "responses", "200", "content", "text/event-stream", "schema").(map[string]any)
	if schema["$ref"] != "#/components/schemas/Paint" {
		t.Errorf("frame schema = %v, want a reference to Paint", schema)
	}
}
