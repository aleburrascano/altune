package service_test

import (
	"altune/go-api/internal/library/internal/adapters/memory"
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/internal/service"
	"altune/go-api/internal/library/librarytest"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/errtest"
	"altune/go-api/internal/shared/events"
	sharedids "altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/timingtest"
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
		make func() (*service.PlaylistMembershipService, error)
		want error
	}{
		{"playlist repository", func() (*service.PlaylistMembershipService, error) {
			return service.NewPlaylistMembershipService(nil, tracks, pub, clock.Now)
		}, domain.ErrPlaylistCollaboratorRequired},
		{"track lookup", func() (*service.PlaylistMembershipService, error) {
			return service.NewPlaylistMembershipService(repo, nil, pub, clock.Now)
		}, domain.ErrPlaylistCollaboratorRequired},
		{"events", func() (*service.PlaylistMembershipService, error) {
			return service.NewPlaylistMembershipService(repo, tracks, nil, clock.Now)
		}, domain.ErrPlaylistCollaboratorRequired},
		{"clock", func() (*service.PlaylistMembershipService, error) {
			return service.NewPlaylistMembershipService(repo, tracks, pub, nil)
		}, domain.ErrPlaylistClockRequired},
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
		service.MustNewPlaylistMembershipService(memory.NewPlaylistRepo(), memory.NewTrackRepo(), events.NoopPublisher(), nil)
	})
}

func TestPlaylistMembershipService_AddTrack(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	errRepo := errors.New("db error")

	tests := []struct {
		name    string
		setup   func(*memory.PlaylistRepo, *memory.TrackRepo) (domain.PlaylistId, domain.TrackId)
		wantErr error
	}{
		{
			name: "track added to playlist",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (domain.PlaylistId, domain.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
				return pl.ID, track.ID()
			},
		},
		{
			name: "playlist not found returns ErrPlaylistNotFound",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (domain.PlaylistId, domain.TrackId) {
				track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
				return librarytest.NewPlaylistId(), track.ID()
			},
			wantErr: domain.ErrPlaylistNotFound,
		},
		{
			name: "track not found returns ErrTrackNotFound",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (domain.PlaylistId, domain.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				return pl.ID, librarytest.NewTrackId()
			},
			wantErr: domain.ErrTrackNotFound,
		},
		{
			name: "track deleted before the insert returns ErrTrackNotFound",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (domain.PlaylistId, domain.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
				plRepo.ErrOnAddTrack = domain.ErrTrackMissing
				return pl.ID, track.ID()
			},
			wantErr: domain.ErrTrackNotFound,
		},
		{
			name: "track already in playlist returns ErrTrackAlreadyInPlaylist",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (domain.PlaylistId, domain.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
				_ = pl.AddTrack(track.ID(), clock.Now())
				return pl.ID, track.ID()
			},
			wantErr: domain.ErrTrackAlreadyInPlaylist,
		},
		{
			name: "repo error propagates",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (domain.PlaylistId, domain.TrackId) {
				plRepo.ErrOnHolding = errRepo
				return librarytest.NewPlaylistId(), librarytest.NewTrackId()
			},
			wantErr: errRepo,
		},
		{
			name: "never loads the playlist's track list",
			setup: func(plRepo *memory.PlaylistRepo, trRepo *memory.TrackRepo) (domain.PlaylistId, domain.TrackId) {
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
			svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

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
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []domain.TrackId{first.ID(), second.ID()}, 2)
		requirePersisted(t, plRepo, domain.PlaylistTrack{TrackId: first.ID(), Position: 0}, domain.PlaylistTrack{TrackId: second.ID(), Position: 1})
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
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []domain.TrackId{fresh.ID()}, 1)
		requirePersisted(t, plRepo, domain.PlaylistTrack{TrackId: fresh.ID(), Position: 1})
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
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []domain.TrackId{existing.ID(), fresh.ID()}, 1)
		requirePersisted(t, plRepo, domain.PlaylistTrack{TrackId: fresh.ID(), Position: 1})
	})

	t.Run("skips a duplicate inside one request", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		track := librarytest.SeedTrack(t, trRepo, userId, "Repeated", "Artist", "Album")
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []domain.TrackId{track.ID(), track.ID()}, 1)
	})

	t.Run("skips a track the user does not own", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		owned := librarytest.SeedTrack(t, trRepo, userId, "Owned", "Artist", "Album")
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []domain.TrackId{owned.ID(), librarytest.NewTrackId()}, 1)
		requirePersisted(t, plRepo, domain.PlaylistTrack{TrackId: owned.ID(), Position: 0})
	})

	t.Run("does not touch the repository when nothing is addable", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		plRepo.ErrOnAddTracks = errRepo
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []domain.TrackId{librarytest.NewTrackId()}, 0)
	})

	t.Run("takes a batch at the cap and rejects one past it", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		svc := service.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)

		assertBatchCap(t, func(ids []domain.TrackId) error {
			_, err := svc.AddTracks(ctx, userId, pl.ID, ids)
			return errtest.Surface(err)
		})
	})

	t.Run("playlist not found returns ErrPlaylistNotFound", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.AddTracks(ctx, userId, librarytest.NewPlaylistId(), []domain.TrackId{librarytest.NewTrackId()})

		requireErrorIs(t, err, domain.ErrPlaylistNotFound)
	})

	t.Run("repo error propagates", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
		plRepo.ErrOnAddTracks = errRepo
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.AddTracks(ctx, userId, pl.ID, []domain.TrackId{track.ID()})

		requireErrorIs(t, err, errRepo)
	})

	t.Run("a track deleted before the insert returns ErrTrackNotFound", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
		plRepo.ErrOnAddTracks = domain.ErrTrackMissing
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.AddTracks(ctx, userId, pl.ID, []domain.TrackId{track.ID()})

		requireErrorIs(t, err, domain.ErrTrackNotFound)
	})
}

func requireAdded(ctx context.Context, t *testing.T, svc *service.PlaylistMembershipService, userId sharedids.UserId, playlistId domain.PlaylistId, tracks []domain.TrackId, want int) {
	t.Helper()
	added, err := svc.AddTracks(ctx, userId, playlistId, tracks)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if added != want {
		t.Fatalf("added = %d, want %d", added, want)
	}
}

func requirePersisted(t *testing.T, plRepo *memory.PlaylistRepo, want ...domain.PlaylistTrack) {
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

func freshTrackIds(n int) []domain.TrackId {
	ids := make([]domain.TrackId, n)
	for i := range ids {
		ids[i] = librarytest.NewTrackId()
	}
	return ids
}

func isValidationRejection(err error) bool {
	var invalid *domain.ValidationError
	return errors.As(err, &invalid)
}

func assertBatchCap(t *testing.T, call func([]domain.TrackId) error) {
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
	if !errors.Is(err, domain.ErrPlaylistFull) {
		t.Fatalf("error = %v, want ErrPlaylistFull", err)
	}
	if err.Error() != domain.ErrPlaylistFull.Error() {
		t.Fatalf("detail = %q, want %q", err.Error(), domain.ErrPlaylistFull.Error())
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
		plRepo.ErrOnAddTrack = domain.ErrPlaylistFull
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		err := svc.AddTrack(ctx, userId, pl.ID, track.ID())

		assertPlaylistFull(t, err)
	})

	t.Run("AddTracks", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
		plRepo.ErrOnAddTracks = domain.ErrPlaylistFull
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.AddTracks(ctx, userId, pl.ID, []domain.TrackId{track.ID()})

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
	svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

	err := svc.AddTrack(ctx, userId, pl.ID, track.ID())

	if !errors.Is(err, domain.ErrTrackAlreadyInPlaylist) || err.Error() != domain.ErrTrackAlreadyInPlaylist.Error() {
		t.Fatalf("error = %v, want the bare ErrTrackAlreadyInPlaylist", err)
	}
}

func fillPlaylist(pl *domain.Playlist, n int) {
	for i := range n {
		pl.Tracks = append(pl.Tracks, domain.PlaylistTrack{TrackId: librarytest.NewTrackId(), Position: i})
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
		fillPlaylist(pl, domain.MaxPlaylistTracks)
		track := librarytest.SeedTrack(t, trRepo, userId, "Track", "Artist", "Album")
		plRepo.ErrOnAddTrack = errWritten
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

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
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireErrorIs(t, svc.AddTrack(ctx, userId, pl.ID, track.ID()), domain.ErrTrackAlreadyInPlaylist)
	})

	t.Run("AddTracks of a batch that would pass the cap", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "Nearly full")
		fillPlaylist(pl, domain.MaxPlaylistTracks-1)
		first := librarytest.SeedTrack(t, trRepo, userId, "First", "Artist", "Album")
		second := librarytest.SeedTrack(t, trRepo, userId, "Second", "Artist", "Album")
		plRepo.ErrOnAddTracks = errWritten
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.AddTracks(ctx, userId, pl.ID, []domain.TrackId{first.ID(), second.ID()})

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
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []domain.TrackId{track.ID()}, 0)
	})
}

type addTracksRecorder struct {
	*memory.PlaylistRepo
	asked [][]domain.TrackId
}

func (r *addTracksRecorder) AddTracks(ctx context.Context, userId sharedids.UserId, playlistId domain.PlaylistId, trackIds []domain.TrackId) ([]domain.TrackId, error) {
	r.asked = append(r.asked, append([]domain.TrackId(nil), trackIds...))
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
	svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

	added, err := svc.AddTracks(ctx, userId, pl.ID, []domain.TrackId{a.ID(), b.ID(), a.ID(), b.ID()})
	if err != nil {
		t.Fatalf("AddTracks: %v", err)
	}
	if added != 2 {
		t.Fatalf("added = %d, want 2", added)
	}
	want := [][]domain.TrackId{{a.ID(), b.ID()}}
	if !reflect.DeepEqual(plRepo.asked, want) {
		t.Fatalf("repository asked to add %v, want %v: each track once, in request order", plRepo.asked, want)
	}
}

func TestPlaylistMembershipService_RemoveTrack(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	errRepo := errors.New("db error")

	tests := []struct {
		name    string
		setup   func(*memory.PlaylistRepo) (domain.PlaylistId, domain.TrackId)
		wantErr error
	}{
		{
			name: "track removed from playlist",
			setup: func(plRepo *memory.PlaylistRepo) (domain.PlaylistId, domain.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				trackId := librarytest.NewTrackId()
				return pl.ID, trackId
			},
			wantErr: nil,
		},
		{
			name: "playlist not found returns ErrPlaylistNotFound",
			setup: func(plRepo *memory.PlaylistRepo) (domain.PlaylistId, domain.TrackId) {
				return librarytest.NewPlaylistId(), librarytest.NewTrackId()
			},
			wantErr: domain.ErrPlaylistNotFound,
		},
		{
			name: "repo error propagates",
			setup: func(plRepo *memory.PlaylistRepo) (domain.PlaylistId, domain.TrackId) {
				plRepo.ErrOnRemoveTrack = errRepo
				return librarytest.NewPlaylistId(), librarytest.NewTrackId()
			},
			wantErr: errRepo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plRepo := memory.NewPlaylistRepo()
			trRepo := memory.NewTrackRepo()
			playlistId, trackId := tt.setup(plRepo)
			svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

			err := svc.RemoveTrack(ctx, userId, playlistId, trackId)

			librarytest.RefusedWith(t, err, tt.wantErr)
		})
	}
}

func TestPlaylistMembershipService_RemoveTracks(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	errRepo := errors.New("db error")

	seedPlaylistWithTracks := func(t *testing.T, plRepo *memory.PlaylistRepo, trackIds ...domain.TrackId) *domain.Playlist {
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
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []domain.TrackId{first, third}, 2)
		if !reflect.DeepEqual(plRepo.Removed, []domain.TrackId{first, third}) {
			t.Fatalf("persisted = %v, want %v", plRepo.Removed, []domain.TrackId{first, third})
		}
	})

	t.Run("leaves the surviving tracks at contiguous positions", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		first, second, third := librarytest.NewTrackId(), librarytest.NewTrackId(), librarytest.NewTrackId()
		pl := seedPlaylistWithTracks(t, plRepo, first, second, third)
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []domain.TrackId{first}, 1)

		want := []domain.PlaylistTrack{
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
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []domain.TrackId{member, librarytest.NewTrackId()}, 1)
	})

	t.Run("removes nothing and reports zero when nothing was a member", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		member := librarytest.NewTrackId()
		pl := seedPlaylistWithTracks(t, plRepo, member)
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []domain.TrackId{librarytest.NewTrackId()}, 0)
		if len(plRepo.Removed) != 0 {
			t.Fatalf("persisted %v, want nothing removed", plRepo.Removed)
		}
		if want := []domain.PlaylistTrack{{TrackId: member, Position: 0}}; !reflect.DeepEqual(pl.Tracks, want) {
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
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []domain.TrackId{first}, 1)
		requireNoError(t, svc.RemoveTrack(ctx, userId, pl.ID, second))
		if len(pl.Tracks) != 0 {
			t.Fatalf("tracks = %v, want none", pl.Tracks)
		}
	})

	t.Run("takes a batch at the cap and rejects one past it", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
		svc := service.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)

		assertBatchCap(t, func(ids []domain.TrackId) error {
			_, err := svc.RemoveTracks(ctx, userId, pl.ID, ids)
			return errtest.Surface(err)
		})
	})

	t.Run("playlist not found returns ErrPlaylistNotFound", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.RemoveTracks(ctx, userId, librarytest.NewPlaylistId(), []domain.TrackId{librarytest.NewTrackId()})

		requireErrorIs(t, err, domain.ErrPlaylistNotFound)
	})

	t.Run("repo error propagates", func(t *testing.T) {
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		member := librarytest.NewTrackId()
		pl := seedPlaylistWithTracks(t, plRepo, member)
		plRepo.ErrOnRemoveTracks = errRepo
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

		_, err := svc.RemoveTracks(ctx, userId, pl.ID, []domain.TrackId{member})

		requireErrorIs(t, err, errRepo)
	})
}

func requireRemoved(ctx context.Context, t *testing.T, svc *service.PlaylistMembershipService, userId sharedids.UserId, playlistId domain.PlaylistId, tracks []domain.TrackId, want int) {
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
		setup   func(*memory.PlaylistRepo) (domain.PlaylistId, []domain.TrackId)
		wantErr error
	}{
		{
			name: "valid reorder succeeds",
			setup: func(plRepo *memory.PlaylistRepo) (domain.PlaylistId, []domain.TrackId) {
				pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
				t1 := librarytest.NewTrackId()
				t2 := librarytest.NewTrackId()
				pl.Tracks = []domain.PlaylistTrack{
					{TrackId: t1, Position: 0},
					{TrackId: t2, Position: 1},
				}
				plRepo.Seed(pl)
				return pl.ID, []domain.TrackId{t2, t1}
			},
			wantErr: nil,
		},
		{
			name: "playlist not found returns ErrPlaylistNotFound",
			setup: func(plRepo *memory.PlaylistRepo) (domain.PlaylistId, []domain.TrackId) {
				return librarytest.NewPlaylistId(), []domain.TrackId{}
			},
			wantErr: domain.ErrPlaylistNotFound,
		},
		{
			name: "repo error propagates",
			setup: func(plRepo *memory.PlaylistRepo) (domain.PlaylistId, []domain.TrackId) {
				plRepo.ErrOnGetTrackOrder = errRepo
				return librarytest.NewPlaylistId(), []domain.TrackId{}
			},
			wantErr: errRepo,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plRepo := memory.NewPlaylistRepo()
			trRepo := memory.NewTrackRepo()
			playlistId, trackIds := tt.setup(plRepo)
			svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now)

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
		order []domain.TrackId
	}{
		{"a member is missing", []domain.TrackId{second}},
		{"an extra track is listed", []domain.TrackId{second, first, librarytest.NewTrackId()}},
		{"a stranger replaces a member", []domain.TrackId{second, librarytest.NewTrackId()}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plRepo := memory.NewPlaylistRepo()
			pl := librarytest.SeedPlaylist(t, plRepo, userId, "My Playlist")
			for _, id := range []domain.TrackId{first, second} {
				if err := pl.AddTrack(id, clock.Now()); err != nil {
					t.Fatalf("seed AddTrack: %v", err)
				}
			}
			svc := service.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)

			err := svc.Reorder(ctx, userId, pl.ID, tc.order)

			if !isValidationRejection(err) {
				t.Fatalf("error = %v, want a validation error", err)
			}
			want := []domain.PlaylistTrack{{TrackId: first, Position: 0}, {TrackId: second, Position: 1}}
			if !reflect.DeepEqual(pl.Tracks, want) {
				t.Fatalf("tracks = %v, want the order left as %v", pl.Tracks, want)
			}
		})
	}
}

func TestPlaylistMembershipService_Reorder_AnUnknownPlaylistIsNotFoundWhateverTheOrder(t *testing.T) {
	svc := service.MustNewPlaylistMembershipService(memory.NewPlaylistRepo(), memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)

	err := svc.Reorder(t.Context(), librarytest.UserId(), librarytest.NewPlaylistId(), []domain.TrackId{librarytest.NewTrackId()})

	if !errors.Is(err, domain.ErrPlaylistNotFound) {
		t.Fatalf("error = %v, want ErrPlaylistNotFound rather than a complaint about the order", err)
	}
}

type playlistEditedAfterRead struct {
	*memory.PlaylistRepo
	added domain.TrackId
}

func (r *playlistEditedAfterRead) GetTrackOrder(ctx context.Context, playlistId domain.PlaylistId, userId sharedids.UserId) ([]domain.TrackId, bool, error) {
	ids, found, err := r.PlaylistRepo.GetTrackOrder(ctx, playlistId, userId)
	if err != nil || !found {
		return ids, found, errtest.Surface(err)
	}
	if _, err := r.RemoveTrack(ctx, userId, playlistId, ids[0]); err != nil {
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
	pl.Tracks = []domain.PlaylistTrack{
		{TrackId: first, Position: 0},
		{TrackId: second, Position: 1},
		{TrackId: third, Position: 2},
	}
	plRepo.Seed(pl)
	racing := &playlistEditedAfterRead{PlaylistRepo: plRepo, added: librarytest.NewTrackId()}
	svc := service.MustNewPlaylistMembershipService(racing, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)

	err := svc.Reorder(ctx, userId, pl.ID, []domain.TrackId{third, second, first})

	if !errors.Is(err, domain.ErrPlaylistChangedDuringReorder) {
		t.Fatalf("error = %v, want %v", err, domain.ErrPlaylistChangedDuringReorder)
	}
	if !isValidationRejection(err) {
		t.Fatalf("error = %v, want a validation error the client can retry from", err)
	}
}

type ownerBlindReadRepo struct {
	*memory.PlaylistRepo
}

func (r ownerBlindReadRepo) Exists(_ context.Context, id domain.PlaylistId, _ sharedids.UserId) (bool, error) {
	_, ok := r.Playlists[id.String()]
	return ok, nil
}

func (r ownerBlindReadRepo) GetTrackOrder(_ context.Context, id domain.PlaylistId, _ sharedids.UserId) ([]domain.TrackId, bool, error) {
	p, ok := r.Playlists[id.String()]
	if !ok {
		return nil, false, nil
	}
	ids := make([]domain.TrackId, len(p.Tracks))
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
		call func(*service.PlaylistMembershipService, domain.PlaylistId, []domain.TrackId, domain.TrackId) error
	}{
		{"AddTrack", func(s *service.PlaylistMembershipService, pl domain.PlaylistId, _ []domain.TrackId, own domain.TrackId) error {
			return s.AddTrack(ctx, attacker, pl, own)
		}},
		{"AddTracks", func(s *service.PlaylistMembershipService, pl domain.PlaylistId, _ []domain.TrackId, own domain.TrackId) error {
			_, err := s.AddTracks(ctx, attacker, pl, []domain.TrackId{own})
			return errtest.Surface(err)
		}},
		{"RemoveTrack", func(s *service.PlaylistMembershipService, pl domain.PlaylistId, members []domain.TrackId, _ domain.TrackId) error {
			return s.RemoveTrack(ctx, attacker, pl, members[0])
		}},
		{"RemoveTracks", func(s *service.PlaylistMembershipService, pl domain.PlaylistId, members []domain.TrackId, _ domain.TrackId) error {
			_, err := s.RemoveTracks(ctx, attacker, pl, members)
			return errtest.Surface(err)
		}},
		{"Reorder", func(s *service.PlaylistMembershipService, pl domain.PlaylistId, members []domain.TrackId, _ domain.TrackId) error {
			return s.Reorder(ctx, attacker, pl, []domain.TrackId{members[1], members[0]})
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plRepo := memory.NewPlaylistRepo()
			trRepo := memory.NewTrackRepo()
			pl := librarytest.SeedPlaylist(t, plRepo, victim, "Victim's Playlist")
			members := []domain.TrackId{librarytest.NewTrackId(), librarytest.NewTrackId()}
			addMembers(t, pl, members...)
			own := librarytest.SeedTrack(t, trRepo, attacker, "Attacker Track", "Artist", "Album")
			pub := &recordingPublisher{}
			svc := service.MustNewPlaylistMembershipService(ownerBlindReadRepo{plRepo}, trRepo, pub, clock.Now)

			err := tc.call(svc, pl.ID, members, own.ID())

			if !errors.Is(err, domain.ErrPlaylistNotFound) {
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

func TestPlaylistMembershipService_RemoveTrack_LogsThePlaylistAndTrack(t *testing.T) {
	logs := memory.CaptureAuditLogs(t)
	userId := librarytest.UserId()
	plRepo := memory.NewPlaylistRepo()
	pl := librarytest.SeedPlaylist(t, plRepo, userId, "Mix")
	trackId := librarytest.NewTrackId()
	if err := pl.AddTrack(trackId, clock.Now()); err != nil {
		t.Fatalf("seed track: %v", err)
	}

	svc := service.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)
	if err := svc.RemoveTrack(t.Context(), userId, pl.ID, trackId); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	memory.AssertAttrs(t, logs.Find(t, "track removed from playlist"), map[string]string{
		"playlist_id": pl.ID.String(),
		"track_id":    trackId.String(),
	})
}

func TestPlaylistMembershipService_RemoveTracks_LogsThePlaylistAndTrack(t *testing.T) {
	logs := memory.CaptureAuditLogs(t)
	userId := librarytest.UserId()
	plRepo := memory.NewPlaylistRepo()
	pl := librarytest.SeedPlaylist(t, plRepo, userId, "Mix")
	a, b := librarytest.NewTrackId(), librarytest.NewTrackId()
	for _, id := range []domain.TrackId{a, b} {
		if err := pl.AddTrack(id, clock.Now()); err != nil {
			t.Fatalf("seed track: %v", err)
		}
	}
	absent := librarytest.NewTrackId()

	svc := service.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now)
	n, err := svc.RemoveTracks(t.Context(), userId, pl.ID, []domain.TrackId{a, absent, b})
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

func addMembers(t *testing.T, pl *domain.Playlist, trackIds ...domain.TrackId) {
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

	t.Run("remove track", func(t *testing.T) {
		pub := &memory.RecordingPlaylistPublisher{}
		plRepo := memory.NewPlaylistRepo()
		track := librarytest.Track(t, librarytest.WithUser(userId))
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "PL")
		_ = pl.AddTrack(track.ID(), clock.Now())
		plRepo.SeedWithTracks(t, pl, []*domain.Track{track})
		svc := service.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), pub, clock.Now)

		requireNoError(t, svc.RemoveTrack(ctx, userId, pl.ID, track.ID()))
		p := pub.LastFields("track_removed_from_playlist")
		if p == nil || p["playlist_id"] != pl.ID.String() || p["track_id"] != track.ID().String() {
			t.Fatalf("track_removed_from_playlist payload = %v", p)
		}
	})

	t.Run("reorder", func(t *testing.T) {
		pub := &memory.RecordingPlaylistPublisher{}
		plRepo := memory.NewPlaylistRepo()
		t1 := librarytest.Track(t, librarytest.WithUser(userId))
		t2 := librarytest.Track(t, librarytest.WithUser(userId))
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "PL")
		_ = pl.AddTrack(t1.ID(), clock.Now())
		_ = pl.AddTrack(t2.ID(), clock.Now())
		plRepo.SeedWithTracks(t, pl, []*domain.Track{t1, t2})
		svc := service.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), pub, clock.Now)

		requireNoError(t, svc.Reorder(ctx, userId, pl.ID, []domain.TrackId{t2.ID(), t1.ID()}))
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
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, pub, clock.Now)

		requireAdded(ctx, t, svc, userId, pl.ID, []domain.TrackId{b.ID(), member.ID(), a.ID(), b.ID()}, 2)
		requirePublishedTrackIds(t, pub.LastFields("tracks_added_to_playlist"), b.ID().String(), a.ID().String())
	})

	t.Run("remove tracks names only the removed tracks in request order", func(t *testing.T) {
		pub := &memory.RecordingPlaylistPublisher{}
		plRepo := memory.NewPlaylistRepo()
		first, second, third := librarytest.NewTrackId(), librarytest.NewTrackId(), librarytest.NewTrackId()
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "PL")
		for _, id := range []domain.TrackId{first, second, third} {
			_ = pl.AddTrack(id, clock.Now())
		}
		svc := service.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), pub, clock.Now)

		requireRemoved(ctx, t, svc, userId, pl.ID, []domain.TrackId{third, librarytest.NewTrackId(), first, third}, 2)
		requirePublishedTrackIds(t, pub.LastFields("tracks_removed_from_playlist"), third.String(), first.String())
	})

	t.Run("no-op membership writes publish nothing", func(t *testing.T) {
		pub := &memory.RecordingPlaylistPublisher{}
		plRepo := memory.NewPlaylistRepo()
		trRepo := memory.NewTrackRepo()
		member := librarytest.SeedTrack(t, trRepo, userId, "Member", "A", "")
		pl := librarytest.SeedPlaylist(t, plRepo, userId, "PL")
		_ = pl.AddTrack(member.ID(), clock.Now())
		svc := service.MustNewPlaylistMembershipService(plRepo, trRepo, pub, clock.Now)

		_ = svc.AddTrack(ctx, userId, pl.ID, member.ID())
		_, _ = svc.AddTracks(ctx, userId, pl.ID, []domain.TrackId{member.ID()})
		_ = svc.RemoveTrack(ctx, userId, pl.ID, librarytest.NewTrackId())
		_, _ = svc.RemoveTracks(ctx, userId, pl.ID, []domain.TrackId{librarytest.NewTrackId()})

		if len(pub.Events) != 0 {
			t.Fatalf("no-op writes published %v", pub.Events)
		}
	})
}
