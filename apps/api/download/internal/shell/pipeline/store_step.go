package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/random"
	"altune/api/shared/redact"
	"altune/api/shared/resilience"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"time"
)

const (
	rollbackDeleteTries = 3
)

const (
	rollbackDeleteBackoffBase  = 100 * time.Millisecond
	rollbackDeleteBackoffLimit = time.Second
)

var rollbackDeleteBackoff = resilience.MustCappedBackoff(rollbackDeleteBackoffBase, rollbackDeleteBackoffLimit, resilience.BackoffSettings{})

type StoreStep struct {
	audioStore  ports.AudioWriter
	prober      ports.AudioProber
	trackRefs   ports.AudioRefLookup
	ownTrackID  ids.TrackId
	attemptID   func() string
	orphans     orphanQueue
	userID      ids.UserId
	keyPrefix   string
	deleteTries int
	workspace   ports.ScratchFolder
	sleep       clock.Sleeper
	unit        random.Unit
}

type StoreStepDeps struct {
	Store     ports.AudioWriter
	Workspace ports.ScratchFolder
	Prober    ports.AudioProber
	Orphans   ports.OrphanedAudioRecorder
	Refs      ports.AudioRefLookup
	Sleep     clock.Sleeper
	Timeout   clock.TimeoutFunc
	Unit      random.Unit
}

func NewStoreStep(d StoreStepDeps, settings StoreSettings) (*StoreStep, error) {
	const owner = "NewStoreStep"
	if err := errors.Join(
		MissingPort(owner, "audio store", d.Store),
		MissingPort(owner, "prober", d.Prober),
		MissingPort(owner, "orphan recorder", d.Orphans),
		MissingPort(owner, "audio ref lookup", d.Refs),
		MissingPort(owner, "sleeper", d.Sleep),
		MissingPort(owner, "timeout clock", d.Timeout),
		MissingPort(owner, "jitter source", d.Unit),
		requireWorkspace(owner, d.Workspace),
	); err != nil {
		return nil, err
	}
	return buildStoreStep(d, settings), nil
}

func buildStoreStep(d StoreStepDeps, settings StoreSettings) *StoreStep {
	return &StoreStep{
		audioStore:  d.Store,
		workspace:   d.Workspace,
		prober:      d.Prober,
		orphans:     orphanQueue{recorder: d.Orphans, timeout: d.Timeout},
		trackRefs:   d.Refs,
		attemptID:   ids.RandomID,
		deleteTries: rollbackDeleteTries,
		sleep:       d.Sleep,
		unit:        d.Unit,
		userID:      settings.OwnerID,
		ownTrackID:  settings.OwnTrackID,
		keyPrefix:   settings.KeyPrefix,
	}
}

func (s *StoreStep) Name() StepName { return stepNameStore }

func (s *StoreStep) Execute(ctx context.Context, ac *AcquisitionContext, tagged afterTag) (AfterStore, error) {
	if err := s.prober.ValidateDecodable(ctx, ac.TempPath); err != nil {
		return AfterStore{}, withCancellation(ctx, fmt.Errorf("final audio failed decode validation: %w", err))
	}

	audioRef := s.refFor(ctx, ac)
	ac.AudioRef = audioRef

	file := s.storedFileAt(ac.TempPath)
	if err := s.audioStore.Store(ctx, ac.TempPath, audioRef); err != nil {
		return AfterStore{}, withCancellation(ctx, fmt.Errorf("store audio: %w", err))
	}
	ac.Job.Progress().Stored(file)

	return AfterStore(tagged), nil
}

func (s *StoreStep) refFor(ctx context.Context, ac *AcquisitionContext) core.AudioRef {
	audioRef := core.AudioRef(s.keyPrefix) + BuildAudioRef(ac.Track, ac.TempPath)
	if ac.Replace.PreservedRef != "" {
		return core.StagedReplace(audioRef, s.attemptID())
	}
	if s.usageByOthers(ctx, audioRef) != refUnused {
		return core.TrackScoped(audioRef, s.ownTrackID)
	}
	return audioRef
}

func (s *StoreStep) storedFileAt(path string) core.StoredFile {
	file := core.StoredFile{Codec: strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), ".")}
	if size, err := s.workspace.Size(path); err == nil {
		file.Bytes = size
	}
	return file
}

func (s *StoreStep) Rollback(ctx context.Context, ac *AcquisitionContext) error {
	if ac.rollbackHandedOver {
		s.queueOrphan(ctx, ac.AudioRef)
		return nil
	}
	switch s.usageByOthers(ctx, ac.AudioRef) {
	case refUsageUnknown:
		s.queueOrphan(ctx, ac.AudioRef)
		return nil
	case refServed:
		slog.WarnContext(ctx, "acquisition.rollback_kept_shared_audio",
			"audio_ref", ac.AudioRef, logging.KeyTrackID, ac.Track.ID.String())
		return nil
	case refUnused:
	}
	err := s.deleteWithRetry(ctx, ac.AudioRef)
	if err != nil {
		s.queueOrphan(ctx, ac.AudioRef)
	}
	return err
}

func (s *StoreStep) queueOrphan(ctx context.Context, audioRef core.AudioRef) {
	s.orphans.add(ctx, core.OrphanedAudio{AudioRef: audioRef, UserId: s.userID, TrackId: s.ownTrackID})
}

type refUsage int

const (
	refUnused refUsage = iota + 1
	refServed
	refUsageUnknown
)

func (s *StoreStep) usageByOthers(ctx context.Context, audioRef core.AudioRef) refUsage {
	inUse, err := s.trackRefs.AudioRefInUse(ctx, audioRef, s.ownTrackID)
	if err != nil {
		slog.ErrorContext(ctx, "acquisition.audio_usage_unknown",
			"audio_ref", audioRef, logging.KeyError, redact.LogError(err))
		return refUsageUnknown
	}
	if inUse {
		return refServed
	}
	return refUnused
}

func (s *StoreStep) deleteWithRetry(ctx context.Context, audioRef core.AudioRef) error {
	var err error
	for attempt := 1; attempt <= s.deleteTries; attempt++ {
		if err = s.audioStore.Delete(ctx, audioRef); err == nil {
			return nil
		}
		slog.WarnContext(ctx, "acquisition.rollback_delete_retrying",
			"audio_ref", audioRef, "attempt", attempt, logging.KeyError, err)
		if attempt == s.deleteTries || s.sleep(ctx, rollbackDeleteBackoff.DelayAt(attempt, s.unit())) != nil {
			break
		}
	}
	return fmt.Errorf("orphaned audio file after rollback: delete audio %q: %w", audioRef, err)
}
