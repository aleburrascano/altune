package service_test

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/search/searchtest"
	"context"
	"slices"
	"sync"
	"testing"
)

type artistContentFuncs struct {
	topTracks func(ctx context.Context, provider domain.Provider, id string) ([]domain.SearchResult, error)
	albums    func(ctx context.Context, provider domain.Provider, id string) ([]domain.SearchResult, error)
}

func (p artistContentFuncs) GetArtistTopTracks(ctx context.Context, provider domain.Provider, id string) ([]domain.SearchResult, error) {
	if p.topTracks == nil {
		return nil, nil
	}
	return p.topTracks(ctx, provider, id)
}

func (p artistContentFuncs) GetArtistAlbums(ctx context.Context, provider domain.Provider, id string) ([]domain.SearchResult, error) {
	if p.albums == nil {
		return nil, nil
	}
	return p.albums(ctx, provider, id)
}

func topTrackLookups(t *testing.T, known map[domain.Provider]string) map[domain.Provider][]string {
	t.Helper()
	var mu sync.Mutex
	asked := map[domain.Provider][]string{}
	providers := map[domain.Provider]ports.ArtistContentProvider{}
	for _, name := range []domain.Provider{domain.ProviderDeezer, domain.ProviderSpotify, domain.ProviderAppleMusic} {
		providers[name] = artistContentFuncs{topTracks: func(_ context.Context, provider domain.Provider, id string) ([]domain.SearchResult, error) {
			mu.Lock()
			defer mu.Unlock()
			asked[provider] = append(asked[provider], id)
			return nil, nil
		}}
	}
	svc := searchtest.NewArtistContent(t, providers)
	if _, err := svc.GetTopTracks(t.Context(), domain.ProviderDeezer, "deezer-che", known, 10); err != nil {
		t.Fatalf("GetTopTracks: %v", err)
	}
	return asked
}

func assertAsked(t *testing.T, asked map[domain.Provider][]string, want map[domain.Provider]string) {
	t.Helper()
	for provider, ids := range asked {
		if want[provider] == "" {
			t.Errorf("%s asked for %v, want it not asked", provider, ids)
		}
	}
	for provider, id := range want {
		if !slices.Equal(asked[provider], []string{id}) {
			t.Errorf("%s asked for %v, want once for %q", provider, asked[provider], id)
		}
	}
}

func TestGetTopTracks_KnownArtistFansOutToEveryKnownIdPlusTheSeed(t *testing.T) {
	known := map[domain.Provider]string{
		domain.ProviderSpotify:    "spot-che",
		domain.ProviderAppleMusic: "apple-che",
	}

	assertAsked(t, topTrackLookups(t, known), map[domain.Provider]string{
		domain.ProviderDeezer:     "deezer-che",
		domain.ProviderSpotify:    "spot-che",
		domain.ProviderAppleMusic: "apple-che",
	})
}

func TestGetTopTracks_NoKnownIdsAsksOnlyTheSeedProvider(t *testing.T) {
	assertAsked(t, topTrackLookups(t, nil), map[domain.Provider]string{
		domain.ProviderDeezer: "deezer-che",
	})
}

func TestGetTopTracks_AppleMusicSharesTheITunesId(t *testing.T) {
	known := map[domain.Provider]string{domain.ProviderITunes: "it1"}

	assertAsked(t, topTrackLookups(t, known), map[domain.Provider]string{
		domain.ProviderDeezer:     "deezer-che",
		domain.ProviderAppleMusic: "it1",
	})
}

func TestGetTopTracks_AsksTheSeedAndTheCallersKnownIds(t *testing.T) {
	known := map[domain.Provider]string{domain.ProviderDeezer: "deezer-che", domain.ProviderSpotify: "spot-known"}

	assertAsked(t, topTrackLookups(t, known), map[domain.Provider]string{
		domain.ProviderDeezer:  "deezer-che",
		domain.ProviderSpotify: "spot-known",
	})
}

func TestSeedPathIdentity_ServesTheIdentityPathOnlyWithKnownIDs(t *testing.T) {
	ctx := t.Context()

	identity, serves := service.SeedPathIdentity{}.Identify(ctx, domain.ProviderDeezer, "dz-che", nil)
	if serves {
		t.Error("serves = true without known IDs, want the seed path")
	}
	if got := identity.ProviderIDs; len(got) != 1 || got[domain.ProviderDeezer] != "dz-che" || identity.MBID != "" {
		t.Errorf("identity = %+v, want just the seed id and no MBID", identity)
	}

	known := map[domain.Provider]string{domain.ProviderSpotify: "sp-che", domain.ProviderDeezer: "other"}
	identity, serves = service.SeedPathIdentity{}.Identify(ctx, domain.ProviderDeezer, "dz-che", known)
	if !serves {
		t.Error("serves = false with known IDs, want the identity path")
	}
	if got := identity.ProviderIDs; len(got) != 2 || got[domain.ProviderDeezer] != "dz-che" || got[domain.ProviderSpotify] != "sp-che" {
		t.Errorf("identity = %+v, want the seed id kept and the known spotify id added", identity)
	}
}
