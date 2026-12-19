package core_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"slices"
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
		if got := core.ValidUPC(tt.raw); got != tt.want {
			t.Errorf("ValidUPC(%q) = %q, want %q", tt.raw, got, tt.want)
		}
	}
}

func TestObservation_KeepsOnlyValidValuesOfItsKindsScheme(t *testing.T) {
	track := core.SourceRef{Provider: core.ProviderDeezer, ExternalID: "1", Kind: core.ResultKindTrack}
	o, ok := core.Observation{Ref: track, Origin: core.FactOriginListing, Facts: core.ItemFacts{
		ISRCs: []string{"us-rc1-76-07839", "bad"}, UPCs: []string{"012345678905"},
	}}.Cleaned()

	if !ok || len(o.Facts.ISRCs) != 1 || o.Facts.ISRCs[0] != "USRC17607839" || len(o.Facts.UPCs) != 0 {
		t.Fatalf("cleaned = %+v (%v), want the one canonical ISRC and no UPC for a track", o.Facts, ok)
	}
}

func TestObservation_WithNothingValidIsDropped(t *testing.T) {
	album := core.SourceRef{Provider: core.ProviderDeezer, ExternalID: "1", Kind: core.ResultKindAlbum}

	_, ok := core.Observation{Ref: album, Origin: core.FactOriginDetail, Facts: core.ItemFacts{UPCs: []string{"012345678906"}}}.Cleaned()

	if ok {
		t.Fatal("an observation holding only a bad UPC was kept")
	}
}

func TestFillFacts_LeavesTheProvidersGroupsUntouched(t *testing.T) {
	bare := memory.TrackFrom(core.ProviderDeezer, "d1", "Humble", "Kendrick Lamar")
	groups := [][]core.SearchResult{{bare}}
	facts := map[core.SourceRef]core.ItemFacts{
		{Provider: core.ProviderDeezer, ExternalID: "d1", Kind: core.ResultKindTrack}: {ISRCs: []string{"USRC17607839"}},
	}

	filled := core.FillFacts(groups, facts)

	if filled[0][0].ISRC != "USRC17607839" || groups[0][0].ISRC != "" {
		t.Fatalf("filled = %q, original = %q, want the copy filled and the original kept", filled[0][0].ISRC, groups[0][0].ISRC)
	}
}

func TestFillFacts_GivesAnItemEveryStoredValueAndNotOnlyTheFirst(t *testing.T) {
	bare := memory.TrackFrom(core.ProviderMusicBrainz, "m1", "Humble", "Kendrick Lamar")
	ref := core.SourceRef{Provider: core.ProviderMusicBrainz, ExternalID: "m1", Kind: core.ResultKindTrack}
	facts := map[core.SourceRef]core.ItemFacts{ref: {ISRCs: []string{"USRC17607839", "GBUM71600001", "USUM71600002"}}}

	filled := core.FillFacts([][]core.SearchResult{{bare}}, facts)[0][0]

	if got, want := filled.ISRCSet(), []string{"GBUM71600001", "USRC17607839", "USUM71600002"}; !slices.Equal(got, want) {
		t.Fatalf("ISRCSet = %v, want every stored value %v", got, want)
	}
	other := memory.TrackFrom(core.ProviderDeezer, "d1", "Humble", "Kendrick Lamar")
	other.ISRC = "USUM71600002"
	if _, same := core.SameItem(core.ProfileOf(filled), core.ProfileOf(other), core.Matcher{}); !same {
		t.Fatal("a match on the last of a recording's ISRCs was not counted")
	}
}

func TestFillFacts_GivesAnAlbumEveryStoredUPCAndKeepsAnItemsOwnValue(t *testing.T) {
	bare := memory.AlbumFrom(core.ProviderDeezer, "d1", "Fully Loaded")
	own := memory.AlbumFrom(core.ProviderSpotify, "s1", "Fully Loaded", memory.WithUPC("012345678905"))
	facts := map[core.SourceRef]core.ItemFacts{
		{Provider: core.ProviderDeezer, ExternalID: "d1", Kind: core.ResultKindAlbum}:  {UPCs: []string{"012345678905", "036000291452"}},
		{Provider: core.ProviderSpotify, ExternalID: "s1", Kind: core.ResultKindAlbum}: {UPCs: []string{"036000291452"}},
	}

	filled := core.FillFacts([][]core.SearchResult{{bare, own}}, facts)[0]

	if got, want := filled[0].UPCSet(), []string{"012345678905", "036000291452"}; !slices.Equal(got, want) {
		t.Errorf("filled UPCSet = %v, want %v", got, want)
	}
	if got, want := filled[1].UPCSet(), []string{"012345678905"}; !slices.Equal(got, want) {
		t.Errorf("an item with its own UPC has %v, want it left as listed", got)
	}
}

func TestDisagreeingSources_NamesTheSourcesOfAnItemWhoseIdsShareNothing(t *testing.T) {
	merged := memory.AlbumFrom(core.ProviderDeezer, "d1", "Fully Loaded")
	merged.Sources = append(merged.Sources, core.ProviderLink{Provider: core.ProviderSpotify, ExternalID: "s1"})
	deezer := core.SourceRef{Provider: core.ProviderDeezer, ExternalID: "d1", Kind: core.ResultKindAlbum}
	spotify := core.SourceRef{Provider: core.ProviderSpotify, ExternalID: "s1", Kind: core.ResultKindAlbum}

	agree := map[core.SourceRef]core.ItemFacts{deezer: {UPCs: []string{"012345678905"}}, spotify: {UPCs: []string{"012345678905"}}}
	differ := map[core.SourceRef]core.ItemFacts{deezer: {UPCs: []string{"012345678905"}}, spotify: {UPCs: []string{"036000291452"}}}
	oneKnown := map[core.SourceRef]core.ItemFacts{deezer: {UPCs: []string{"012345678905"}}}

	if got := core.DisagreeingSources([]core.SearchResult{merged}, agree); len(got) != 0 {
		t.Errorf("agreeing sources named %v", got)
	}
	if got := core.DisagreeingSources([]core.SearchResult{merged}, oneKnown); len(got) != 0 {
		t.Errorf("a source with no id named %v", got)
	}
	if got := core.DisagreeingSources([]core.SearchResult{merged}, differ); len(got) != 2 {
		t.Errorf("disagreeing sources = %v, want both", got)
	}
}

func TestMissingFacts_ListsOnlyItemsWithoutTheirKindsId(t *testing.T) {
	carried := memory.TrackFrom(core.ProviderDeezer, "d1", "Humble", "Kendrick Lamar")
	carried.ISRC = "USRC17607839"
	bare := memory.TrackFrom(core.ProviderDeezer, "d2", "DNA.", "Kendrick Lamar")
	artist := memory.DeezerArtist("Kendrick Lamar", 90)

	missing := core.MissingFacts([][]core.SearchResult{{carried, bare, artist}})

	if len(missing) != 1 || missing[0].ExternalID != "d2" {
		t.Fatalf("missing = %+v, want only deezer d2", missing)
	}
}
