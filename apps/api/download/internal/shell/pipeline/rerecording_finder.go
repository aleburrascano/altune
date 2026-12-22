package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/recording"
	"altune/api/download/internal/ports"
	"context"
	"fmt"
	"log/slog"
)

const maxRerecordingLookups = 5

var _ ports.RerecordingFinder = (*IdentityResolver)(nil)

type rerecordingFinder struct {
	rerecording ports.RerecordingLookup
}

func (r *rerecordingFinder) FindRerecording(ctx context.Context, q core.RerecordingQuery) (core.TrackLabel, bool, error) {
	original, found, err := r.rerecording.RecordingDetail(ctx, q.OriginalMBID)
	if err != nil {
		return core.TrackLabel{}, false, fmt.Errorf("rerecording original %s: %w", q.OriginalMBID, err)
	}
	if !found {
		slog.InfoContext(ctx, "acquisition.rerecording_none", "original_mbid", q.OriginalMBID, "candidates", 0)
		return core.TrackLabel{}, false, nil
	}
	return r.rerecordingOf(ctx, original)
}

func (r *rerecordingFinder) rerecordingOf(ctx context.Context, original core.RecordingDetail) (core.TrackLabel, bool, error) {
	work, err := r.rerecording.WorkRecordings(ctx, original.MBID)
	if err != nil {
		return core.TrackLabel{}, false, fmt.Errorf("rerecording work of %s: %w", original.MBID, err)
	}
	candidates := recording.LabelledRerecordings(original, work)
	details, err := r.releasedAfter(ctx, original, candidates)
	if err != nil {
		return core.TrackLabel{}, false, err
	}
	label, found := recording.ChooseRerecording(details)
	if !found {
		slog.InfoContext(ctx, "acquisition.rerecording_none", "original_mbid", original.MBID, "candidates", len(candidates))
		return core.TrackLabel{}, false, nil
	}
	slog.InfoContext(ctx, "acquisition.rerecording_found",
		"original_mbid", original.MBID, "rerecording_mbid", label.MBID, "candidates", len(candidates))
	return label, true, nil
}

func (r *rerecordingFinder) releasedAfter(ctx context.Context, original core.RecordingDetail, candidates []core.WorkRecording) ([]core.RecordingDetail, error) {
	var kept []core.RecordingDetail
	for _, rec := range candidates[:min(len(candidates), maxRerecordingLookups)] {
		detail, found, err := r.rerecording.RecordingDetail(ctx, rec.MBID)
		if err != nil {
			return nil, fmt.Errorf("rerecording candidate %s: %w", rec.MBID, err)
		}
		if found && (recording.RerecordingCandidate{Original: original, Candidate: detail}).ReleasedLaterOfficially() {
			kept = append(kept, detail)
		}
	}
	return kept, nil
}
