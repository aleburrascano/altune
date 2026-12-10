package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/clock"
	"testing"
)

func TestRejectionRepo_KeepsTheRejectionRepoContract(t *testing.T) {
	contracttest.RejectionRepoContract(t, func(*testing.T) contracttest.RejectionRepoUnderTest {
		return memory.NewRejectionRepo(clock.Now)
	})
}
