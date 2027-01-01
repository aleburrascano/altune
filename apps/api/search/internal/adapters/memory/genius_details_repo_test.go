package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"testing"
)

func TestGeniusDetails_KeepsTheGeniusDetailsContract(t *testing.T) {
	contracttest.GeniusDetailsContract(t, func(*testing.T) ports.GeniusDetails { return memory.NewGeniusDetails() })
}
