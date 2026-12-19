package memory_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/ids"
	"testing"
)

type recordedOutcomes struct{ *memory.OutcomeRepo }

func (r recordedOutcomes) Recorded(_ *testing.T, trackID ids.TrackId) []core.AcquisitionOutcome {
	return r.OutcomeRepo.Recorded(trackID)
}

func (r recordedOutcomes) AddTrack(*testing.T) ids.TrackId {
	id := ids.NewTrackId()
	r.OutcomeRepo.AddTrack(id)
	return id
}

func TestOutcomeRepo_KeepsTheOutcomeRepoContract(t *testing.T) {
	contracttest.OutcomeRepoContract(t, func(*testing.T) contracttest.OutcomeRepoUnderTest {
		return recordedOutcomes{memory.NewOutcomeRepo(downloadtest.FixedNow)}
	})
}
