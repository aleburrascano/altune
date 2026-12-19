package shell_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/core"
	"altune/api/library/internal/shell"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	sharedids "altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

const playlistBatchCap = 500

func TestNewPlaylistMembershipService_RefusesAMissingCollaborator(t *testing.T) {
	repo := memory.NewPlaylistRepo()
	tracks := memory.NewTrackRepo()
	pub := events.NoopPublisher()
	tests := []struct {
		name string
		make func() (*shell.PlaylistMembershipService, error)
		want error
	}{
		{"playlist repository", func() (*shell.PlaylistMembershipService, error) {
			return shell.NewPlaylistMembershipService(nil, tracks, pub, clock.Now)
		}, core.ErrPlaylistCollaboratorRequired},
		{"track lookup", func() (*shell.PlaylistMembershipService, error) {
			return shell.NewPlaylistMembershipService(repo, nil, pub, clock.Now)
		}, core.ErrPlaylistCollaboratorRequired},
		{"events", func() (*shell.PlaylistMembershipService, error) {
			return shell.NewPlaylistMembershipService(repo, tracks, nil, clock.Now)
		}, core.ErrPlaylistCollaboratorRequired},
		{"clock", func() (*shell.PlaylistMembershipService, error) {
			return shell.NewPlaylistMembershipService(repo, tracks, pub, nil)
		}, core.ErrPlaylistClockRequired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, err := tt.make()

			if !errors.Is(err, tt.want) || svc != nil {
				t.Fatalf("construction without %s = (%v, %v), want %v and no service", tt.name, svc, err, tt.want)
			}
			if !strings.Contains(err.Error(), "NewPlaylistMembershipService") {
				t.Fatalf("error %q does not name the constructor", err)
			}
		})
	}
}

func TestMustNewPlaylistMembershipService_PanicsOnANilClock(t *testing.T) {
	timingtest.ExpectPanic(t, "MustNewPlaylistMembershipService accepted a nil clock", func() {
		shell.MustNewPlaylistMembershipService(memory.NewPlaylistRepo(), memory.NewTrackRepo(), events.NoopPublisher(), nil)
	})
}

func TestPlaylistMembershipService_AddTrack(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	errRepo := errors.New("db error")

	tests := []struct {
		name    string
		setup   func(*memory.PlaylistRepo, *memory.TrackRepo) (core.PlaylistId, core.TrackId)
		wantErr error
	}{
		{
			name: "track added to playlist",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (core.PlaylistId, core.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
				return pl.ID, track.ID()
			},
		},
		{
			name: "playlist not found returns ErrPlaylistNotFound",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (core.PlaylistId, core.TrackId) {
				track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
				return librarytest.NewPlaylistId(), track.ID()
			},
			wantErr: core.ErrPlaylistNotFound,
		},
		{
			name: "track not found returns ErrTrackNotFound",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (core.PlaylistId, core.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				return pl.ID, librarytest.NewTrackId()
			},
			wantErr: core.ErrTrackNotFound,
		},
		{
			name: "track deleted before the insert returns ErrTrackNotFound",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (core.PlaylistId, core.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
				plRepo.ErrOnAddTrack = core.ErrTrackMissing
				return pl.ID, track.ID()
			},
			wantErr: core.ErrTrackNotFound,
		},
		{
			name: "track already in playlist returns ErrTrackAlreadyInPlaylist",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (core.PlaylistId, core.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
				_ = pl.AddTrack(track.ID(), clock.Now())
				return pl.ID, track.ID()
			},
			wantErr: core.ErrTrackAlreadyInPlaylist,
		},
		{
			name: "repo error propagates",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (core.PlaylistId, core.TrackId) {
				plRepo.ErrOnHolding = errRepo
				return librarytest.NewPlaylistId(), librarytest.NewTrackId()
			},
			wantErr: errRepo,
		},
		{
			name: "never loads the playlist's track list",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (core.PlaylistId, core.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
				plRepo.ErrOnGetWithTracks = errRepo
				plRepo.ErrOnGetTrackOrder = errRepo
				return pl.ID, track.ID()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plRepo := memory.NewPlaylistRepo()
			trRepo := memory.NewTrackRepo()
			playlistId, trackId := tt.setup(plRepo, trRepo)
			svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

			err := svc.AddTrack(ctx, userId, playlistId, trackId)

			librarytest.RefusedWith(t, err, tt.wantErr)
		})
	}
}

func TestPlaylistMembershipService_AddTracks(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	errRepo := errors.New("db error")

	t.Run("adds every owned track at contiguous positions", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		first := librarytest.SeedTrack(t, trRepo, userId, "First", "Artist", "Album")
		second := librarytest.SeedTrack(t, trRepo, userId, "Second", "Artist", "Album")
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []core.TrackId{first.ID(), second.ID()}, 2)
		requirePersisted(t, plRepo, core.PlaylistTrack{TrackId: first.ID(), Position: 0}, core.PlaylistTrack{TrackId: second.ID(), Position: 1})
	})

	t.Run("appends after the tracks already in the playlist", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		existing := librarytest.SeedTrack(t, trRepo, userId, "Existing", "Artist", "Album")
		fresh := librarytest.SeedTrack(t, trRepo, userId, "Fresh", "Artist", "Album")
		if err := pl.AddTrack(existing.ID(), clock.Now()); err != nil {
			t.Fatalf("seed AddTrack: %v", err)
		}
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []core.TrackId{fresh.ID()}, 1)
		requirePersisted(t, plRepo, core.PlaylistTrack{TrackId: fresh.ID(), Position: 1})
	})

	t.Run("skips tracks already in the playlist instead of failing the batch", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		existing := librarytest.SeedTrack(t, trRepo, userId, "Existing", "Artist", "Album")
		fresh := librarytest.SeedTrack(t, trRepo, userId, "Fresh", "Artist", "Album")
		if err := pl.AddTrack(existing.ID(), clock.Now()); err != nil {
			t.Fatalf("seed AddTrack: %v", err)
		}
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []core.TrackId{existing.ID(), fresh.ID()}, 1)
		requirePersisted(t, plRepo, core.PlaylistTrack{TrackId: fresh.ID(), Position: 1})
	})

	t.Run("skips a duplicate inside one request", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		track := librarytest.SeedTrack(t, trRepo, userId, "Repeated", "Artist", "Album")
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []core.TrackId{track.ID(), track.ID()}, 1)
	})

	t.Run("skips a track the user does not own", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		owned := librarytest.SeedTrack(t, trRepo, userId, "Owned", "Artist", "Album")
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []core.TrackId{owned.ID(), librarytest.NewTrackId()}, 1)
		requirePersisted(t, plRepo, core.PlaylistTrack{TrackId: owned.ID(), Position: 0})
	})

	t.Run("does not touch the repository when nothing is addable", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		plRepo.ErrOnAddTracks = errRepo
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []core.TrackId{librarytest.NewTrackId()}, 0)
	})

	t.Run("takes a batch at the cap and rejects one past it", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		svc := shell.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)

		assertBatchCap(t, func(ids []core.TrackId) error {
			_, err := svc.AddTracks(ctx, userId, pl.ID, ids)
			return errtest.Surface(err)
		})
	})

	t.Run("playlist not found returns ErrPlaylistNotFound", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.AddTracks(ctx, userId, librarytest.NewPlaylistId(), []core.TrackId{librarytest.NewTrackId()})

		requireErrorIs(t, err, core.ErrPlaylistNotFound)
	})

	t.Run("repo error propagates", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
		plRepo.ErrOnAddTracks = errRepo
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.AddTracks(ctx, userId, pl.ID, []core.TrackId{track.ID()})

		requireErrorIs(t, err, errRepo)
	})

	t.Run("a track deleted before the insert returns ErrTrackNotFound", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
		plRepo.ErrOnAddTracks = core.ErrTrackMissing
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.AddTracks(ctx, userId, pl.ID, []core.TrackId{track.ID()})

		requireErrorIs(t, err, core.ErrTrackNotFound)
	})
}

func requireAdded(ctx context.Context, t *testing.T, svc *shell.PlaylistMembershipService, userId sharedids.UserId, playlistId core.PlaylistId, tracks []core.TrackId, want int) {
	t.Helper()
	added, err := svc.AddTracks(ctx, userId, playlistId, tracks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if added != want {
		t.Fatalf("added = %d, want %d", added, want)
	}
}

func requirePersisted(t *testing.T, plRepo *memory.PlaylistRepo, want ...core.PlaylistTrack) {
	t.Helper()
	if !reflect.DeepEqual(plRepo.Added, want) {
		t.Fatalf("persisted = %v, want %v", plRepo.Added, want)
	}
}

func requireErrorIs(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
}

func freshTrackIds(n int) []core.TrackId {
	ids := make([]core.TrackId, n)
	for i := range ids {
		ids[i] = librarytest.NewTrackId()
	}
	return ids
}

func isValidationRejection(err error) bool {
	var invalid *core.ValidationError
	return errors.As(err, &invalid)
}

func assertBatchCap(t *testing.T, call func([]core.TrackId) error) {
	t.Helper()
	if err := call(freshTrackIds(playlistBatchCap)); err != nil {
		t.Fatalf("a batch of exactly %d: %v, want it taken", playlistBatchCap, err)
	}
	if err := call(freshTrackIds(playlistBatchCap + 1)); !isValidationRejection(err) {
		t.Fatalf("a batch of %d: error = %v, want a validation error", playlistBatchCap+1, err)
	}
}

func assertPlaylistFull(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, core.ErrPlaylistFull) {
		t.Fatalf("error = %v, want ErrPlaylistFull", err)
	}
	if err.Error() != core.ErrPlaylistFull.Error() {
		t.Fatalf("detail = %q, want %q", err.Error(), core.ErrPlaylistFull.Error())
	}
}

func TestPlaylistMembershipService_AddPastTheCap_SurfacesTheRefusalWhole(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()

	t.Run("AddTrack", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
		plRepo.ErrOnAddTrack = core.ErrPlaylistFull
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		err := svc.AddTrack(ctx, userId, pl.ID, track.ID())

		assertPlaylistFull(t, err)
	})

	t.Run("AddTracks", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
		plRepo.ErrOnAddTracks = core.ErrPlaylistFull
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.AddTracks(ctx, userId, pl.ID, []core.TrackId{track.ID()})

		assertPlaylistFull(t, err)
	})
}

func TestPlaylistMembershipService_AddTrack_SurfacesTheDuplicateRefusalWhole(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	plRepo := memory.NewPlaylistRepo()
	trRepo := memory.NewTrackRepo()
	pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
	track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
	if err := pl.AddTrack(track.ID(), clock.Now()); err != nil {
		t.Fatalf("seed AddTrack: %v", err)
	}
	svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

	err := svc.AddTrack(ctx, userId, pl.ID, track.ID())

	if !errors.Is(err, core.ErrTrackAlreadyInPlaylist) || err.Error() != core.ErrTrackAlreadyInPlaylist.Error() {
		t.Fatalf("error = %v, want the bare ErrTrackAlreadyInPlaylist", err)
	}
}

func fillPlaylist(pl *core.Playlist, n int) {
	for i := range n {
		pl.Tracks = append(pl.Tracks, core.PlaylistTrack{TrackId: librarytest.NewTrackId(), Position: i})
	}
}

func TestPlaylistMembershipService_TheAggregateRefusesBeforeAnythingIsWritten(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	errWritten := errors.New("the repository was asked to write")

	t.Run("AddTrack at the cap", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "Full")
		fillPlaylist(pl, core.MaxPlaylistTracks)
		track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
		plRepo.ErrOnAddTrack = errWritten
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		assertPlaylistFull(t, svc.AddTrack(ctx, userId, pl.ID, track.ID()))
	})

	t.Run("AddTrack of a member", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "Mine")
		track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
		if err := pl.AddTrack(track.ID(), clock.Now()); err != nil {
			t.Fatalf("seed AddTrack: %v", err)
		}
		plRepo.ErrOnAddTrack = errWritten
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireErrorIs(t, svc.AddTrack(ctx, userId, pl.ID, track.ID()), core.ErrTrackAlreadyInPlaylist)
	})

	t.Run("AddTracks of a batch that would pass the cap", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "Nearly full")
		fillPlaylist(pl, core.MaxPlaylistTracks-1)
		first := librarytest.SeedTrack(t, trRepo, userId, "First", "Artist", "Album")
		second := librarytest.SeedTrack(t, trRepo, userId, "Second", "Artist", "Album")
		plRepo.ErrOnAddTracks = errWritten
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.AddTracks(ctx, userId, pl.ID, []core.TrackId{first.ID(), second.ID()})

		assertPlaylistFull(t, err)
	})

	t.Run("AddTracks of only members writes nothing", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "Mine")
		track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
		if err := pl.AddTrack(track.ID(), clock.Now()); err != nil {
			t.Fatalf("seed AddTrack: %v", err)
		}
		plRepo.ErrOnAddTracks = errWritten
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []core.TrackId{track.ID()}, 0)
	})
}

type addTracksRecorder struct {
	*memory.PlaylistRepo
	asked [][]core.TrackId
}

func (r *addTracksRecorder) AddTracks(ctx context.Context, userId sharedids.UserId, playlistId core.PlaylistId, trackIds []core.TrackId) ([]core.TrackId, error) {
	r.asked = append(r.asked, append([]core.TrackId(nil), trackIds...))
	return errtest.SurfaceValue(r.PlaylistRepo.AddTracks(ctx, userId, playlistId, trackIds))
}

func TestPlaylistMembershipService_AddTracks_SendsEachRepeatedTrackOnce(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	plRepo := &addTracksRecorder{PlaylistRepo: memory.NewPlaylistRepo()}
	trRepo := memory.NewTrackRepo()
	pl := librarytest.SeedPlaylist(t, plRepo.PlaylistRepo, userId, "My Playlist")
	a := librarytest.SeedTrack(t, trRepo, userId, "A", "Artist", "Album")
	b := librarytest.SeedTrack(t, trRepo, userId, "B", "Artist", "Album")
	svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

	added, err := svc.AddTracks(ctx, userId, pl.ID, []core.TrackId{a.ID(), b.ID(), a.ID(), b.ID()})
	if err != nil {
		t.Fatalf("AddTracks: %v", err)
	}
	if added != 2 {
		t.Fatalf("added = %d, want 2", added)
	}
	want := [][]core.TrackId{{a.ID(), b.ID()}}
	if !reflect.DeepEqual(plRepo.asked, want) {
		t.Fatalf("repository asked to add %v, want %v: each track once, in request order", plRepo.asked, want)
	}
}

func TestPlaylistMembershipService_RemoveTracks(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	errRepo := errors.New("db error")

	seedPlaylistWithTracks := func(t *testing.T, plRepo *memory.PlaylistRepo, trackIds ...core.TrackId) *core.Playlist {
		t.Helper()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		addMembers(t, pl, trackIds...)
		return pl
	}

	t.Run("removes every listed track in one repository call", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		first, second, third := librarytest.NewTrackId(), librarytest.NewTrackId(), librarytest.NewTrackId()
		pl := seedPlaylistWithTracks(t, plRepo, first, second, third)
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []core.TrackId{first, third}, 2)
		if !reflect.DeepEqual(plRepo.Removed, []core.TrackId{first, third}) {
			t.Fatalf("persisted = %v, want %v", plRepo.Removed, []core.TrackId{first, third})
		}
	})

	t.Run("leaves the surviving tracks at contiguous positions", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		first, second, third := librarytest.NewTrackId(), librarytest.NewTrackId(), librarytest.NewTrackId()
		pl := seedPlaylistWithTracks(t, plRepo, first, second, third)
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []core.TrackId{first}, 1)

		want := []core.PlaylistTrack{
			{TrackId: second, Position: 0},
			{TrackId: third, Position: 1},
		}
		if !reflect.DeepEqual(pl.Tracks, want) {
			t.Fatalf("tracks = %v, want %v", pl.Tracks, want)
		}
	})

	t.Run("skips a track that is not in the playlist rather than failing the batch", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		member := librarytest.NewTrackId()
		pl := seedPlaylistWithTracks(t, plRepo, member)
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []core.TrackId{member, librarytest.NewTrackId()}, 1)
	})

	t.Run("removes nothing and reports zero when nothing was a member", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		member := librarytest.NewTrackId()
		pl := seedPlaylistWithTracks(t, plRepo, member)
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []core.TrackId{librarytest.NewTrackId()}, 0)
		if len(plRepo.Removed) != 0 {
			t.Fatalf("persisted %v, want nothing removed", plRepo.Removed)
		}
		if want := []core.PlaylistTrack{{TrackId: member, Position: 0}}; !reflect.DeepEqual(pl.Tracks, want) {
			t.Fatalf("tracks = %v, want %v", pl.Tracks, want)
		}
	})

	t.Run("never loads the playlist's track list", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		first, second := librarytest.NewTrackId(), librarytest.NewTrackId()
		pl := seedPlaylistWithTracks(t, plRepo, first, second)
		plRepo.ErrOnGetWithTracks = errRepo
		plRepo.ErrOnGetTrackOrder = errRepo
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []core.TrackId{first, second}, 2)
		if len(pl.Tracks) != 0 {
			t.Fatalf("tracks = %v, want none", pl.Tracks)
		}
	})

	t.Run("takes a batch at the cap and rejects one past it", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		svc := shell.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)

		assertBatchCap(t, func(ids []core.TrackId) error {
			_, err := svc.RemoveTracks(ctx, userId, pl.ID, ids)
			return errtest.Surface(err)
		})
	})

	t.Run("playlist not found returns ErrPlaylistNotFound", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.RemoveTracks(ctx, userId, librarytest.NewPlaylistId(), []core.TrackId{librarytest.NewTrackId()})

		requireErrorIs(t, err, core.ErrPlaylistNotFound)
	})

	t.Run("repo error propagates", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		member := librarytest.NewTrackId()
		pl := seedPlaylistWithTracks(t, plRepo, member)
		plRepo.ErrOnRemoveTracks = errRepo
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.RemoveTracks(ctx, userId, pl.ID, []core.TrackId{member})

		requireErrorIs(t, err, errRepo)
	})
}

func requireRemoved(ctx context.Context, t *testing.T, svc *shell.PlaylistMembershipService, userId sharedids.UserId, playlistId core.PlaylistId, tracks []core.TrackId, want int) {
	t.Helper()
	removed, err := svc.RemoveTracks(ctx, userId, playlistId, tracks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if removed != want {
		t.Fatalf("removed = %d, want %d", removed, want)
	}
}

func TestPlaylistMembershipService_Reorder(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	errRepo := errors.New("db error")

	tests := []struct {
		name    string
		setup   func(*memory.PlaylistRepo) (core.PlaylistId, []core.TrackId)
		wantErr error
	}{
		{
			name: "valid reorder succeeds",
			setup: func(plRepo *memory.PlaylistRepo) (core.PlaylistId, []core.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				t1 := librarytest.NewTrackId()
				t2 := librarytest.NewTrackId()
				pl.Tracks = []core.PlaylistTrack{
					{TrackId: t1, Position: 0},
					{TrackId: t2, Position: 1},
				}
				plRepo.Seed(pl)
				return pl.ID, []core.TrackId{t2, t1}
			},
			wantErr: nil,
		},
		{
			name: "playlist not found returns ErrPlaylistNotFound",
			setup: func(plRepo *memory.PlaylistRepo) (core.PlaylistId, []core.TrackId) {
				return librarytest.NewPlaylistId(), []core.TrackId{}
			},
			wantErr: core.ErrPlaylistNotFound,
		},
		{
			name: "repo error propagates",
			setup: func(plRepo *memory.PlaylistRepo) (core.PlaylistId, []core.TrackId) {
				plRepo.ErrOnGetTrackOrder = errRepo
				return librarytest.NewPlaylistId(), []core.TrackId{}
			},
			wantErr: errRepo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plRepo := memory.NewPlaylistRepo()
			trRepo := memory.NewTrackRepo()
			playlistId, trackIds := tt.setup(plRepo)
			svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

			err := svc.Reorder(ctx, userId, playlistId, trackIds)

			librarytest.RefusedWith(t, err, tt.wantErr)
		})
	}
}

func TestPlaylistMembershipService_Reorder_RefusesAnOrderThatIsNotThePlaylist(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	first, second := librarytest.NewTrackId(), librarytest.NewTrackId()

	cases := []struct {
		name  string
		order []core.TrackId
	}{
		{"a member is missing", []core.TrackId{second}},
		{"an extra track is listed", []core.TrackId{second, first, librarytest.NewTrackId()}},
		{"a stranger replaces a member", []core.TrackId{second, librarytest.NewTrackId()}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plRepo := memory.NewPlaylistRepo()
			pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
			for _, id := range []core.TrackId{first, second} {
				if err := pl.AddTrack(id, clock.Now()); err != nil {
					t.Fatalf("seed AddTrack: %v", err)
				}
			}
			svc := shell.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)

			err := svc.Reorder(ctx, userId, pl.ID, tc.order)

			if !isValidationRejection(err) {
				t.Fatalf("error = %v, want a validation error", err)
			}
			want := []core.PlaylistTrack{{TrackId: first, Position: 0}, {TrackId: second, Position: 1}}
			if !reflect.DeepEqual(pl.Tracks, want) {
				t.Fatalf("tracks = %v, want the order left as %v", pl.Tracks, want)
			}
		})
	}
}

func TestPlaylistMembershipService_Reorder_AnUnknownPlaylistIsNotFoundWhateverTheOrder(t *testing.T) {
	svc := shell.MustNewPlaylistMembershipService(memory.NewPlaylistRepo(), memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)

	err := svc.Reorder(t.Context(), librarytest.UserId(), librarytest.NewPlaylistId(), []core.TrackId{librarytest.NewTrackId()})

	if !errors.Is(err, core.ErrPlaylistNotFound) {
		t.Fatalf("error = %v, want ErrPlaylistNotFound rather than a complaint about the order", err)
	}
}

type playlistEditedAfterRead struct {
	*memory.PlaylistRepo
	added core.TrackId
}

func (r *playlistEditedAfterRead) GetTrackOrder(ctx context.Context, playlistId core.PlaylistId, userId sharedids.UserId) ([]core.TrackId, bool, error) {
	ids, found, err := r.PlaylistRepo.GetTrackOrder(ctx, playlistId, userId)
	if err != nil || !found {
		return ids, found, errtest.Surface(err)
	}
	if _, err := r.RemoveTracks(ctx, userId, playlistId, ids[:1]); err != nil {
		return nil, false, errtest.Surface(err)
	}
	if err := r.AddTrack(ctx, userId, playlistId, r.added); err != nil {
		return nil, false, errtest.Surface(err)
	}
	return ids, true, nil
}

func TestPlaylistMembershipService_Reorder_RefusesAPlanInvalidatedAfterTheRead(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	plRepo := memory.NewPlaylistRepo()
	pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
	first, second, third := librarytest.NewTrackId(), librarytest.NewTrackId(), librarytest.NewTrackId()
	pl.Tracks = []core.PlaylistTrack{
		{TrackId: first, Position: 0},
		{TrackId: second, Position: 1},
		{TrackId: third, Position: 2},
	}
	plRepo.Seed(pl)
	racing := &playlistEditedAfterRead{PlaylistRepo: plRepo, added: librarytest.NewTrackId()}
	svc := shell.MustNewPlaylistMembershipService(racing, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)

	err := svc.Reorder(ctx, userId, pl.ID, []core.TrackId{third, second, first})

	if !errors.Is(err, core.ErrPlaylistChangedDuringReorder) {
		t.Fatalf("error = %v, want %v", err, core.ErrPlaylistChangedDuringReorder)
	}
	if !isValidationRejection(err) {
		t.Fatalf("error = %v, want a validation error the client can retry from", err)
	}
}

type ownerBlindReadRepo struct {
	*memory.PlaylistRepo
}

func (r ownerBlindReadRepo) Exists(_ context.Context, id core.PlaylistId, _ sharedids.UserId) (bool, error) {
	_, ok := r.Playlists[id.String()]
	return ok, nil
}

func (r ownerBlindReadRepo) GetTrackOrder(_ context.Context, id core.PlaylistId, _ sharedids.UserId) ([]core.TrackId, bool, error) {
	p, ok := r.Playlists[id.String()]
	if !ok {
		return nil, false, nil
	}
	ids := make([]core.TrackId, len(p.Tracks))
	for i, t := range p.Tracks {
		ids[i] = t.TrackId
	}
	return ids, true, nil
}

func wireStrings(v any) ([]string, bool) {
	items, ok := v.([]any)
	if !ok {
		return nil, false
	}
	out := make([]string, len(items))
	for i, item := range items {
		s, ok := item.(string)
		if !ok {
			return nil, false
		}
		out[i] = s
	}
	return out, true
}

type recordingPublisher struct{ types []string }

func (p *recordingPublisher) Publish(_ context.Context, _ sharedids.UserId, payload events.Payload) {
	p.types = append(p.types, string(payload.EventType()))
}

func TestPlaylistMembershipService_ForeignWriteRefusedBelowLoadCheck(t *testing.T) {
	ctx := t.Context()
	victim := librarytest.UserId()
	attacker := sharedids.NewUserId(uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"))

	cases := []struct {
		name string
		call func(*shell.PlaylistMembershipService, core.PlaylistId, []core.TrackId, core.TrackId) error
	}{
		{"AddTrack", func(s *shell.PlaylistMembershipService, pl core.PlaylistId, _ []core.TrackId, own core.TrackId) error {
			return s.AddTrack(ctx, attacker, pl, own)
		}},
		{"AddTracks", func(s *shell.PlaylistMembershipService, pl core.PlaylistId, _ []core.TrackId, own core.TrackId) error {
			_, err := s.AddTracks(ctx, attacker, pl, []core.TrackId{own})
			return errtest.Surface(err)
		}},
		{"RemoveTracks", func(s *shell.PlaylistMembershipService, pl core.PlaylistId, members []core.TrackId, _ core.TrackId) error {
			_, err := s.RemoveTracks(ctx, attacker, pl, members)
			return errtest.Surface(err)
		}},
		{"Reorder", func(s *shell.PlaylistMembershipService, pl core.PlaylistId, members []core.TrackId, _ core.TrackId) error {
			return s.Reorder(ctx, attacker, pl, []core.TrackId{members[1], members[0]})
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plRepo := memory.NewPlaylistRepo()
			trRepo := memory.NewTrackRepo()
			pl := librarytest.SeedPlaylist(t, plRepo, victim, "Victim's Playlist")
			members := []core.TrackId{librarytest.NewTrackId(), librarytest.NewTrackId()}
			addMembers(t, pl, members...)
			own := librarytest.SeedTrack(t, trRepo, attacker, "Attacker Track", "Artist", "Album")
			pub := &recordingPublisher{}
			svc := shell.MustNewPlaylistMembershipService(ownerBlindReadRepo{plRepo}, trRepo, pub, clock.Now)

			err := tc.call(svc, pl.ID, members, own.ID())

			if !errors.Is(err, core.ErrPlaylistNotFound) {
				t.Fatalf("%s by non-owner: err = %v, want ErrPlaylistNotFound", tc.name, err)
			}
			if len(plRepo.Added) != 0 || len(plRepo.Removed) != 0 {
				t.Fatalf("%s by non-owner persisted: added=%v removed=%v", tc.name, plRepo.Added, plRepo.Removed)
			}
			if len(pub.types) != 0 {
				t.Fatalf("%s by non-owner published events: %v", tc.name, pub.types)
			}
		})
	}
}

func TestPlaylistMembershipService_RemoveTracks_LogsThePlaylistAndTrack(t *testing.T) {
	logs := memory.CaptureAuditLogs(t)
	userId := librarytest.UserId()
	plRepo := memory.NewPlaylistRepo()
	pl := librarytest.SeedPlaylist(t, plRepo, userId, "Mix")
	a, b := librarytest.NewTrackId(), librarytest.NewTrackId()
	for _, id := range []core.TrackId{a, b} {
		if err := pl.AddTrack(id, clock.Now()); err != nil {
			t.Fatalf("seed track: %v", err)
		}
	}
	absent := librarytest.NewTrackId()

	svc := shell.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)
	n, err := svc.RemoveTracks(t.Context(), userId, pl.ID, []core.TrackId{a, absent, b})
	if err != nil || n != 2 {
		t.Fatalf("RemoveTracks = %d, %v; want 2, nil", n, err)
	}

	rec := logs.Find(t, "tracks removed from playlist")
	memory.AssertAttrs(t, rec, map[string]string{
		"playlist_id": pl.ID.String(),
		"removed":     "2",
		"requested":   "3",
	})
	ids := rec.Attrs["track_ids"]
	if !strings.Contains(ids, a.String()) || !strings.Contains(ids, b.String()) || strings.Contains(ids, absent.String()) {
		t.Errorf("track_ids = %q, want exactly the removed ids %s and %s", ids, a, b)
	}
}

func addMembers(t *testing.T, pl *core.Playlist, trackIds ...core.TrackId) {
	t.Helper()
	for _, id := range trackIds {
		if err := pl.AddTrack(id, clock.Now()); err != nil {
			t.Fatalf("seed AddTrack: %v", err)
		}
	}
}

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requirePublishedTrackIds(t *testing.T, payload map[string]any, want ...string) {
	t.Helper()
	ids, ok := wireStrings(payload["track_ids"])
	if !ok || !slices.Equal(ids, want) {
		t.Fatalf("track_ids = %v, want %v", payload["track_ids"], want)
	}
}

func TestPlaylistMembershipService_PublishesMutationEvents(t *testing.T) {
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	t.Run("reorder", func(t *testing.T) {
		pub := &memory.RecordingPlaylistPublisher{}
		plRepo := memory.NewPlaylistRepo()
		t1 := librarytest.Track(t, librarytest.WithUser(userId))
		t2 := librarytest.Track(t, librarytest.WithUser(userId))
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "PL")
		_ = pl.AddTrack(t1.ID(), clock.Now())
		_ = pl.AddTrack(t2.ID(), clock.Now())
		plRepo.SeedWithTracks(t, pl, []*core.Track{t1, t2})
		svc := shell.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), pub, clock.Now)

		requireNoError(t, svc.Reorder(ctx, userId, pl.ID, []core.TrackId{t2.ID(), t1.ID()}))
		p := pub.LastFields("playlist_reordered")
		if p == nil || p["playlist_id"] != pl.ID.String() {
			t.Fatalf("playlist_reordered payload = %v", p)
		}
		requirePublishedTrackIds(t, p, t2.ID().String(), t1.ID().String())
	})

	t.Run("add tracks names only the inserted tracks in request order", func(t *testing.T) {
		pub := &memory.RecordingPlaylistPublisher{}
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		member := librarytest.SeedTrack(t, trRepo, userId, "Member", "A", "")
		b := librarytest.SeedTrack(t, trRepo, userId, "B", "A", "")
		a := librarytest.SeedTrack(t, trRepo, userId, "A", "A", "")
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "PL")
		_ = pl.AddTrack(member.ID(), clock.Now())
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, pub, clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []core.TrackId{b.ID(), member.ID(), a.ID(), b.ID()}, 2)
		requirePublishedTrackIds(t, pub.LastFields("tracks_added_to_playlist"), b.ID().String(), a.ID().String())
	})

	t.Run("remove tracks names only the removed tracks in request order", func(t *testing.T) {
		pub := &memory.RecordingPlaylistPublisher{}
		plRepo := memory.NewPlaylistRepo()
		first, second, third := librarytest.NewTrackId(), librarytest.NewTrackId(), librarytest.NewTrackId()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "PL")
		for _, id := range []core.TrackId{first, second, third} {
			_ = pl.AddTrack(id, clock.Now())
		}
		svc := shell.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), pub, clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []core.TrackId{third, librarytest.NewTrackId(), first, third}, 2)
		requirePublishedTrackIds(t, pub.LastFields("tracks_removed_from_playlist"), third.String(), first.String())
	})

	t.Run("no-op membership writes publish nothing", func(t *testing.T) {
		pub := &memory.RecordingPlaylistPublisher{}
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		member := librarytest.SeedTrack(t, trRepo, userId, "Member", "A", "")
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "PL")
		_ = pl.AddTrack(member.ID(), clock.Now())
		svc := shell.MustNewPlaylistMembershipService(plRepo, trRepo, pub, clock.Now)

		_ = svc.AddTrack(ctx, userId, pl.ID, member.ID())
		_, _ = svc.AddTracks(ctx, userId, pl.ID, []core.TrackId{member.ID()})
		_, _ = svc.RemoveTracks(ctx, userId, pl.ID, []core.TrackId{librarytest.NewTrackId()})

		if len(pub.Events) != 0 {
			t.Fatalf("no-op writes published %v", pub.Events)
		}
	})
}
