package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"testing"
)

func TestStoreFacts_KeepsTheStoreFactsContract(t *testing.T) {
	contracttest.StoreFactsContract(t, func(*testing.T) contracttest.SeededStoreFacts { return memory.NewStoreFacts() })
}
