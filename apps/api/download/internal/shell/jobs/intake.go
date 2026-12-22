package jobs

import (
	"altune/api/download/internal/core"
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
	Gate    *intakeGate
	Pending *pendingTracker
}

type intake struct {
	queue    ports.DownloadQueue
	gate     *intakeGate
	pending  *pendingTracker
	rejected atomic.Uint64
}

func newIntake(deps intakeDeps) *intake {
	return &intake{queue: deps.Queue, gate: deps.Gate, pending: deps.Pending}
}

func (s *intake) rejections() uint64 { return s.rejected.Load() }

func (s *intake) ScheduleReplace(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
	return s.enqueue(ctx, userId, trackId, core.JobKindReplace)
}

func (s *intake) ScheduleUpgrade(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
	return s.enqueue(ctx, userId, trackId, core.JobKindUpgrade)
}

func (s *intake) Schedule(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
	return s.enqueue(ctx, userId, trackId, core.JobKindAcquire)
}

func (s *intake) ScheduleAll(ctx context.Context, tracks []core.UnqueuedTrack) (core.BatchSchedule, error) {
	if outcome := s.admit(ctx); outcome != core.ScheduleAccepted {
		return core.BatchSchedule{Outcome: outcome}, nil
	}
	fresh := make([]ids.TrackId, 0, len(tracks))
	trackIDs := make([]ids.TrackId, len(tracks))
	for i, track := range tracks {
		trackIDs[i] = track.TrackID
		if !s.pending.track(track.TrackID.String()) {
			fresh = append(fresh, track.TrackID)
		}
		s.rememberUser(track.TrackID, track.UserID)
	}
	refused, err := s.queue.EnqueueAll(ctx, trackIDs, core.JobKindAcquire)
	s.untrackUnqueued(fresh, refused, err)
	if err != nil {
		return core.BatchSchedule{}, fmt.Errorf("enqueue %d tracks: %w", len(tracks), err)
	}
	batch := core.BatchSchedule{Outcome: core.ScheduleAccepted, Refused: map[ids.TrackId]core.ScheduleOutcome{}, Failed: map[ids.TrackId]error{}}
	for _, track := range tracks {
		trackCtx := logging.ContextWithSubjectUser(ctx, track.UserID.String())
		outcome, err := s.concludeEnqueue(trackCtx, track.TrackID, core.JobKindAcquire, refused[track.TrackID])
		switch {
		case err != nil:
			batch.Failed[track.TrackID] = err
		case outcome != core.ScheduleAccepted:
			batch.Refused[track.TrackID] = outcome
		}
	}
	return batch, nil
}

func (s *intake) untrackUnqueued(fresh []ids.TrackId, refused map[ids.TrackId]error, err error) {
	for _, id := range fresh {
		if err != nil || refused[id] != nil {
			s.pending.untrack(id.String())
		}
	}
}

func (s *intake) admit(ctx context.Context, attrs ...any) core.ScheduleOutcome {
	if s.gate.closed.Load() {
		s.rejected.Add(1)
		slog.WarnContext(ctx, "schedule_after_shutdown", attrs...)
		return core.ScheduleShuttingDown
	}
	if s.gate.paused.Load() {
		s.rejected.Add(1)
		slog.WarnContext(ctx, "acquisition.schedule_while_paused", attrs...)
		return core.SchedulePaused
	}
	return core.ScheduleAccepted
}

func (s *intake) enqueue(ctx context.Context, userId ids.UserId, trackId ids.TrackId, kind core.JobKind) (core.ScheduleOutcome, error) {
	ctx = logging.ContextWithSubjectUser(ctx, userId.String())
	if outcome := s.admit(ctx, logging.KeyTrackID, trackId.String()); outcome != core.ScheduleAccepted {
		return outcome, nil
	}

	key := trackId.String()
	alreadyTracked := s.pending.track(key)
	s.rememberUser(trackId, userId)

	err := s.queue.Enqueue(ctx, trackId, kind, 0)
	if err != nil && !alreadyTracked {
		s.pending.untrack(key)
	}
	return s.concludeEnqueue(ctx, trackId, kind, err)
}

type userRememberer interface {
	RememberUser(trackId ids.TrackId, userId ids.UserId)
}

func (s *intake) rememberUser(trackId ids.TrackId, userId ids.UserId) {
	if r, ok := s.queue.(userRememberer); ok {
		r.RememberUser(trackId, userId)
	}
}

func (s *intake) finishEnqueue(ctx context.Context, trackId ids.TrackId, kind core.JobKind) {
	s.pending.accepted(trackId.String(), kind)
	if s.gate.closed.Load() {
		s.pending.untrack(trackId.String())
	}
	slog.InfoContext(ctx, "acquisition.scheduling", logging.KeyTrackID, trackId.String(), "kind", string(kind))
}

func (s *intake) concludeEnqueue(ctx context.Context, trackId ids.TrackId, kind core.JobKind, err error) (core.ScheduleOutcome, error) {
	if err == nil {
		s.finishEnqueue(ctx, trackId, kind)
		return core.ScheduleAccepted, nil
	}
	if errors.Is(err, core.ErrJobKindConflict) {
		s.rejected.Add(1)
		slog.WarnContext(ctx, "acquisition.job_in_flight",
			logging.KeyTrackID, trackId.String(), "requested_kind", string(kind))
		return core.ScheduleJobInFlight, nil
	}
	if errors.Is(err, core.ErrTrackMissing) {
		slog.InfoContext(ctx, "acquisition.track_missing",
			logging.KeyTrackID, trackId.String(), "requested_kind", string(kind))
		return core.ScheduleTrackMissing, nil
	}
	return 0, err
}
