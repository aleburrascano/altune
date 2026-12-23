package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

type reacquirePolicy struct {
	ledger ports.LibraryTracks
}

func (p reacquirePolicy) reconcile(ctx context.Context, track *core.TrackSnapshot) (proceed bool, err error) {
	switch track.Status {
	case core.TrackPending:
		return true, nil
	case core.TrackFailed:
		slog.InfoContext(ctx, "acquire_retrying_failed", logging.KeyTrackID, track.ID.String())
		if err := p.revertToPending(ctx, track); err != nil {
			return false, err
		}
		return true, nil
	case core.TrackReady:
		return false, fmt.Errorf("track %s is ready, so a newer claim settled it: %w", track.ID, core.ErrLeaseLost)
	default:
		panic(fmt.Sprintf("track %s has unknown status %d", track.ID, track.Status))
	}
}

func (p reacquirePolicy) revertToPending(ctx context.Context, track *core.TrackSnapshot) error {
	err := p.ledger.RevertAt(ctx, *track)
	if errors.Is(err, core.ErrTrackNotFound) {
		slog.InfoContext(ctx, "acquisition.track_missing", logging.KeyTrackID, track.ID.String())
		return fmt.Errorf("the track was deleted before its new run: %w", core.ErrLeaseLost)
	}
	if err != nil {
		return fmt.Errorf("revert to pending: %w", err)
	}
	return nil
}
