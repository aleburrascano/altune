package contracttest

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"slices"
	"testing"
)

type FactsRepoUnderTest interface {
	ports.FactsReader
	ports.FactsWriter
	RowsOf(t *testing.T, ref domain.SourceRef) int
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

func factTrack(provider domain.Provider, id string) domain.SourceRef {
	return domain.SourceRef{Provider: provider, ExternalID: domain.ProviderExternalID(id), Kind: domain.ResultKindTrack}
}

func factAlbum(provider domain.Provider, id string) domain.SourceRef {
	return domain.SourceRef{Provider: provider, ExternalID: domain.ProviderExternalID(id), Kind: domain.ResultKindAlbum}
}

func observeOrFail(t *testing.T, r FactsRepoUnderTest, observations ...domain.Observation) {
	t.Helper()
	if err := r.Observe(t.Context(), observations); err != nil {
		t.Fatalf("Observe: %v", err)
	}
}

func factsOf(t *testing.T, r FactsRepoUnderTest, ref domain.SourceRef) domain.ItemFacts {
	t.Helper()
	got, err := r.FactsFor(t.Context(), []domain.SourceRef{ref})
	if err != nil {
		t.Fatalf("FactsFor: %v", err)
	}
	return got[ref]
}

func listed(ref domain.SourceRef, facts domain.ItemFacts) domain.Observation {
	return domain.Observation{Ref: ref, Origin: domain.FactOriginListing, Facts: facts}
}

func detailed(ref domain.SourceRef, facts domain.ItemFacts) domain.Observation {
	return domain.Observation{Ref: ref, Origin: domain.FactOriginDetail, Facts: facts}
}

func requireValues(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("values = %v, want %v", got, want)
	}
}

func contractFactsReadBack(t *testing.T, r FactsRepoUnderTest) {
	track, album := factTrack(domain.ProviderDeezer, "1"), factAlbum(domain.ProviderDeezer, "2")
	observeOrFail(t, r,
		listed(track, domain.ItemFacts{ISRCs: []string{" us-rc1-76-07839 "}}),
		listed(album, domain.ItemFacts{UPCs: []string{factUPC}}))

	requireValues(t, factsOf(t, r, track).ISRCs, []string{factISRC})
	requireValues(t, factsOf(t, r, album).UPCs, []string{factUPC})
}

func contractFactsUnknownItem(t *testing.T, r FactsRepoUnderTest) {
	got, err := r.FactsFor(t.Context(), []domain.SourceRef{factTrack(domain.ProviderDeezer, "nobody")})
	if err != nil || len(got) != 0 {
		t.Fatalf("FactsFor = (%v, %v), want an empty answer", got, err)
	}
}

func contractFactsSeveralValues(t *testing.T, r FactsRepoUnderTest) {
	recording := factTrack(domain.ProviderMusicBrainz, "mbid-1")
	observeOrFail(t, r, detailed(recording, domain.ItemFacts{ISRCs: []string{factThirdISRC, factISRC, factOtherISRC}}))

	requireValues(t, factsOf(t, r, recording).ISRCs, []string{factThirdISRC, factOtherISRC, factISRC})
}

func contractFactsProvidersApart(t *testing.T, r FactsRepoUnderTest) {
	deezer, apple := factTrack(domain.ProviderDeezer, "1"), factTrack(domain.ProviderAppleMusic, "1")
	observeOrFail(t, r, listed(deezer, domain.ItemFacts{ISRCs: []string{factISRC}}))

	if got := factsOf(t, r, apple); !got.Empty() {
		t.Fatalf("apple item read %v from deezer's row", got)
	}
}

func contractFactsRefuseBadValues(t *testing.T, r FactsRepoUnderTest) {
	track, album := factTrack(domain.ProviderDeezer, "1"), factAlbum(domain.ProviderDeezer, "2")
	observeOrFail(t, r,
		listed(track, domain.ItemFacts{ISRCs: []string{"NOT-AN-ISRC", "", "USRC1760783"}}),
		listed(album, domain.ItemFacts{UPCs: []string{"012345678906", "12345", "01234567890A"}}))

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
	album := factAlbum(domain.ProviderDeezer, "2")
	observeOrFail(t, r, listed(album, domain.ItemFacts{UPCs: []string{factUPC}}))
	observeOrFail(t, r, listed(album, domain.ItemFacts{UPCs: []string{factOtherUPC}}))

	requireValues(t, factsOf(t, r, album).UPCs, []string{factOtherUPC})
}

func contractFactsRetractedStays(t *testing.T, r FactsRepoUnderTest) {
	album := factAlbum(domain.ProviderDeezer, "2")
	observeOrFail(t, r, listed(album, domain.ItemFacts{UPCs: []string{factUPC}}))
	observeOrFail(t, r, listed(album, domain.ItemFacts{UPCs: []string{factOtherUPC}}))

	if rows := r.RowsOf(t, album); rows != 2 {
		t.Fatalf("rows = %d after a correction, want the retracted one kept (2)", rows)
	}
	observeOrFail(t, r, listed(album, domain.ItemFacts{UPCs: []string{factUPC}}))
	requireValues(t, factsOf(t, r, album).UPCs, []string{factUPC})
}

func contractFactsOriginsApart(t *testing.T, r FactsRepoUnderTest) {
	recording := factTrack(domain.ProviderMusicBrainz, "mbid-1")
	observeOrFail(t, r, detailed(recording, domain.ItemFacts{ISRCs: []string{factISRC, factOtherISRC}}))
	observeOrFail(t, r, listed(recording, domain.ItemFacts{ISRCs: []string{factISRC}}))

	requireValues(t, factsOf(t, r, recording).ISRCs, []string{factOtherISRC, factISRC})
}

func contractFactsEmptyKeepsValues(t *testing.T, r FactsRepoUnderTest) {
	track := factTrack(domain.ProviderDeezer, "1")
	observeOrFail(t, r, listed(track, domain.ItemFacts{ISRCs: []string{factISRC}}))
	observeOrFail(t, r, listed(track, domain.ItemFacts{}))

	requireValues(t, factsOf(t, r, track).ISRCs, []string{factISRC})
}

func contractFactsBatchRead(t *testing.T, r FactsRepoUnderTest) {
	one, two, none := factTrack(domain.ProviderDeezer, "1"), factTrack(domain.ProviderAppleMusic, "9"), factTrack(domain.ProviderSpotify, "x")
	observeOrFail(t, r,
		listed(one, domain.ItemFacts{ISRCs: []string{factISRC}}),
		listed(two, domain.ItemFacts{ISRCs: []string{factOtherISRC}}))

	got, err := r.FactsFor(t.Context(), []domain.SourceRef{one, two, none})
	if err != nil {
		t.Fatalf("FactsFor: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("answer holds %d items, want 2", len(got))
	}
	requireValues(t, got[one].ISRCs, []string{factISRC})
	requireValues(t, got[two].ISRCs, []string{factOtherISRC})
}
