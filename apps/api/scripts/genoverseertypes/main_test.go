package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleSpec = `{
  "paths": {
    "/observe/status": {"get": {"responses": {
      "200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Status"}}}},
      "401": {"content": {"application/problem+json": {"schema": {"$ref": "#/components/schemas/Problem"}}}}
    }}},
    "/v1/other": {"get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Unrelated"}}}}}}}
  },
  "components": {"schemas": {
    "Status": {"type": "object", "required": ["db_latency_ms", "count", "checked_at", "rows"], "properties": {
      "db_latency_ms": {"type": "integer"},
      "count": {"type": "integer", "minimum": 0},
      "checked_at": {"type": "string", "format": "date-time"},
      "last_run": {"type": ["null", "string"], "format": "date-time"},
      "score": {"type": ["null", "number"]},
      "note": {"type": "string"},
      "2xx": {"type": "integer", "minimum": 0},
      "rows": {"type": "array", "items": {"$ref": "#/components/schemas/Row"}},
      "by_name": {"type": ["object", "null"], "additionalProperties": {"type": "integer"}}
    }},
    "Row": {"type": "object", "required": ["track_id"], "properties": {"track_id": {"type": "string"}}},
    "Problem": {"type": "object", "properties": {"code": {"type": "string"}}},
    "Unrelated": {"type": "object", "properties": {"x": {"type": "string"}}}
  }}
}`

func generated(t *testing.T, spec string) string {
	t.Helper()
	out, err := Generate([]byte(spec), "goapi")
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	return string(out)
}

func TestGenerate_ReadsAnEnumSchemaAsItsBaseType(t *testing.T) {
	spec := `{
  "paths": {"/observe/status": {"get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Status"}}}}}}}},
  "components": {"schemas": {
    "Status": {"type": "object", "required": ["state"], "properties": {"state": {"$ref": "#/components/schemas/State"}}},
    "State": {"type": "string", "enum": ["ok", "down"]}
  }}
}`

	out := strings.Join(strings.Fields(generated(t, spec)), " ")

	if !strings.Contains(out, "State string `json:\"state\"`") {
		t.Errorf("the state field is not a plain string:\n%s", out)
	}
	if strings.Contains(out, "type State") {
		t.Errorf("the output declares a type for an enum schema:\n%s", out)
	}
}

func TestGenerate_TypesEachSchemaAnObserveResponseReaches(t *testing.T) {
	out := generated(t, sampleSpec)

	for _, want := range []string{
		"package goapi",
		"type Status struct",
		"type Row struct",
		"DBLatencyMs int64 `json:\"db_latency_ms\"`",
		"Count uint64 `json:\"count\"`",
		"CheckedAt time.Time `json:\"checked_at\"`",
		"LastRun *time.Time `json:\"last_run,omitempty\"`",
		"Score *float64 `json:\"score,omitempty\"`",
		"Note string `json:\"note,omitempty\"`",
		"X2xx uint64 `json:\"2xx,omitempty\"`",
		"Rows []Row `json:\"rows\"`",
		"ByName map[string]int64 `json:\"by_name,omitempty\"`",
		"TrackID string `json:\"track_id\"`",
	} {
		if !strings.Contains(strings.Join(strings.Fields(out), " "), strings.Join(strings.Fields(want), " ")) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
	for _, unwanted := range []string{"type Problem", "type Unrelated"} {
		if strings.Contains(out, unwanted) {
			t.Errorf("the output holds %q, which no observe response reaches", unwanted)
		}
	}
}

func TestGenerate_IsTheSameOnEveryRun(t *testing.T) {
	first := generated(t, sampleSpec)

	for range 5 {
		if again := generated(t, sampleSpec); again != first {
			t.Fatalf("two runs differ:\n%s\n---\n%s", first, again)
		}
	}
}

func TestGenerate_FailsAndNamesWhatItCannotType(t *testing.T) {
	cases := map[string]struct {
		spec string
		want string
	}{
		"no observe route": {
			spec: `{"paths": {"/v1/x": {}}, "components": {"schemas": {}}}`,
			want: "/observe/",
		},
		"a dangling reference": {
			spec: `{"paths": {"/observe/x": {"get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/Gone"}}}}}}}}, "components": {"schemas": {}}}`,
			want: "Gone",
		},
		"an unknown type": {
			spec: `{"paths": {"/observe/x": {"get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/A"}}}}}}}}, "components": {"schemas": {"A": {"type": "object", "properties": {"f": {"type": "weird"}}}}}}`,
			want: "A.f",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := Generate([]byte(tc.spec), "goapi")

			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want it to mention %q", err, tc.want)
			}
		})
	}
}

func TestRun_WritesThenChecksTheFile(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "openapi.json")
	out := filepath.Join(dir, "wire.generated.go")
	if err := os.WriteFile(spec, []byte(sampleSpec), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer

	if code := run([]string{"--check", spec, out}, &stdout, &stderr); code != 1 || !strings.Contains(stderr.String(), "stale") {
		t.Fatalf("check on a missing file: code %d, stderr %q, want 1 and stale", code, stderr.String())
	}
	if code := run([]string{spec, out}, &stdout, &stderr); code != 0 {
		t.Fatalf("write: code %d, stderr %q", code, stderr.String())
	}
	stderr.Reset()
	if code := run([]string{"--check", spec, out}, &stdout, &stderr); code != 0 {
		t.Fatalf("check on a fresh file: code %d, stderr %q", code, stderr.String())
	}
}

func TestRun_RefusesTheWrongArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer

	if code := run([]string{"only-one"}, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), "usage") {
		t.Fatalf("code %d, stderr %q, want 2 and the usage line", code, stderr.String())
	}
}
