package memory_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/contracttest"
	"testing"
)

func TestOutcomeStore_KeepsTheStoreContract(t *testing.T) {
	contracttest.OutcomeStoreContract(t, func(*testing.T) contracttest.ReadableOutcomeStore { return memory.NewOutcomeStore() })
}
