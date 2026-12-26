package favorite

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/favorite"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
)

type Service struct {
	repo ports.FavoritesRepository
}

func New(repo ports.FavoritesRepository) (*Service, error) {
	if repo == nil {
		return nil, core.ErrFavoritesCollaboratorRequired
	}
	return &Service{repo: repo}, nil
}

func (s *Service) Add(ctx context.Context, userId ids.UserId, fav core.Favorite) (core.Favorite, error) {
	checked, err := favorite.Check(fav)
	if err != nil {
		return core.Favorite{}, fmt.Errorf("%w", err)
	}
	stored, err := s.repo.Add(ctx, userId, checked)
	if errors.Is(err, core.ErrFavoritesFull) {
		return core.Favorite{}, core.NewFavoritesFullError(favorite.Cap)
	}
	if err != nil {
		return core.Favorite{}, fmt.Errorf("add favorite: %w", err)
	}
	return stored, nil
}

func (s *Service) Remove(ctx context.Context, userId ids.UserId, kind core.ResultKind, title, subtitle string) error {
	if err := s.repo.Remove(ctx, userId, kind, core.FavoriteKey(kind, title, subtitle)); err != nil {
		return fmt.Errorf("remove favorite: %w", err)
	}
	return nil
}

func (s *Service) List(ctx context.Context, userId ids.UserId) ([]core.Favorite, error) {
	favorites, err := s.repo.ListForUser(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("list favorites: %w", err)
	}
	return favorites, nil
}
