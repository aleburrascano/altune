package memory_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/contracttest"
	"altune/api/library/internal/ports"
	"testing"
)

func TestAudioStoreFake_Contract(t *testing.T) {
	contracttest.AudioStoreContract(t, func(*testing.T) ports.AudioStore {
		return memory.NewAudioStore()
	})
}
