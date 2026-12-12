package memory_test

import (
	"altune/api/platform/monitoring/internal/adapters/memory"
	"altune/api/platform/monitoring/internal/contracttest"
	"testing"
)

type memoryRefusals struct {
	*memory.RefusalRepo
}

func (m memoryRefusals) Totals(*testing.T) (rows, total int64) {
	for _, n := range m.Cells() {
		rows++
		total += int64(n)
	}
	return rows, total
}

func TestRefusalRepo_KeepsTheRepoContract(t *testing.T) {
	contracttest.RefusalRepoContract(t, func(*testing.T) contracttest.RefusalRepoUnderTest {
		return memoryRefusals{memory.NewRefusalRepo()}
	})
}
