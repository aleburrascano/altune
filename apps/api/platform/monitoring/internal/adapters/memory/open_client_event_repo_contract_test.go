package memory_test

import (
	"altune/api/platform/monitoring/internal/adapters/memory"
	"altune/api/platform/monitoring/internal/contracttest"
	"testing"
)

type memoryOpenClientEvents struct {
	*memory.OpenClientEventRepo
}

func (m memoryOpenClientEvents) Count(*testing.T) int { return m.OpenClientEventRepo.Count() }

func TestOpenClientEventRepo_KeepsTheRepoContract(t *testing.T) {
	contracttest.OpenClientEventRepoContract(t, func(*testing.T) contracttest.OpenClientEventRepoUnderTest {
		return memoryOpenClientEvents{memory.NewOpenClientEventRepo()}
	})
}
