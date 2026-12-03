package memory_test

import (
	"altune/go-api/internal/library/internal/adapters/memory"
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/librarytest"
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

	err = repo.UpdateFenced(t.Context(), loaded, loaded.Version(), 1)

	if !errors.Is(err, domain.ErrTrackNotFound) {
		t.Errorf("UpdateFenced on a deleted row = %v, want it to wrap ErrTrackNotFound", err)
	}
}
