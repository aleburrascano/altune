package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"altune/api/shared/ids"
	"context"
)

type FakeFavoritesRepo struct {
	Favorites []core.Favorite
	Err       error
	Added     []core.Favorite
	Removed   []string
	ListCalls int
}

func (f *FakeFavoritesRepo) Add(_ context.Context, _ ids.UserId, fav core.Favorite) (core.Favorite, error) {
	f.Added = append(f.Added, fav)
	return fav, f.Err
}

func (f *FakeFavoritesRepo) Remove(_ context.Context, _ ids.UserId, kind core.ResultKind, key string) error {
	f.Removed = append(f.Removed, kind.String()+"|"+key)
	return f.Err
}

func (f *FakeFavoritesRepo) ListForUser(_ context.Context, _ ids.UserId) ([]core.Favorite, error) {
	f.ListCalls++
	return f.Favorites, f.Err
}

func Subtitles(results []core.SearchResult) []string {
	out := make([]string, len(results))
	for i, r := range results {
		out[i] = r.Subtitle
	}
	return out
}

func FavoriteOf(kind core.ResultKind, title, subtitle string) core.Favorite {
	return core.Favorite{
		Kind:     kind,
		Key:      core.FavoriteKey(kind, title, subtitle),
		Title:    title,
		Subtitle: subtitle,
	}
}

func NewFavorites(t TB, repo ports.FavoritesRepository) *shell.FavoritesService {
	t.Helper()
	svc, err := shell.NewFavoritesService(repo)
	if err != nil {
		t.Fatalf("favorites.NewFavoritesService: %v", err)
	}
	return svc
}
