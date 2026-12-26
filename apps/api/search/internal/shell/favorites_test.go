package shell_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/search/searchtest"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"errors"
	"fmt"
	"slices"
	"testing"
)

const (
	favoriteLiftWindow            = 40
	favoritesEveryResultOnOnePage = 50
	liftQuery                     = "no idea"
)

func noIdeaBy(artist string, popularity float64) core.SearchResult {
	return memory.DeezerTrack("No Idea", artist, popularity)
}

func threeNoIdeaTracks() []core.SearchResult {
	return []core.SearchResult{
		noIdeaBy("Cover Band", 90),
		noIdeaBy("Some DJ", 50),
		noIdeaBy("Don Toliver", 10),
	}
}

func searchFor(t *testing.T, svc *shell.SearchService, user ids.UserId) []string {
	t.Helper()
	q, err := core.NewSearchQuery(liftQuery, map[core.ResultKind]bool{core.ResultKindTrack: true}, favoritesEveryResultOnOnePage)
	if err != nil {
		t.Fatalf("NewSearchQuery: %v", err)
	}
	out, err := svc.Execute(t.Context(), user, q)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	return memory.Subtitles(out.Results)
}

func rankedWithFavorites(t *testing.T, repo *memory.FakeFavoritesRepo, results []core.SearchResult) []string {
	t.Helper()
	bg := memory.NewTracker(t)
	p := &memory.FakeProvider{Provider: core.ProviderDeezer, Results: results}
	svc := searchtest.NewSearchServiceWith(t, bg, []ports.SearchProvider{p}, shell.NewCircuitBreaker(clock.Now), func(c *shell.Collaborators) { c.Favorites = repo })
	return searchFor(t, svc, memory.NewUser())
}

func favoritesRepoOf(favorites ...core.Favorite) *memory.FakeFavoritesRepo {
	return &memory.FakeFavoritesRepo{Favorites: favorites}
}

func assertOrder(t *testing.T, got, want []string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestSearchLift_WithoutFavoritesTheRankingStands(t *testing.T) {
	got := rankedWithFavorites(t, favoritesRepoOf(), threeNoIdeaTracks())

	assertOrder(t, got, []string{"Cover Band", "Some DJ", "Don Toliver"})
}

func TestSearchLift_FavoritedArtistLiftsTheirTracks(t *testing.T) {
	repo := favoritesRepoOf(memory.FavoriteOf(core.ResultKindArtist, "Don Toliver", ""))

	got := rankedWithFavorites(t, repo, threeNoIdeaTracks())

	assertOrder(t, got, []string{"Don Toliver", "Cover Band", "Some DJ"})
}

func TestSearchLift_FavoritedTrackLiftsItself(t *testing.T) {
	repo := favoritesRepoOf(memory.FavoriteOf(core.ResultKindTrack, "No Idea", "Don Toliver"))

	got := rankedWithFavorites(t, repo, threeNoIdeaTracks())

	assertOrder(t, got, []string{"Don Toliver", "Cover Band", "Some DJ"})
}

func TestSearchLift_LeavesOrderAloneWhenFavoritesFailToLoad(t *testing.T) {
	repo := &memory.FakeFavoritesRepo{
		Favorites: []core.Favorite{memory.FavoriteOf(core.ResultKindArtist, "Don Toliver", "")},
		Err:       errors.New("boom"),
	}

	got := rankedWithFavorites(t, repo, threeNoIdeaTracks())

	assertOrder(t, got, []string{"Cover Band", "Some DJ", "Don Toliver"})
}

func tracksEndingWithDistant(count int) []core.SearchResult {
	results := make([]core.SearchResult, count)
	for i := range count - 1 {
		results[i] = noIdeaBy(fmt.Sprintf("Artist %02d", i), float64(95-i))
	}
	results[count-1] = noIdeaBy("Distant", 1)
	return results
}

func TestSearchLift_LiftsAFavoriteOnTheLastPlaceInsideTheWindow(t *testing.T) {
	repo := favoritesRepoOf(memory.FavoriteOf(core.ResultKindArtist, "Distant", ""))
	results := tracksEndingWithDistant(favoriteLiftWindow)

	unlifted := rankedWithFavorites(t, favoritesRepoOf(), results)
	if unlifted[favoriteLiftWindow-1] != "Distant" {
		t.Fatalf("without favorites Distant ranks at %d, want the window's last place %d", slices.Index(unlifted, "Distant"), favoriteLiftWindow-1)
	}

	if got := rankedWithFavorites(t, repo, results); got[0] != "Distant" {
		t.Errorf("a favorite inside the lift window stayed at %d, want 0", slices.Index(got, "Distant"))
	}
}

func TestSearchLift_DoesNotLiftAFavoriteJustOutsideTheWindow(t *testing.T) {
	repo := favoritesRepoOf(memory.FavoriteOf(core.ResultKindArtist, "Distant", ""))
	results := tracksEndingWithDistant(favoriteLiftWindow + 1)

	unlifted := rankedWithFavorites(t, favoritesRepoOf(), results)
	if unlifted[favoriteLiftWindow] != "Distant" {
		t.Fatalf("without favorites Distant ranks at %d, want just past the window at %d", slices.Index(unlifted, "Distant"), favoriteLiftWindow)
	}

	assertOrder(t, rankedWithFavorites(t, repo, results), unlifted)
}

func TestSearchLift_OneUsersFavoritesDoNotReorderTheCachedRankingOthersSee(t *testing.T) {
	bg := memory.NewTracker(t)
	repo := favoritesRepoOf(memory.FavoriteOf(core.ResultKindArtist, "Don Toliver", ""))
	p := &memory.FakeProvider{Provider: core.ProviderDeezer, Results: threeNoIdeaTracks()}
	svc := searchtest.NewSearchServiceWith(t, bg, []ports.SearchProvider{p}, shell.NewCircuitBreaker(clock.Now), func(c *shell.Collaborators) { c.Favorites = repo; c.ResultCache = memory.NewFakeResultCache() })

	unlifted := []string{"Cover Band", "Some DJ", "Don Toliver"}
	assertOrder(t, searchFor(t, svc, ids.SystemUserId()), unlifted)
	assertOrder(t, searchFor(t, svc, memory.NewUser()), []string{"Don Toliver", "Cover Band", "Some DJ"})
	assertOrder(t, searchFor(t, svc, ids.SystemUserId()), unlifted)
}

func TestFavoritesLifter_RefusesAMissingRepository(t *testing.T) {
	if _, err := shell.NewFavoritesLifter(nil); !errors.Is(err, core.ErrFavoritesCollaboratorRequired) {
		t.Fatalf("err = %v, want favorites.ErrCollaboratorRequired", err)
	}
}
