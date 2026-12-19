package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"testing"
)

type trackedRejections struct{ *memory.RejectionRepo }

func (r trackedRejections) AddTrack(*testing.T) ids.TrackId {
	id := ids.NewTrackId()
	r.RejectionRepo.AddTrack(id)
	return id
}

func TestRejectionRepo_KeepsTheRejectionRepoContract(t *testing.T) {
	contracttest.RejectionRepoContract(t, func(*testing.T) contracttest.RejectionRepoUnderTest {
		return trackedRejections{memory.NewRejectionRepo(clock.Now)}
	})
}
