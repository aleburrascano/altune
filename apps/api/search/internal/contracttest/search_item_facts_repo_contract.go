package contracttest

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"slices"
	"testing"
)

type FactsRepoUnderTest interface {
	ports.FactsReader
	ports.FactsWriter
	RowsOf(t *testing.T, ref core.SourceRef) int
}

const (
	factISRC      = "USRC17607839"
	factOtherISRC = "GBAYE0601498"
	factThirdISRC = "FRZ039800212"
	factUPC       = "012345678905"
	factOtherUPC  = "036000291452"
)

func FactsRepoContract(t *testing.T, newRepo func(t *testing.T) FactsRepoUnderTest) {
	t.Helper()
	contracts := map[string]func(*testing.T, FactsRepoUnderTest){
		"an observed isrc and upc read back for their item":      contractFactsReadBack,
		"an item nobody observed reads as nothing":               contractFactsUnknownItem,
		"one recording carries several isrcs":                    contractFactsSeveralValues,
		"the same value under two providers stays apart":         contractFactsProvidersApart,
		"a bad isrc or upc is not stored":                        contractFactsRefuseBadValues,
		"a listing that changes a value retracts the old one":    contractFactsListingCorrection,
		"a retracted value stays stored and returns when seen":   contractFactsRetractedStays,
		"a listing leaves a detail's values alone":               contractFactsOriginsApart,
		"an observation without a value for a scheme keeps them": contractFactsEmptyKeepsValues,
		"a read of many items returns each one's own facts":      contractFactsBatchRead,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newRepo(t)) })
	}
}

func factTrack(provider core.Provider, id string) core.SourceRef {
	return core.SourceRef{Provider: provider, ExternalID: core.ProviderExternalID(id), Kind: core.ResultKindTrack}
}

func factAlbum(provider core.Provider, id string) core.SourceRef {
	return core.SourceRef{Provider: provider, ExternalID: core.ProviderExternalID(id), Kind: core.ResultKindAlbum}
}

func observeOrFail(t *testing.T, r FactsRepoUnderTest, observations ...core.Observation) {
	t.Helper()
	if err := r.Observe(t.Context(), observations); err != nil {
		t.Fatalf("Observe: %v", err)
	}
}

func factsOf(t *testing.T, r FactsRepoUnderTest, ref core.SourceRef) core.ItemFacts {
	t.Helper()
	got, err := r.FactsFor(t.Context(), []core.SourceRef{ref})
	if err != nil {
		t.Fatalf("FactsFor: %v", err)
	}
	return got[ref]
}

func listed(ref core.SourceRef, facts core.ItemFacts) core.Observation {
	return core.Observation{Ref: ref, Origin: core.FactOriginListing, Facts: facts}
}

func detailed(ref core.SourceRef, facts core.ItemFacts) core.Observation {
	return core.Observation{Ref: ref, Origin: core.FactOriginDetail, Facts: facts}
}

func requireValues(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("values = %v, want %v", got, want)
	}
}

func contractFactsReadBack(t *testing.T, r FactsRepoUnderTest) {
	track, album := factTrack(core.ProviderDeezer, "1"), factAlbum(core.ProviderDeezer, "2")
	observeOrFail(t, r,
		listed(track, core.ItemFacts{ISRCs: []string{" us-rc1-76-07839 "}}),
		listed(album, core.ItemFacts{UPCs: []string{factUPC}}))

	requireValues(t, factsOf(t, r, track).ISRCs, []string{factISRC})
	requireValues(t, factsOf(t, r, album).UPCs, []string{factUPC})
}

func contractFactsUnknownItem(t *testing.T, r FactsRepoUnderTest) {
	got, err := r.FactsFor(t.Context(), []core.SourceRef{factTrack(core.ProviderDeezer, "nobody")})
	if err != nil || len(got) != 0 {
		t.Fatalf("FactsFor = (%v, %v), want an empty answer", got, err)
	}
}

func contractFactsSeveralValues(t *testing.T, r FactsRepoUnderTest) {
	recording := factTrack(core.ProviderMusicBrainz, "mbid-1")
	observeOrFail(t, r, detailed(recording, core.ItemFacts{ISRCs: []string{factThirdISRC, factISRC, factOtherISRC}}))

	requireValues(t, factsOf(t, r, recording).ISRCs, []string{factThirdISRC, factOtherISRC, factISRC})
}

func contractFactsProvidersApart(t *testing.T, r FactsRepoUnderTest) {
	deezer, apple := factTrack(core.ProviderDeezer, "1"), factTrack(core.ProviderAppleMusic, "1")
	observeOrFail(t, r, listed(deezer, core.ItemFacts{ISRCs: []string{factISRC}}))

	if got := factsOf(t, r, apple); !got.Empty() {
		t.Fatalf("apple item read %v from deezer's row", got)
	}
}

func contractFactsRefuseBadValues(t *testing.T, r FactsRepoUnderTest) {
	track, album := factTrack(core.ProviderDeezer, "1"), factAlbum(core.ProviderDeezer, "2")
	observeOrFail(t, r,
		listed(track, core.ItemFacts{ISRCs: []string{"NOT-AN-ISRC", "", "USRC1760783"}}),
		listed(album, core.ItemFacts{UPCs: []string{"012345678906", "12345", "01234567890A"}}))

	if got := factsOf(t, r, track); !got.Empty() {
		t.Errorf("bad isrcs stored: %v", got)
	}
	if got := factsOf(t, r, album); !got.Empty() {
		t.Errorf("bad upcs stored: %v", got)
	}
	if rows := r.RowsOf(t, track) + r.RowsOf(t, album); rows != 0 {
		t.Errorf("%d rows hold a bad value", rows)
	}
}

func contractFactsListingCorrection(t *testing.T, r FactsRepoUnderTest) {
	album := factAlbum(core.ProviderDeezer, "2")
	observeOrFail(t, r, listed(album, core.ItemFacts{UPCs: []string{factUPC}}))
	observeOrFail(t, r, listed(album, core.ItemFacts{UPCs: []string{factOtherUPC}}))

	requireValues(t, factsOf(t, r, album).UPCs, []string{factOtherUPC})
}

func contractFactsRetractedStays(t *testing.T, r FactsRepoUnderTest) {
	album := factAlbum(core.ProviderDeezer, "2")
	observeOrFail(t, r, listed(album, core.ItemFacts{UPCs: []string{factUPC}}))
	observeOrFail(t, r, listed(album, core.ItemFacts{UPCs: []string{factOtherUPC}}))

	if rows := r.RowsOf(t, album); rows != 2 {
		t.Fatalf("rows = %d after a correction, want the retracted one kept (2)", rows)
	}
	observeOrFail(t, r, listed(album, core.ItemFacts{UPCs: []string{factUPC}}))
	requireValues(t, factsOf(t, r, album).UPCs, []string{factUPC})
}

func contractFactsOriginsApart(t *testing.T, r FactsRepoUnderTest) {
	recording := factTrack(core.ProviderMusicBrainz, "mbid-1")
	observeOrFail(t, r, detailed(recording, core.ItemFacts{ISRCs: []string{factISRC, factOtherISRC}}))
	observeOrFail(t, r, listed(recording, core.ItemFacts{ISRCs: []string{factISRC}}))

	requireValues(t, factsOf(t, r, recording).ISRCs, []string{factOtherISRC, factISRC})
}

func contractFactsEmptyKeepsValues(t *testing.T, r FactsRepoUnderTest) {
	track := factTrack(core.ProviderDeezer, "1")
	observeOrFail(t, r, listed(track, core.ItemFacts{ISRCs: []string{factISRC}}))
	observeOrFail(t, r, listed(track, core.ItemFacts{}))

	requireValues(t, factsOf(t, r, track).ISRCs, []string{factISRC})
}

func contractFactsBatchRead(t *testing.T, r FactsRepoUnderTest) {
	one, two, none := factTrack(core.ProviderDeezer, "1"), factTrack(core.ProviderAppleMusic, "9"), factTrack(core.ProviderSpotify, "x")
	observeOrFail(t, r,
		listed(one, core.ItemFacts{ISRCs: []string{factISRC}}),
		listed(two, core.ItemFacts{ISRCs: []string{factOtherISRC}}))

	got, err := r.FactsFor(t.Context(), []core.SourceRef{one, two, none})
	if err != nil {
		t.Fatalf("FactsFor: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("answer holds %d items, want 2", len(got))
	}
	requireValues(t, got[one].ISRCs, []string{factISRC})
	requireValues(t, got[two].ISRCs, []string{factOtherISRC})
}
