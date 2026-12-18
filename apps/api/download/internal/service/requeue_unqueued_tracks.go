package service

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

type batchScheduler interface {
	ScheduleAll(ctx context.Context, tracks []domain.UnqueuedTrack) (refused map[ids.TrackId]error, err error)
}

func RequeueUnqueuedTracks(finder ports.UnqueuedTrackFinder, scheduler batchScheduler, clk clock.Func) func(context.Context) error {
	return func(ctx context.Context) error {
		unqueued, err := finder.FindUnqueued(ctx, clk().Add(-domain.UnqueuedGrace), domain.UnqueuedBatch)
		if err != nil {
			return fmt.Errorf("find pending tracks with no job: %w", err)
		}
		if len(unqueued) == 0 {
			return nil
		}
		refused, err := scheduler.ScheduleAll(ctx, unqueued)
		if errors.Is(err, domain.ErrAcquisitionPaused) {
			slog.InfoContext(ctx, "acquisition.requeue_paused", "waiting", len(unqueued))
			return nil
		}
		if err != nil {
			return fmt.Errorf("requeue %d tracks: %w", len(unqueued), err)
		}
		return reportRequeued(ctx, unqueued, refused)
	}
}

func reportRequeued(ctx context.Context, unqueued []domain.UnqueuedTrack, refused map[ids.TrackId]error) error {
	var errs []error
	requeued := 0
	for _, track := range unqueued {
		if err := refused[track.TrackID]; err != nil {
			errs = append(errs, fmt.Errorf("requeue track %s: %w", track.TrackID, err))
			continue
		}
		requeued++
		slog.WarnContext(ctx, "acquisition.unqueued_track_requeued", logging.KeyTrackID, track.TrackID.String())
	}
	if requeued > 0 {
		slog.InfoContext(ctx, "acquisition.unqueued_tracks_requeued", "count", requeued)
	}
	return errors.Join(errs...)
}
