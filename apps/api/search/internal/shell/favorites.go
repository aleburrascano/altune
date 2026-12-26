package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"log/slog"
	"slices"
	"sort"
)

const favoriteLiftWindow = 40

type favoriteSet struct {
	byKind  map[string]bool
	artists map[string]bool
}

func newFavoriteSet(favorites []core.Favorite) favoriteSet {
	set := favoriteSet{byKind: map[string]bool{}, artists: map[string]bool{}}
	for _, f := range favorites {
		set.byKind[f.Kind.String()+"|"+f.Key] = true
		if f.Kind == core.ResultKindArtist {
			set.artists[f.Key] = true
		}
	}
	return set
}

func (f favoriteSet) covers(r core.SearchResult) bool {
	if f.artists[core.ArtistKeyOf(r)] {
		return true
	}
	return f.byKind[r.Kind.String()+"|"+core.FavoriteKeyOf(r)]
}

type FavoritesLifter struct {
	repo ports.FavoritesRepository
}

func NewFavoritesLifter(repo ports.FavoritesRepository) (*FavoritesLifter, error) {
	if repo == nil {
		return nil, core.ErrFavoritesCollaboratorRequired
	}
	return &FavoritesLifter{repo: repo}, nil
}

func (s *FavoritesLifter) Lift(
	ctx context.Context,
	userId ids.UserId,
	ranked []core.SearchResult,
) []core.SearchResult {
	if len(ranked) < 2 {
		return ranked
	}
	if err := ids.GuardNotSystem(userId); err != nil {
		return ranked
	}
	favorites, err := s.repo.ListForUser(ctx, userId)
	if err != nil {
		slog.WarnContext(ctx, "search.v2.favorites_load_failed", logging.KeyError, err)
		return ranked
	}
	if len(favorites) == 0 {
		return ranked
	}

	return liftCovered(ranked, newFavoriteSet(favorites))
}

func liftCovered(ranked []core.SearchResult, set favoriteSet) []core.SearchResult {
	window := min(favoriteLiftWindow, len(ranked))
	out := slices.Clone(ranked)
	head := out[:window]
	sort.SliceStable(head, func(i, j int) bool {
		return set.covers(head[i]) && !set.covers(head[j])
	})
	return out
}
