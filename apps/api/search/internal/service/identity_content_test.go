package service_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"context"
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
	bg := memory.NewTracker(t)
	known := map[domain.Provider]string{domain.ProviderSpotify: "sp-che", domain.ProviderDeezer: "dz-che"}
	withFacts := searchtest.NewFacts(t, bg, service.NewCircuitBreaker(clock.Now), facts, factsTimeout)
	svc := searchtest.NewArtistContent(t, albumsFrom(upcAlbums()), searchtest.ArtistFacts(withFacts))
	resp, err := svc.GetAlbums(t.Context(), domain.ProviderSpotify, "abc123", known, 50)
	if err != nil {
		t.Fatalf("GetAlbums: %v", err)
	}
	return memory.Titles(resp.Items)
}

func TestFacts_AStoredUpcKeepsApartTwoAlbumsWithOneTitleAndDifferentUpcs(t *testing.T) {
	ref := domain.SourceRef{Provider: domain.ProviderDeezer, ExternalID: "dz-a", Kind: domain.ResultKindAlbum}
	stored := &memory.FakeFacts{Found: map[domain.SourceRef]domain.ItemFacts{ref: {UPCs: []string{"036000291452"}}}}

	apart := albumTitlesWith(t, stored)
	folded := albumTitlesWith(t, &memory.FakeFacts{})

	if len(folded) != 1 || len(apart) != 2 {
		t.Fatalf("albums with facts %v, without %v, want the stored UPC to veto the title fold", apart, folded)
	}
}

func TestFacts_AnArtistPageWithAFailingStoreStillServesItsAlbums(t *testing.T) {
	stored := &memory.FakeFacts{Hang: true}

	titles := albumTitlesWith(t, stored)

	if len(titles) != 1 {
		t.Fatalf("albums = %v, want the page served as it was before facts existed", titles)
	}
}
