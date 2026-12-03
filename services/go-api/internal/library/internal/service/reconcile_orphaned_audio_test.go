package service_test

import (
	"altune/go-api/internal/library/internal/adapters/memory"
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/internal/ports"
	"altune/go-api/internal/library/internal/service"
	"altune/go-api/internal/library/librarytest"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/errtest"
	"altune/go-api/internal/shared/events"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/logging"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

const orphanRef = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa/artist/album/title.mp3"

type orphanFixture struct {
	repo    *memory.TrackRepo
	store   *memory.AudioStore
	queue   *memory.OrphanedAudioQueue
	metrics *memory.Metrics
	del     *service.DeleteTrackService
	sweep   *service.CleanUpUnusedAudioService
}

func newOrphanFixture() *orphanFixture {
	return newOrphanFixtureWithSwitch(service.AlwaysEnabled)
}

func newOrphanFixtureWithSwitch(sweepEnabled func() bool) *orphanFixture {
	repo := memory.NewTrackRepo()
	store := memory.NewAudioStore()
	queue := memory.NewOrphanedAudioQueue(repo, clock.Now)
	metrics := &memory.Metrics{}
	return &orphanFixture{
		repo:    repo,
		store:   store,
		queue:   queue,
		metrics: metrics,
		del:     service.NewDeleteTrackService(repo, store, events.NoopPublisher(), &memory.Metrics{}, queue),
		sweep:   service.NewReconcileOrphanedAudioService(queue, store, metrics, sweepEnabled),
	}
}

func (f *orphanFixture) orphan(t *testing.T, ref string) {
	t.Helper()
	track := librarytest.SeedReadyTrack(t, f.repo, librarytest.UserId(), "Title", "Artist", "Album", ref)
	f.store.Seed(ref, []byte("audio"))
	f.store.ErrOnDelete = errors.New("storage unavailable")
	if err := f.del.Execute(t.Context(), librarytest.UserId(), track.ID()); !errors.Is(err, domain.ErrAudioOrphaned) {
		t.Fatalf("delete err = %v, want ErrAudioOrphaned", err)
	}
	f.store.ErrOnDelete = nil
}

func (f *orphanFixture) run(t *testing.T) service.OrphanedAudioSweep {
	t.Helper()
	sweep, err := f.sweep.Execute(t.Context())
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	return sweep
}

func TestReconcile_SupersededAudioInsideTheGraceIsKeptAndReusedAudioIsReleasedAfter(t *testing.T) {
	f := newOrphanFixture()
	ctx := t.Context()
	userId := librarytest.UserId()
	f.store.Seed(orphanRef, []byte("audio"))
	held := ports.OrphanedAudio{AudioRef: orphanRef, UserId: userId, TrackId: librarytest.NewTrackId(), NotBefore: clock.Now().Add(time.Hour)}
	if err := f.queue.RecordOrphanedAudio(ctx, held); err != nil {
		t.Fatal(err)
	}

	if sweep := f.run(t); sweep != (service.OrphanedAudioSweep{}) {
		t.Errorf("sweep inside the grace = %+v, want nothing touched", sweep)
	}
	if _, ok := f.store.Files[orphanRef]; !ok {
		t.Fatal("object deleted inside the grace window")
	}

	librarytest.SeedReadyTrack(t, f.repo, userId, "Title", "Artist", "Album", orphanRef)
	held.NotBefore = clock.Now().Add(-time.Minute)
	if err := f.queue.RecordOrphanedAudio(ctx, held); err != nil {
		t.Fatal(err)
	}

	if sweep := f.run(t); sweep.Released != 1 || sweep.Deleted != 0 {
		t.Errorf("sweep after the grace = %+v, want the reused ref released, not deleted", sweep)
	}
	f.assertReferencedAudioIntact(t)
}

func (f *orphanFixture) assertReferencedAudioIntact(t *testing.T) {
	t.Helper()
	for _, track := range f.repo.Tracks {
		if track.AudioRef() == nil {
			continue
		}
		if _, ok := f.store.Files[*track.AudioRef()]; !ok {
			t.Errorf("sweep deleted %q, still referenced by track %s", *track.AudioRef(), track.ID())
		}
	}
}

func TestDeleteTrack_OrphanedAudioIsRetriedUntilCleanedUp(t *testing.T) {
	f := newOrphanFixture()
	f.orphan(t, orphanRef)

	recorded, ok := f.queue.Orphans[orphanRef]
	if !ok {
		t.Fatalf("storage delete failure left no durable orphan record; queue = %v", f.queue.Orphans)
	}
	if recorded.UserId != librarytest.UserId() {
		t.Errorf("recorded owner = %v, want %v", recorded.UserId, librarytest.UserId())
	}

	f.store.ErrOnDelete = errors.New("still unavailable")
	if got := f.run(t); got.Failed != 1 {
		t.Fatalf("first sweep = %+v, want one failed retry", got)
	}
	if f.queue.Orphans[orphanRef] == nil || f.queue.Orphans[orphanRef].Attempts != 1 {
		t.Fatalf("failed retry must stay queued with its attempt counted; queue = %v", f.queue.Orphans)
	}
	if _, ok := f.store.Files[orphanRef]; !ok {
		t.Fatal("object vanished although storage delete failed")
	}

	f.store.ErrOnDelete = nil
	if got := f.run(t); got.Deleted != 1 {
		t.Fatalf("second sweep = %+v, want the orphan deleted", got)
	}
	if _, ok := f.store.Files[orphanRef]; ok {
		t.Error("orphaned object still in storage after a successful retry")
	}
	if len(f.queue.Orphans) != 0 {
		t.Errorf("resolved orphan still queued: %v", f.queue.Orphans)
	}
}

func requirePresence[V any](t *testing.T, what string, want map[string]bool, have map[string]V) {
	t.Helper()
	for ref, wantPresent := range want {
		if _, ok := have[ref]; ok != wantPresent {
			t.Errorf("%s %q present = %v, want %v", what, ref, ok, wantPresent)
		}
	}
}

func TestReconcileOrphanedAudio_NeverDeletesReferencedAudio(t *testing.T) {
	replaceRef := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa/artist/album/title.replace-0f8e7d6c-1234-4abc-9def-001122334455.mp3"

	tests := []struct {
		name    string
		arrange func(t *testing.T, f *orphanFixture)
		want    service.OrphanedAudioSweep
		present map[string]bool
		queued  map[string]bool
	}{
		{
			name: "sibling track with equivalent metadata shares the key",
			arrange: func(t *testing.T, f *orphanFixture) {
				librarytest.SeedReadyTrack(t, f.repo, librarytest.UserId(), "title", "ARTIST", "album", orphanRef)
			},
			want:    service.OrphanedAudioSweep{Released: 1},
			present: map[string]bool{orphanRef: true},
			queued:  map[string]bool{orphanRef: false},
		},
		{
			name: "another user's track references the key",
			arrange: func(t *testing.T, f *orphanFixture) {
				librarytest.SeedReadyTrack(t, f.repo, librarytest.OtherUserId(), "Title", "Artist", "Album", orphanRef)
			},
			want:    service.OrphanedAudioSweep{Released: 1},
			present: map[string]bool{orphanRef: true},
			queued:  map[string]bool{orphanRef: false},
		},
		{
			name: "owner acquisition pending that may store to the key",
			arrange: func(t *testing.T, f *orphanFixture) {
				librarytest.SeedTrack(t, f.repo, librarytest.UserId(), "Title", "Artist", "Album")
			},
			want:    service.OrphanedAudioSweep{Deferred: 1},
			present: map[string]bool{orphanRef: true},
			queued:  map[string]bool{orphanRef: true},
		},
		{
			name: "orphaned canonical key beside a live replace key",
			arrange: func(t *testing.T, f *orphanFixture) {
				librarytest.SeedReadyTrack(t, f.repo, librarytest.UserId(), "Title", "Artist", "Album", replaceRef)
				f.store.Seed(replaceRef, []byte("replacement"))
			},
			want:    service.OrphanedAudioSweep{Deleted: 1},
			present: map[string]bool{orphanRef: false, replaceRef: true},
			queued:  map[string]bool{orphanRef: false},
		},
		{
			name: "orphaned replace key beside the live canonical key",
			arrange: func(t *testing.T, f *orphanFixture) {
				delete(f.queue.Orphans, orphanRef)
				librarytest.SeedReadyTrack(t, f.repo, librarytest.UserId(), "Title", "Artist", "Album", orphanRef)
				f.store.Seed(orphanRef, []byte("audio"))
				f.store.Seed(replaceRef, []byte("staged"))
				if err := f.queue.RecordOrphanedAudio(t.Context(), ports.OrphanedAudio{AudioRef: replaceRef, UserId: librarytest.UserId()}); err != nil {
					t.Fatal(err)
				}
			},
			want:    service.OrphanedAudioSweep{Deleted: 1},
			present: map[string]bool{orphanRef: true, replaceRef: false},
			queued:  map[string]bool{replaceRef: false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOrphanFixture()
			f.orphan(t, orphanRef)
			tt.arrange(t, f)

			if got := f.run(t); got != tt.want {
				t.Errorf("sweep = %+v, want %+v", got, tt.want)
			}
			f.assertReferencedAudioIntact(t)
			requirePresence(t, "object", tt.present, f.store.Files)
			requirePresence(t, "orphan", tt.queued, f.queue.Orphans)
		})
	}
}

func TestReconcileOrphanedAudio_UsageCheckErrorNeverDeletes(t *testing.T) {
	f := newOrphanFixture()
	f.orphan(t, orphanRef)
	f.queue.ErrOnUsage = errors.New("db down")

	if _, err := f.sweep.Execute(t.Context()); err == nil {
		t.Fatal("sweep err = nil, want the usage-check failure surfaced")
	}
	if _, ok := f.store.Files[orphanRef]; !ok {
		t.Error("sweep deleted an object whose reference check failed")
	}
	if _, ok := f.queue.Orphans[orphanRef]; !ok {
		t.Error("orphan dropped from the queue although it was never cleaned up")
	}
}

func TestReconcileOrphanedAudio_AlreadyAbsentObjectResolves(t *testing.T) {
	f := newOrphanFixture()
	f.orphan(t, orphanRef)
	delete(f.store.Files, orphanRef)

	if got := f.run(t); got.Deleted != 1 {
		t.Errorf("sweep = %+v, want the absent object resolved", got)
	}
	if len(f.queue.Orphans) != 0 {
		t.Errorf("absent object still queued: %v", f.queue.Orphans)
	}
}

func TestOrphanedAudio_DegradesWithoutMigration(t *testing.T) {
	unavailable := fmt.Errorf("record: %w", domain.ErrOrphanedAudioQueueUnavailable)
	f := newOrphanFixture()
	f.queue.ErrOnRecord = unavailable
	f.queue.ErrOnList = unavailable

	f.orphan(t, orphanRef)

	if got, err := f.sweep.Execute(t.Context()); err != nil || got != (service.OrphanedAudioSweep{}) {
		t.Errorf("sweep = %+v, %v; want an idle, successful run", got, err)
	}
	if _, ok := f.store.Files[orphanRef]; !ok {
		t.Error("object deleted although nothing was queued")
	}
}

func TestReconcileOrphanedAudio_ListErrorFailsRun(t *testing.T) {
	f := newOrphanFixture()
	f.queue.ErrOnList = errors.New("db down")
	if _, err := f.sweep.Execute(t.Context()); err == nil {
		t.Error("sweep err = nil, want the list failure surfaced")
	}
}

func TestReconcileOrphanedAudio_FailedDeleteNamesTheStuckOrphan(t *testing.T) {
	ring := logging.CaptureRing(t, "info")
	f := newOrphanFixture()
	f.orphan(t, orphanRef)
	f.store.ErrOnDelete = errors.New("storage unavailable")

	if got := f.run(t); got.Failed != 1 {
		t.Fatalf("sweep = %+v, want one failed delete", got)
	}

	logged := false
	for _, r := range ring.Snapshot() {
		if r.Message != "catalog.orphaned_audio_delete_failed" {
			continue
		}
		logged = true
		for k, want := range map[string]string{
			"audio_ref": orphanRef,
			"user_id":   librarytest.UserId().String(),
			"attempts":  "0",
			"error":     "storage unavailable",
		} {
			if got := r.Attrs[k]; got != want {
				t.Errorf("attr %s = %q, want %q", k, got, want)
			}
		}
	}
	if !logged {
		t.Fatal("no catalog.orphaned_audio_delete_failed line")
	}
	if f.metrics.OrphanedAudioReconcileFailures != 1 {
		t.Errorf("reconcile-failure metric = %d, want 1 so a stuck orphan is alertable",
			f.metrics.OrphanedAudioReconcileFailures)
	}
}

func TestReconcileOrphanedAudio_SwitchOffDeletesNothing(t *testing.T) {
	f := newOrphanFixtureWithSwitch(func() bool { return false })
	f.orphan(t, orphanRef)
	f.store.ErrOnDelete = errors.New("delete must not be attempted")

	if got := f.run(t); got != (service.OrphanedAudioSweep{}) {
		t.Errorf("sweep = %+v, want an idle run while the switch is off", got)
	}
	if _, ok := f.store.Files[orphanRef]; !ok {
		t.Error("switched-off sweep deleted the object anyway")
	}
	if _, ok := f.queue.Orphans[orphanRef]; !ok {
		t.Error("switched-off sweep resolved the orphan, so it will never be retried")
	}
}

type usageUnanswerableFor struct {
	*memory.OrphanedAudioQueue
	audioRef string
}

func (q usageUnanswerableFor) AudioUsage(ctx context.Context, audioRef string, owner ids.UserId) (ports.AudioUsage, error) {
	if audioRef == q.audioRef {
		return ports.AudioReferenced, errors.New("db down")
	}
	return errtest.SurfaceValue(q.OrphanedAudioQueue.AudioUsage(ctx, audioRef, owner))
}

func TestReconcileOrphanedAudio_AbortedRunLogsItsPartialCounts(t *testing.T) {
	const unanswerableRef = "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa/artist/album/zz-title.mp3"
	logs := memory.CaptureAuditLogs(t)
	f := newOrphanFixture()
	f.orphan(t, orphanRef)
	f.orphan(t, unanswerableRef)
	f.sweep = service.NewReconcileOrphanedAudioService(usageUnanswerableFor{f.queue, unanswerableRef}, f.store, &librarytest.Metrics{}, service.AlwaysEnabled)

	if _, err := f.sweep.Execute(t.Context()); err == nil {
		t.Fatal("sweep err = nil, want the usage-check failure surfaced")
	}

	memory.AssertAttrs(t, logs.Find(t, "catalog.orphaned_audio_reconciled"), map[string]string{
		"deleted": "1",
		"failed":  "0",
	})
}

func TestNewReconcileOrphanedAudioService_RefusesAMissingCollaborator(t *testing.T) {
	repo := memory.NewTrackRepo()
	queue := memory.NewOrphanedAudioQueue(repo, clock.Now)
	store := memory.NewAudioStore()
	for name, build := range map[string]func(){
		"no metrics":      func() { service.NewReconcileOrphanedAudioService(queue, store, nil, service.AlwaysEnabled) },
		"no sweep switch": func() { service.NewReconcileOrphanedAudioService(queue, store, &librarytest.Metrics{}, nil) },
	} {
		t.Run(name, func(t *testing.T) {
			timingtest.ExpectPanic(t, "construction succeeded, want a panic at construction", build)
		})
	}
}
