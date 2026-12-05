package memory_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/contracttest"
	"testing"
)

func TestLibraryLensFake_Contract(t *testing.T) {
	contracttest.LibraryLensContract(t, func(*testing.T) contracttest.LibraryLensUnderTest {
		return memory.NewTrackRepo()
	})
}
