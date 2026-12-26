package favorite

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"context"
)

type Service struct {
	repo ports.FavoritesRepository
}

func New(repo ports.FavoritesRepository) (*Service, error) {
	return &Service{repo: repo}, nil
}

func (s *Service) Add(_ context.Context, _ ids.UserId, fav core.Favorite) (core.Favorite, error) {
	return fav, nil
}

func (s *Service) Remove(context.Context, ids.UserId, core.ResultKind, string, string) error {
	return nil
}

func (s *Service) List(context.Context, ids.UserId) ([]core.Favorite, error) {
	return nil, nil
}
