package catalog_test

import (
	"altune/api/search/internal/core/catalog"
	"errors"
	"slices"
	"testing"
)

const daftPunk = "056e4f3e-d505-4dad-8ec1-d04f521cbb56"

func table(t *testing.T, name string) catalog.Table {
	t.Helper()
	kept, ok := catalog.TableNamed(name)
	if !ok {
		t.Fatalf("TableNamed(%q) found no kept table", name)
	}
	return kept
}

func artistRow() catalog.Fields {
	return catalog.Fields{
		"id": catalog.Text("1"), "gid": catalog.Text(daftPunk), "name": catalog.Text("Daft Punk"), "sort_name": catalog.Text("Daft Punk"),
		"area": catalog.Text("73"), "type": catalog.Text("2"), "comment": catalog.Text(""),
	}
}

func TestTableNamed_KeepsOnlyTheFifteenTablesTheScreensRead(t *testing.T) {
	var names []string
	for _, kept := range catalog.Tables() {
		names = append(names, kept.Name)
	}
	want := []string{
		"area", "artist", "artist_credit_name", "artist_meta", "artist_tag", "genre", "l_artist_url", "release_group",
		"release_group_meta", "release_group_primary_type", "release_group_secondary_type", "release_group_secondary_type_join",
		"release_group_tag", "tag", "url",
	}
	if !slices.Equal(names, want) {
		t.Errorf("Tables = %v, want %v", names, want)
	}
	if _, ok := catalog.TableNamed("recording"); ok {
		t.Error("TableNamed(recording) found a kept table, want recordings left to the API")
	}
}

func TestKeep_ProjectsARowOntoTheKeptColumnsInTheirOrderAndTypes(t *testing.T) {
	got, keep, err := catalog.Keep(table(t, "artist"), artistRow())

	want := []catalog.Cell{
		{Kind: catalog.ColumnInt, Int: 1},
		{Kind: catalog.ColumnUUID, Text: daftPunk},
		{Kind: catalog.ColumnText, Text: "Daft Punk"},
		{Kind: catalog.ColumnInt, Int: 73},
	}
	if err != nil || !keep || got.Table != "artist" || !slices.Equal(got.Cells, want) {
		t.Errorf("Keep = %+v, %v, %v; want artist cells %+v", got, keep, err, want)
	}
}

func TestKeep_ANullInANullableColumnIsKeptAsNull(t *testing.T) {
	row := artistRow()
	row["area"] = catalog.Null

	got, keep, err := catalog.Keep(table(t, "artist"), row)

	if err != nil || !keep || len(got.Cells) != 4 || got.Cells[3] != (catalog.Cell{Kind: catalog.ColumnInt, Null: true}) {
		t.Errorf("Keep = %+v, %v, %v; want the area kept as a null int", got, keep, err)
	}
}

func TestKeep_ARowThatLacksAKeptColumnIsAnError(t *testing.T) {
	row := artistRow()
	delete(row, "gid")

	_, _, err := catalog.Keep(table(t, "artist"), row)

	if !errors.Is(err, catalog.ErrMissingColumn) {
		t.Errorf("Keep without gid = %v, want ErrMissingColumn", err)
	}
}

func TestKeep_AValueOfTheWrongKindIsAnError(t *testing.T) {
	for name, change := range map[string]func(catalog.Fields){
		"text in an int column":   func(r catalog.Fields) { r["id"] = catalog.Text("one") },
		"a gid that is no uuid":   func(r catalog.Fields) { r["gid"] = catalog.Text("not-a-uuid") },
		"null in a needed column": func(r catalog.Fields) { r["name"] = catalog.Null },
	} {
		row := artistRow()
		change(row)

		if _, _, err := catalog.Keep(table(t, "artist"), row); !errors.Is(err, catalog.ErrBadValue) {
			t.Errorf("%s: Keep = %v, want ErrBadValue", name, err)
		}
	}
}

func TestKeep_AURLOffTheFourKeptKindsIsSkipped(t *testing.T) {
	urls := table(t, "url")
	kept, keepChannel, err := catalog.Keep(urls, catalog.Fields{"id": catalog.Text("9"), "url": catalog.Text("https://www.youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q")})
	_, keepDiscogs, discogsErr := catalog.Keep(urls, catalog.Fields{"id": catalog.Text("10"), "url": catalog.Text("https://www.discogs.com/artist/1289")})

	if err != nil || !keepChannel || len(kept.Cells) != 2 {
		t.Errorf("Keep(channel url) = %+v, %v, %v; want kept", kept, keepChannel, err)
	}
	if discogsErr != nil || keepDiscogs {
		t.Errorf("Keep(discogs url) = %v, %v; want skipped with no error", keepDiscogs, discogsErr)
	}
}

func TestKeyOf_GivesTheKeyColumnsOfARowInKeyOrder(t *testing.T) {
	old := catalog.Fields{"position": catalog.Text("1"), "artist_credit": catalog.Text("4005"), "artist": catalog.Text("1"), "name": catalog.Text("Daft Punk")}

	got, err := catalog.KeyOf(table(t, "artist_credit_name"), old)

	want := []catalog.Cell{{Kind: catalog.ColumnInt, Int: 4005}, {Kind: catalog.ColumnInt, Int: 1}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("KeyOf = %+v, %v; want %+v", got, err, want)
	}
	if _, err := catalog.KeyOf(table(t, "artist_credit_name"), catalog.Fields{"artist_credit": catalog.Text("4005")}); !errors.Is(err, catalog.ErrMissingColumn) {
		t.Errorf("KeyOf without position = %v, want ErrMissingColumn", err)
	}
}
