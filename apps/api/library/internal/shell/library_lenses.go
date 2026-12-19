package shell

import (
	"altune/api/library/internal/core"
	"altune/api/library/internal/ports"
	"altune/api/shared/ids"
	"context"
	"fmt"
)

type LibraryViewService struct {
	lensRepo ports.LibraryViewRepository
}

func NewLibraryLensService(lensRepo ports.LibraryViewRepository) *LibraryViewService {
	return &LibraryViewService{lensRepo: lensRepo}
}

func (s *LibraryViewService) Albums(
	ctx context.Context,
	userId ids.UserId,
	query core.LibraryQuery,
) ([]core.AlbumGroup, error) {
	query, err := core.NormalizeLibraryPage(query)
	if err != nil {
		return nil, fmt.Errorf("normalize library page: %w", err)
	}
	albums, err := s.lensRepo.ListAlbumsForUser(ctx, userId, query)
	if err != nil {
		return nil, wrapRepoError(ctx, "library albums", err)
	}
	return albums, nil
}

func (s *LibraryViewService) Artists(
	ctx context.Context,
	userId ids.UserId,
	query core.LibraryQuery,
) ([]core.ArtistGroup, error) {
	if query.Sort == core.SortYear {
		return nil, core.NewValidationError("artists cannot be sorted by year")
	}
	query, err := core.NormalizeLibraryPage(query)
	if err != nil {
		return nil, fmt.Errorf("normalize library page: %w", err)
	}
	artists, err := s.lensRepo.ListArtistsForUser(ctx, userId, query)
	if err != nil {
		return nil, wrapRepoError(ctx, "library artists", err)
	}
	return artists, nil
}
