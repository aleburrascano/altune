package domain_test

import (
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/librarytest"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/ids/idstest"
	"cmp"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestParsePlaylistId(t *testing.T) {
	t.Parallel()
	validUUID := "550e8400-e29b-41d4-a716-446655440000"

	tests := []struct {
		name    string
		input   string
		wantErr bool
		wantStr string
	}{
		{
			name:    "valid UUID",
			input:   validUUID,
			wantErr: false,
			wantStr: validUUID,
		},
		{
			name:    "invalid UUID",
			input:   "not-a-uuid",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id, err := domain.ParsePlaylistId(tt.input)
			switch {
			case tt.wantErr && err == nil:
				t.Fatalf("expected error for input %q, got nil", tt.input)
			case tt.wantErr:
				return
			case err != nil:
				t.Fatalf("unexpected error: %v", err)
			}
			if got := id.String(); got != tt.wantStr {
				t.Errorf("String() = %q, want %q", got, tt.wantStr)
			}
		})
	}
}

func TestNewPlaylist(t *testing.T) {
	t.Parallel()
	userId := ids.NewUserId(ids.Real())

	tests := []struct {
		name     string
		plName   string
		wantName string
		wantErr  string
	}{
		{
			name:   "valid name",
			plName: "My Playlist",
		},
		{
			name:    "empty name returns error",
			plName:  "",
			wantErr: "playlist name required",
		},
		{
			name:    "name over 100 chars returns error",
			plName:  strings.Repeat("a", 101),
			wantErr: "playlist name exceeds 100 characters",
		},
		{
			name:   "exactly 100 chars is OK",
			plName: strings.Repeat("a", 100),
		},
		{
			name:    "whitespace-only name returns error",
			plName:  " \t\n ",
			wantErr: "playlist name required",
		},
		{
			name:     "surrounding whitespace is trimmed before the length check",
			plName:   "  " + strings.Repeat("a", 100) + "\t",
			wantName: strings.Repeat("a", 100),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pl, err := domain.NewPlaylist(userId, tt.plName, testPlaylistCreatedAt, ids.Real)
			refused := refusedAsExpected(t, err, tt.wantErr)
			if refused && pl != nil {
				t.Error("expected nil playlist on error")
			}
			if refused {
				return
			}
			requireNewPlaylistFields(t, pl, userId, cmp.Or(tt.wantName, tt.plName))
		})
	}
}

func requireNewPlaylistFields(t *testing.T, pl *domain.Playlist, userId ids.UserId, wantName string) {
	t.Helper()
	if pl.ID.IsZero() {
		t.Error("expected non-zero ID")
	}
	if pl.UserId != userId {
		t.Errorf("UserId = %v, want %v", pl.UserId, userId)
	}
	if pl.Name != wantName {
		t.Errorf("Name = %q, want %q", pl.Name, wantName)
	}
	if !pl.CreatedAt.Equal(testPlaylistCreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", pl.CreatedAt, testPlaylistCreatedAt)
	}
	if !pl.UpdatedAt.Equal(testPlaylistCreatedAt) {
		t.Errorf("UpdatedAt = %v, want %v", pl.UpdatedAt, testPlaylistCreatedAt)
	}
	if len(pl.Tracks) != 0 {
		t.Errorf("expected empty Tracks, got %d", len(pl.Tracks))
	}
}

func TestPlaylist_Rename(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		newName string
		wantErr string
	}{
		{
			name:    "valid new name",
			newName: "Renamed Playlist",
		},
		{
			name:    "empty name returns error",
			newName: "",
			wantErr: "playlist name required",
		},
		{
			name:    "name over 100 chars returns error",
			newName: strings.Repeat("x", 101),
			wantErr: "playlist name exceeds 100 characters",
		},
		{
			name:    "whitespace-only name returns error",
			newName: "   \t ",
			wantErr: "playlist name required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pl := newTestPlaylist(t)
			renamedAt := testPlaylistCreatedAt.Add(time.Minute)

			err := pl.Rename(tt.newName, renamedAt)
			if refusedAsExpected(t, err, tt.wantErr) {
				return
			}
			if pl.Name != tt.newName {
				t.Errorf("Name = %q, want %q", pl.Name, tt.newName)
			}
			if !pl.UpdatedAt.Equal(renamedAt) {
				t.Errorf("UpdatedAt = %v, want %v after Rename", pl.UpdatedAt, renamedAt)
			}
		})
	}
}

func TestPlaylist_AddTrack(t *testing.T) {
	t.Parallel()
	t.Run("adds track at correct position", func(t *testing.T) {
		pl := newTestPlaylist(t)
		addedAAt := testPlaylistCreatedAt.Add(time.Minute)
		addedBAt := addedAAt.Add(time.Minute)

		trackA := librarytest.NewTrackId()
		trackB := librarytest.NewTrackId()

		mustAddTrack(t, pl, trackA, addedAAt)
		requireUpdatedAt(t, pl, addedAAt)
		mustAddTrack(t, pl, trackB, addedBAt)

		requireTrackOrder(t, pl, trackA, trackB)
		requireUpdatedAt(t, pl, addedBAt)
	})

	t.Run("takes the last slot then refuses with ErrPlaylistFull", func(t *testing.T) {
		pl := newTestPlaylist(t)
		for range domain.MaxPlaylistTracks {
			mustAddTrack(t, pl, librarytest.NewTrackId(), testPlaylistCreatedAt)
		}

		err := pl.AddTrack(librarytest.NewTrackId(), testPlaylistCreatedAt)

		if !errors.Is(err, domain.ErrPlaylistFull) {
			t.Fatalf("AddTrack past the cap: err = %v, want ErrPlaylistFull", err)
		}
		if len(pl.Tracks) != domain.MaxPlaylistTracks {
			t.Errorf("tracks = %d, want %d", len(pl.Tracks), domain.MaxPlaylistTracks)
		}
	})

	t.Run("duplicate track returns error", func(t *testing.T) {
		pl := newTestPlaylist(t)
		trackA := librarytest.NewTrackId()

		mustAddTrack(t, pl, trackA, testPlaylistCreatedAt)

		err := pl.AddTrack(trackA, testPlaylistCreatedAt)

		requireErrorText(t, err, "track already in playlist")
	})
}

func TestPlaylistHolding_Admit(t *testing.T) {
	member, fresh, another := librarytest.NewTrackId(), librarytest.NewTrackId(), librarytest.NewTrackId()

	t.Run("refuses a member", func(t *testing.T) {
		h := domain.NewPlaylistHolding(1, []domain.TrackId{member})

		if err := h.Admit(member); !errors.Is(err, domain.ErrTrackAlreadyInPlaylist) {
			t.Fatalf("Admit(member) = %v, want ErrTrackAlreadyInPlaylist", err)
		}
	})

	t.Run("takes the last slot then refuses", func(t *testing.T) {
		h := domain.NewPlaylistHolding(domain.MaxPlaylistTracks-1, nil)

		if err := h.Admit(fresh); err != nil {
			t.Fatalf("Admit into the last slot = %v, want it admitted", err)
		}
		if err := h.Admit(another); !errors.Is(err, domain.ErrPlaylistFull) {
			t.Fatalf("Admit past the cap = %v, want ErrPlaylistFull", err)
		}
		if h.Count() != domain.MaxPlaylistTracks {
			t.Errorf("Count = %d, want %d", h.Count(), domain.MaxPlaylistTracks)
		}
	})

	t.Run("refuses a repeat inside one batch", func(t *testing.T) {
		var h domain.PlaylistHolding

		if err := h.Admit(fresh); err != nil {
			t.Fatalf("first Admit = %v", err)
		}
		if err := h.Admit(fresh); !errors.Is(err, domain.ErrTrackAlreadyInPlaylist) {
			t.Fatalf("second Admit = %v, want ErrTrackAlreadyInPlaylist", err)
		}
	})
}

func mustAddTrack(t *testing.T, pl *domain.Playlist, id domain.TrackId, at time.Time) {
	t.Helper()
	if err := pl.AddTrack(id, at); err != nil {
		t.Fatalf("AddTrack setup failed: %v", err)
	}
}

func requireUpdatedAt(t *testing.T, pl *domain.Playlist, want time.Time) {
	t.Helper()
	if !pl.UpdatedAt.Equal(want) {
		t.Errorf("UpdatedAt = %v, want %v", pl.UpdatedAt, want)
	}
}

func requireTrackOrder(t *testing.T, pl *domain.Playlist, want ...domain.TrackId) {
	t.Helper()
	if len(pl.Tracks) != len(want) {
		t.Fatalf("expected %d tracks, got %d", len(want), len(pl.Tracks))
	}
	for i, id := range want {
		if pl.Tracks[i].TrackId != id || pl.Tracks[i].Position != i {
			t.Errorf("Tracks[%d] = {%v, %d}, want {%v, %d}", i, pl.Tracks[i].TrackId, pl.Tracks[i].Position, id, i)
		}
	}
}

func TestPlaylist_RemoveTrack(t *testing.T) {
	t.Parallel()
	t.Run("removes and reorders positions", func(t *testing.T) {
		pl := newTestPlaylist(t)
		trackA := librarytest.NewTrackId()
		trackB := librarytest.NewTrackId()
		trackC := librarytest.NewTrackId()

		mustAddTracks(t, pl, trackA, trackB, trackC)

		removedAt := testPlaylistCreatedAt.Add(time.Hour)

		removed := pl.RemoveTrack(trackB, removedAt)
		if !removed {
			t.Fatal("expected RemoveTrack to return true")
		}

		requireTrackOrder(t, pl, trackA, trackC)
		requireUpdatedAt(t, pl, removedAt)
	})

	t.Run("absent track returns false", func(t *testing.T) {
		pl := newTestPlaylist(t)
		absent := librarytest.NewTrackId()

		removed := pl.RemoveTrack(absent, testPlaylistCreatedAt)
		if removed {
			t.Error("expected RemoveTrack to return false for absent track")
		}
	})
}

func TestPlaylist_Reorder(t *testing.T) {
	t.Parallel()
	t.Run("valid reorder", func(t *testing.T) {
		pl := newTestPlaylist(t)
		trackA := librarytest.NewTrackId()
		trackB := librarytest.NewTrackId()
		trackC := librarytest.NewTrackId()

		mustAddTracks(t, pl, trackA, trackB, trackC)

		reorderedAt := testPlaylistCreatedAt.Add(time.Hour)

		err := pl.Reorder([]domain.TrackId{trackC, trackB, trackA}, reorderedAt)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		requireTrackOrder(t, pl, trackC, trackB, trackA)
		requireUpdatedAt(t, pl, reorderedAt)
	})

	t.Run("length mismatch returns error", func(t *testing.T) {
		pl := newTestPlaylist(t)
		trackA := librarytest.NewTrackId()
		mustAddTrack(t, pl, trackA, testPlaylistCreatedAt)

		err := pl.Reorder([]domain.TrackId{trackA, librarytest.NewTrackId()}, testPlaylistCreatedAt)

		requireErrorText(t, err, "track list length mismatch")
	})

	t.Run("unknown track returns error", func(t *testing.T) {
		pl := newTestPlaylist(t)
		mustAddTrack(t, pl, librarytest.NewTrackId(), testPlaylistCreatedAt)

		err := pl.Reorder([]domain.TrackId{librarytest.NewTrackId()}, testPlaylistCreatedAt)

		requireErrorText(t, err, "unknown track in reorder list")
	})

	t.Run("duplicate track returns validation error", func(t *testing.T) {
		pl := newTestPlaylist(t)
		trackA := librarytest.NewTrackId()
		trackB := librarytest.NewTrackId()
		mustAddTracks(t, pl, trackA, trackB)

		err := pl.Reorder([]domain.TrackId{trackA, trackA}, testPlaylistCreatedAt)
		if err == nil {
			t.Fatal("expected error for duplicate track, got nil")
		}
		librarytest.AssertValidationError(t, err)
		requireTrackOrder(t, pl, trackA, trackB)
	})
}

func mustAddTracks(t *testing.T, pl *domain.Playlist, tracks ...domain.TrackId) {
	t.Helper()
	for _, id := range tracks {
		mustAddTrack(t, pl, id, testPlaylistCreatedAt)
	}
}

func TestPlaylist_StampsInjectedTimeAsUTC(t *testing.T) {
	t.Parallel()
	local := time.Date(2026, time.March, 4, 5, 6, 7, 0, time.FixedZone("UTC+2", 2*60*60))

	pl, err := domain.NewPlaylist(ids.NewUserId(ids.Real()), "Zoned", local, ids.Real)
	if err != nil {
		t.Fatalf("NewPlaylist: %v", err)
	}
	if pl.CreatedAt.Location() != time.UTC || !pl.CreatedAt.Equal(local) {
		t.Errorf("CreatedAt = %v, want %v in UTC", pl.CreatedAt, local)
	}
	if err := pl.Rename("Zoned again", local.Add(time.Minute)); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	if pl.UpdatedAt.Location() != time.UTC || !pl.UpdatedAt.Equal(local.Add(time.Minute)) {
		t.Errorf("UpdatedAt = %v, want %v in UTC", pl.UpdatedAt, local.Add(time.Minute))
	}
}

var testPlaylistCreatedAt = time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)

func newTestPlaylist(t *testing.T) *domain.Playlist {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	pl, err := domain.NewPlaylist(userId, "Test Playlist", testPlaylistCreatedAt, ids.Real)
	if err != nil {
		t.Fatalf("newTestPlaylist: unexpected error: %v", err)
	}
	return pl
}

func TestNewPlaylist_RefusesANilIDSourceAndMintsFromTheGivenOne(t *testing.T) {
	user := ids.NewUserId(ids.Real())

	if pl, err := domain.NewPlaylist(user, "Mix", clock.Now(), nil); !errors.Is(err, domain.ErrIDSourceRequired) || pl != nil {
		t.Fatalf("NewPlaylist(nil id source) = (%v, %v), want ErrIDSourceRequired and no playlist", pl, err)
	}
	pl, err := domain.NewPlaylist(user, "Mix", clock.Now(), idstest.Sequence())
	if err != nil {
		t.Fatalf("NewPlaylist: %v", err)
	}
	if pl.ID.String() != "00000000-0000-0000-0000-000000000001" {
		t.Errorf("playlist id = %s, want the injected source's first draw", pl.ID)
	}
}
