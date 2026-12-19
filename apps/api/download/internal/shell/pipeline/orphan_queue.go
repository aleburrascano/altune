package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"fmt"
	"log/slog"
	"time"
)

const orphanRecordTimeout = 5 * time.Second

type audioDeleter interface {
	Delete(ctx context.Context, audioRef core.AudioRef) error
}

type directDeleteOrphans struct{ store audioDeleter }

func DirectDeleteOrphans(store audioDeleter) (ports.OrphanedAudioRecorder, error) {
	if err := MissingPort("DirectDeleteOrphans", "audio store", store); err != nil {
		return nil, err
	}
	return directDeleteOrphans{store: store}, nil
}

func MustDirectDeleteOrphans(store audioDeleter) ports.OrphanedAudioRecorder {
	recorder, err := DirectDeleteOrphans(store)
	if err != nil {
		panic(err)
	}
	return recorder
}

func (d directDeleteOrphans) RecordOrphanedAudio(ctx context.Context, orphan core.OrphanedAudio) error {
	if err := d.store.Delete(ctx, orphan.AudioRef); err != nil {
		return fmt.Errorf("delete orphaned audio: %w", err)
	}
	return nil
}

type orphanQueue struct {
	recorder ports.OrphanedAudioRecorder
	timeout  clock.TimeoutFunc
}

func (q orphanQueue) add(ctx context.Context, orphan core.OrphanedAudio) bool {
	recordCtx, cancel := background.DetachWith(ctx, q.timeout, orphanRecordTimeout)
	defer cancel()
	if err := q.recorder.RecordOrphanedAudio(recordCtx, orphan); err != nil {
		slog.ErrorContext(ctx, "acquisition.orphaned_audio_not_queued",
			logging.KeyTrackID, orphan.TrackId.String(), "audio_ref", orphan.AudioRef, logging.KeyError, redact.LogError(err))
		return false
	}
	return true
}
