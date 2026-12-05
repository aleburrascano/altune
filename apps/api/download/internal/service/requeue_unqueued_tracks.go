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

type trackScheduler interface {
	Schedule(ctx context.Context, userId ids.UserId, trackId ids.TrackId, sourceURL string) error
}

func RequeueUnqueuedTracks(finder ports.UnqueuedTrackFinder, scheduler trackScheduler, clk clock.Func) func(context.Context) error {
	return func(ctx context.Context) error {
		unqueued, err := finder.FindUnqueued(ctx, clk().Add(-domain.UnqueuedGrace), domain.UnqueuedBatch)
		if err != nil {
			return fmt.Errorf("find pending tracks with no job: %w", err)
		}
		var failures []error
		requeued := 0
		for _, track := range unqueued {
			err := scheduler.Schedule(ctx, track.UserID, track.TrackID, "")
			if errors.Is(err, domain.ErrAcquisitionPaused) {
				slog.InfoContext(ctx, "acquisition.requeue_paused", "waiting", len(unqueued)-requeued)
				return errors.Join(failures...)
			}
			if err != nil {
				failures = append(failures, fmt.Errorf("requeue track %s: %w", track.TrackID, err))
				continue
			}
			requeued++
			slog.WarnContext(ctx, "acquisition.unqueued_track_requeued", logging.KeyTrackID, track.TrackID.String())
		}
		if requeued > 0 {
			slog.InfoContext(ctx, "acquisition.unqueued_tracks_requeued", "count", requeued)
		}
		return errors.Join(failures...)
	}
}
