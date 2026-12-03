package service_test

import (
	"altune/go-api/internal/search/internal/adapters/memory"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/service"
	"testing"
)

func threeProviderArtist(name string) domain.SearchResult {
	return memory.Res(domain.ResultKindArtist, name, "", domain.ProviderDeezer,
		memory.WithAlsoOn(domain.ProviderSpotify), memory.WithAlsoOn(domain.ProviderAppleMusic))
}

func sameTitleTracks(title string, popularity float64) []service.Entity {
	var out []service.Entity
	for _, by := range []string{"Augustana", "Other Band", "Third Act"} {
		out = append(out, ent(memory.DeezerTrack(title, by, popularity)))
	}
	return out
}

func TestRank_ArtistCardOnThreeProvidersOutranksSameTitleTracks(t *testing.T) {
	entities := append(sameTitleTracks("Boston", 900), ent(threeProviderArtist("Boston")))

	got := service.Rank(entities, "boston")

	if got[0].Kind != domain.ResultKindArtist {
		t.Fatalf("want the three-provider Boston artist card first, got %v", memory.Titles(got))
	}
}

func TestRank_ArtistCardOnTwoProvidersStaysBelowPopularTracks(t *testing.T) {
	weak := memory.Res(domain.ResultKindArtist, "Boston", "", domain.ProviderDeezer, memory.WithAlsoOn(domain.ProviderSpotify))
	entities := append(sameTitleTracks("Boston", 900), ent(weak))

	got := service.Rank(entities, "boston")

	if got[0].Kind != domain.ResultKindTrack {
		t.Fatalf("a two-provider card must not be lifted, got %v", memory.Titles(got))
	}
}

func TestRank_ArtistCardWithDifferentNameIsNotLifted(t *testing.T) {
	entities := append(sameTitleTracks("Boston", 900), ent(threeProviderArtist("Boston Manor")))

	got := service.Rank(entities, "boston")

	if got[0].Kind != domain.ResultKindTrack {
		t.Fatalf("only an exact-name artist is lifted, got %v", memory.Titles(got))
	}
}
