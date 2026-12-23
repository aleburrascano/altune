package memory_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/contracttest"
	"altune/api/library/internal/core"
	"testing"
)

func TestTrackRepoFake_LibraryCapContract(t *testing.T) {
	contracttest.TrackRepositoryLibraryCapContract(t, func(_ *testing.T, libraryCap int) contracttest.TrackRepositoryUnderTest {
		return memory.NewCappedTrackRepo(libraryCap)
	})
}

func TestTrackRepoFake_Contract(t *testing.T) {
	contracttest.TrackRepositoryContract(t, func(*testing.T) contracttest.TrackRepositoryUnderTest {
		return memory.NewTrackRepo()
	})
}

type claimHoldingTrackRepo struct{ *memory.TrackRepo }

func (r claimHoldingTrackRepo) HoldClaims(t *testing.T, id core.TrackId, claims int) {
	t.Helper()
	track, ok := r.Tracks[id.String()]
	if !ok {
		t.Fatalf("hold %d claims: track %s not stored", claims, id)
	}
	snapshot := track.Snapshot()
	snapshot.AcquisitionFence = claims
	r.Tracks[id.String()] = core.RestoreTrack(snapshot)
}

func TestTrackRepoFake_RefusalContract(t *testing.T) {
	contracttest.TrackRefusalContract(t, func(*testing.T) contracttest.TrackRefuserUnderTest {
		return claimHoldingTrackRepo{memory.NewTrackRepo()}
	})
}
