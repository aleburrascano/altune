package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type recordingOrphanQueue struct {
	mu       sync.Mutex
	recorded []core.OrphanedAudio
	err      error
}

func (q *recordingOrphanQueue) RecordOrphanedAudio(_ context.Context, o core.OrphanedAudio) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.err != nil {
		return q.err
	}
	q.recorded = append(q.recorded, o)
	return nil
}

func (q *recordingOrphanQueue) entries() []core.OrphanedAudio {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]core.OrphanedAudio(nil), q.recorded...)
}

func TestExecuteReplace_FailedOldAudioDeleteIsQueuedForTheSweep(t *testing.T) {
	track := seedReadyTrack(t)
	track.store.deleteErr = errors.New("object storage unavailable")
	queue := &recordingOrphanQueue{}
	grace := 24 * time.Hour
	svc := track.serviceStaged(noStages(orphaningInto(queue)), withTestSupersededGrace(grace))

	before := clock.Now()
	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: track.userID, TrackID: track.trackID}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	recorded := queue.entries()
	if len(recorded) != 1 {
		t.Fatalf("recorded = %+v, want exactly one orphan", recorded)
	}
	got := recorded[0]
	notBefore := got.NotBefore
	got.NotBefore = time.Time{}
	want := core.OrphanedAudio{AudioRef: track.originalRef, UserId: track.userID, TrackId: track.trackID}
	if got != want {
		t.Errorf("recorded = %+v, want %+v", got, want)
	}
	if notBefore.Before(before.Add(grace)) || notBefore.After(clock.Now().Add(grace)) {
		t.Errorf("not before = %s, want now plus %s", notBefore, grace)
	}
}

func TestExecuteReplace_SupersededAudioIsQueuedAfterTheGraceAndKept(t *testing.T) {
	track := seedReadyTrack(t)
	queue := &recordingOrphanQueue{}
	grace := 168 * time.Hour
	svc := track.serviceStaged(noStages(orphaningInto(queue)), withTestSupersededGrace(grace))

	before := clock.Now()
	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: track.userID, TrackID: track.trackID}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	recorded := queue.entries()
	if len(recorded) != 1 {
		t.Fatalf("recorded = %+v, want exactly one orphan", recorded)
	}
	got := recorded[0]
	if got.AudioRef != track.originalRef || got.UserId != track.userID || got.TrackId != track.trackID {
		t.Errorf("recorded = %+v, want the superseded ref %s for user %s track %s", got, track.originalRef, track.userID, track.trackID)
	}
	if got.NotBefore.Before(before.Add(grace)) || got.NotBefore.After(clock.Now().Add(grace)) {
		t.Errorf("not before = %s, want now plus %s", got.NotBefore, grace)
	}
	if !track.store.holds(track.originalRef) {
		t.Error("the superseded object was deleted inside the grace window")
	}
}

func TestExecuteReplace_SupersededAudioOfUnknownUsageIsQueuedAfterTheGraceAndKept(t *testing.T) {
	track := seedReadyTrack(t)
	queue, grace, now := &recordingOrphanQueue{}, 168*time.Hour, time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC)
	stages := noStages(orphaningInto(queue))
	stages.Now = func() time.Time { return now }
	ledger := &refUsageLedger{Ledger: track.ledger, usage: func(int) (bool, error) { return false, errors.New("database unavailable") }}
	svc := mustAcquisitionServices(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: track.store, Workspace: scratchfiles.New(), Verification: downloadtest.VerificationPorts(), Stages: stages}, withTestSupersededGrace(grace))

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: track.userID, TrackID: track.trackID}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	want := core.OrphanedAudio{AudioRef: track.originalRef, UserId: track.userID, TrackId: track.trackID, NotBefore: now.Add(grace)}
	if recorded := queue.entries(); len(recorded) != 1 || recorded[0] != want {
		t.Errorf("recorded = %+v, want exactly %+v: the sweep checks the usage again before it deletes", recorded, want)
	}
	if !track.store.holds(track.originalRef) {
		t.Error("the superseded object was deleted while its usage was unknown")
	}
}

func TestExecuteReplace_QueueFailureDoesNotFailTheJob(t *testing.T) {
	track := seedReadyTrack(t)
	track.store.deleteErr = errors.New("object storage unavailable")
	queue := &recordingOrphanQueue{err: errors.New("queue down")}
	svc := track.serviceStaged(noStages(orphaningInto(queue)))

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: track.userID, TrackID: track.trackID}); err != nil {
		t.Fatalf("ExecuteReplace: %v, want success despite the queue failing", err)
	}
}

func TestExecuteReplace_NothingIsDeletedAtCommitAndExactlyOneEntryIsQueued(t *testing.T) {
	track := seedReadyTrack(t)
	queue := &recordingOrphanQueue{}
	svc := track.serviceStaged(noStages(orphaningInto(queue)), withTestSupersededGrace(time.Hour))

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: track.userID, TrackID: track.trackID}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}
	if !track.store.holds(track.originalRef) {
		t.Error("the superseded object was deleted at commit, want it kept for the sweep")
	}
	if recorded := queue.entries(); len(recorded) != 1 || recorded[0].AudioRef != track.originalRef {
		t.Errorf("recorded = %+v, want exactly one entry for %s", recorded, track.originalRef)
	}
}

func TestExecuteReplace_FailedRollbackDeleteIsQueuedForTheSweep(t *testing.T) {
	track := seedReadyTrack(t)
	track.ledger.FailWrites(errors.New("transient db error"))
	track.store.deleteErr = errors.New("object storage unavailable")
	queue := &recordingOrphanQueue{}
	svc := track.serviceStaged(noStages(orphaningInto(queue)))

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: track.userID, TrackID: track.trackID}); err == nil {
		t.Fatal("expected the replace to fail")
	}

	recorded := queue.entries()
	if len(recorded) != 1 {
		t.Fatalf("recorded = %+v, want exactly one orphan", recorded)
	}
	got := recorded[0]
	if got.AudioRef == track.originalRef || got.AudioRef == "" || got.UserId != track.userID || got.TrackId != track.trackID {
		t.Errorf("recorded = %+v, want the staged ref for user %s track %s", got, track.userID, track.trackID)
	}
}

func TestDirectDeleteOrphans_DeleteTheRefAtOnceWhateverTheGrace(t *testing.T) {
	store := &objectStore{objects: map[core.AudioRef]string{"u/old.mp3": "old bytes"}}
	recorder := pipeline.MustDirectDeleteOrphans(store)

	err := recorder.RecordOrphanedAudio(t.Context(), core.OrphanedAudio{AudioRef: "u/old.mp3", NotBefore: clock.Now().Add(time.Hour)})

	if err != nil || store.holds("u/old.mp3") {
		t.Errorf("RecordOrphanedAudio = %v, holds = %v, want the ref deleted now and no error", err, store.holds("u/old.mp3"))
	}
}

func TestDirectDeleteOrphans_SurfacesAFailedDelete(t *testing.T) {
	store := &objectStore{objects: map[core.AudioRef]string{"u/old.mp3": "old bytes"}, deleteErr: errors.New("down")}

	err := pipeline.MustDirectDeleteOrphans(store).RecordOrphanedAudio(t.Context(), core.OrphanedAudio{AudioRef: "u/old.mp3"})

	if err == nil {
		t.Error("RecordOrphanedAudio = nil, want the delete failure so the caller can log it")
	}
}

func TestStoreRollback_ExhaustedDeleteQueuesTheOrphan(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userID, trackID := ids.NewUserId(ids.Real()), ids.NewTrackId()
		store := &objectStore{objects: map[core.AudioRef]string{"u/new.mp3": "new bytes"}, deleteErr: errors.New("down")}
		queue := &recordingOrphanQueue{}
		step := mustNewStoreStep(pipeline.StoreStepDeps{Store: store, Workspace: scratchfiles.New(), Orphans: queue, Refs: memory.NewLedger()}, withTestStoreOwner(userID, trackID))

		if err := step.Rollback(t.Context(), &pipeline.AcquisitionContext{AudioRef: "u/new.mp3"}); err == nil {
			t.Fatal("want the delete failure surfaced")
		}

		want := core.OrphanedAudio{AudioRef: "u/new.mp3", UserId: userID, TrackId: trackID}
		if recorded := queue.entries(); len(recorded) != 1 || recorded[0] != want {
			t.Errorf("recorded = %+v, want exactly %+v", recorded, want)
		}
	})
}

func TestStoreRollback_SharedRefIsNeverQueued(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userID, own := ids.NewUserId(ids.Real()), ids.NewTrackId()
		sharedRef := core.AudioRef("u/shared.mp3")
		refs := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: core.TrackSnapshot{
			ID: ids.NewTrackId(), UserId: userID, Status: core.TrackReady, Streamable: true, AudioRef: &sharedRef,
		}})
		queue := &recordingOrphanQueue{}
		store := &objectStore{objects: map[core.AudioRef]string{}, deleteErr: errors.New("down")}
		step := mustNewStoreStep(pipeline.StoreStepDeps{Store: store, Workspace: scratchfiles.New(), Orphans: queue, Refs: refs}, withTestStoreOwner(userID, own))

		if err := step.Rollback(t.Context(), &pipeline.AcquisitionContext{AudioRef: sharedRef}); err != nil {
			t.Fatalf("Rollback: %v", err)
		}
		if recorded := queue.entries(); len(recorded) != 0 {
			t.Errorf("recorded = %+v, want none", recorded)
		}
	})
}

func TestDirectDeleteOrphans_RefusesAMissingAudioStore(t *testing.T) {
	_, err := pipeline.DirectDeleteOrphans(nil)

	if !errors.Is(err, pipeline.ErrMissingCollaborator) || !strings.Contains(err.Error(), "audio store") {
		t.Errorf("error = %v, want ErrMissingCollaborator naming the audio store", err)
	}
}
