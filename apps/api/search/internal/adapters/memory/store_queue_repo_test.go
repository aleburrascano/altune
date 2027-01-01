package memory_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"testing"
)

func TestStoreQueue_KeepsTheStoreQueueContract(t *testing.T) {
	contracttest.StoreQueueContract(t, func(_ *testing.T, capacity int) ports.StoreQueue { return memory.NewStoreQueue(capacity) })
}
