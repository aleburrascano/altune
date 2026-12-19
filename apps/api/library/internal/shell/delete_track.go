package shell

import (
	"altune/api/library/internal/core"
	"altune/api/library/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

type DeleteTrackService struct {
	trackRepo  ports.TrackAudioDeleter
	audioStore ports.AudioStore
	events     events.Publisher
	metrics    ports.AudioStoreMetrics
	orphans    ports.OrphanedAudioRecorder
}

const orphanRecordTimeout = 5 * time.Second

func NewDeleteTrackService(trackRepo ports.TrackAudioDeleter, audioStore ports.AudioStore, publisher events.Publisher, metrics ports.AudioStoreMetrics, orphans ports.OrphanedAudioRecorder) *DeleteTrackService {
	switch {
	case trackRepo == nil:
		panic("track: NewDeleteTrackService requires a track repository")
	case publisher == nil:
		panic("track: NewDeleteTrackService requires an events publisher")
	case metrics == nil:
		panic("track: NewDeleteTrackService requires audio store metrics")
	case orphans == nil:
		panic("track: NewDeleteTrackService requires an orphaned audio recorder")
	}
	return &DeleteTrackService{trackRepo: trackRepo, audioStore: audioStore, events: publisher, metrics: metrics, orphans: orphans}
}

func (s *DeleteTrackService) Execute(ctx context.Context, userId ids.UserId, trackId core.TrackId) error {
	deleted, audioRef, err := s.trackRepo.Delete(ctx, trackId, userId)
	if err != nil {
		return wrapRepoError(ctx, "delete track", err)
	}
	if !deleted {
		return core.ErrTrackNotFound
	}

	slog.InfoContext(ctx, "track deleted from library",
		logging.KeyTrackID, trackId.String())
	s.events.Publish(ctx, userId, events.TrackDeleted{TrackID: trackId.String()})

	if audioRef == nil {
		return nil
	}
	return s.deleteAudio(ctx, userId, trackId, *audioRef)
}

func (s *DeleteTrackService) deleteAudio(ctx context.Context, userId ids.UserId, trackId core.TrackId, audioRef string) error {
	inUse, err := s.trackRepo.AudioRefInUse(ctx, audioRef, trackId)
	if err != nil {
		return s.reportOrphanedAudio(ctx, userId, trackId, audioRef, fmt.Errorf("audio usage unknown: %w", err))
	}
	if inUse {
		slog.InfoContext(ctx, "audio kept: another track still references it",
			"event", "catalog.shared_audio_kept",
			logging.KeyTrackID, trackId.String(), "audio_ref", audioRef)
		return nil
	}
	if err := s.audioStore.Delete(ctx, audioRef); err != nil {
		return s.reportOrphanedAudio(ctx, userId, trackId, audioRef, err)
	}
	return nil
}

func (s *DeleteTrackService) reportOrphanedAudio(ctx context.Context, userId ids.UserId, trackId core.TrackId, audioRef string, cause error) error {
	s.metrics.OrphanedDelete()
	queued := s.recordOrphan(ctx, userId, trackId, audioRef)
	return fmt.Errorf("%w: track %s audio %q queued for retry %t: %w", core.ErrAudioOrphaned, trackId, audioRef, queued, cause)
}

func (s *DeleteTrackService) recordOrphan(ctx context.Context, userId ids.UserId, trackId core.TrackId, audioRef string) bool {
	recordCtx, cancel := background.Detach(ctx, orphanRecordTimeout)
	defer cancel()
	err := s.orphans.RecordOrphanedAudio(recordCtx, ports.OrphanedAudio{AudioRef: audioRef, UserId: userId, TrackId: trackId})
	if err == nil {
		return true
	}
	level := slog.LevelError
	if errors.Is(err, core.ErrOrphanedAudioQueueUnavailable) {
		level = slog.LevelWarn
	}
	slog.Log(ctx, level, "orphaned audio not queued for retry", "audio_ref", audioRef, logging.KeyError, err)
	return false
}
