package shell_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/search/searchtest"
	"context"
	"slices"
	"sync"
	"testing"
)

type artistContentFuncs struct {
	topTracks func(ctx context.Context, provider core.Provider, id string) ([]core.SearchResult, error)
	albums    func(ctx context.Context, provider core.Provider, id string) ([]core.SearchResult, error)
}

func (p artistContentFuncs) GetArtistTopTracks(ctx context.Context, provider core.Provider, id string) ([]core.SearchResult, error) {
	if p.topTracks == nil {
		return nil, nil
	}
	return p.topTracks(ctx, provider, id)
}

func (p artistContentFuncs) GetArtistAlbums(ctx context.Context, provider core.Provider, id string) ([]core.SearchResult, error) {
	if p.albums == nil {
		return nil, nil
	}
	return p.albums(ctx, provider, id)
}

func topTrackLookups(t *testing.T, known map[core.Provider]string) map[core.Provider][]string {
	t.Helper()
	var mu sync.Mutex
	asked := map[core.Provider][]string{}
	providers := map[core.Provider]ports.ArtistContentProvider{}
	for _, name := range []core.Provider{core.ProviderDeezer, core.ProviderSpotify, core.ProviderAppleMusic} {
		providers[name] = artistContentFuncs{topTracks: func(_ context.Context, provider core.Provider, id string) ([]core.SearchResult, error) {
			mu.Lock()
			defer mu.Unlock()
			asked[provider] = append(asked[provider], id)
			return nil, nil
		}}
	}
	svc := searchtest.NewArtistContent(t, providers)
	if _, err := svc.GetTopTracks(t.Context(), core.ProviderDeezer, "deezer-che", known, 10); err != nil {
		t.Fatalf("GetTopTracks: %v", err)
	}
	return asked
}

func assertAsked(t *testing.T, asked map[core.Provider][]string, want map[core.Provider]string) {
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
	known := map[core.Provider]string{
		core.ProviderSpotify:    "spot-che",
		core.ProviderAppleMusic: "apple-che",
	}

	assertAsked(t, topTrackLookups(t, known), map[core.Provider]string{
		core.ProviderDeezer:     "deezer-che",
		core.ProviderSpotify:    "spot-che",
		core.ProviderAppleMusic: "apple-che",
	})
}

func TestGetTopTracks_NoKnownIdsAsksOnlyTheSeedProvider(t *testing.T) {
	assertAsked(t, topTrackLookups(t, nil), map[core.Provider]string{
		core.ProviderDeezer: "deezer-che",
	})
}

func TestGetTopTracks_AppleMusicSharesTheITunesId(t *testing.T) {
	known := map[core.Provider]string{core.ProviderITunes: "it1"}

	assertAsked(t, topTrackLookups(t, known), map[core.Provider]string{
		core.ProviderDeezer:     "deezer-che",
		core.ProviderAppleMusic: "it1",
	})
}

func TestGetTopTracks_AsksTheSeedAndTheCallersKnownIds(t *testing.T) {
	known := map[core.Provider]string{core.ProviderDeezer: "deezer-che", core.ProviderSpotify: "spot-known"}

	assertAsked(t, topTrackLookups(t, known), map[core.Provider]string{
		core.ProviderDeezer:  "deezer-che",
		core.ProviderSpotify: "spot-known",
	})
}

func TestSeedPathIdentity_ServesTheIdentityPathOnlyWithKnownIDs(t *testing.T) {
	ctx := t.Context()

	identity, serves := shell.SeedPathIdentity{}.Identify(ctx, core.ProviderDeezer, "dz-che", nil)
	if serves {
		t.Error("serves = true without known IDs, want the seed path")
	}
	if got := identity.ProviderIDs; len(got) != 1 || got[core.ProviderDeezer] != "dz-che" || identity.MBID != "" {
		t.Errorf("identity = %+v, want just the seed id and no MBID", identity)
	}

	known := map[core.Provider]string{core.ProviderSpotify: "sp-che", core.ProviderDeezer: "other"}
	identity, serves = shell.SeedPathIdentity{}.Identify(ctx, core.ProviderDeezer, "dz-che", known)
	if !serves {
		t.Error("serves = false with known IDs, want the identity path")
	}
	if got := identity.ProviderIDs; len(got) != 2 || got[core.ProviderDeezer] != "dz-che" || got[core.ProviderSpotify] != "sp-che" {
		t.Errorf("identity = %+v, want the seed id kept and the known spotify id added", identity)
	}
}
