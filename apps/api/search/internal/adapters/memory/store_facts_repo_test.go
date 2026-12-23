package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"testing"
)

func TestStoreFacts_KeepsTheStoreFactsContract(t *testing.T) {
	contracttest.StoreFactsContract(t, func(*testing.T) ports.StoreFacts { return memory.NewStoreFacts() })
}
