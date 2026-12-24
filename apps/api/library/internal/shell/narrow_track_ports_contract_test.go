package shell_test

import (
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/adapters/storage"
	"altune/api/library/internal/core"
	"altune/api/library/internal/ports"
	"altune/api/library/internal/shell"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"testing"
)

type stubAdder struct{}

func (stubAdder) Add(context.Context, *core.Track) (*core.Track, bool, error) {
	return nil, false, nil
}

type stubGetter struct{ track *core.Track }

func (g stubGetter) GetByID(context.Context, core.TrackId, ids.UserId) (*core.Track, error) {
	return g.track, nil
}

type stubBatchGetter struct{}

func (stubBatchGetter) ListByIDs(context.Context, ids.UserId, []core.TrackId) ([]*core.Track, error) {
	return nil, nil
}

type stubLister struct{}

func (stubLister) ListForUser(context.Context, ids.UserId, int, int) ([]*core.Track, int, error) {
	return nil, 0, nil
}

type stubCounter struct{ held int }

func (c stubCounter) CountForUser(context.Context, ids.UserId, int) (int, error) {
	return c.held, nil
}

type stubUpdater struct{}

func (stubUpdater) Update(context.Context, *core.Track, int) error { return nil }

type stubDeleter struct{ deleted bool }

func (d stubDeleter) Delete(context.Context, core.TrackId, ids.UserId) (bool, *string, error) {
	return d.deleted, nil, nil
}

type stubAudioRefLookup struct{}

func (stubAudioRefLookup) AudioRefInUse(context.Context, string, core.TrackId) (bool, error) {
	return false, nil
}

func TestServicesDependOnNarrowTrackPorts(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	store := memory.NewAudioStore()
	want := librarytest.RestoreTrack(librarytest.TrackSnapshot{Title: "Narrow"})

	got, err := shell.NewGetTrackStatusService(stubGetter{track: want}, memory.NewTrackFacts(), memory.NewDownloadAttempts()).Execute(ctx, userId, librarytest.NewTrackId())
	if err != nil || got != want {
		t.Fatalf("GetTrackStatus via getter-only port = (%v, %v), want the stub's track", got, err)
	}
	if err := shell.NewDeleteTrackService(struct {
		stubDeleter
		stubAudioRefLookup
	}{stubDeleter: stubDeleter{deleted: true}}, store, events.NoopPublisher(), &memory.Metrics{}, memory.NewOrphanedAudioQueue(memory.NewTrackRepo(), clock.Now)).Execute(ctx, userId, librarytest.NewTrackId()); err != nil {
		t.Fatalf("DeleteTrack via deleter-only port: %v", err)
	}
	if _, err := shell.NewSetTrackNumberService(struct {
		stubGetter
		stubUpdater
	}{stubGetter: stubGetter{track: want}}).Execute(ctx, userId, librarytest.NewTrackId(), 7); err != nil {
		t.Fatalf("SetTrackNumber via getter and updater ports: %v", err)
	}

	_ = shell.MustNewAddTrackService(struct {
		stubAdder
		stubCounter
		stubUpdater
	}{}, memory.NewTrackEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real)
	_ = shell.MustNewAudioURLService(stubBatchGetter{}, storage.NoAudioLinks{}, clock.Now, &librarytest.Metrics{})
	_ = shell.MustNewBackfillFeaturedService(stubLister{}, nil, nil, clock.Now, shell.BackfillSettings{})
	_ = shell.NewStreamTrackService(struct {
		stubGetter
		stubUpdater
	}{}, store, &memory.Scheduler{}, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now)
	_ = shell.MustNewPlaylistMembershipService(memory.NewPlaylistRepo(), struct {
		stubGetter
		stubBatchGetter
	}{}, events.NoopPublisher(), clock.Now)
}

func TestHotPaths_ClassifyTransientDBFailures(t *testing.T) {
	userId := librarytest.UserId()
	cause := context.DeadlineExceeded
	transient := fmt.Errorf("%w: %w", core.ErrDBTransient, cause)
	permanent := errors.New("relation \"tracks\" does not exist")

	paths := []struct {
		name string
		call func(repo *memory.TrackRepo) error
	}{
		{"stream", func(repo *memory.TrackRepo) error {
			_, err := shell.NewStreamTrackService(repo, memory.NewAudioStore(), &memory.Scheduler{}, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now).Execute(t.Context(), userId, librarytest.NewTrackId())
			return errtest.Surface(err)
		}},
		{"recover", func(repo *memory.TrackRepo) error {
			return shell.NewStreamTrackService(repo, memory.NewAudioStore(), &memory.Scheduler{}, &librarytest.Metrics{}, shell.AlwaysEnabled, clock.Now).RecoverIfMissing(t.Context(), userId, librarytest.NewTrackId())
		}},
		{"status", func(repo *memory.TrackRepo) error {
			_, err := shell.NewGetTrackStatusService(repo, memory.NewTrackFacts(), memory.NewDownloadAttempts()).Execute(t.Context(), userId, librarytest.NewTrackId())
			return errtest.Surface(err)
		}},
	}
	for _, p := range paths {
		t.Run(p.name+"/transient is a retryable 503", func(t *testing.T) {
			repo := memory.NewTrackRepo()
			repo.ErrOnGetBy = transient
			err := p.call(repo)
			if !errors.Is(err, core.ErrCatalogTemporarilyUnavailable) {
				t.Fatalf("err = %v, want ErrCatalogTemporarilyUnavailable", err)
			}
		})
		t.Run(p.name+"/permanent stays a 500", func(t *testing.T) {
			repo := memory.NewTrackRepo()
			repo.ErrOnGetBy = permanent
			err := p.call(repo)
			if errors.Is(err, core.ErrCatalogTemporarilyUnavailable) {
				t.Fatalf("permanent failure classified transient: %v", err)
			}
			if !errors.Is(err, permanent) {
				t.Errorf("err = %v lost the original error", err)
			}
		})
	}
}

type lensErrRepo struct {
	ports.LibraryViewRepository
	err error
}

func (l lensErrRepo) ListAlbumsForUser(context.Context, ids.UserId, core.LibraryQuery) ([]core.AlbumGroup, error) {
	return nil, l.err
}

func (l lensErrRepo) ListArtistsForUser(context.Context, ids.UserId, core.LibraryQuery) ([]core.ArtistGroup, error) {
	return nil, l.err
}

func TestPlaylistAndLibraryPaths_ClassifyTransientDBFailures(t *testing.T) {
	ctx := t.Context()
	userId := librarytest.UserId()
	playlistId := librarytest.NewPlaylistId()
	cause := context.DeadlineExceeded
	transient := fmt.Errorf("%w: %w", core.ErrDBTransient, cause)
	permanent := errors.New("relation \"playlists\" does not exist")
	fa := core.NewFeaturedArtistIdentityOnly("SZA", "", 0)

	paths := []struct {
		name string
		call func(injected error) error
	}{
		{"playlist list", func(e error) error {
			repo := memory.NewPlaylistRepo()
			repo.ErrOnList = e
			_, err := shell.MustNewPlaylistLifecycleService(repo, events.NoopPublisher(), clock.Now, ids.Real).List(ctx, userId, core.PlaylistSortRecent, "", 10, 0)
			return errtest.Surface(err)
		}},
		{"playlist get", func(e error) error {
			repo := memory.NewPlaylistRepo()
			repo.ErrOnGetWithTracks = e
			_, _, err := shell.MustNewPlaylistLifecycleService(repo, events.NoopPublisher(), clock.Now, ids.Real).Get(ctx, userId, playlistId)
			return errtest.Surface(err)
		}},
		{"playlist rename write", func(e error) error {
			repo := memory.NewPlaylistRepo()
			p := librarytest.SeedPlaylist(t, repo, userId, "before")
			repo.ErrOnUpdate = e
			_, _, err := shell.MustNewPlaylistLifecycleService(repo, events.NoopPublisher(), clock.Now, ids.Real).Rename(ctx, userId, p.ID, "after")
			return errtest.Surface(err)
		}},
		{"membership add track", func(e error) error {
			plRepo := memory.NewPlaylistRepo()
			p := librarytest.SeedPlaylist(t, plRepo, userId, "mine")
			trRepo := memory.NewTrackRepo()
			track := librarytest.SeedTrack(t, trRepo, userId, "T", "A", "B")
			plRepo.ErrOnAddTrack = e
			return shell.MustNewPlaylistMembershipService(plRepo, trRepo, events.NoopPublisher(), clock.Now).AddTrack(ctx, userId, p.ID, track.ID())
		}},
		{"membership reorder", func(e error) error {
			plRepo := memory.NewPlaylistRepo()
			plRepo.ErrOnGetTrackOrder = e
			return shell.MustNewPlaylistMembershipService(plRepo, memory.NewTrackRepo(), events.NoopPublisher(), clock.Now).Reorder(ctx, userId, playlistId, nil)
		}},
		{"library albums", func(e error) error {
			_, err := shell.NewLibraryLensService(lensErrRepo{err: e}).Albums(ctx, userId, core.LibraryQuery{})
			return errtest.Surface(err)
		}},
		{"library artists", func(e error) error {
			_, err := shell.NewLibraryLensService(lensErrRepo{err: e}).Artists(ctx, userId, core.LibraryQuery{})
			return errtest.Surface(err)
		}},
		{"list featuring", func(e error) error {
			_, err := shell.NewListFeaturingService(featuringErrLister{err: e}).Execute(ctx, userId, fa)
			return errtest.Surface(err)
		}},
	}
	for _, p := range paths {
		t.Run(p.name+"/transient is a retryable 503", func(t *testing.T) {
			err := p.call(transient)
			if !errors.Is(err, core.ErrCatalogTemporarilyUnavailable) {
				t.Fatalf("err = %v, want ErrCatalogTemporarilyUnavailable", err)
			}
		})
		t.Run(p.name+"/permanent stays a 500", func(t *testing.T) {
			err := p.call(permanent)
			if errors.Is(err, core.ErrCatalogTemporarilyUnavailable) {
				t.Fatalf("permanent failure classified transient: %v", err)
			}
			if !errors.Is(err, permanent) {
				t.Errorf("err = %v lost the original error", err)
			}
		})
	}
}
