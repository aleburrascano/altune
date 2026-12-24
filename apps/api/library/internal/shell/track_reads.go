package shell

import (
	"altune/api/library/internal/core"
	"altune/api/library/internal/ports"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
)

type GetTrackStatusService struct {
	trackRepo ports.TrackGetter
	facts     ports.TrackFactsReader
	attempts  ports.DownloadAttemptReader
}

func NewGetTrackStatusService(trackRepo ports.TrackGetter, facts ports.TrackFactsReader, attempts ports.DownloadAttemptReader) *GetTrackStatusService {
	if facts == nil {
		panic("shell.NewGetTrackStatusService: a facts reader is required")
	}
	if attempts == nil {
		panic("shell.NewGetTrackStatusService: a download attempt reader is required")
	}
	return &GetTrackStatusService{trackRepo: trackRepo, facts: facts, attempts: attempts}
}

func (s *GetTrackStatusService) Attempt(ctx context.Context, trackId core.TrackId) (core.DownloadAttempt, error) {
	attempt, err := s.attempts.AttemptOf(ctx, trackId)
	if err != nil {
		return core.DownloadAttempt{}, wrapRepoError(ctx, "get download attempt", err)
	}
	return attempt, nil
}

func (s *GetTrackStatusService) Facts(ctx context.Context, trackId core.TrackId) (core.AcquisitionFacts, bool, error) {
	facts, found, err := s.facts.LatestAcquisitionFacts(ctx, trackId)
	if err != nil {
		return core.AcquisitionFacts{}, false, wrapRepoError(ctx, "get acquisition facts", err)
	}
	return facts, found, nil
}

func (s *GetTrackStatusService) Execute(ctx context.Context, userId ids.UserId, trackId core.TrackId) (*core.Track, error) {
	track, err := s.trackRepo.GetByID(ctx, trackId, userId)
	if errors.Is(err, core.ErrTrackNotFound) {
		return nil, core.ErrTrackNotFound
	}
	if err != nil {
		return nil, wrapRepoError(ctx, "get track status", err)
	}
	return track, nil
}

type ListTracksOutput struct {
	Tracks  []*core.Track
	Total   int
	Limit   int
	HasMore bool
}

type ListTracksService struct {
	lensRepo ports.LibraryViewRepository
}

func NewListTracksService(lensRepo ports.LibraryViewRepository) *ListTracksService {
	return &ListTracksService{lensRepo: lensRepo}
}

func (s *ListTracksService) Execute(ctx context.Context, userId ids.UserId, query core.LibraryQuery) (*ListTracksOutput, error) {
	query, err := core.NormalizeLibraryPage(query)
	if err != nil {
		return nil, fmt.Errorf("normalize library page: %w", err)
	}

	tracks, total, err := s.lensRepo.ListFilteredForUser(ctx, userId, query)
	if err != nil {
		return nil, wrapRepoError(ctx, "list tracks", err)
	}

	return &ListTracksOutput{
		Tracks:  tracks,
		Total:   total,
		Limit:   query.Limit,
		HasMore: query.Offset+len(tracks) < total,
	}, nil
}
