package domain_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"testing"
)

func TestValidUPC_ChecksTheGTINCheckDigit(t *testing.T) {
	tests := []struct{ raw, want string }{
		{"012345678905", "012345678905"},
		{"\t036000291452\n", "036000291452"},
		{"0036000291452", "0036000291452"},
		{"012345678906", ""},
		{"12345", ""},
		{"01234567890A", ""},
		{"", ""},
	}
	for _, tt := range tests {
		if got := domain.ValidUPC(tt.raw); got != tt.want {
			t.Errorf("ValidUPC(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}

func TestObservation_KeepsOnlyValidValuesOfItsKindsScheme(t *testing.T) {
	track := domain.SourceRef{Provider: domain.ProviderDeezer, ExternalID: "1", Kind: domain.ResultKindTrack}
	o, ok := domain.Observation{Ref: track, Origin: domain.FactOriginListing, Facts: domain.ItemFacts{
		ISRCs: []string{"us-rc1-76-07839", "bad"}, UPCs: []string{"012345678905"},
	}}.Cleaned()

	if !ok || len(o.Facts.ISRCs) != 1 || o.Facts.ISRCs[0] != "USRC17607839" || len(o.Facts.UPCs) != 0 {
		t.Fatalf("cleaned = %+v (%v), want the one canonical ISRC and no UPC for a track", o.Facts, ok)
	}
}

func TestObservation_WithNothingValidIsDropped(t *testing.T) {
	album := domain.SourceRef{Provider: domain.ProviderDeezer, ExternalID: "1", Kind: domain.ResultKindAlbum}

	_, ok := domain.Observation{Ref: album, Origin: domain.FactOriginDetail, Facts: domain.ItemFacts{UPCs: []string{"012345678906"}}}.Cleaned()

	if ok {
		t.Fatal("an observation holding only a bad UPC was kept")
	}
}

func TestFillFacts_LeavesTheProvidersGroupsUntouched(t *testing.T) {
	bare := memory.TrackFrom(domain.ProviderDeezer, "d1", "Humble", "Kendrick Lamar")
	groups := [][]domain.SearchResult{{bare}}
	facts := map[domain.SourceRef]domain.ItemFacts{
		{Provider: domain.ProviderDeezer, ExternalID: "d1", Kind: domain.ResultKindTrack}: {ISRCs: []string{"USRC17607839"}},
	}

	filled := domain.FillFacts(groups, facts)

	if filled[0][0].ISRC != "USRC17607839" || groups[0][0].ISRC != "" {
		t.Fatalf("filled = %q, original = %q, want the copy filled and the original kept", filled[0][0].ISRC, groups[0][0].ISRC)
	}
}

func TestMissingFacts_ListsOnlyItemsWithoutTheirKindsId(t *testing.T) {
	carried := memory.TrackFrom(domain.ProviderDeezer, "d1", "Humble", "Kendrick Lamar")
	carried.ISRC = "USRC17607839"
	bare := memory.TrackFrom(domain.ProviderDeezer, "d2", "DNA.", "Kendrick Lamar")
	artist := memory.DeezerArtist("Kendrick Lamar", 90)

	missing := domain.MissingFacts([][]domain.SearchResult{{carried, bare, artist}})

	if len(missing) != 1 || missing[0].ExternalID != "d2" {
		t.Fatalf("missing = %+v, want only deezer d2", missing)
	}
}
