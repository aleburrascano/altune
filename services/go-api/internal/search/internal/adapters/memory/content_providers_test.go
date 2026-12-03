package memory_test

import (
	"altune/go-api/internal/search/internal/adapters/memory"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"testing"
)

func TestAlbumContentProvider_ZeroValueReturnsNothing(t *testing.T) {
	got, err := (&memory.AlbumContentProvider{}).GetAlbumTracks(t.Context(), domain.ProviderDeezer, "1")

	if got != nil || err != nil {
		t.Fatalf("got (%v, %v), want (nil, nil)", got, err)
	}
}

func TestAlbumContentProvider_ReturnsCannedResults(t *testing.T) {
	want := []domain.SearchResult{memory.NewResult(0, "a")}
	p := &memory.AlbumContentProvider{Results: want}

	got, err := p.GetAlbumTracks(t.Context(), domain.ProviderDeezer, "1")

	if err != nil || len(got) != 1 || got[0].Title != "a" {
		t.Fatalf("got (%v, %v), want the canned result", got, err)
	}
}

func TestAlbumContentProvider_FuncOverrideWinsOverCannedResults(t *testing.T) {
	p := &memory.AlbumContentProvider{
		Results: []domain.SearchResult{memory.NewResult(0, "canned")},
		GetAlbumTracksFn: func(context.Context, domain.ProviderName, string) ([]domain.SearchResult, error) {
			return []domain.SearchResult{memory.NewResult(0, "override")}, nil
		},
	}

	got, _ := p.GetAlbumTracks(t.Context(), domain.ProviderDeezer, "1")

	if len(got) != 1 || got[0].Title != "override" {
		t.Fatalf("got %v, want the override result", got)
	}
}

func TestAlbumContentProvider_ErrorSetBetweenCallsFailsOnlyTheSecond(t *testing.T) {
	boom := errors.New("boom")
	p := &memory.AlbumContentProvider{Results: []domain.SearchResult{memory.NewResult(0, "a")}}

	_, first := p.GetAlbumTracks(t.Context(), domain.ProviderDeezer, "1")
	p.Err = boom
	_, second := p.GetAlbumTracks(t.Context(), domain.ProviderDeezer, "1")

	if first != nil || !errors.Is(second, boom) {
		t.Fatalf("errors = (%v, %v), want (nil, boom)", first, second)
	}
}

func TestArtworkResolver_CountsConcurrentCallsExactly(t *testing.T) {
	r := &memory.ArtworkLookup{URL: "u"}
	if r.Calls() != 0 {
		t.Fatalf("calls before use = %d, want 0", r.Calls())
	}

	wg := timingtest.NewGroup(t)
	for range 10 {
		wg.Go(t.Context(), func() {
			_, _, _ = r.ResolveTagged(t.Context(), domain.ResultKindTrack, "t", "s", "")
		})
	}
	wg.Wait()

	if r.Calls() != 10 {
		t.Fatalf("calls after 10 concurrent = %d, want 10", r.Calls())
	}
}
