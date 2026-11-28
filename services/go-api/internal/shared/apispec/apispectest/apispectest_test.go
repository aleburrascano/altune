package apispectest_test

import (
	"altune/go-api/internal/shared/apispec/apispectest"
	"fmt"
	"strings"
	"testing"
)

const spec = `{
  "paths": {"/v1/x": {"put": {
    "requestBody": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Thing"}}}},
    "responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Thing"}}}}}
  }}},
  "components": {"schemas": {
    "Thing": {"type": "object", "required": ["name", "tags"], "properties": {
      "name": {"type": "string", "enum": ["a", "b"]},
      "tags": {"type": "array", "items": {"type": "integer"}},
      "next": {"anyOf": [{"type": "null"}, {"$ref": "#/components/schemas/Thing"}]}
    }}
  }}
}`

type recorder struct {
	errs []string
}

func (r *recorder) Helper() {}

func (r *recorder) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

func (r *recorder) Fatalf(format string, args ...any) {
	panic(fmt.Sprintf(format, args...))
}

func TestResponseConforms(t *testing.T) {
	cases := map[string]struct {
		body string
		want string
	}{
		"matching body":     {`{"name":"a","tags":[1,2],"next":null}`, ""},
		"nested reference":  {`{"name":"a","tags":[],"next":{"name":"b","tags":[]}}`, ""},
		"missing key":       {`{"name":"a"}`, "$.tags: missing"},
		"unexpected key":    {`{"name":"a","tags":[],"extra":1}`, "$.extra: unexpected key"},
		"null for an array": {`{"name":"a","tags":null}`, "kind null"},
		"value off enum":    {`{"name":"z","tags":[]}`, "is not one of"},
		"fraction":          {`{"name":"a","tags":[1.5]}`, "$.tags[0]: kind number"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rec := &recorder{}

			apispectest.ResponseConforms(rec, []byte(spec), "PUT", "/v1/x", 200, []byte(tc.body))

			got := strings.Join(rec.errs, "\n")
			if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
				t.Errorf("errors = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRequestConforms_ReadsTheRequestBodySchema(t *testing.T) {
	rec := &recorder{}

	apispectest.RequestConforms(rec, []byte(spec), "PUT", "/v1/x", []byte(`{"name":"a"}`))

	if len(rec.errs) != 1 {
		t.Errorf("errors = %q, want the missing tags key", rec.errs)
	}
}
