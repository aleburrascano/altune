package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"log/slog"
	"time"
)

const supersededDeleteBudget = 30 * time.Second

type supersededAudio struct {
	ledger  ports.LibraryTracks
	orphans orphanQueue
	grace   time.Duration
	now     clock.Func
	timeout clock.TimeoutFunc
}

func (a supersededAudio) release(ctx context.Context, userId ids.UserId, trackId ids.TrackId, ac *AcquisitionContext) {
	old := ac.Replace.PreservedRef
	if old == "" || old == ac.AudioRef {
		return
	}
	delCtx, cancel := background.DetachWith(ctx, a.timeout, supersededDeleteBudget)
	defer cancel()
	if a.knownToServeAnotherTrack(delCtx, trackId, old) {
		return
	}
	a.handToRecorder(delCtx, userId, trackId, old)
}

func (a supersededAudio) handToRecorder(ctx context.Context, userId ids.UserId, trackId ids.TrackId, old core.AudioRef) {
	queued := a.orphans.add(ctx, core.OrphanedAudio{
		AudioRef:  old,
		UserId:    userId,
		TrackId:   trackId,
		NotBefore: a.now().Add(a.grace),
	})
	if !queued {
		return
	}
	slog.InfoContext(ctx, "acquisition.replace_superseded_audio_released",
		logging.KeyTrackID, trackId.String(), "audio_ref", old, "grace", a.grace.String())
}

func (a supersededAudio) knownToServeAnotherTrack(ctx context.Context, trackId ids.TrackId, audioRef core.AudioRef) bool {
	inUse, err := a.ledger.AudioRefInUse(ctx, audioRef, trackId)
	if err != nil {
		slog.ErrorContext(ctx, "acquisition.replace_audio_usage_unknown",
			logging.KeyTrackID, trackId.String(), "audio_ref", audioRef, logging.KeyError, redact.LogError(err))
		return false
	}
	if inUse {
		slog.InfoContext(ctx, "acquisition.replace_kept_shared_audio",
			logging.KeyTrackID, trackId.String(), "audio_ref", audioRef)
	}
	return inUse
}
