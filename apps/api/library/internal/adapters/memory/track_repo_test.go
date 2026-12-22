package memory_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/core"
	"altune/api/library/librarytest"
	"altune/api/shared/database"
	"errors"
	"testing"
)

func TestTrackRepoFake_UpdateFenced_DeletedRowIsNotFound(t *testing.T) {
	repo := memory.NewTrackRepo()
	userId := librarytest.UserId()
	track := librarytest.SeedTrack(t, repo, userId, "Dreams", "Fleetwood Mac", "Rumours")
	loaded, err := repo.GetByID(t.Context(), track.ID(), userId)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if _, _, err := repo.Delete(t.Context(), track.ID(), userId); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	err = repo.UpdateFenced(t.Context(), loaded, core.WriteGuard{Version: loaded.Version(), Fence: 1}, database.NoTxWork)

	if !errors.Is(err, core.ErrTrackNotFound) {
		t.Errorf("UpdateFenced on a deleted row = %v, want it to wrap ErrTrackNotFound", err)
	}
}
