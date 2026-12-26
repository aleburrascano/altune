package fansheets_test

import (
	"altune/api/search/internal/adapters/fansheets"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

const kenSheetID = "1OARID98xCqRaBr8gyQCvI3aD4jKQDGgtedyRaiP_pyo"

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestHub_MapsArtistNameToTheSheetIDInItsHyperlink(t *testing.T) {
	srv := newSheetsServer(t, readFixture(t, "hub_artists.json"), readFixture(t, "ken_carson_unreleased.json"))
	songs, err := srv.client(t, nil).ArtistSongs(t.Context(), "Ken Carson")
	if err != nil || len(songs) == 0 || srv.artistCalls.Load() == 0 {
		t.Errorf("ArtistSongs = %d songs, err %v, %d reads of sheet %s; want Ken Carson's sheet read", len(songs), err, srv.artistCalls.Load(), kenSheetID)
	}
}

func kenSheetLink() string {
	return "https://docs.google.com/spreadsheets/d/" + kenSheetID + "/edit"
}

func TestHub_ATrailingTagIsNotPartOfTheArtistsName(t *testing.T) {
	hub := gridBody(t, []string{"Trackers"}, []cell{{value: "Ken Carson [Alt]", link: kenSheetLink()}})
	srv := newSheetsServer(t, hub, readFixture(t, "ken_carson_unreleased.json"))

	songs, err := srv.client(t, nil).ArtistSongs(t.Context(), "Ken Carson")

	if err != nil || len(songs) == 0 || srv.artistCalls.Load() == 0 {
		t.Errorf("ArtistSongs = %d songs, %v; want the sheet listed under its tag read", len(songs), err)
	}
}

func TestHub_TheFirstRowOfANameWinsOverATaggedOne(t *testing.T) {
	hub := gridBody(t, []string{"Trackers"},
		[]cell{{value: "Ken Carson", link: kenSheetLink()}},
		[]cell{{value: "Ken Carson [Alt]", link: "https://docs.google.com/spreadsheets/d/1AltSheetAltSheetAltSheetAltSheet00/edit"}},
	)
	srv := newSheetsServer(t, hub, readFixture(t, "ken_carson_unreleased.json"))

	songs, err := srv.client(t, nil).ArtistSongs(t.Context(), "Ken Carson")

	if err != nil || len(songs) == 0 || srv.artistCalls.Load() == 0 {
		t.Errorf("ArtistSongs = %d songs, %v; want the first row's sheet read", len(songs), err)
	}
}

func TestHub_SkipsLinksThatAreNotSheets(t *testing.T) {
	index, err := fansheets.ParseHub(readFixture(t, "hub_artists.json"))
	if err != nil {
		t.Fatalf("ParseHub: %v", err)
	}
	names := slices.Sorted(maps.Keys(index))
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			t.Errorf("empty artist name in %q", names)
		}
	}
	if slices.Contains(names, "asap rocky") {
		t.Errorf("a non-Sheets tracker got an entry: %q", names)
	}
	if len(names) != 4 {
		t.Errorf("hub has %d artists, want 4 (50 Cent, Ariana Grande, Baby Keem, Ken Carson): %q", len(names), names)
	}
}
