package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

type batchScheduler interface {
	ScheduleAll(ctx context.Context, tracks []core.UnqueuedTrack) (core.BatchSchedule, error)
}

func RequeueUnqueuedTracks(finder ports.UnqueuedTrackFinder, scheduler batchScheduler, now clock.Func) func(context.Context) error {
	return func(ctx context.Context) error {
		unqueued, err := finder.FindUnqueued(ctx, now().Add(-core.UnqueuedGrace), core.UnqueuedBatch)
		if err != nil {
			return fmt.Errorf("find pending tracks with no job: %w", err)
		}
		if len(unqueued) == 0 {
			return nil
		}
		batch, err := scheduler.ScheduleAll(ctx, unqueued)
		if err != nil {
			return fmt.Errorf("requeue %d tracks: %w", len(unqueued), err)
		}
		switch batch.Outcome {
		case core.ScheduleAccepted:
			return reportRequeued(ctx, unqueued, batch)
		case core.SchedulePaused:
			slog.InfoContext(ctx, "acquisition.requeue_paused", "waiting", len(unqueued))
			return nil
		case core.ScheduleShuttingDown, core.ScheduleJobInFlight, core.ScheduleTrackMissing:
		}
		return fmt.Errorf("requeue %d tracks: %s", len(unqueued), batch.Outcome)
	}
}

func reportRequeued(ctx context.Context, unqueued []core.UnqueuedTrack, batch core.BatchSchedule) error {
	var errs []error
	requeued, missing := 0, 0
	for _, track := range unqueued {
		if err := batch.Failed[track.TrackID]; err != nil {
			errs = append(errs, fmt.Errorf("requeue track %s: %w", track.TrackID, err))
			continue
		}
		switch outcome := cmp.Or(batch.Refused[track.TrackID], core.ScheduleAccepted); outcome {
		case core.ScheduleAccepted:
			requeued++
			slog.WarnContext(ctx, "acquisition.unqueued_track_requeued", logging.KeyTrackID, track.TrackID.String())
		case core.ScheduleTrackMissing:
			missing++
		case core.ScheduleJobInFlight, core.ScheduleShuttingDown, core.SchedulePaused:
			errs = append(errs, fmt.Errorf("requeue track %s: %s", track.TrackID, outcome))
		}
	}
	if requeued > 0 {
		slog.InfoContext(ctx, "acquisition.unqueued_tracks_requeued", "count", requeued)
	}
	if missing > 0 {
		slog.InfoContext(ctx, "acquisition.unqueued_tracks_missing", "count", missing)
	}
	return errors.Join(errs...)
}
