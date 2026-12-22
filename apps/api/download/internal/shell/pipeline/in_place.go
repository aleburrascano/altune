package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/redact"
	"context"
	"errors"
	"fmt"
	"log/slog"
)

type InPlaceChecker struct {
	workspace       ports.ScratchFolder
	storedAudio     ports.StoredAudioReader
	recordings      ports.RecordingResolver
	identifier      ports.AudioIdentifier
	previews        ports.PreviewMatcher
	recordingLookup ports.RecordingLookup
	evidence        ports.EvidenceCodec
	now             clock.Func
	timeout         clock.TimeoutFunc
	cuts            matching.Cuts
}

func NewInPlaceChecker(acquire *AcquireTrackAudioService) *InPlaceChecker {
	return acquire.inPlace
}

func (c *InPlaceChecker) CheckInPlace(ctx context.Context, track *core.TrackSnapshot) (matching.Finding, error) {
	if track.AudioRef == nil {
		return matching.Finding{}, ErrInPlaceUnavailable
	}
	finding, err := c.checkStoredFile(ctx, track)
	if errors.Is(err, core.ErrNoStoredAudioReader) || errors.Is(err, core.ErrNoAudioIdentifier) {
		return matching.Finding{}, ErrInPlaceUnavailable
	}
	return finding, err
}

func (c *InPlaceChecker) checkStoredFile(ctx context.Context, track *core.TrackSnapshot) (matching.Finding, error) {
	dir, err := c.workspace.Create("in-place-*")
	if err != nil {
		return matching.Finding{}, fmt.Errorf("create in-place dir: %w", err)
	}
	defer removeScratch(ctx, c.workspace, dir)
	path, err := c.storedAudio.CopyStored(ctx, *track.AudioRef, dir)
	if err != nil {
		return matching.Finding{}, fmt.Errorf("copy stored audio: %w", err)
	}
	ac := &AcquisitionContext{Track: buildTrackRef(track)}
	ResolveIdentity(ctx, c.recordings, ac)
	return c.judgeInPlace(ctx, ac, track, path)
}

func (c *InPlaceChecker) judgeInPlace(ctx context.Context, ac *AcquisitionContext, track *core.TrackSnapshot, path string) (matching.Finding, error) {
	input := judgedTrackOf(ac).Input(matching.AudioEvidence{LengthSeconds: track.StoredDuration.Seconds()}, storedSourceOf(ctx, c.evidence, track))
	score, err := c.fingerprintInto(ctx, ac, &input, path)
	if err != nil {
		return matching.Finding{}, err
	}
	verdict := matching.Judge(input, c.cuts)
	if verdict.Kind == matching.RulingProven {
		return matching.FindingOf(verdict, matching.Comparison{Basis: matching.BasisFingerprint, Score: score}), nil
	}
	preview := c.previewInPlace(ctx, track, path)
	if preview == nil {
		return matching.FindingOf(verdict, matching.Comparison{Basis: matching.BasisFingerprint, Score: score}), nil
	}
	input.Audio.Preview = preview
	return matching.FindingOf(matching.Judge(input, c.cuts), matching.Comparison{Basis: matching.BasisPreview, Score: score, BitErrorRate: preview.BitErrorRate}), nil
}

func (c *InPlaceChecker) fingerprintInto(ctx context.Context, ac *AcquisitionContext, input *matching.VerdictInput, path string) (float64, error) {
	if ac.Identity.MBID == "" {
		return 0, nil
	}
	match, err := c.identifier.Identify(ctx, path, music.TrackLength{})
	if errors.Is(err, core.ErrEmptyFingerprint) {
		slog.WarnContext(ctx, "acquisition.in_place_fingerprint_empty",
			logging.KeyTrackID, ac.Track.ID.String(), logging.KeyError, redact.LogError(err))
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("fingerprint the stored file: %w", err)
	}
	input.Audio.FingerprintHits = match.Results
	input.Audio.RecordingFacts = versionFactsOf(ctx, newRecordingFactsCache(c.now, c.timeout), c.recordingLookup, *input)
	return matching.TopScore(match.Results), nil
}

func (c *InPlaceChecker) previewInPlace(ctx context.Context, track *core.TrackSnapshot, path string) *matching.PreviewEvidence {
	target := core.PreviewTarget{ISRC: deref(track.ISRC), Sources: track.CatalogSources}
	comparison, err := c.previews.MatchesPreview(ctx, path, target)
	if err != nil {
		slog.WarnContext(ctx, "acquisition.in_place_preview_failed",
			logging.KeyTrackID, track.ID.String(), logging.KeyError, redact.LogError(err))
		return nil
	}
	if comparison.Unavailable != "" {
		return nil
	}
	return &matching.PreviewEvidence{BitErrorRate: comparison.BitErrorRate, OverlapSeconds: comparison.OverlapSeconds}
}
