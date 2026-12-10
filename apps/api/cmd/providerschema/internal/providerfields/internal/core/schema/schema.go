package schema

import (
	"fmt"
	"slices"
	"strings"
)

const (
	SeenReference = "reference"
	SeenLive      = "live"
	TypeUnseen    = "unseen"
)

type Schema struct {
	Provider  string             `yaml:"provider"`
	Reference string             `yaml:"reference"`
	Entities  map[string]*Entity `yaml:"entities"`
}

type Entity struct {
	Fixtures []Fixture `yaml:"fixtures"`
	Fields   []Field   `yaml:"fields"`
}

type Fixture struct {
	ID  string `yaml:"id"`
	Why string `yaml:"why"`
}

type Field struct {
	Path   string   `yaml:"path"`
	Type   string   `yaml:"type"`
	Seen   []string `yaml:"seen,flow"`
	Read   bool     `yaml:"read"`
	ByKey  bool     `yaml:"by_key,omitempty"`
	Unused string   `yaml:"unused,omitempty"`
	Absent string   `yaml:"absent,omitempty"`
}

func (s Schema) Sorted() Schema {
	for _, entity := range s.Entities {
		sortFields(entity.Fields)
	}
	return s
}

func sortFields(fields []Field) {
	slices.SortFunc(fields, func(a, b Field) int { return strings.Compare(a.Path, b.Path) })
}

func (e *Entity) Account(reads Reads) {
	known := map[string]bool{}
	for i := range e.Fields {
		match := reads.Match(e.Fields[i].Path)
		e.Fields[i].Read, e.Fields[i].ByKey = match.Read, match.ByKey
		known[e.Fields[i].Path] = true
	}
	for path := range reads.Paths {
		if !known[path] {
			e.Fields = append(e.Fields, Field{Path: path, Type: TypeUnseen, Read: true})
		}
	}
	sortFields(e.Fields)
}

func (e *Entity) Audit(name string, reads Reads) []string {
	var problems []string
	known := map[string]bool{}
	for _, field := range e.Fields {
		known[field.Path] = true
		problems = append(problems, fieldProblems(name, field, reads.Match(field.Path))...)
	}
	for path := range reads.Paths {
		if !known[path] {
			problems = append(problems, fmt.Sprintf("%s.%s: the adapter decodes it but the schema does not list it", name, path))
		}
	}
	slices.Sort(problems)
	return problems
}

func (e *Entity) Merge(reference, live Observed) {
	byPath := make(map[string]int, len(e.Fields))
	for i := range e.Fields {
		e.Fields[i].Seen = nil
		byPath[e.Fields[i].Path] = i
	}
	e.mark(reference, SeenReference, byPath)
	e.mark(live, SeenLive, byPath)
	sortFields(e.Fields)
}

func (e *Entity) mark(observed Observed, source string, byPath map[string]int) {
	for path, kind := range observed {
		i, known := byPath[path]
		if !known {
			e.Fields = append(e.Fields, Field{Path: path, Type: kind})
			i = len(e.Fields) - 1
			byPath[path] = i
		}
		e.Fields[i].Seen = append(e.Fields[i].Seen, source)
		if len(e.Fields[i].Seen) == 1 {
			e.Fields[i].Type = kind
		}
	}
}
