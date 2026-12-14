package service_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestFanOutByIdentity_SlowProviderIsCutOffAtTheTenSecondDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fast := &memory.ArtistContentProvider{
			GetAlbumsFn: func(_ context.Context, _ domain.Provider, _ string) ([]domain.SearchResult, error) {
				return []domain.SearchResult{memory.AlbumFrom(domain.ProviderDeezer, "d-fl", "Fully Loaded", memory.WithReleaseDate("2026-04-01"))}, nil
			},
		}
		slow := &memory.ArtistContentProvider{
			GetAlbumsFn: func(ctx context.Context, _ domain.Provider, _ string) ([]domain.SearchResult, error) {
				<-ctx.Done()
				return nil, ctx.Err()
			},
		}
		store := memory.FixedIdentity{MBID: "mbid-che", Xref: map[domain.Provider]string{"deezer": "d1", "itunes": "i1"}}
		svc := searchtest.NewArtistContent(t, map[domain.Provider]ports.ArtistContentProvider{
			domain.ProviderDeezer: fast,
			domain.ProviderITunes: slow,
		}, searchtest.ArtistIdentity(store))

		start := clock.Now()
		resp, err := svc.GetAlbums(t.Context(), domain.ProviderDeezer, "d1", nil, 50)
		if err != nil {
			t.Fatalf("GetAlbums error = %v", err)
		}
		if elapsed := clock.Now().Sub(start); elapsed != 10*time.Second {
			t.Errorf("fan-out took %v, want the slow provider cut off at the 10s deadline", elapsed)
		}
		if len(resp.Items) != 1 || resp.Items[0].Title != "Fully Loaded" {
			t.Fatalf("items = %+v, want just the fast provider's album (slow one degraded)", resp.Items)
		}
	})
}

const factsUPC = "012345678905"

func upcAlbums() map[domain.Provider][]domain.SearchResult {
	return map[domain.Provider][]domain.SearchResult{
		domain.ProviderSpotify: {memory.AlbumFrom(domain.ProviderSpotify, "sp-a", "Fully Loaded", memory.WithUPC(factsUPC))},
		domain.ProviderDeezer:  {memory.AlbumFrom(domain.ProviderDeezer, "dz-a", "Fully Loaded")},
	}
}

func albumTitlesWith(t *testing.T, facts *memory.FakeFacts) []string {
	t.Helper()
	return albumTitlesFrom(t, upcAlbums(), facts)
}

func albumTitlesFrom(t *testing.T, albums map[domain.Provider][]domain.SearchResult, facts *memory.FakeFacts) []string {
	t.Helper()
	bg := memory.NewTracker(t)
	known := map[domain.Provider]string{domain.ProviderSpotify: "sp-che", domain.ProviderDeezer: "dz-che"}
	withFacts := searchtest.NewFacts(t, bg, service.NewCircuitBreaker(clock.Now), facts, factsTimeout)
	svc := searchtest.NewArtistContent(t, albumsFrom(albums), searchtest.ArtistFacts(withFacts))
	resp, err := svc.GetAlbums(t.Context(), domain.ProviderSpotify, "abc123", known, 50)
	if err != nil {
		t.Fatalf("GetAlbums: %v", err)
	}
	return memory.Titles(resp.Items)
}

func TestFacts_AStoredUpcLeavesTwoAlbumsWithOneTitleAndDifferentUpcsToTheModel(t *testing.T) {
	ref := domain.SourceRef{Provider: domain.ProviderDeezer, ExternalID: "dz-a", Kind: domain.ResultKindAlbum}
	stored := &memory.FakeFacts{Found: map[domain.SourceRef]domain.ItemFacts{ref: {UPCs: []string{"036000291452"}}}}

	withFacts := albumTitlesWith(t, stored)
	without := albumTitlesWith(t, &memory.FakeFacts{})

	if len(withFacts) != 1 || len(without) != 1 {
		t.Fatalf("albums with facts %v, without %v, want one either way: a differing UPC is no veto, the model sees the same title", withFacts, without)
	}
}

func TestFacts_AStoredUpcSharedWithAnotherAlbumFoldsTwoAlbumsWithDifferentTitles(t *testing.T) {
	albums := map[domain.Provider][]domain.SearchResult{
		domain.ProviderSpotify: {memory.AlbumFrom(domain.ProviderSpotify, "sp-a", "Fully Loaded", memory.WithUPC(factsUPC))},
		domain.ProviderDeezer:  {memory.AlbumFrom(domain.ProviderDeezer, "dz-a", "Sundown")},
	}
	ref := domain.SourceRef{Provider: domain.ProviderDeezer, ExternalID: "dz-a", Kind: domain.ResultKindAlbum}
	stored := &memory.FakeFacts{Found: map[domain.SourceRef]domain.ItemFacts{ref: {UPCs: []string{factsUPC}}}}

	folded := albumTitlesFrom(t, albums, stored)
	apart := albumTitlesFrom(t, albums, &memory.FakeFacts{})

	if len(folded) != 1 || len(apart) != 2 {
		t.Fatalf("albums with facts %v, without %v, want the shared stored UPC to fold what the titles keep apart", folded, apart)
	}
}

func artistPagePartial(t *testing.T, facts *memory.FakeFacts) (albums, tracks bool) {
	t.Helper()
	bg := memory.NewTracker(t)
	withFacts := searchtest.NewFacts(t, bg, service.NewCircuitBreaker(clock.Now), facts, factsTimeout)
	providers := map[domain.Provider]ports.ArtistContentProvider{}
	for _, name := range []domain.Provider{domain.ProviderSpotify, domain.ProviderDeezer} {
		id := name.String()
		providers[name] = artistContentFuncs{
			albums: func(context.Context, domain.Provider, string) ([]domain.SearchResult, error) {
				return []domain.SearchResult{memory.AlbumFrom(name, id+"-a", "Fully Loaded")}, nil
			},
			topTracks: func(context.Context, domain.Provider, string) ([]domain.SearchResult, error) {
				return []domain.SearchResult{memory.TrackFrom(name, id+"-t", "Fully Loaded", "Che")}, nil
			},
		}
	}
	known := map[domain.Provider]string{domain.ProviderSpotify: "sp-che", domain.ProviderDeezer: "dz-che"}
	svc := searchtest.NewArtistContent(t, providers, searchtest.ArtistFacts(withFacts))
	albumsResp, err := svc.GetAlbums(t.Context(), domain.ProviderSpotify, "abc123", known, 50)
	if err != nil {
		t.Fatalf("GetAlbums: %v", err)
	}
	tracksResp, err := svc.GetTopTracks(t.Context(), domain.ProviderSpotify, "abc123", known, 50)
	if err != nil {
		t.Fatalf("GetTopTracks: %v", err)
	}
	return albumsResp.Partial, tracksResp.Partial
}

func TestFacts_AnArtistPageWhoseFactsReadFailedIsMarkedPartialAndOneWhoseReadWorkedIsNot(t *testing.T) {
	for name, store := range map[string]*memory.FakeFacts{
		"a store that errors": {Err: errors.New("store down")},
		"a store that hangs":  {Hang: true},
	} {
		albums, tracks := artistPagePartial(t, store)
		if !albums || !tracks {
			t.Errorf("%s: albums partial %v, top tracks partial %v, want both marked so the client does not take a degraded page as complete", name, albums, tracks)
		}
	}

	albums, tracks := artistPagePartial(t, &memory.FakeFacts{})

	if albums || tracks {
		t.Errorf("a working store: albums partial %v, top tracks partial %v, want neither", albums, tracks)
	}
}

func TestFacts_AnArtistPageWithAFailingStoreStillServesItsAlbums(t *testing.T) {
	stored := &memory.FakeFacts{Hang: true}

	titles := albumTitlesWith(t, stored)

	if len(titles) != 1 {
		t.Fatalf("albums = %v, want the page served as it was before facts existed", titles)
	}
}
