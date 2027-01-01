package contracttest

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/favorite"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"errors"
	"slices"
	"testing"
)

type FavoritesRepoUnderTest interface {
	ports.FavoritesRepository
	NewUser(t *testing.T) ids.UserId
	SeedFavorites(t *testing.T, user ids.UserId, count int)
}

func FavoritesRepoContract(t *testing.T, newRepo func(t *testing.T) FavoritesRepoUnderTest) {
	t.Helper()
	contracts := map[string]func(*testing.T, FavoritesRepoUnderTest){
		"favorites list newest first":                             contractFavoritesListNewestFirst,
		"adding a favorite again updates it without duplicating":  contractFavoriteAddIsAnUpsert,
		"a favorite's source reads back and a plain one has none": contractFavoriteSourceReadsBack,
		"a re-add without a source keeps it, with one replaces":   contractFavoriteSourceUpsert,
		"a provider outside the known set reads as no source":     contractFavoriteRetiredProviderReadsAsNoSource,
		"removing a favorite drops only that one":                 contractFavoriteRemove,
		"one user's favorites are invisible to another":           contractFavoritesAreUserScoped,
		"a full list refuses a new favorite":                      contractFavoritesFullRefusesNew,
		"a full list still updates a favorite it holds":           contractFavoritesFullUpdatesExisting,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newRepo(t)) })
	}
}

func favoriteKeys(favorites []favorite.Favorite) []string {
	keys := make([]string, len(favorites))
	for i, f := range favorites {
		keys[i] = f.Key
	}
	return keys
}

func addFavoriteOrFail(t *testing.T, r FavoritesRepoUnderTest, user ids.UserId, fav favorite.Favorite) favorite.Favorite {
	t.Helper()
	stored, err := r.Add(t.Context(), user, fav)
	if err != nil {
		t.Fatalf("Add(%q): %v", fav.Key, err)
	}
	return stored
}

func listFavoritesOrFail(t *testing.T, r FavoritesRepoUnderTest, user ids.UserId) []favorite.Favorite {
	t.Helper()
	got, err := r.ListForUser(t.Context(), user)
	if err != nil {
		t.Fatalf("ListForUser: %v", err)
	}
	return got
}

func albumFav(key, title string) favorite.Favorite {
	return favorite.Favorite{Kind: core.ResultKindAlbum, Key: key, Title: title}
}

func contractFavoritesListNewestFirst(t *testing.T, r FavoritesRepoUnderTest) {
	user := r.NewUser(t)
	for _, key := range []string{"first", "second", "third"} {
		addFavoriteOrFail(t, r, user, albumFav(key, key))
	}

	if got, want := favoriteKeys(listFavoritesOrFail(t, r, user)), []string{"third", "second", "first"}; !slices.Equal(got, want) {
		t.Errorf("list = %v, want %v", got, want)
	}
}

func contractFavoriteAddIsAnUpsert(t *testing.T, r FavoritesRepoUnderTest) {
	user := r.NewUser(t)
	addFavoriteOrFail(t, r, user, albumFav("k", "Old"))
	addFavoriteOrFail(t, r, user, favorite.Favorite{Kind: core.ResultKindAlbum, Key: "k", Title: "New", Subtitle: "Sub", ImageURL: "http://img"})

	got := listFavoritesOrFail(t, r, user)
	if len(got) != 1 || got[0].Title != "New" || got[0].Subtitle != "Sub" || got[0].ImageURL != "http://img" {
		t.Errorf("list = %+v, want one favorite carrying the latest fields", got)
	}
}

func sourcedFav(key string, provider core.Provider, externalID core.ProviderExternalID) favorite.Favorite {
	fav := albumFav(key, key)
	fav.Provider, fav.ExternalID = provider, externalID
	return fav
}

func contractFavoriteSourceReadsBack(t *testing.T, r FavoritesRepoUnderTest) {
	user := r.NewUser(t)
	addFavoriteOrFail(t, r, user, albumFav("plain", "plain"))
	addFavoriteOrFail(t, r, user, sourcedFav("sourced", core.ProviderDeezer, "42"))

	byKey := map[string]favorite.Favorite{}
	for _, f := range listFavoritesOrFail(t, r, user) {
		byKey[f.Key] = f
	}
	if got := byKey["sourced"]; got.Provider != core.ProviderDeezer || got.ExternalID != "42" {
		t.Errorf("sourced = %+v, want deezer/42", got)
	}
	if got := byKey["plain"]; got.Provider != "" || got.ExternalID != "" {
		t.Errorf("plain = %+v, want no source", got)
	}
}

func contractFavoriteSourceUpsert(t *testing.T, r FavoritesRepoUnderTest) {
	user := r.NewUser(t)
	addFavoriteOrFail(t, r, user, sourcedFav("k", core.ProviderDeezer, "42"))
	if kept := addFavoriteOrFail(t, r, user, albumFav("k", "k")); kept.Provider != core.ProviderDeezer || kept.ExternalID != "42" {
		t.Errorf("Add without a source returned %+v, want the stored deezer/42", kept)
	}
	got := listFavoritesOrFail(t, r, user)
	if len(got) != 1 || got[0].Provider != core.ProviderDeezer || got[0].ExternalID != "42" {
		t.Fatalf("after a re-add without a source: %+v, want deezer/42 kept", got)
	}

	addFavoriteOrFail(t, r, user, sourcedFav("k", core.ProviderITunes, "99"))
	got = listFavoritesOrFail(t, r, user)
	if len(got) != 1 || got[0].Provider != core.ProviderITunes || got[0].ExternalID != "99" {
		t.Errorf("after a re-add with a source: %+v, want itunes/99", got)
	}
}

func contractFavoriteRetiredProviderReadsAsNoSource(t *testing.T, r FavoritesRepoUnderTest) {
	user := r.NewUser(t)

	added := addFavoriteOrFail(t, r, user, sourcedFav("k", core.Provider("retired"), "7"))

	got := listFavoritesOrFail(t, r, user)
	if len(got) != 1 || got[0].Provider != "" || got[0].ExternalID != "" {
		t.Errorf("list = %+v, want one favorite with no source", got)
	}
	if added.Provider != "" || added.ExternalID != "" {
		t.Errorf("Add returned %+v, want no source", added)
	}
}

func contractFavoriteRemove(t *testing.T, r FavoritesRepoUnderTest) {
	user := r.NewUser(t)
	addFavoriteOrFail(t, r, user, albumFav("keep", "Keep"))
	addFavoriteOrFail(t, r, user, albumFav("drop", "Drop"))

	if err := r.Remove(t.Context(), user, core.ResultKindAlbum, "drop"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if err := r.Remove(t.Context(), user, core.ResultKindAlbum, "never-added"); err != nil {
		t.Errorf("Remove of an absent favorite: %v, want nil", err)
	}

	if got, want := favoriteKeys(listFavoritesOrFail(t, r, user)), []string{"keep"}; !slices.Equal(got, want) {
		t.Errorf("list = %v, want %v", got, want)
	}
}

func contractFavoritesAreUserScoped(t *testing.T, r FavoritesRepoUnderTest) {
	alice, bob := r.NewUser(t), r.NewUser(t)
	addFavoriteOrFail(t, r, alice, albumFav("k", "Alice's"))

	if got := listFavoritesOrFail(t, r, bob); len(got) != 0 {
		t.Errorf("bob sees %+v, want nothing", got)
	}
	if err := r.Remove(t.Context(), bob, core.ResultKindAlbum, "k"); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if got := listFavoritesOrFail(t, r, alice); len(got) != 1 {
		t.Errorf("alice has %d favorites after bob's remove, want 1", len(got))
	}
}

func contractFavoritesFullRefusesNew(t *testing.T, r FavoritesRepoUnderTest) {
	user := r.NewUser(t)
	r.SeedFavorites(t, user, ports.MaxFavoritesPerUser)

	_, err := r.Add(t.Context(), user, albumFav("one-too-many", "x"))

	if !errors.Is(err, favorite.ErrFavoritesFull) {
		t.Errorf("Add past the cap = %v, want ErrFavoritesFull", err)
	}
}

func contractFavoritesFullUpdatesExisting(t *testing.T, r FavoritesRepoUnderTest) {
	user := r.NewUser(t)
	addFavoriteOrFail(t, r, user, albumFav("held", "Old"))
	r.SeedFavorites(t, user, ports.MaxFavoritesPerUser-1)

	if _, err := r.Add(t.Context(), user, albumFav("held", "New")); err != nil {
		t.Errorf("Add of a held favorite at the cap = %v, want nil", err)
	}
}
