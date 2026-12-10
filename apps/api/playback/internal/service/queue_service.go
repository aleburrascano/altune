package service

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

type QueueService struct {
	repo       ports.QueueStateRepository
	nowPlaying ports.NowPlayingReader
	now        clock.Func
}

var ErrQueueClockRequired = errors.New("queue: the queue service requires a clock")

func NewQueueService(repo ports.QueueStateRepository, nowPlaying ports.NowPlayingReader, now clock.Func) (*QueueService, error) {
	if now == nil {
		return nil, fmt.Errorf("NewQueueService: %w", ErrQueueClockRequired)
	}
	return &QueueService{repo: repo, nowPlaying: nowPlaying, now: now}, nil
}

func MustNewQueueService(repo ports.QueueStateRepository, nowPlaying ports.NowPlayingReader, now clock.Func) *QueueService {
	s, err := NewQueueService(repo, nowPlaying, now)
	if err != nil {
		panic(err)
	}
	return s
}

func (s *QueueService) Forget(ctx context.Context, userId ids.UserId) error {
	return s.forget(ctx, userId, forgetTriggerSelf)
}

func (s *QueueService) ForgetDeletedAccount(ctx context.Context, userId ids.UserId) error {
	return s.forget(ctx, userId, forgetTriggerSweep)
}

func (s *QueueService) forget(ctx context.Context, userId ids.UserId, trigger string) error {
	if err := s.repo.DeleteForUser(ctx, userId); err != nil {
		return err
	}
	auditQueueStateForgotten(ctx, userId, trigger)
	return nil
}

func (s *QueueService) Resume(ctx context.Context, userId ids.UserId) (*domain.QueueState, error) {
	state, err := s.repo.GetForUser(ctx, userId)
	if errors.Is(err, domain.ErrCorruptStoredState) {
		slog.ErrorContext(ctx, "resume.corrupt_stored_queue_state",
			logging.KeyError, err)
		return domain.EmptyQueueState(userId, s.now()), nil
	}
	if errors.Is(err, domain.ErrQueueStateNotFound) {
		return domain.EmptyQueueState(userId, s.now()), nil
	}
	if err != nil {
		return nil, err
	}
	return state, nil
}

func (s *QueueService) ResumeView(ctx context.Context, userId ids.UserId) (*ResumeView, error) {
	state, err := s.Resume(ctx, userId)
	if err != nil {
		return nil, err
	}

	view := &ResumeView{State: state}
	trackId, isPlaying := state.CurrentTrackId()
	if !isPlaying {
		return view, nil
	}

	current, err := s.nowPlaying.Lookup(ctx, userId, string(trackId))
	if errors.Is(err, domain.ErrNowPlayingTrackNotFound) {
		return view, nil
	}
	if err != nil {
		slog.WarnContext(ctx, "resume.current_track_enrichment_failed",
			logging.KeyError, err)
		view.CurrentTrackUnavailable = true
		return view, nil
	}
	view.CurrentTrack = current
	return view, nil
}

func (s *QueueService) SavePosition(ctx context.Context, userId ids.UserId, input SaveQueuePositionInput) error {
	position, err := domain.NewQueuePosition(domain.QueuePositionInput{
		UserId:         userId,
		CurrentIdx:     input.CurrentIdx,
		CurrentTrackId: input.CurrentTrackId,
		PositionMs:     input.PositionMs,
	}, s.now())
	if err != nil {
		return fmt.Errorf("invalid queue position: %w", err)
	}
	return s.repo.UpdatePosition(ctx, position)
}

func (s *QueueService) Save(ctx context.Context, userId ids.UserId, input SaveQueueStateInput) error {
	state, err := newQueueState(userId, input, s.now())
	if err != nil {
		return err
	}
	return s.repo.Upsert(ctx, state)
}
