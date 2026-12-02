package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"slices"
	"strings"
	"unicode"
)

const (
	observePrefix = "/observe/"
	refPrefix     = "#/components/schemas/"
	timeFormat    = "date-time"
	nullType      = "null"
)

var initialisms = map[string]string{"id": "ID", "db": "DB", "url": "URL"}

type schema struct {
	Ref                  string            `json:"$ref"`
	Type                 json.RawMessage   `json:"type"`
	Format               string            `json:"format"`
	Required             []string          `json:"required"`
	Properties           map[string]schema `json:"properties"`
	Items                *schema           `json:"items"`
	AdditionalProperties json.RawMessage   `json:"additionalProperties"`
	Minimum              *float64          `json:"minimum"`
}

type specDocument struct {
	Paths map[string]map[string]struct {
		Responses map[string]struct {
			Content map[string]struct {
				Schema schema `json:"schema"`
			} `json:"content"`
		} `json:"responses"`
	} `json:"paths"`
	Components struct {
		Schemas map[string]schema `json:"schemas"`
	} `json:"components"`
}

type kinds struct {
	names    []string
	nullable bool
}

func parseKinds(raw json.RawMessage) (kinds, error) {
	var one string
	if err := json.Unmarshal(raw, &one); err == nil {
		return kinds{names: []string{one}}, nil
	}
	var many []string
	if err := json.Unmarshal(raw, &many); err != nil {
		return kinds{}, fmt.Errorf("type %s is neither a string nor a list", raw)
	}
	var out kinds
	for _, name := range many {
		if name == nullType {
			out.nullable = true
			continue
		}
		out.names = append(out.names, name)
	}
	return out, nil
}

func Generate(spec []byte, pkg string) ([]byte, error) {
	var doc specDocument
	if err := json.Unmarshal(spec, &doc); err != nil {
		return nil, fmt.Errorf("parse the spec: %w", err)
	}
	roots := observeRoots(doc)
	if len(roots) == 0 {
		return nil, errors.New("the spec documents no response under " + observePrefix)
	}
	names, err := reachable(doc, roots)
	if err != nil {
		return nil, err
	}
	g := &emitter{schemas: doc.Components.Schemas}
	for _, name := range names {
		if err := g.declare(name); err != nil {
			return nil, err
		}
	}
	return g.source(pkg)
}

func observeRoots(doc specDocument) []string {
	var roots []string
	for path, operations := range doc.Paths {
		if !strings.HasPrefix(path, observePrefix) {
			continue
		}
		for _, op := range operations {
			for status, resp := range op.Responses {
				if !strings.HasPrefix(status, "2") {
					continue
				}
				for _, media := range resp.Content {
					if name, ok := strings.CutPrefix(media.Schema.Ref, refPrefix); ok {
						roots = append(roots, name)
					}
				}
			}
		}
	}
	return roots
}

func reachable(doc specDocument, roots []string) ([]string, error) {
	seen := map[string]bool{}
	var visit func(name string) error
	var walk func(s schema) error
	visit = func(name string) error {
		if seen[name] {
			return nil
		}
		s, ok := doc.Components.Schemas[name]
		if !ok {
			return fmt.Errorf("the spec has no schema %s", name)
		}
		seen[name] = true
		return walk(s)
	}
	walk = func(s schema) error {
		if name, ok := strings.CutPrefix(s.Ref, refPrefix); ok {
			return visit(name)
		}
		for _, prop := range s.Properties {
			if err := walk(prop); err != nil {
				return err
			}
		}
		if s.Items != nil {
			if err := walk(*s.Items); err != nil {
				return err
			}
		}
		if extra, ok := additional(s); ok {
			return walk(extra)
		}
		return nil
	}
	for _, root := range roots {
		if err := visit(root); err != nil {
			return nil, err
		}
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

func additional(s schema) (schema, bool) {
	trimmed := bytes.TrimSpace(s.AdditionalProperties)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return schema{}, false
	}
	var out schema
	if err := json.Unmarshal(trimmed, &out); err != nil {
		return schema{}, false
	}
	return out, true
}

type emitter struct {
	schemas  map[string]schema
	body     bytes.Buffer
	usesTime bool
}

func (g *emitter) declare(name string) error {
	s := g.schemas[name]
	fmt.Fprintf(&g.body, "type %s struct {\n", name)
	keys := make([]string, 0, len(s.Properties))
	for key := range s.Properties {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	for _, key := range keys {
		goType, err := g.goType(s.Properties[key])
		if err != nil {
			return fmt.Errorf("%s.%s: %w", name, key, err)
		}
		tag := key
		if !slices.Contains(s.Required, key) {
			tag += ",omitempty"
		}
		fmt.Fprintf(&g.body, "\t%s %s `json:\"%s\"`\n", fieldName(key), goType, tag)
	}
	g.body.WriteString("}\n\n")
	return nil
}

func (g *emitter) goType(s schema) (string, error) {
	if name, ok := strings.CutPrefix(s.Ref, refPrefix); ok {
		return name, nil
	}
	k, err := parseKinds(s.Type)
	if err != nil {
		return "", err
	}
	if len(k.names) != 1 {
		return "", fmt.Errorf("type %s has %d non-null kinds, want 1", s.Type, len(k.names))
	}
	switch k.names[0] {
	case "string":
		if s.Format == timeFormat {
			g.usesTime = true
			return k.typed("time.Time"), nil
		}
		return k.typed("string"), nil
	case "integer":
		if s.Minimum != nil && *s.Minimum == 0 {
			return k.typed("uint64"), nil
		}
		return k.typed("int64"), nil
	case "number":
		return k.typed("float64"), nil
	case "boolean":
		return k.typed("bool"), nil
	case "array":
		if s.Items == nil {
			return "", errors.New("an array without items")
		}
		item, err := g.goType(*s.Items)
		if err != nil {
			return "", err
		}
		return "[]" + item, nil
	case "object":
		extra, ok := additional(s)
		if !ok {
			return "", errors.New("an object without additionalProperties of one schema")
		}
		value, err := g.goType(extra)
		if err != nil {
			return "", err
		}
		return "map[string]" + value, nil
	}
	return "", fmt.Errorf("type %s has no Go type", s.Type)
}

func (k kinds) typed(goType string) string {
	if k.nullable {
		return "*" + goType
	}
	return goType
}

func fieldName(key string) string {
	var b strings.Builder
	for _, part := range strings.FieldsFunc(key, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		if initialism, ok := initialisms[part]; ok {
			b.WriteString(initialism)
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	name := b.String()
	if name == "" || unicode.IsDigit(rune(name[0])) {
		return "X" + name
	}
	return name
}

func (g *emitter) source(pkg string) ([]byte, error) {
	var out bytes.Buffer
	fmt.Fprintf(&out, "package %s\n\n", pkg)
	if g.usesTime {
		out.WriteString("import \"time\"\n\n")
	}
	out.Write(g.body.Bytes())
	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format the generated source: %w", err)
	}
	return formatted, nil
}
