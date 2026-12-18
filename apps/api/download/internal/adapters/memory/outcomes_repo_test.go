package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"testing"
)

type recordedOutcomes struct{ *memory.OutcomeRepo }

func (r recordedOutcomes) Recorded(_ *testing.T, trackID ids.TrackId) []domain.AcquisitionOutcome {
	return r.OutcomeRepo.Recorded(trackID)
}

func (recordedOutcomes) Track(*testing.T) ids.TrackId {
	return ids.NewTrackId()
}

func TestOutcomeRepo_KeepsTheOutcomeRepoContract(t *testing.T) {
	contracttest.OutcomeRepoContract(t, func(*testing.T) contracttest.OutcomeRepoUnderTest {
		return recordedOutcomes{memory.NewOutcomeRepo(clock.Now)}
	})
}
