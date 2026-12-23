package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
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
