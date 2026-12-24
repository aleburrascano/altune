package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/database"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"testing"
)

type committingEvidence struct{ *memory.AcquisitionEvidence }

func (e committingEvidence) Commit(t *testing.T, work database.Step) error {
	t.Helper()
	return errtest.Surface(work.Run(t.Context(), nil))
}

func (committingEvidence) NewTrack(*testing.T) ids.TrackId { return ids.NewTrackId() }

func TestAcquisitionEvidence_KeepsTheAcquisitionEvidenceContract(t *testing.T) {
	contracttest.AcquisitionEvidenceContract(t, func(*testing.T) contracttest.AcquisitionEvidenceUnderTest {
		return committingEvidence{memory.NewAcquisitionEvidence()}
	})
}
