package service

import (
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/internal/ports"
	"altune/go-api/internal/shared/ids"
	"context"
	"errors"
	"fmt"
)

const setTrackNumberAttempts = 3

type SetTrackNumberService struct {
	trackRepo ports.TrackReadWriter
}

func NewSetTrackNumberService(trackRepo ports.TrackReadWriter) *SetTrackNumberService {
	return &SetTrackNumberService{trackRepo: trackRepo}
}

func (s *SetTrackNumberService) Execute(
	ctx context.Context,
	userId ids.UserId,
	trackId domain.TrackId,
	trackNumber int,
) (updated bool, err error) {
	number, err := domain.NewTrackNumber(trackNumber)
	if err != nil {
		return false, fmt.Errorf("validate track number: %w", err)
	}
	for range setTrackNumberAttempts {
		updated, err = s.fill(ctx, userId, trackId, number)
		if !errors.Is(err, domain.ErrTrackVersionConflict) {
			return updated, err
		}
	}
	return false, fmt.Errorf("set track number: exhausted %d attempts: %w", setTrackNumberAttempts,
		errors.Join(domain.ErrCatalogTemporarilyUnavailable, err))
}

func (s *SetTrackNumberService) fill(ctx context.Context, userId ids.UserId, trackId domain.TrackId, number domain.TrackNumber) (bool, error) {
	track, err := s.trackRepo.GetByID(ctx, trackId, userId)
	if err != nil {
		return false, wrapRepoError(ctx, "set track number", err)
	}
	expectedVersion := track.Version()
	if !track.FillTrackNumber(number) {
		return false, nil
	}
	if err := s.trackRepo.Update(ctx, track, expectedVersion); err != nil {
		return false, wrapRepoError(ctx, "set track number", err)
	}
	return true, nil
}
