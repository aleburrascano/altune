package catalog

import "slices"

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
	for _, t := range Tables() {
		if t.Name == name {
			return t, true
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
	return KeptRow{}, false, nil
}

func KeyOf(table Table, row Row) ([]Cell, error) {
	return nil, nil
}
