package handler_test

import (
	"altune/go-api/internal/search/internal/adapters/memory"
	"altune/go-api/internal/search/internal/domain"
	"testing"
)

func TestCollapsedArtistSources_KeepTheirIntegerProviderOnTheWire(t *testing.T) {
	wantNumbers := []struct {
		provider domain.Provider
		number   float64
	}{
		{domain.ProviderDeezer, 1},
		{domain.ProviderMusicBrainz, 2},
		{domain.ProviderSoundCloud, 3},
		{domain.ProviderITunes, 5},
		{domain.ProviderTheAudioDB, 6},
		{domain.ProviderDiscogs, 7},
		{domain.ProviderYouTube, 8},
		{domain.ProviderAppleMusic, 10},
		{domain.ProviderSpotify, 11},
		{domain.ProviderWikidata, 0},
		{domain.ProviderUnknown, 0},
		{"", 0},
	}
	sources := make([]domain.ProviderLink, len(wantNumbers))
	for i, tt := range wantNumbers {
		sources[i] = domain.ProviderLink{Provider: tt.provider, ExternalID: "id"}
	}
	result := memory.NewResult(domain.ResultKindArtist, "Band",
		memory.WithExtras(domain.Extras{CollapsedArtists: []domain.CollapsedArtistSummary{{Title: "Band", Sources: sources}}}))

	collapsed, ok := wireExtras(t, servedItem(t, result))["collapsed_artists"].([]any)
	if !ok || len(collapsed) != 1 {
		t.Fatalf("collapsed_artists = %v, want one entry", collapsed)
	}
	served, ok := collapsed[0].(map[string]any)["sources"].([]any)
	if !ok || len(served) != len(wantNumbers) {
		t.Fatalf("sources = %v, want %d", served, len(wantNumbers))
	}
	for i, tt := range wantNumbers {
		if got := served[i].(map[string]any)["Provider"]; got != tt.number {
			t.Errorf("%q served as Provider %v, want the integer %v the client was built against", tt.provider, got, tt.number)
		}
	}
}
