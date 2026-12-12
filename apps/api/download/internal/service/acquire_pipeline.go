package service

import (
	"altune/api/download/internal/domain"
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
	evidence        ports.EvidenceCodec
	workspace       ports.ScratchFolder
	contextObserver func(*AcquisitionContext)
	now             clock.Func

	acquireTimeout time.Duration
	floorKbps      int

	steps       stepFactory
	rejections  rejectionMemory
	storedFiles storedFileFingerprinter
	superseded  supersededAudio
}

func (s *pipeline) outcomes() outcomeReporter {
	return outcomeReporter{ledger: s.ledger, events: s.events}
}

func (s *pipeline) observe(ac *AcquisitionContext) {
	s.contextObserver(ac)
}

func (s *pipeline) acquireBudget(ctx context.Context, job domain.AcquisitionJob) (context.Context, context.CancelFunc) {
	ctx = logging.ContextWithSubjectUser(ctx, job.UserID.String())
	return context.WithTimeoutCause(ctx, s.acquireTimeout, errAcquireBudgetSpent)
}

func (s *pipeline) loadTrack(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (*domain.TrackSnapshot, bool, error) {
	track, err := s.ledger.Get(ctx, trackId, userId)
	if errors.Is(err, domain.ErrTrackNotFound) {
		slog.WarnContext(ctx, "acquire_track_not_found", logging.KeyTrackID, trackId.String())
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get track: %w", err)
	}
	return track, true, nil
}

func (s *pipeline) startAcquisition(ctx context.Context, job domain.AcquisitionJob, track *domain.TrackSnapshot, kind domain.JobKind) *AcquisitionContext {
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
	failure := RunPipeline(ctx, steps, ac)
	if failure != nil {
		failure = s.rerecording().take(ctx, steps, ac, failure)
	}
	if failure != nil {
		return failure
	}

	ac.Job.Progress().Fetched(ac.SourceFormat)
	ac.Job.Progress().Provenance(string(ac.Provenance()))
	s.outcomes().completed(ctx, ac.Job.UserID, ac.Job.TrackID, ac.AudioRef)
	return nil
}

func reportDecision(ac *AcquisitionContext) {
	var key string
	if ac.Selected != nil {
		key = sourceKey(ac.Selected.URL)
	}
	ac.Job.Progress().Decided(ac.Confidence, key, ac.ExpectedLength().Seconds(), ac.StoredLength().Seconds())
}

func deref[T any](p *T) T {
	if p == nil {
		var zero T
		return zero
	}
	return *p
}

func buildTrackRef(track *domain.TrackSnapshot) TrackRef {
	return TrackRef{
		ID:          track.ID.String(),
		UserID:      domain.UserID(track.UserId.String()),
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

func mergeSourceKeys(existing []string, add ...string) []string {
	merged := make([]string, 0, len(existing)+len(add))
	seen := make(map[string]bool, len(existing)+len(add))
	for _, key := range append(append([]string{}, existing...), add...) {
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
