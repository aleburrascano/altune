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
		return nil, ErrFavoritesCollaboratorRequired
	}
	return &Service{repo: repo}, nil
}

func (s *Service) Add(ctx context.Context, userId ids.UserId, fav favorite.Favorite) (favorite.Favorite, error) {
	checked, err := favorite.Check(fav)
	if err != nil {
		return favorite.Favorite{}, fmt.Errorf("%w", err)
	}
	stored, err := s.repo.Add(ctx, userId, checked)
	if errors.Is(err, favorite.ErrFavoritesFull) {
		return favorite.Favorite{}, favorite.NewFavoritesFullError(favorite.Cap)
	}
	if err != nil {
		return favorite.Favorite{}, fmt.Errorf("add favorite: %w", err)
	}
	return stored, nil
}

func (s *Service) Remove(ctx context.Context, userId ids.UserId, kind core.ResultKind, title, subtitle string) error {
	if err := s.repo.Remove(ctx, userId, kind, favorite.FavoriteKey(kind, title, subtitle)); err != nil {
		return fmt.Errorf("remove favorite: %w", err)
	}
	return nil
}

func (s *Service) List(ctx context.Context, userId ids.UserId) ([]favorite.Favorite, error) {
	favorites, err := s.repo.ListForUser(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("list favorites: %w", err)
	}
	return favorites, nil
}

var ErrFavoritesCollaboratorRequired = errors.New("favorites services need their repository, pass the absent adapter to switch it off")
