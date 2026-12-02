package apispectest

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
)

const refPrefix = "#/components/schemas/"

type T interface {
	Helper()
	Errorf(format string, args ...any)
	Fatalf(format string, args ...any)
}

type checker struct {
	doc map[string]any
}

func RequestConforms(t T, spec []byte, method, path string, body []byte) {
	t.Helper()
	c := load(t, spec)
	schema := c.lookup(t, "paths", path, strings.ToLower(method), "requestBody", "content", "application/json", "schema")
	c.assert(t, schema, body)
}

func ResponseConforms(t T, spec []byte, method, path string, status int, body []byte) {
	t.Helper()
	c := load(t, spec)
	schema := c.lookup(t, "paths", path, strings.ToLower(method), "responses", fmt.Sprint(status), "content", "application/json", "schema")
	c.assert(t, schema, body)
}

func StreamFrameConforms(t T, spec []byte, path string, frame []byte) {
	t.Helper()
	c := load(t, spec)
	schema := c.lookup(t, "paths", path, "get", "responses", "200", "content", "text/event-stream", "schema")
	union, _ := schema.(map[string]any)
	if ref, ok := union["$ref"].(string); ok {
		union, _ = c.resolve(ref).(map[string]any)
	}
	discriminator, _ := union["discriminator"].(map[string]any)
	property, _ := discriminator["propertyName"].(string)
	mapping, _ := discriminator["mapping"].(map[string]any)
	var value map[string]any
	if err := json.Unmarshal(frame, &value); err != nil {
		t.Fatalf("the frame is not a JSON object: %v: %s", err, frame)
	}
	tag, _ := value[property].(string)
	member, ok := mapping[tag]
	if !ok {
		t.Errorf("the stream at %s has no frame for %s %q", path, property, tag)
		return
	}
	c.assert(t, map[string]any{"$ref": member}, frame)
}

func load(t T, spec []byte) *checker {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(spec, &doc); err != nil {
		t.Fatalf("the spec is not JSON: %v", err)
	}
	return &checker{doc: doc}
}

func (c *checker) lookup(t T, keys ...string) any {
	t.Helper()
	var cur any = c.doc
	for _, key := range keys {
		m, ok := cur.(map[string]any)
		if !ok || m[key] == nil {
			t.Fatalf("the spec has nothing at %s", strings.Join(keys, " > "))
		}
		cur = m[key]
	}
	return cur
}

func (c *checker) assert(t T, schema any, body []byte) {
	t.Helper()
	var value any
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatalf("the body is not JSON: %v: %s", err, body)
	}
	for _, problem := range c.validate(schema, value, "$") {
		t.Errorf("body does not match the schema: %s", problem)
	}
}

func (c *checker) validate(schema, value any, at string) []string {
	s, ok := schema.(map[string]any)
	if !ok {
		return nil
	}
	if ref, ok := s["$ref"].(string); ok {
		return c.validate(c.resolve(ref), value, at)
	}
	var problems []string
	if all, ok := s["allOf"].([]any); ok {
		problems = append(problems, c.validate(c.merged(all), value, at)...)
	}
	if anyOf, ok := s["anyOf"].([]any); ok && !c.matchesAny(anyOf, value, at) {
		problems = append(problems, at+": matches none of the anyOf schemas")
	}
	if want, ok := s["type"]; ok && !kindMatches(want, value) {
		return append(problems, fmt.Sprintf("%s: kind %s, want %v", at, kindOf(value), want))
	}
	if enum, ok := s["enum"].([]any); ok && isScalar(value) && !slices.Contains(enum, value) {
		problems = append(problems, fmt.Sprintf("%s: %v is not one of %v", at, value, enum))
	}
	switch v := value.(type) {
	case map[string]any:
		problems = append(problems, c.validateObject(s, v, at)...)
	case []any:
		for i, item := range v {
			problems = append(problems, c.validate(s["items"], item, fmt.Sprintf("%s[%d]", at, i))...)
		}
	}
	return problems
}

func (c *checker) merged(parts []any) map[string]any {
	out := map[string]any{}
	props := map[string]any{}
	var required []any
	for _, part := range parts {
		s, _ := part.(map[string]any)
		if ref, ok := s["$ref"].(string); ok {
			s, _ = c.resolve(ref).(map[string]any)
		}
		for key, keyword := range s {
			switch key {
			case "properties":
				for name, prop := range keyword.(map[string]any) {
					props[name] = prop
				}
			case "required":
				required = append(required, keyword.([]any)...)
			default:
				out[key] = keyword
			}
		}
	}
	out["properties"] = props
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

func (c *checker) matchesAny(options []any, value any, at string) bool {
	for _, option := range options {
		if len(c.validate(option, value, at)) == 0 {
			return true
		}
	}
	return false
}

func (c *checker) validateObject(s, v map[string]any, at string) []string {
	props, _ := s["properties"].(map[string]any)
	var problems []string
	if required, ok := s["required"].([]any); ok {
		for _, name := range required {
			if _, present := v[name.(string)]; !present {
				problems = append(problems, at+"."+name.(string)+": missing")
			}
		}
	}
	keys := make([]string, 0, len(v))
	for key := range v {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		prop, known := props[key]
		if !known {
			if props != nil && s["additionalProperties"] == nil {
				problems = append(problems, at+"."+key+": unexpected key")
			}
			continue
		}
		problems = append(problems, c.validate(prop, v[key], at+"."+key)...)
	}
	return problems
}

func (c *checker) resolve(ref string) any {
	name := strings.TrimPrefix(ref, refPrefix)
	schemas, _ := c.doc["components"].(map[string]any)["schemas"].(map[string]any)
	return schemas[name]
}

func kindOf(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case float64:
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	default:
		return "object"
	}
}

func kindMatches(want, value any) bool {
	var wanted []any
	switch w := want.(type) {
	case string:
		wanted = []any{w}
	case []any:
		wanted = w
	}
	got := kindOf(value)
	for _, w := range wanted {
		switch {
		case w == got, w == "integer" && isInteger(value), w == "number" && got == "number":
			return w != "integer" || isInteger(value)
		}
	}
	return false
}

func isScalar(value any) bool {
	switch value.(type) {
	case string, float64, bool:
		return true
	}
	return false
}

func isInteger(value any) bool {
	f, ok := value.(float64)
	return ok && f == math.Trunc(f)
}
