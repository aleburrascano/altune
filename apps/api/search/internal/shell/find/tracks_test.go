package find_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	shellfind "altune/api/search/internal/shell/find"
	shellstore "altune/api/search/internal/shell/store"
	"altune/api/search/searchtest"
	"errors"
	"testing"

	findcore "altune/api/search/internal/core/find"
)

type tracksRig struct {
	tracks *shellfind.Tracks
	events *memory.FakeEventStore
	wait   func()
}

func tracksOver(t *testing.T, catalog *memory.LiveCatalog) tracksRig {
	t.Helper()
	bg := memory.NewTracker(t)
	events := &memory.FakeEventStore{}
	finder, err := shellfind.New(searchtest.FindDeps(t, bg, catalog, shellstore.NoMemory{}, events))
	if err != nil {
		t.Fatal(err)
	}
	tracks, err := shellfind.NewTracks(finder)
	if err != nil {
		t.Fatal(err)
	}
	return tracksRig{tracks: tracks, events: events, wait: bg.Wait}
}

func TestNewTracks_RefusesAMissingFinder(t *testing.T) {
	if _, err := shellfind.NewTracks(nil); !errors.Is(err, shellfind.ErrFinderRequired) {
		t.Errorf("err = %v, want a finder required", err)
	}
}

func TestFindRecordings_GivesTheFoundSongsWithTheirYouTubeVideoAndRecordsNoSearch(t *testing.T) {
	rig := tracksOver(t, queen())

	got, err := rig.tracks.FindRecordings(t.Context(), "Bohemian Rhapsody", 5)
	rig.wait()

	if err != nil || len(got) != 2 || got[0].Artist != "Queen" || len(got[0].Sources) != 1 || got[0].Sources[0].ExternalID != "fJ9rUzIMcZQ" {
		t.Fatalf("FindRecordings = %+v, %v; want Queen's video first, then the other song", got, err)
	}
	if got[0].RecordingMBID != "" || got[0].ISRC != "" {
		t.Errorf("recording = %+v, want no MusicBrainz id or ISRC before the fill links it", got[0])
	}
	if stored := rig.events.Snapshot(); len(stored) != 0 {
		t.Errorf("stored %+v, want no search_performed: a bridge is no listener", stored)
	}
}

func TestFindRecordings_KeepsToTheLimit(t *testing.T) {
	got, err := tracksOver(t, queen()).tracks.FindRecordings(t.Context(), "Bohemian Rhapsody", 1)

	if err != nil || len(got) != 1 {
		t.Errorf("FindRecordings = %+v, %v; want one", got, err)
	}
}

func TestFindRecordings_AQueryFindCannotRunIsRefused(t *testing.T) {
	_, err := tracksOver(t, queen()).tracks.FindRecordings(t.Context(), "   ", 5)

	if !errors.Is(err, findcore.ErrEmptyQuery) {
		t.Errorf("err = %v, want the empty query refused", err)
	}
}

func TestFindRecordings_ACatalogFailurePassesThrough(t *testing.T) {
	down := errors.New("youtube music down")

	got, err := tracksOver(t, &memory.LiveCatalog{Err: down}).tracks.FindRecordings(t.Context(), "Bohemian Rhapsody", 5)

	if !errors.Is(err, down) || got != nil {
		t.Errorf("FindRecordings = %+v, %v; want the failure", got, err)
	}
}

func work(artists ...string) *memory.LiveCatalog {
	return &memory.LiveCatalog{Items: []findcore.Item{{
		Kind: findcore.KindTrack, Title: "Work", Artists: artists,
		Source: core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "HL1UzIK-flA"},
	}}}
}

func TestFeaturedArtists_TheNamesAfterTheLeadAreFeatured(t *testing.T) {
	got, err := tracksOver(t, work("Drake", "Rihanna")).tracks.FeaturedArtists(t.Context(), "Drake", "Work")

	if err != nil || len(got) != 1 || got[0].Name != "Rihanna" {
		t.Errorf("FeaturedArtists = %+v, %v; want Rihanna", got, err)
	}
}

func TestFeaturedArtists_ASongLedByAnotherArtistHasNone(t *testing.T) {
	got, err := tracksOver(t, work("Rihanna", "Drake")).tracks.FeaturedArtists(t.Context(), "Drake", "Work")

	if err != nil || len(got) != 0 {
		t.Errorf("FeaturedArtists = %+v, %v; want none: the lead is Rihanna", got, err)
	}
}

func TestFeaturedArtists_ACatalogFailurePassesThrough(t *testing.T) {
	down := errors.New("youtube music down")

	_, err := tracksOver(t, &memory.LiveCatalog{Err: down}).tracks.FeaturedArtists(t.Context(), "Drake", "Work")

	if !errors.Is(err, down) {
		t.Errorf("err = %v, want the failure", err)
	}
}
