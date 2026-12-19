package core_test

import (
	"altune/api/search/internal/core"
	"testing"
)

func TestEmptyEnrichment_NonNilCollections(t *testing.T) {
	e := core.EmptyEnrichment()

	if e.Genres == nil || e.SecondaryTypes == nil || e.ExternalIDs == nil {
		t.Fatalf("EmptyEnrichment must have non-nil collections, got %#v", e)
	}
	if len(e.Genres) != 0 || len(e.SecondaryTypes) != 0 || len(e.ExternalIDs) != 0 {
		t.Errorf("EmptyEnrichment collections must be empty, got %#v", e)
	}
	if !e.IsZero() {
		t.Error("EmptyEnrichment must report IsZero")
	}
}

func TestMBEnrichment_IsZero(t *testing.T) {
	tests := []struct {
		name string
		e    core.MusicBrainzEnrichment
		want bool
	}{
		{"empty", core.EmptyEnrichment(), true},
		{"mbid only", core.MusicBrainzEnrichment{MBID: "abc", Genres: []string{}, SecondaryTypes: []string{}, ExternalIDs: map[core.Provider]string{}}, false},
		{"genres only", core.MusicBrainzEnrichment{Genres: []string{"hip hop"}}, false},
		{"artwork only", core.MusicBrainzEnrichment{ArtworkURL: "https://x/y.jpg"}, false},
		{"year only", core.MusicBrainzEnrichment{Year: 2017}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.e.IsZero(); got != tt.want {
				t.Errorf("IsZero() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEmptyDeezerEnrichment_NonNilCollections(t *testing.T) {
	e := core.EmptyDeezerEnrichment()

	if e.Genres == nil {
		t.Fatalf("EmptyDeezerEnrichment must have a non-nil Genres slice, got %#v", e)
	}
	if len(e.Genres) != 0 {
		t.Errorf("EmptyDeezerEnrichment Genres must be empty, got %#v", e.Genres)
	}
	if !e.IsZero() {
		t.Error("EmptyDeezerEnrichment must report IsZero")
	}
}

func TestDeezerEnrichment_IsZero(t *testing.T) {
	tests := []struct {
		name string
		e    core.DeezerEnrichment
		want bool
	}{
		{"empty", core.EmptyDeezerEnrichment(), true},
		{"zero value", core.DeezerEnrichment{}, true},
		{"bpm only", core.DeezerEnrichment{BPM: 120}, false},
		{"gain only", core.DeezerEnrichment{Gain: -7.4}, false},
		{"explicit only", core.DeezerEnrichment{Explicit: true}, false},
		{"label only", core.DeezerEnrichment{Label: "Top Dawg"}, false},
		{"genres only", core.DeezerEnrichment{Genres: []string{"rap"}}, false},
		{"upc only", core.DeezerEnrichment{UPC: "0602557798456"}, false},
		{"record type only", core.DeezerEnrichment{RecordType: "ep"}, false},
		{"featured excluded from IsZero", core.DeezerEnrichment{Featured: []core.FeaturedArtist{{Name: "SZA"}}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.e.IsZero(); got != tt.want {
				t.Errorf("IsZero() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEmptyDeezerLyrics_NonNilCollections(t *testing.T) {
	l := core.EmptyDeezerLyrics()

	if l.SyncedLines == nil || l.Writers == nil {
		t.Fatalf("EmptyDeezerLyrics must have non-nil collections, got %#v", l)
	}
	if len(l.SyncedLines) != 0 || len(l.Writers) != 0 {
		t.Errorf("EmptyDeezerLyrics collections must be empty, got %#v", l)
	}
	if !l.IsZero() {
		t.Error("EmptyDeezerLyrics must report IsZero")
	}
}

func TestDeezerLyrics_IsZero(t *testing.T) {
	tests := []struct {
		name string
		l    core.DeezerLyrics
		want bool
	}{
		{"empty", core.EmptyDeezerLyrics(), true},
		{"plain only", core.DeezerLyrics{Plain: "line one"}, false},
		{"synced only", core.DeezerLyrics{SyncedLines: []core.SyncedLyricLine{{Line: "line one"}}}, false},
		{"credits only", core.DeezerLyrics{Writers: []string{"K. Duckworth"}, Copyright: "© 2017"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.l.IsZero(); got != tt.want {
				t.Errorf("IsZero() = %v, want %v", got, tt.want)
			}
		})
	}
}
