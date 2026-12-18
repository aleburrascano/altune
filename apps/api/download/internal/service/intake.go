package service

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
)

type intakeDeps struct {
	Queue   ports.DownloadQueue
	Gate    *admission
	Pending *pendingTracker
}

type intake struct {
	queue    ports.DownloadQueue
	gate     *admission
	pending  *pendingTracker
	rejected atomic.Uint64
}

func newIntake(deps intakeDeps) *intake {
	return &intake{queue: deps.Queue, gate: deps.Gate, pending: deps.Pending}
}

func (s *intake) rejections() uint64 { return s.rejected.Load() }

func (s *intake) ScheduleReplace(ctx context.Context, userId ids.UserId, trackId ids.TrackId) error {
	return s.enqueue(ctx, userId, trackId, domain.JobKindReplace)
}

func (s *intake) ScheduleUpgrade(ctx context.Context, userId ids.UserId, trackId ids.TrackId) error {
	return s.enqueue(ctx, userId, trackId, domain.JobKindUpgrade)
}

func (s *intake) Schedule(ctx context.Context, userId ids.UserId, trackId ids.TrackId) error {
	return s.enqueue(ctx, userId, trackId, domain.JobKindAcquire)
}

func (s *intake) ScheduleAll(ctx context.Context, tracks []domain.UnqueuedTrack) (map[ids.TrackId]error, error) {
	if err := s.admit(ctx); err != nil {
		return nil, err
	}
	fresh := make([]ids.TrackId, 0, len(tracks))
	trackIDs := make([]ids.TrackId, len(tracks))
	for i, track := range tracks {
		trackIDs[i] = track.TrackID
		if !s.pending.track(track.TrackID.String()) {
			fresh = append(fresh, track.TrackID)
		}
		s.primeEnqueue(track.TrackID, track.UserID)
	}
	refused, err := s.queue.EnqueueAll(ctx, trackIDs, domain.JobKindAcquire)
	s.untrackUnqueued(fresh, refused, err)
	if err != nil {
		return nil, fmt.Errorf("enqueue %d tracks: %w", len(tracks), err)
	}
	outcomes := make(map[ids.TrackId]error, len(refused))
	for _, track := range tracks {
		trackCtx := logging.ContextWithSubjectUser(ctx, track.UserID.String())
		if refusal := refused[track.TrackID]; refusal != nil {
			outcomes[track.TrackID] = s.refuseEnqueue(trackCtx, track.TrackID, domain.JobKindAcquire, refusal)
			continue
		}
		s.finishEnqueue(trackCtx, track.TrackID, domain.JobKindAcquire)
	}
	return outcomes, nil
}

func (s *intake) untrackUnqueued(fresh []ids.TrackId, refused map[ids.TrackId]error, err error) {
	for _, id := range fresh {
		if err != nil || refused[id] != nil {
			s.pending.untrack(id.String())
		}
	}
}

func (s *intake) admit(ctx context.Context, attrs ...any) error {
	if s.gate.closed.Load() {
		s.rejected.Add(1)
		slog.WarnContext(ctx, "schedule_after_shutdown", attrs...)
		return domain.ErrSchedulerShutdown
	}
	if s.gate.paused.Load() {
		s.rejected.Add(1)
		slog.WarnContext(ctx, "acquisition.schedule_while_paused", attrs...)
		return domain.ErrAcquisitionPaused
	}
	return nil
}

func (s *intake) enqueue(ctx context.Context, userId ids.UserId, trackId ids.TrackId, kind domain.JobKind) error {
	ctx = logging.ContextWithSubjectUser(ctx, userId.String())
	if err := s.admit(ctx, logging.KeyTrackID, trackId.String()); err != nil {
		return err
	}

	key := trackId.String()
	alreadyTracked := s.pending.track(key)
	s.primeEnqueue(trackId, userId)

	err := s.queue.Enqueue(ctx, trackId, kind, 0)
	if err != nil && !alreadyTracked {
		s.pending.untrack(key)
	}
	if err != nil {
		return s.refuseEnqueue(ctx, trackId, kind, err)
	}
	s.finishEnqueue(ctx, trackId, kind)
	return nil
}

type userRememberer interface {
	RememberUser(trackId ids.TrackId, userId ids.UserId)
}

func (s *intake) primeEnqueue(trackId ids.TrackId, userId ids.UserId) {
	if r, ok := s.queue.(userRememberer); ok {
		r.RememberUser(trackId, userId)
	}
}

func (s *intake) finishEnqueue(ctx context.Context, trackId ids.TrackId, kind domain.JobKind) {
	if s.gate.closed.Load() {
		s.pending.untrack(trackId.String())
	}
	slog.InfoContext(ctx, "acquisition.scheduling", logging.KeyTrackID, trackId.String(), "kind", string(kind))
}

func (s *intake) refuseEnqueue(ctx context.Context, trackId ids.TrackId, kind domain.JobKind, err error) error {
	if errors.Is(err, domain.ErrJobKindConflict) {
		s.rejected.Add(1)
		slog.WarnContext(ctx, "acquisition.job_in_flight",
			logging.KeyTrackID, trackId.String(), "requested_kind", string(kind))
		return domain.ErrTrackJobInFlight
	}
	return err
}
