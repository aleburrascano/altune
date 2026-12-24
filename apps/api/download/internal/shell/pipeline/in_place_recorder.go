package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
)

type InPlaceRecorder struct {
	verdicts ports.InPlaceVerdicts
	evidence ports.AcquisitionEvidence
	state    ports.InPlaceState
}

var _ ports.InPlaceStore = (*InPlaceRecorder)(nil)

var errInPlaceRecorderPortMissing = errors.New("download: the in-place recorder needs the library verdicts, the acquisition evidence and the upgrade state")

func NewInPlaceRecorder(verdicts ports.InPlaceVerdicts, evidence ports.AcquisitionEvidence, state ports.InPlaceState) (*InPlaceRecorder, error) {
	if verdicts == nil || evidence == nil || state == nil {
		return nil, errInPlaceRecorderPortMissing
	}
	return &InPlaceRecorder{verdicts: verdicts, evidence: evidence, state: state}, nil
}

func (r *InPlaceRecorder) RecordInPlace(ctx context.Context, trackID ids.TrackId, record core.InPlaceRecord) (bool, error) {
	recorded, err := r.evidence.RecordInPlaceVerdict(ctx, trackID, record, r.verdicts)
	if err != nil {
		return false, fmt.Errorf("record in-place verdict: %w", err)
	}
	if !recorded {
		return false, nil
	}
	if err := r.state.RecordInPlaceState(ctx, trackID, record); err != nil {
		return false, fmt.Errorf("record in-place state: %w", err)
	}
	return true, nil
}

func (r *InPlaceRecorder) NoteInPlaceError(ctx context.Context, trackID ids.TrackId) (int, error) {
	errCount, err := r.state.NoteInPlaceError(ctx, trackID)
	if err != nil {
		return errCount, fmt.Errorf("note in place failure: %w", err)
	}
	return errCount, nil
}
