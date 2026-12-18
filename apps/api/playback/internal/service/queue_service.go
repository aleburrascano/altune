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
	"time"
)

type QueueService struct {
	repo       ports.QueueStateRepository
	nowPlaying ports.NowPlayingReader
	now        clock.Func
}

func NewQueueService(repo ports.QueueStateRepository, nowPlaying ports.NowPlayingReader, now clock.Func) (*QueueService, error) {
	switch {
	case repo == nil:
		return nil, fmt.Errorf("NewQueueService: the queue state repository: %w", domain.ErrCollaboratorRequired)
	case nowPlaying == nil:
		return nil, fmt.Errorf("NewQueueService: the now-playing reader: %w", domain.ErrCollaboratorRequired)
	case now == nil:
		return nil, fmt.Errorf("NewQueueService: the clock: %w", domain.ErrCollaboratorRequired)
	}
	return &QueueService{repo: repo, nowPlaying: nowPlaying, now: now}, nil
}

func (s *QueueService) Forget(ctx context.Context, userId ids.UserId) error {
	if err := s.repo.EraseForUser(ctx, userId); err != nil {
		return err
	}
	auditQueueStateForgotten(ctx, userId, forgetTriggerSelf)
	return nil
}

func (s *QueueService) ForgetDeletedAccounts(ctx context.Context, userIds []ids.UserId) error {
	if err := s.repo.EraseForUsers(ctx, userIds); err != nil {
		return err
	}
	for _, userId := range userIds {
		auditQueueStateForgotten(ctx, userId, forgetTriggerSweep)
	}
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

	current, err := s.nowPlaying.Lookup(ctx, userId, trackId)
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

type ResumeView struct {
	State                   *domain.QueueState
	CurrentTrack            *ports.NowPlayingTrack
	CurrentTrackUnavailable bool
}

type SaveQueuePositionInput struct {
	CurrentIdx     int
	CurrentTrackId domain.TrackID
	PositionMs     int64
}

type SaveQueueStateInput struct {
	TrackIds       []domain.TrackID
	CurrentIdx     int
	PositionMs     int64
	Shuffled       bool
	RepeatMode     string
	Source         domain.QueueSource
	LegacySourceId domain.SourceID
	NaturalOrder   []domain.TrackID
}

func parseSourceAndRepeat(input SaveQueueStateInput) (domain.SourceID, domain.RepeatMode, error) {
	sourceId, err := domain.FormatQueueSource(input.Source, input.LegacySourceId)
	if err != nil {
		return "", 0, fmt.Errorf("invalid queue source: %w", err)
	}
	rm, err := domain.ParseRepeatMode(input.RepeatMode)
	if err != nil {
		return "", 0, fmt.Errorf("invalid repeat mode: %w", err)
	}
	return sourceId, rm, nil
}

func newQueueState(userId ids.UserId, input SaveQueueStateInput, now time.Time) (*domain.QueueState, error) {
	sourceId, rm, err := parseSourceAndRepeat(input)
	if err != nil {
		return nil, err
	}
	state, err := domain.NewQueueState(domain.QueueStateInput{
		UserId:       userId,
		TrackIds:     input.TrackIds,
		CurrentIdx:   input.CurrentIdx,
		PositionMs:   input.PositionMs,
		Shuffled:     input.Shuffled,
		RepeatMode:   rm,
		SourceId:     sourceId,
		NaturalOrder: input.NaturalOrder,
	}, now)
	if err != nil {
		return nil, fmt.Errorf("invalid queue state: %w", err)
	}
	return state, nil
}

const forgetQueueStateAction = "queue_state.forget"

const (
	forgetTriggerSelf  = "self"
	forgetTriggerSweep = "sweep"
)

func auditQueueStateForgotten(ctx context.Context, userId ids.UserId, trigger string) {
	ctx = logging.ContextWithSubjectUser(ctx, userId.String())
	slog.InfoContext(ctx, "playback.queue_state_forgotten",
		"action", forgetQueueStateAction,
		"object", "playback_queue_state",
		"trigger", trigger)
}
