package memory_test

import (
	"altune/go-api/internal/download/internal/adapters/memory"
	"altune/go-api/internal/download/internal/contracttest"
	"altune/go-api/internal/shared/clock"
	"testing"
)

func TestRejectionRepo_KeepsTheRejectionRepoContract(t *testing.T) {
	contracttest.RejectionRepoContract(t, func(*testing.T) contracttest.RejectionRepoUnderTest {
		return memory.NewRejectionRepo(clock.Now)
	})
}
