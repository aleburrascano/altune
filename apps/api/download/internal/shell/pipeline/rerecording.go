package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"cmp"
	"context"
	"errors"
	"log/slog"
)

type rerecording struct {
	finder           ports.RerecordingFinder
	resolveIdentity  func(context.Context, *AcquisitionContext)
	recordRejections func(context.Context, *AcquisitionContext)
}

func (r rerecording) take(ctx context.Context, steps Pipeline, ac *AcquisitionContext, originalErr error) error {
	originalMBID := cmp.Or(ac.Identity.MBID, ac.Track.CatalogMBID)
	if !r.mayTake(ctx, ac, originalErr) || originalMBID == "" {
		return originalErr
	}
	label, found := r.find(ctx, ac, originalMBID)
	if !found {
		return originalErr
	}
	err := r.runPass(ctx, steps, ac, label)
	if err == nil {
		logRerecordingTier(ctx, ac, rerecordingTier{original: originalMBID, rerecording: label.MBID, outcome: "taken"})
		return nil
	}
	logRerecordingTier(ctx, ac, rerecordingTier{original: originalMBID, rerecording: label.MBID, outcome: "pass_failed", err: err})
	if ctx.Err() != nil || errors.Is(err, core.ErrLeaseLost) {
		return err
	}
	return originalErr
}

func (r rerecording) runPass(ctx context.Context, steps Pipeline, ac *AcquisitionContext, label core.TrackLabel) error {
	pass := ac.Snapshot()
	pass.retargetTo(label)
	r.resolveIdentity(ctx, &pass)
	if err := RunPipeline(ctx, steps, &pass); err != nil {
		return err
	}
	r.recordRejections(ctx, ac)
	pass.Rejections = pass.Rejections[len(ac.Rejections):]
	*ac = pass
	return nil
}

func (r rerecording) mayTake(ctx context.Context, ac *AcquisitionContext, err error) bool {
	return noSourceHasIt(err) && ctx.Err() == nil && ac.Replace.allowsRerecording()
}

func (r rerecording) find(ctx context.Context, ac *AcquisitionContext, originalMBID core.MBID) (core.TrackLabel, bool) {
	label, found, err := r.finder.FindRerecording(ctx, core.RerecordingQuery{OriginalMBID: originalMBID})
	switch {
	case err != nil:
		logRerecordingTier(ctx, ac, rerecordingTier{original: originalMBID, outcome: "finder_failed", err: err})
	case !found:
		logRerecordingTier(ctx, ac, rerecordingTier{original: originalMBID, outcome: "none"})
	case label.MBID == ac.Track.CatalogMBID:
		logRerecordingTier(ctx, ac, rerecordingTier{original: originalMBID, rerecording: label.MBID, outcome: "already_the_rerecording"})
	default:
		return label, true
	}
	return core.TrackLabel{}, false
}

type rerecordingTier struct {
	original    core.MBID
	rerecording core.MBID
	outcome     string
	err         error
}

func logRerecordingTier(ctx context.Context, ac *AcquisitionContext, tier rerecordingTier) {
	attrs := []any{logging.KeyTrackID, ac.Track.ID.String(), "original_mbid", tier.original, "rerecording_mbid", tier.rerecording, "outcome", tier.outcome}
	if tier.err != nil {
		slog.WarnContext(ctx, "acquisition.rerecording_tier", append(attrs, logging.KeyError, redact.LogError(tier.err))...)
		return
	}
	slog.InfoContext(ctx, "acquisition.rerecording_tier", attrs...)
}
