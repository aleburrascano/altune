package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"maps"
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
	Enum                 []json.RawMessage `json:"enum"`
}

type specMedia struct {
	Schema schema `json:"schema"`
}

type specResponse struct {
	Content map[string]specMedia `json:"content"`
}

type specOperation struct {
	Responses map[string]specResponse `json:"responses"`
}

type specDocument struct {
	Paths      map[string]map[string]specOperation `json:"paths"`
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
		if len(g.schemas[name].Enum) > 0 {
			continue
		}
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
			roots = append(roots, successRoots(op)...)
		}
	}
	return roots
}

func successRoots(op specOperation) []string {
	var roots []string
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
	return roots
}

type reachWalker struct {
	schemas map[string]schema
	seen    map[string]bool
}

func (w *reachWalker) visit(name string) error {
	if w.seen[name] {
		return nil
	}
	s, ok := w.schemas[name]
	if !ok {
		return fmt.Errorf("the spec has no schema %s", name)
	}
	w.seen[name] = true
	return w.walk(s)
}

func (w *reachWalker) walk(s schema) error {
	if name, ok := strings.CutPrefix(s.Ref, refPrefix); ok {
		return w.visit(name)
	}
	children := slices.Collect(maps.Values(s.Properties))
	if s.Items != nil {
		children = append(children, *s.Items)
	}
	if extra, ok := additional(s); ok {
		children = append(children, extra)
	}
	for _, child := range children {
		if err := w.walk(child); err != nil {
			return err
		}
	}
	return nil
}

func reachable(doc specDocument, roots []string) ([]string, error) {
	w := &reachWalker{schemas: doc.Components.Schemas, seen: map[string]bool{}}
	for _, root := range roots {
		if err := w.visit(root); err != nil {
			return nil, err
		}
	}
	return slices.Sorted(maps.Keys(w.seen)), nil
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

func (g *emitter) refType(name string) (string, error) {
	target := g.schemas[name]
	if len(target.Enum) > 0 {
		return g.goType(target)
	}
	return name, nil
}

func (g *emitter) goType(s schema) (string, error) {
	if name, ok := strings.CutPrefix(s.Ref, refPrefix); ok {
		return g.refType(name)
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
		return g.stringType(s, k), nil
	case "integer":
		return integerType(s, k), nil
	case "number":
		return k.typed("float64"), nil
	case "boolean":
		return k.typed("bool"), nil
	case "array":
		return g.arrayType(s)
	case "object":
		return g.mapType(s)
	}
	return "", fmt.Errorf("type %s has no Go type", s.Type)
}

func (g *emitter) stringType(s schema, k kinds) string {
	if s.Format != timeFormat {
		return k.typed("string")
	}
	g.usesTime = true
	return k.typed("time.Time")
}

func integerType(s schema, k kinds) string {
	if s.Minimum != nil && *s.Minimum == 0 {
		return k.typed("uint64")
	}
	return k.typed("int64")
}

func (g *emitter) arrayType(s schema) (string, error) {
	if s.Items == nil {
		return "", errors.New("an array without items")
	}
	item, err := g.goType(*s.Items)
	if err != nil {
		return "", err
	}
	return "[]" + item, nil
}

func (g *emitter) mapType(s schema) (string, error) {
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
