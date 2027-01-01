package catalog

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type ColumnKind int

const (
	ColumnInt ColumnKind = iota + 1
	ColumnText
	ColumnUUID
)

type Column struct {
	Name     string
	Kind     ColumnKind
	Nullable bool
}

type Filter int

const (
	FilterNone Filter = iota
	FilterURLKind
)

type Table struct {
	Name    string
	Columns []Column
	Key     []string
	Filter  Filter
}

func (t Table) ColumnNames() []string {
	names := make([]string, len(t.Columns))
	for i, c := range t.Columns {
		names[i] = c.Name
	}
	return names
}

func id() Column                     { return Column{Name: "id", Kind: ColumnInt} }
func ref(name string) Column         { return Column{Name: name, Kind: ColumnInt} }
func optionalRef(name string) Column { return Column{Name: name, Kind: ColumnInt, Nullable: true} }
func text(name string) Column        { return Column{Name: name, Kind: ColumnText} }

var kept = []Table{
	{Name: "area", Columns: []Column{id(), text("name")}, Key: []string{"id"}},
	{Name: "artist", Columns: []Column{id(), {Name: "gid", Kind: ColumnUUID}, text("name"), optionalRef("area")}, Key: []string{"id"}},
	{Name: "artist_credit_name", Columns: []Column{ref("artist_credit"), ref("position"), ref("artist"), text("name")}, Key: []string{"artist_credit", "position"}},
	{Name: "artist_meta", Columns: []Column{id(), optionalRef("rating"), optionalRef("rating_count")}, Key: []string{"id"}},
	{Name: "artist_tag", Columns: []Column{ref("artist"), ref("tag"), ref("count")}, Key: []string{"artist", "tag"}},
	{Name: "genre", Columns: []Column{id(), text("name")}, Key: []string{"id"}},
	{Name: "l_artist_url", Columns: []Column{id(), ref("entity0"), ref("entity1")}, Key: []string{"id"}},
	{Name: "release_group", Columns: []Column{id(), {Name: "gid", Kind: ColumnUUID}, text("name"), ref("artist_credit"), optionalRef("type")}, Key: []string{"id"}},
	{Name: "release_group_meta", Columns: []Column{id(), optionalRef("first_release_date_year"), optionalRef("rating"), optionalRef("rating_count")}, Key: []string{"id"}},
	{Name: "release_group_primary_type", Columns: []Column{id(), text("name")}, Key: []string{"id"}},
	{Name: "release_group_secondary_type", Columns: []Column{id(), text("name")}, Key: []string{"id"}},
	{Name: "release_group_secondary_type_join", Columns: []Column{ref("release_group"), ref("secondary_type")}, Key: []string{"release_group", "secondary_type"}},
	{Name: "release_group_tag", Columns: []Column{ref("release_group"), ref("tag"), ref("count")}, Key: []string{"release_group", "tag"}},
	{Name: "tag", Columns: []Column{id(), text("name")}, Key: []string{"id"}},
	{Name: "url", Columns: []Column{id(), text("url")}, Key: []string{"id"}, Filter: FilterURLKind},
}

func Tables() []Table {
	out := make([]Table, len(kept))
	for i, t := range kept {
		out[i] = Table{Name: t.Name, Columns: slices.Clone(t.Columns), Key: slices.Clone(t.Key), Filter: t.Filter}
	}
	return out
}

func TableNamed(name string) (Table, bool) {
	for _, t := range kept {
		if t.Name == name {
			return Table{Name: t.Name, Columns: slices.Clone(t.Columns), Key: slices.Clone(t.Key), Filter: t.Filter}, true
		}
	}
	return Table{}, false
}

type Value struct {
	Text string
	Null bool
}

func Text(text string) Value { return Value{Text: text} }

var Null = Value{Null: true}

type Row interface {
	Value(column string) (Value, bool)
}

type Fields map[string]Value

func (f Fields) Value(column string) (Value, bool) {
	v, ok := f[column]
	return v, ok
}

type Cell struct {
	Kind ColumnKind
	Int  int64
	Text string
	Null bool
}

type KeptRow struct {
	Table string
	Cells []Cell
}

func Keep(table Table, row Row) (KeptRow, bool, error) {
	cells := make([]Cell, len(table.Columns))
	for i, column := range table.Columns {
		cell, err := cellOf(table.Name, column, row)
		if err != nil {
			return KeptRow{}, false, err
		}
		cells[i] = cell
	}
	if table.Filter == FilterURLKind && KindOfURL(cells[urlColumn(table)].Text) == URLNotKept {
		return KeptRow{}, false, nil
	}
	return KeptRow{Table: table.Name, Cells: cells}, true, nil
}

func urlColumn(table Table) int {
	return slices.IndexFunc(table.Columns, func(c Column) bool { return c.Name == "url" })
}

func KeyOf(table Table, row Row) ([]Cell, error) {
	key := make([]Cell, len(table.Key))
	for i, name := range table.Key {
		at := slices.IndexFunc(table.Columns, func(c Column) bool { return c.Name == name })
		if at < 0 {
			return nil, fmt.Errorf("%w: %s.%s is no column", ErrMissingColumn, table.Name, name)
		}
		cell, err := cellOf(table.Name, table.Columns[at], row)
		if err != nil {
			return nil, err
		}
		key[i] = cell
	}
	return key, nil
}

func cellOf(table string, column Column, row Row) (Cell, error) {
	value, ok := row.Value(column.Name)
	if !ok {
		return Cell{}, fmt.Errorf("%w: %s.%s", ErrMissingColumn, table, column.Name)
	}
	switch {
	case value.Null && !column.Nullable:
		return Cell{}, fmt.Errorf("%w: %s.%s is null", ErrBadValue, table, column.Name)
	case value.Null:
		return Cell{Kind: column.Kind, Null: true}, nil
	}
	switch column.Kind {
	case ColumnInt:
		n, err := strconv.ParseInt(value.Text, 10, 64)
		if err != nil {
			return Cell{}, fmt.Errorf("%w: %s.%s is no whole number", ErrBadValue, table, column.Name)
		}
		return Cell{Kind: ColumnInt, Int: n}, nil
	case ColumnUUID:
		if !isUUID(value.Text) {
			return Cell{}, fmt.Errorf("%w: %s.%s is no uuid", ErrBadValue, table, column.Name)
		}
		return Cell{Kind: ColumnUUID, Text: strings.ToLower(value.Text)}, nil
	case ColumnText:
	}
	return Cell{Kind: ColumnText, Text: value.Text}, nil
}

func isUUID(text string) bool {
	if len(text) != uuidLength {
		return false
	}
	for i, r := range text {
		hyphen := slices.Contains(uuidHyphens, i)
		if hyphen != (r == '-') || (!hyphen && !strings.ContainsRune(hexDigits, r)) {
			return false
		}
	}
	return true
}

const (
	uuidLength = 36
	hexDigits  = "0123456789abcdefABCDEF"
)

var uuidHyphens = []int{8, 13, 18, 23}
