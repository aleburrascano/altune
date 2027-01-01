package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/favorite"
	"altune/api/shared/ids"
	"context"
)

type FakeFavoritesRepo struct {
	Favorites []favorite.Favorite
	Err       error
	Added     []favorite.Favorite
	Removed   []string
	ListCalls int
}

func (f *FakeFavoritesRepo) Add(_ context.Context, _ ids.UserId, fav favorite.Favorite) (favorite.Favorite, error) {
	f.Added = append(f.Added, fav)
	return fav, f.Err
}

func (f *FakeFavoritesRepo) Remove(_ context.Context, _ ids.UserId, kind core.ResultKind, key string) error {
	f.Removed = append(f.Removed, kind.String()+"|"+key)
	return f.Err
}

func (f *FakeFavoritesRepo) ListForUser(_ context.Context, _ ids.UserId) ([]favorite.Favorite, error) {
	f.ListCalls++
	return f.Favorites, f.Err
}

func FavoriteOf(kind core.ResultKind, title, subtitle string) favorite.Favorite {
	return favorite.Favorite{
		Kind:     kind,
		Key:      favorite.FavoriteKey(kind, title, subtitle),
		Title:    title,
		Subtitle: subtitle,
	}
}
