package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"testing"
)

type anyTrackRejections struct{ *memory.RejectionRepo }

func (anyTrackRejections) AddTrack(*testing.T) ids.TrackId { return ids.NewTrackId() }

func TestRejectionRepo_KeepsTheRejectionRepoContract(t *testing.T) {
	contracttest.RejectionRepoContract(t, func(*testing.T) contracttest.RejectionRepoUnderTest {
		return anyTrackRejections{memory.NewRejectionRepo(clock.Now)}
	})
}
