package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5"
)

type AcquisitionEvidence struct {
	mu   sync.Mutex
	rows map[ids.TrackId]core.AcquisitionEvidence
}

var _ ports.AcquisitionEvidence = (*AcquisitionEvidence)(nil)

func NewAcquisitionEvidence() *AcquisitionEvidence {
	return &AcquisitionEvidence{rows: map[ids.TrackId]core.AcquisitionEvidence{}}
}

func (s *AcquisitionEvidence) Evidence(_ context.Context, trackID ids.TrackId) (core.AcquisitionEvidence, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rows[trackID].Clone(), nil
}

func (s *AcquisitionEvidence) Stage(trackID ids.TrackId, evidence core.AcquisitionEvidence) database.Step {
	staged := evidence.Clone()
	return database.StepOf(func(context.Context, pgx.Tx) error {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.rows[trackID] = staged
		return nil
	})
}

func (s *AcquisitionEvidence) RecordInPlaceVerdict(ctx context.Context, trackID ids.TrackId, record core.InPlaceRecord, library ports.InPlaceVerdicts) (bool, error) {
	err := library.LockCheckedFile(trackID, record.AudioRef).Run(ctx, nil)
	if errors.Is(err, database.ErrRowChanged) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lock the checked file: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	row := s.rows[trackID].Clone()
	grade, written := core.GradeWrittenInPlace(row.Grade, record)
	if err := library.MirrorInPlaceVerdict(trackID, record, grade).Run(ctx, nil); err != nil {
		return false, fmt.Errorf("mirror the in-place verdict: %w", err)
	}
	if record.Verdict != "" {
		row.Verdict = record.Verdict
	}
	switch {
	case record.Score != 0:
		row.FingerprintScore = record.Score
	case record.DropsScore():
		row.FingerprintScore = 0
	}
	if written {
		row.Grade = grade
	}
	s.rows[trackID] = row
	return true, nil
}
