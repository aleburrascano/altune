package contracttest

import (
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"reflect"
	"testing"
	"time"
)

func GeniusDetailsContract(t *testing.T, newDetails func(t *testing.T) ports.GeniusDetails) {
	t.Helper()
	contracts := map[string]func(*testing.T, ports.GeniusDetails){
		"a saved detail reads back whole by its song": contractDetailSaved,
		"a detail older than thirty days is not read": contractDetailStale,
		"saving a detail again replaces it":           contractDetailResaved,
		"a song never asked has no detail":            contractDetailUnknown,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newDetails(t)) })
	}
}

func contractDetail() unreleased.Detail {
	return unreleased.Detail{
		Released: true, Album: "OK Computer", AlbumCover: "https://images.genius.com/okc.jpg", HasMedia: true,
		AudioLinks: []unreleased.AudioLink{{Provider: unreleased.AudioProviderSoundCloud, ExternalID: "https://soundcloud.com/radiohead/lift", URL: "https://soundcloud.com/radiohead/lift"}},
	}
}

func contractDetailSaved(t *testing.T, d ports.GeniusDetails) {
	if err := d.SaveDetail(t.Context(), 7, contractDetail(), unreleasedNow); err != nil {
		t.Fatalf("SaveDetail: %v", err)
	}
	if err := d.SaveDetail(t.Context(), 8, unreleased.Detail{}, unreleasedNow); err != nil {
		t.Fatalf("SaveDetail: %v", err)
	}

	got, err := d.Details(t.Context(), []unreleased.GeniusID{7, 8}, unreleasedNow.Add(time.Hour))

	want := map[unreleased.GeniusID]unreleased.Detail{7: contractDetail(), 8: {}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Details = %+v, %v; want %+v", got, err, want)
	}
}

func contractDetailStale(t *testing.T, d ports.GeniusDetails) {
	if err := d.SaveDetail(t.Context(), 7, contractDetail(), unreleasedNow); err != nil {
		t.Fatalf("SaveDetail: %v", err)
	}

	got, err := d.Details(t.Context(), []unreleased.GeniusID{7}, unreleasedNow.Add(unreleased.DetailsLast))

	if err != nil || len(got) != 0 {
		t.Errorf("Details = %+v, %v; want none after thirty days", got, err)
	}
}

const detailReadAfterResave = 2 * time.Hour

func contractDetailResaved(t *testing.T, d ports.GeniusDetails) {
	if err := d.SaveDetail(t.Context(), 7, contractDetail(), unreleasedNow); err != nil {
		t.Fatalf("SaveDetail: %v", err)
	}
	if err := d.SaveDetail(t.Context(), 7, unreleased.Detail{Album: "Kid A"}, unreleasedNow.Add(time.Hour)); err != nil {
		t.Fatalf("SaveDetail again: %v", err)
	}

	got, err := d.Details(t.Context(), []unreleased.GeniusID{7}, unreleasedNow.Add(detailReadAfterResave))

	if err != nil || !reflect.DeepEqual(got, map[unreleased.GeniusID]unreleased.Detail{7: {Album: "Kid A"}}) {
		t.Errorf("Details = %+v, %v; want the second detail", got, err)
	}
}

func contractDetailUnknown(t *testing.T, d ports.GeniusDetails) {
	if got, err := d.Details(t.Context(), []unreleased.GeniusID{9}, unreleasedNow); err != nil || len(got) != 0 {
		t.Errorf("Details = %+v, %v; want none", got, err)
	}
}
