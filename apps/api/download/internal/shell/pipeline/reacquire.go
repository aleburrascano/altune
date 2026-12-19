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
	ledger     ports.LibraryTracks
	audioStore ports.AudioWriter
}

func (p reacquirePolicy) reconcile(ctx context.Context, track *core.TrackSnapshot) (proceed bool, err error) {
	switch track.Status {
	case core.TrackReady:
		if proceed, err := p.reconcileReady(ctx, track); !proceed {
			return false, err
		}
		if err := p.revertToPending(ctx, track); err != nil {
			return false, err
		}
	case core.TrackPending:
	case core.TrackFailed:
		slog.InfoContext(ctx, "acquire_retrying_failed", logging.KeyTrackID, track.ID.String())
		if err := p.revertToPending(ctx, track); err != nil {
			return false, err
		}
	}
	return true, nil
}

func (p reacquirePolicy) reconcileReady(ctx context.Context, track *core.TrackSnapshot) (proceed bool, err error) {
	if track.AudioRef == nil {
		return true, nil
	}
	exists, existsErr := p.audioStore.Exists(ctx, *track.AudioRef)
	switch {
	case existsErr != nil:
		return false, fmt.Errorf("reconcile exists check of track %s audio %q: %w", track.ID, *track.AudioRef, existsErr)
	case exists:
		slog.InfoContext(ctx, "acquire_skip_already_ready", logging.KeyTrackID, track.ID.String())
		return false, nil
	default:
		slog.InfoContext(ctx, "acquire_reacquire_missing_file",
			logging.KeyTrackID, track.ID.String(), "audio_ref", *track.AudioRef)
		return true, nil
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
