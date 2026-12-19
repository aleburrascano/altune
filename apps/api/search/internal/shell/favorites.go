package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"unicode/utf8"
)

const (
	favoriteLiftWindow       = 40
	maxFavoriteTextRunes     = 200
	maxFavoriteImageURLBytes = 2048
	maxFavoriteExternalIDLen = 256
)

func validateFavoriteText(title, subtitle string) error {
	if !core.IsStorableText(title) || !core.IsStorableText(subtitle) {
		return core.NewInvalidFavoriteError("title and subtitle must be valid UTF-8 without NUL")
	}
	if utf8.RuneCountInString(title) > maxFavoriteTextRunes {
		return core.NewInvalidFavoriteError(fmt.Sprintf("title must be at most %d characters", maxFavoriteTextRunes))
	}
	if utf8.RuneCountInString(subtitle) > maxFavoriteTextRunes {
		return core.NewInvalidFavoriteError(fmt.Sprintf("subtitle must be at most %d characters", maxFavoriteTextRunes))
	}
	return nil
}

func validateFavoriteImageURL(imageURL string) error {
	if imageURL == "" {
		return nil
	}
	if len(imageURL) > maxFavoriteImageURLBytes {
		return core.NewInvalidFavoriteError(fmt.Sprintf("image_url must be at most %d bytes", maxFavoriteImageURLBytes))
	}
	if core.SafeImageURL(imageURL) == "" {
		return core.NewInvalidFavoriteError("image_url must be an https URL")
	}
	return nil
}

func validateFavoriteSource(provider core.Provider, externalID core.ProviderExternalID) error {
	if provider == "" && externalID == "" {
		return nil
	}
	if provider == core.ProviderUnknown {
		return core.NewInvalidFavoriteError("provider is not a known provider")
	}
	if provider == "" || externalID == "" {
		return core.NewInvalidFavoriteError("provider and external_id must be sent together")
	}
	if len(externalID) > maxFavoriteExternalIDLen || !core.IsStorableText(string(externalID)) {
		return core.NewInvalidFavoriteError(fmt.Sprintf("external_id must be valid text of at most %d bytes", maxFavoriteExternalIDLen))
	}
	return nil
}

func hasTitleKey(kind core.ResultKind, key string) bool {
	return key != "" && key != core.FavoriteKey(kind, "", "")
}

type FavoritesService struct {
	repo ports.FavoritesRepository
}

func NewFavoritesService(repo ports.FavoritesRepository) (*FavoritesService, error) {
	if repo == nil {
		return nil, core.ErrFavoritesCollaboratorRequired
	}
	return &FavoritesService{repo: repo}, nil
}

func (s *FavoritesService) Add(ctx context.Context, userId ids.UserId, fav core.Favorite) (core.Favorite, error) {
	if err := validateFavoriteText(fav.Title, fav.Subtitle); err != nil {
		return core.Favorite{}, err
	}
	if err := validateFavoriteImageURL(fav.ImageURL); err != nil {
		return core.Favorite{}, err
	}
	if err := validateFavoriteSource(fav.Provider, fav.ExternalID); err != nil {
		return core.Favorite{}, err
	}
	fav.Key = core.FavoriteKey(fav.Kind, fav.Title, fav.Subtitle)
	if !hasTitleKey(fav.Kind, fav.Key) {
		return core.Favorite{}, core.NewInvalidFavoriteError("favorite needs a title")
	}
	stored, err := s.repo.Add(ctx, userId, fav)
	if errors.Is(err, core.ErrFavoritesFull) {
		return core.Favorite{}, core.NewFavoritesFullError(ports.MaxFavoritesPerUser)
	}
	if err != nil {
		return core.Favorite{}, fmt.Errorf("add favorite: %w", err)
	}
	return stored, nil
}

func (s *FavoritesService) Remove(ctx context.Context, userId ids.UserId, kind core.ResultKind, title, subtitle string) error {
	if err := s.repo.Remove(ctx, userId, kind, core.FavoriteKey(kind, title, subtitle)); err != nil {
		return fmt.Errorf("remove favorite: %w", err)
	}
	return nil
}

func (s *FavoritesService) List(ctx context.Context, userId ids.UserId) ([]core.Favorite, error) {
	favorites, err := s.repo.ListForUser(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("list favorites: %w", err)
	}
	return favorites, nil
}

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
