package main

import (
	"slices"
	"testing"
)

func TestParseTables_ReadsTheTableAndItsOwner(t *testing.T) {
	got, err := parseTables("plays \ntracks feat\nviews platform/monitoring\n")
	if err != nil {
		t.Fatalf("parseTables: %v", err)
	}
	want := []table{{Name: "plays"}, {Name: "tracks", Owner: "feat"}, {Name: "views", Owner: "platform/monitoring"}}
	if !slices.Equal(got, want) {
		t.Errorf("tables = %v, want %v", got, want)
	}
}

func TestParseTables_RefusesALineWithoutAnOwnerField(t *testing.T) {
	if _, err := parseTables("tracks\n"); err == nil {
		t.Error("a line with no space succeeded, want an error")
	}
}

func TestParseTables_NoTablesIsAnEmptyList(t *testing.T) {
	got, err := parseTables("")

	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("tables = %#v, err = %v, want an empty non-nil list", got, err)
	}
}
