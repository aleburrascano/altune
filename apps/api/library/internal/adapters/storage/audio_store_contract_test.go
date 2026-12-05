package storage_test

import (
	"altune/api/library/internal/adapters/storage"
	"altune/api/library/internal/contracttest"
	"altune/api/library/internal/ports"
	"altune/api/library/librarytest"
	"testing"
)

func TestFilesystemAudioStore_Contract(t *testing.T) {
	contracttest.AudioStoreContract(t, func(t *testing.T) ports.AudioStore {
		return storage.NewFilesystemAudioStore(t.TempDir(), librarytest.DiscardFSCallMetrics())
	})
}
