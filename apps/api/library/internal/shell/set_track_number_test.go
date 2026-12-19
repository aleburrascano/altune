package shell_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/core"
	"altune/api/library/internal/shell"
	"altune/api/library/librarytest"
	"altune/api/shared/errtest"
	"context"
	"errors"
	"strings"
	"testing"
)

type conflictingRepo struct {
	*memory.TrackRepo
	conflicts int
}

func (r *conflictingRepo) Update(ctx context.Context, track *core.Track, expectedVersion int) error {
	if r.conflicts > 0 {
		r.conflicts--
		return core.ErrTrackVersionConflict
	}
	return errtest.Surface(r.TrackRepo.Update(ctx, track, expectedVersion))
}

type deletingRepo struct {
	*memory.TrackRepo
}

func (r *deletingRepo) Update(ctx context.Context, track *core.Track, expectedVersion int) error {
	if _, _, err := r.Delete(ctx, track.ID(), track.UserId()); err != nil {
		return errtest.Surface(err)
	}
	return errtest.Surface(r.TrackRepo.Update(ctx, track, expectedVersion))
}

var setTrackNumberCases = []struct {
	name string
	run  func(t *testing.T)
}{
	{"rejects a non-positive number", setTrackNumberRejectsANonPositiveNumber},
	{"rejects an out-of-range number", setTrackNumberRejectsAnOutOfRangeNumber},
	{"missing or foreign track is not found", setTrackNumberMissingOrForeignIsNotFound},
	{"lookup failure after a no-op write is returned", setTrackNumberReturnsALookupFailure},
	{"a lost version race is retried against the fresh track", setTrackNumberRetriesALostVersionRace},
	{"a version race lost every time is a conflict", setTrackNumberReportsAConflict},
	{"a track deleted between the load and the save is not found", setTrackNumberReportsATrackDeletedMidWrite},
	{"fills an unset position and refuses to overwrite it", setTrackNumberFillsOnlyAnUnsetPosition},
}

func TestSetTrackNumberService(t *testing.T) {
	for _, c := range setTrackNumberCases {
		t.Run(c.name, c.run)
	}
}

func requireTrackNumberIs(t *testing.T, repo *memory.TrackRepo, id core.TrackId, want int) {
	t.Helper()
	if got := repo.Tracks[id.String()].TrackNumber(); got == nil || *got != want {
		t.Fatalf("track number = %v, want %d", got, want)
	}
}

func setTrackNumberRejectsANonPositiveNumber(t *testing.T) {
	svc := shell.NewSetTrackNumberService(memory.NewTrackRepo())
	if _, err := svc.Execute(t.Context(), librarytest.UserId(), librarytest.NewTrackId(), 0); err == nil {
		t.Fatal("expected an error for a zero track number")
	}
}

func setTrackNumberRejectsAnOutOfRangeNumber(t *testing.T) {
	repo := memory.NewTrackRepo()
	svc := shell.NewSetTrackNumberService(repo)
	_, err := svc.Execute(t.Context(), librarytest.UserId(), librarytest.NewTrackId(), 3000000000)
	if err == nil {
		t.Fatal("expected a validation error for an out-of-range track number")
	}
	librarytest.AssertValidationError(t, err)
	if !strings.Contains(err.Error(), "track_number") {
		t.Fatalf("error = %q, want it to mention %q", err.Error(), "track_number")
	}
}

func setTrackNumberMissingOrForeignIsNotFound(t *testing.T) {
	repo := memory.NewTrackRepo()
	svc := shell.NewSetTrackNumberService(repo)
	foreign := librarytest.SeedTrack(t, repo, librarytest.OtherUserId(), "Theirs", "Artist", "Album")

	for _, id := range []core.TrackId{librarytest.NewTrackId(), foreign.ID()} {
		updated, err := svc.Execute(t.Context(), librarytest.UserId(), id, 4)
		if !errors.Is(err, core.ErrTrackNotFound) || updated {
			t.Fatalf("Execute = (%v, %v), want (false, ErrTrackNotFound)", updated, err)
		}
	}
	if foreign.TrackNumber() != nil {
		t.Fatalf("foreign track number = %d, want it left unset", *foreign.TrackNumber())
	}
}

func setTrackNumberReturnsALookupFailure(t *testing.T) {
	repo := memory.NewTrackRepo()
	svc := shell.NewSetTrackNumberService(repo)
	errLookup := errors.New("db down")
	repo.ErrOnGetBy = errLookup

	_, err := svc.Execute(t.Context(), librarytest.UserId(), librarytest.NewTrackId(), 4)

	requireErrorIs(t, err, errLookup)
}

func setTrackNumberRetriesALostVersionRace(t *testing.T) {
	userId := librarytest.UserId()
	repo := &conflictingRepo{TrackRepo: memory.NewTrackRepo(), conflicts: 1}
	svc := shell.NewSetTrackNumberService(repo)
	track := librarytest.SeedTrack(t, repo.TrackRepo, userId, "Sicko Mode", "Travis Scott", "ASTROWORLD")

	updated, err := svc.Execute(t.Context(), userId, track.ID(), 3)
	if err != nil || !updated {
		t.Fatalf("Execute = (%v, %v), want (true, nil)", updated, err)
	}
	requireTrackNumberIs(t, repo.TrackRepo, track.ID(), 3)
}

func setTrackNumberReportsAConflict(t *testing.T) {
	userId := librarytest.UserId()
	repo := &conflictingRepo{TrackRepo: memory.NewTrackRepo(), conflicts: 100}
	svc := shell.NewSetTrackNumberService(repo)
	track := librarytest.SeedTrack(t, repo.TrackRepo, userId, "Sicko Mode", "Travis Scott", "ASTROWORLD")

	updated, err := svc.Execute(t.Context(), userId, track.ID(), 3)
	if updated || !errors.Is(err, core.ErrTrackVersionConflict) || !errors.Is(err, core.ErrCatalogTemporarilyUnavailable) {
		t.Fatalf("Execute = (%v, %v), want (false, a conflict that also reads as temporarily unavailable)", updated, err)
	}
}

func setTrackNumberReportsATrackDeletedMidWrite(t *testing.T) {
	userId := librarytest.UserId()
	repo := &deletingRepo{TrackRepo: memory.NewTrackRepo()}
	svc := shell.NewSetTrackNumberService(repo)
	track := librarytest.SeedTrack(t, repo.TrackRepo, userId, "Sicko Mode", "Travis Scott", "ASTROWORLD")

	updated, err := svc.Execute(t.Context(), userId, track.ID(), 3)
	if updated || !errors.Is(err, core.ErrTrackNotFound) {
		t.Fatalf("Execute = (%v, %v), want (false, ErrTrackNotFound)", updated, err)
	}
}

func setTrackNumberFillsOnlyAnUnsetPosition(t *testing.T) {
	userId := librarytest.UserId()
	repo := memory.NewTrackRepo()
	svc := shell.NewSetTrackNumberService(repo)
	track := librarytest.SeedTrack(t, repo, userId, "Sicko Mode", "Travis Scott", "ASTROWORLD")

	updated, err := svc.Execute(t.Context(), userId, track.ID(), 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !updated {
		t.Fatal("expected updated=true on the first fill")
	}
	requireTrackNumberIs(t, repo, track.ID(), 3)

	updated, err = svc.Execute(t.Context(), userId, track.ID(), 9)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated {
		t.Fatal("expected updated=false when a number is already set")
	}
	requireTrackNumberIs(t, repo, track.ID(), 3)
}
