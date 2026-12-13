package memory

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"altune/api/shared/ids"
	"context"
)

type FakeFavoritesRepo struct {
	Favorites []domain.Favorite
	Err       error
	Added     []domain.Favorite
	Removed   []string
	ListCalls int
}

func (f *FakeFavoritesRepo) Add(_ context.Context, _ ids.UserId, fav domain.Favorite) (domain.Favorite, error) {
	f.Added = append(f.Added, fav)
	return fav, f.Err
}

func (f *FakeFavoritesRepo) Remove(_ context.Context, _ ids.UserId, kind domain.ResultKind, key string) error {
	f.Removed = append(f.Removed, kind.String()+"|"+key)
	return f.Err
}

func (f *FakeFavoritesRepo) ListForUser(_ context.Context, _ ids.UserId) ([]domain.Favorite, error) {
	f.ListCalls++
	return f.Favorites, f.Err
}

func Subtitles(results []domain.SearchResult) []string {
	out := make([]string, len(results))
	for i, r := range results {
		out[i] = r.Subtitle
	}
	return out
}

func FavoriteOf(kind domain.ResultKind, title, subtitle string) domain.Favorite {
	return domain.Favorite{
		Kind:     kind,
		Key:      domain.FavoriteKey(kind, title, subtitle),
		Title:    title,
		Subtitle: subtitle,
	}
}

func NewFavorites(t TB, repo ports.FavoritesRepository) *service.FavoritesService {
	t.Helper()
	svc, err := service.NewFavoritesService(repo)
	if err != nil {
		t.Fatalf("favorites.NewFavoritesService: %v", err)
	}
	return svc
}
