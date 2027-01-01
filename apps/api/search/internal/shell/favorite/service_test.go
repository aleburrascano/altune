package favorite_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/favorite"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"errors"
	"fmt"
	"strings"
	"testing"

	shellfavorite "altune/api/search/internal/shell/favorite"
)

func newService(t *testing.T, repo ports.FavoritesRepository) *shellfavorite.Service {
	t.Helper()
	svc, err := shellfavorite.New(repo)
	if err != nil {
		t.Fatalf("favorite.New: %v", err)
	}
	return svc
}

func TestService_AddNormalizesKey(t *testing.T) {
	repo := &memory.FakeFavoritesRepo{}

	_, err := newService(t, repo).Add(t.Context(), ids.UserId{}, favorite.Favorite{
		Kind:  core.ResultKindArtist,
		Title: "  Don  Tóliver ",
	})
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if len(repo.Added) != 1 {
		t.Fatalf("repo.Add called %d times, want 1", len(repo.Added))
	}
	if want := memory.FavoriteOf(core.ResultKindArtist, "Don Toliver", "").Key; repo.Added[0].Key != want {
		t.Errorf("key = %q, want %q", repo.Added[0].Key, want)
	}
}

func TestNew_RefusesAMissingRepository(t *testing.T) {
	svc, err := shellfavorite.New(nil)

	if svc != nil || !errors.Is(err, shellfavorite.ErrFavoritesCollaboratorRequired) {
		t.Fatalf("got (%v, %v), want a refusal wrapping favorites.ErrCollaboratorRequired", svc, err)
	}
}

func TestService_AddRejectsEmptyTitle(t *testing.T) {
	if _, err := newService(t, &memory.FakeFavoritesRepo{}).Add(t.Context(), ids.UserId{}, favorite.Favorite{Kind: core.ResultKindArtist}); err == nil {
		t.Error("expected an error for a favorite with no title")
	}
}

func assertInvalidFavorite(t *testing.T, err error) {
	t.Helper()
	var invalid *favorite.InvalidFavoriteError
	if !errors.As(err, &invalid) {
		t.Fatalf("err = %v, want a core.InvalidFavoriteError", err)
	}
}

func assertRejectedWithoutWriting(t *testing.T, fav favorite.Favorite) {
	t.Helper()
	repo := &memory.FakeFavoritesRepo{}
	_, err := newService(t, repo).Add(t.Context(), ids.UserId{}, fav)

	assertInvalidFavorite(t, err)
	if len(repo.Added) != 0 {
		t.Errorf("repo.Add called %d times for a rejected favorite", len(repo.Added))
	}
}

func TestService_AddRejectsOversizeOrUnsafeFieldsWithoutWriting(t *testing.T) {
	longText := strings.Repeat("é", favorite.MaxTextRunes+1)
	longURL := "https://img.example/" + strings.Repeat("a", favorite.MaxImageURLBytes)
	cases := map[string]favorite.Favorite{
		"title over cap":            {Kind: core.ResultKindAlbum, Title: longText, Subtitle: "Kendrick Lamar"},
		"subtitle over cap":         {Kind: core.ResultKindAlbum, Title: "DAMN.", Subtitle: longText},
		"image_url over cap":        {Kind: core.ResultKindAlbum, Title: "DAMN.", ImageURL: longURL},
		"image_url http":            {Kind: core.ResultKindAlbum, Title: "DAMN.", ImageURL: "http://img.example/a.jpg"},
		"image_url script":          {Kind: core.ResultKindAlbum, Title: "DAMN.", ImageURL: "javascript:alert(1)"},
		"image_url no host":         {Kind: core.ResultKindAlbum, Title: "DAMN.", ImageURL: "https:///a.jpg"},
		"image_url data":            {Kind: core.ResultKindAlbum, Title: "DAMN.", ImageURL: "data:image/png;base64,AAAA"},
		"image_url scheme-relative": {Kind: core.ResultKindAlbum, Title: "DAMN.", ImageURL: "//img.example/a.jpg"},
		"title with NUL":            {Kind: core.ResultKindAlbum, Title: "a\x00", Subtitle: "Kendrick Lamar"},
		"subtitle with NUL":         {Kind: core.ResultKindAlbum, Title: "DAMN.", Subtitle: "a\x00b"},
		"title invalid UTF-8":       {Kind: core.ResultKindAlbum, Title: "a\xffb"},
		"empty normalized key":      {Kind: core.ResultKindArtist, Title: "!!!"},
		"unknown provider":          {Kind: core.ResultKindAlbum, Title: "DAMN.", Provider: core.ProviderUnknown, ExternalID: "x"},
		"provider without an id":    {Kind: core.ResultKindAlbum, Title: "DAMN.", Provider: core.ProviderYouTube},
	}
	for name, fav := range cases {
		t.Run(name, func(t *testing.T) {
			assertRejectedWithoutWriting(t, fav)
		})
	}
}

func TestService_AddAcceptsFieldsAtTheirCaps(t *testing.T) {
	repo := &memory.FakeFavoritesRepo{}
	fav := favorite.Favorite{
		Kind:     core.ResultKindAlbum,
		Title:    strings.Repeat("é", favorite.MaxTextRunes),
		Subtitle: strings.Repeat("b", favorite.MaxTextRunes),
		ImageURL: "https://img.example/" + strings.Repeat("a", favorite.MaxImageURLBytes-len("https://img.example/")),
	}

	if _, err := newService(t, repo).Add(t.Context(), ids.UserId{}, fav); err != nil {
		t.Fatalf("Add at the caps: %v", err)
	}
	if len(repo.Added) != 1 {
		t.Fatalf("repo.Add called %d times, want 1", len(repo.Added))
	}
}

func TestService_AddStoresExactlyTheImageURLsSearchWouldShow(t *testing.T) {
	shown := []string{
		"https://img.example/a.jpg",
		"https://img.example/a.jpg?w=300#x",
		"HTTPS://img.example/a.jpg",
		"https://img.example:8443/a.jpg",
	}
	hidden := []string{
		"https://",
		"//img.example/a.jpg",
		"https:img.example/a.jpg",
		"ftp://img.example/a.jpg",
		"httpss://img.example/a.jpg",
		" https://img.example/a.jpg",
		"http://img.example/a.jpg",
	}
	for _, imageURL := range shown {
		t.Run(imageURL, func(t *testing.T) {
			repo := &memory.FakeFavoritesRepo{}
			fav := favorite.Favorite{Kind: core.ResultKindAlbum, Title: "DAMN.", ImageURL: imageURL}
			if _, err := newService(t, repo).Add(t.Context(), ids.UserId{}, fav); err != nil {
				t.Fatalf("Add rejected an image_url search shows: %v", err)
			}
			if len(repo.Added) != 1 {
				t.Fatalf("repo.Add called %d times, want 1", len(repo.Added))
			}
		})
	}
	for _, imageURL := range hidden {
		t.Run(imageURL, func(t *testing.T) {
			assertRejectedWithoutWriting(t, favorite.Favorite{Kind: core.ResultKindAlbum, Title: "DAMN.", ImageURL: imageURL})
		})
	}
}

func TestService_RemoveOfAnOversizeTitleStillDeletes(t *testing.T) {
	repo := &memory.FakeFavoritesRepo{}
	err := newService(t, repo).Remove(t.Context(), ids.UserId{},
		core.ResultKindAlbum, strings.Repeat("a", favorite.MaxTextRunes+1), "")
	if err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if len(repo.Removed) != 1 {
		t.Errorf("repo.Remove called %d times, want 1", len(repo.Removed))
	}
}

func TestService_AddOverThePerUserCapIsATypedConflict(t *testing.T) {
	repo := &memory.FakeFavoritesRepo{Err: fmt.Errorf("insert favorite: %w", favorite.ErrFavoritesFull)}
	_, err := newService(t, repo).Add(t.Context(), ids.UserId{},
		favorite.Favorite{Kind: core.ResultKindAlbum, Title: "DAMN.", Subtitle: "Kendrick Lamar"})

	var full *favorite.FavoritesFullError
	if !errors.As(err, &full) || full.Limit != favorite.Cap {
		t.Fatalf("err = %v, want a core.FavoritesFullError at the per-user cap", err)
	}
}

func TestService_ListAnswersTheStoredFavorites(t *testing.T) {
	stored := memory.FavoriteOf(core.ResultKindAlbum, "DAMN.", "Kendrick Lamar")
	repo := &memory.FakeFavoritesRepo{Favorites: []favorite.Favorite{stored}}

	got, err := newService(t, repo).List(t.Context(), ids.UserId{})

	if err != nil || len(got) != 1 || got[0].Key != stored.Key {
		t.Fatalf("List = %+v, %v; want the stored favourite", got, err)
	}
}
