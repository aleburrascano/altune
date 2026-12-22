package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

type pipeline struct {
	ledger          ports.LibraryTracks
	events          events.Publisher
	recordings      ports.RecordingResolver
	rerecordings    ports.RerecordingFinder
	sourceKeys      ports.SourceKeyer
	workspace       ports.ScratchFolder
	contextObserver func(*AcquisitionContext)
	now             clock.Func
	timeout         clock.TimeoutFunc

	acquireTimeout time.Duration
	floorKbps      int

	steps       stepFactory
	rejections  rejectionMemory
	storedFiles storedFileFingerprinter
	superseded  supersededAudio
}

func (s *pipeline) outcomes() outcomeReporter {
	return outcomeReporter{ledger: s.ledger, events: s.events, timeout: s.timeout}
}

func (s *pipeline) observe(ac *AcquisitionContext) {
	s.contextObserver(ac)
}

func (s *pipeline) acquireBudget(ctx context.Context, job core.AcquisitionJob) (context.Context, context.CancelFunc) {
	ctx = logging.ContextWithSubjectUser(ctx, job.UserID.String())
	return s.timeout(ctx, s.acquireTimeout, errAcquireBudgetSpent)
}

func (s *pipeline) loadTrack(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (*core.TrackSnapshot, error) {
	track, err := s.ledger.Get(ctx, trackId, userId)
	if errors.Is(err, core.ErrTrackNotFound) {
		slog.InfoContext(ctx, "acquire_track_not_found", logging.KeyTrackID, trackId.String())
		return nil, errDeletedBeforeTheRun
	}
	if errors.Is(err, core.ErrStoredStateCorrupt) {
		return nil, fmt.Errorf("%w: %w", ErrTrackUnreadable, err)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w: %w", ErrAcquisitionRetryable, ErrLibraryUnavailable, err)
	}
	return track, nil
}

func (s *pipeline) startAcquisition(ctx context.Context, job core.AcquisitionJob, track *core.TrackSnapshot, kind core.JobKind) *AcquisitionContext {
	job.Progress().Meta(track.Title, track.Artist, track.Album)

	slog.InfoContext(ctx, "track_acquisition_started",
		logging.KeyTrackID, job.TrackID.String(),
		"has_isrc", track.ISRC != nil,
	)
	s.events.Publish(ctx, job.UserID, events.TrackAcquisitionStarted{
		TrackID: job.TrackID.String(),
		Title:   track.Title,
		Artist:  track.Artist,
	})
	return &AcquisitionContext{
		Job:       job,
		Track:     buildTrackRef(track),
		Replace:   ReplaceState{ExcludeKeys: mergeSourceKeys(track.RejectedSourceKeys)},
		Kind:      kind,
		StartedAt: s.now(),
	}
}

func (s *pipeline) runAcquisition(ctx context.Context, ac *AcquisitionContext) error {
	defer s.rejections.record(ctx, ac)
	defer reportDecision(ac)
	identityCtx, identityDone := startStage(ctx, ac, s.now, "identity")
	s.resolveIdentity(identityCtx, ac)
	identityDone(nil)
	steps := s.steps.build(ac.Job.UserID, ac.Job.TrackID)
	runErr := RunPipeline(ctx, steps, ac)
	if runErr != nil {
		runErr = s.rerecording().take(ctx, steps, ac, runErr)
	}
	if runErr != nil {
		return runErr
	}

	ac.Job.Progress().Fetched(ac.SourceFormat)
	ac.Job.Progress().Provenance(string(ac.Provenance()))
	s.outcomes().completed(ctx, ac.Job.UserID, ac.Job.TrackID, ac.AudioRef)
	return nil
}

func reportDecision(ac *AcquisitionContext) {
	var key core.SourceKey
	if ac.Selected != nil {
		key = ac.Selected.SourceKey
	}
	ac.Job.Progress().Decided(core.SourceDecision{
		Confidence: ac.Confidence, SourceKey: key,
		TargetSeconds: ac.ExpectedLength().Seconds(), MeasuredSeconds: ac.StoredLength().Seconds(),
	})
}

func deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

func buildTrackRef(track *core.TrackSnapshot) TrackRef {
	return TrackRef{
		ID:          track.ID,
		UserID:      track.UserId,
		Title:       track.Title,
		Artist:      track.Artist,
		Album:       track.Album,
		ISRC:        deref(track.ISRC),
		Year:        deref(track.Year),
		TrackNumber: deref(track.TrackNumber),
		AlbumArtist: deref(track.AlbumArtist),
		Genre:       deref(track.Genre),

		CatalogDuration: track.CatalogDuration,
		CatalogExplicit: track.CatalogExplicit,
		CatalogMBID:     deref(track.CatalogMBID),
		CatalogSources:  track.CatalogSources,

		AudioSourceURL: deref(track.AudioSourceURL),
	}
}

func mergeSourceKeys(existing []core.SourceKey, add ...core.SourceKey) []core.SourceKey {
	merged := make([]core.SourceKey, 0, len(existing)+len(add))
	seen := make(map[core.SourceKey]bool, len(existing)+len(add))
	for _, key := range append(append([]core.SourceKey{}, existing...), add...) {
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		merged = append(merged, key)
	}
	return merged
}

func (s *pipeline) resolveIdentity(ctx context.Context, ac *AcquisitionContext) {
	ResolveIdentity(ctx, s.recordings, ac)
}

func (s *pipeline) rerecording() rerecording {
	return rerecording{finder: s.rerecordings, resolveIdentity: s.resolveIdentity, recordRejections: s.rejections.record}
}
