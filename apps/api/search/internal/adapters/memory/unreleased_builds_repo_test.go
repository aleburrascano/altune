package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"testing"
)

func TestUnreleasedBuilds_KeepsTheUnreleasedBuildsContract(t *testing.T) {
	contracttest.UnreleasedBuildsContract(t, func(*testing.T) ports.UnreleasedBuilds { return memory.NewUnreleasedBuilds() })
}
