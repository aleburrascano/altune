package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
)

var _ ports.FavoritesRepository = (*FavoritesRepo)(nil)

type FavoritesRepo struct {
	mu    sync.Mutex
	seq   int64
	byKey map[favoriteKey]storedFavorite
}

type favoriteKey struct {
	user ids.UserId
	kind core.ResultKind
	key  string
}

type storedFavorite struct {
	favorite core.Favorite
	order    int64
}

func (r *FavoritesRepo) Add(_ context.Context, userId ids.UserId, fav core.Favorite) (core.Favorite, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	k := favoriteKey{userId, fav.Kind, fav.Key}
	if _, exists := r.byKey[k]; !exists && r.countLocked(userId) >= ports.MaxFavoritesPerUser {
		return core.Favorite{}, fmt.Errorf("insert favorite: %w", core.ErrFavoritesFull)
	}
	if r.byKey == nil {
		r.byKey = map[favoriteKey]storedFavorite{}
	}
	stored, exists := r.byKey[k]
	if !exists {
		r.seq++
		stored = storedFavorite{order: r.seq, favorite: core.Favorite{Kind: fav.Kind, Key: fav.Key, CreatedAt: clock.Now()}}
	}
	stored.favorite.Title, stored.favorite.Subtitle, stored.favorite.ImageURL = fav.Title, fav.Subtitle, fav.ImageURL
	if fav.Provider != "" {
		stored.favorite.Provider, stored.favorite.ExternalID = fav.Provider, fav.ExternalID
	}
	r.byKey[k] = stored
	return stored.favorite.WithKnownSource(), nil
}

func (r *FavoritesRepo) Remove(_ context.Context, userId ids.UserId, kind core.ResultKind, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.byKey, favoriteKey{userId, kind, key})
	return nil
}

func (r *FavoritesRepo) ListForUser(_ context.Context, userId ids.UserId) ([]core.Favorite, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ordered := make([]storedFavorite, 0)
	for k, s := range r.byKey {
		if k.user == userId {
			ordered = append(ordered, s)
		}
	}
	slices.SortFunc(ordered, func(a, b storedFavorite) int { return cmp.Compare(b.order, a.order) })
	out := make([]core.Favorite, 0, len(ordered))
	for _, s := range ordered {
		out = append(out, s.favorite.WithKnownSource())
	}
	return out, nil
}

func (r *FavoritesRepo) countLocked(userId ids.UserId) int {
	n := 0
	for k := range r.byKey {
		if k.user == userId {
			n++
		}
	}
	return n
}
