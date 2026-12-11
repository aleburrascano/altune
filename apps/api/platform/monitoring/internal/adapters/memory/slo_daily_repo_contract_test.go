package memory_test

import (
	"altune/api/platform/monitoring/internal/adapters/memory"
	"altune/api/platform/monitoring/internal/contracttest"
	"altune/api/platform/monitoring/internal/ports"
	"testing"
)

func TestSLOStore_KeepsTheStoreContract(t *testing.T) {
	contracttest.SLOStoreContract(t, func(*testing.T) ports.SLOStore { return memory.NewSLOStore() })
}
