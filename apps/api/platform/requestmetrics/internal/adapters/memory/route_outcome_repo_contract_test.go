package memory_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/contracttest"
	"altune/api/platform/requestmetrics/internal/ports"
	"testing"
)

func TestOutcomeStore_KeepsTheStoreContract(t *testing.T) {
	contracttest.OutcomeStoreContract(t, func(*testing.T) ports.OutcomeStore { return memory.NewOutcomeStore() })
}
