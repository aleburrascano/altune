package memory_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/contracttest"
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
