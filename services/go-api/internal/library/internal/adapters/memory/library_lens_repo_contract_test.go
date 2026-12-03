package memory_test

import (
	"altune/go-api/internal/library/internal/adapters/memory"
	"altune/go-api/internal/library/internal/contracttest"
	"testing"
)

func TestLibraryLensFake_Contract(t *testing.T) {
	contracttest.LibraryLensContract(t, func(*testing.T) contracttest.LibraryLensUnderTest {
		return memory.NewTrackRepo()
	})
}
