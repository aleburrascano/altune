package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"errors"
	"testing"
	"time"
)

func seedTwinTrack(ledger *memory.Ledger, userId ids.UserId, audioRef core.AudioRef) ids.TrackId {
	twin := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	downloadtest.MakeReady(&twin, audioRef)
	ledger.Seed(twin)
	return twin.ID
}

func TestExecuteReplace_KeepsSupersededAudioATwinTrackStillServes(t *testing.T) {
	ledger, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	twinId := seedTwinTrack(ledger, userId, originalRef)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store})

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	if got := store.objects[originalRef]; got != "original bytes" {
		t.Errorf("object at %q = %q, want the audio track %s still serves", originalRef, got, twinId)
	}
	row := downloadtest.CommittedTrack(t, ledger, trackId)
	if row.AudioRef == nil || *row.AudioRef == originalRef {
		t.Errorf("audio_ref = %v, want the replaced track moved onto its own new ref", row.AudioRef)
	}
}

func TestExecuteReplace_OldAudioDeleteFailureDoesNotUndoTheSwap(t *testing.T) {
	ledger, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	store.deleteErr = errors.New("object storage unavailable")
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store})

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v, want the committed swap reported as success", err)
	}

	row := downloadtest.CommittedTrack(t, ledger, trackId)
	if row.AudioRef == nil || *row.AudioRef == originalRef || store.objects[*row.AudioRef] != "new bytes" {
		t.Errorf("audio_ref = %v, want the committed ref serving the replacement", row.AudioRef)
	}
}

func TestExecuteReplace_SupersededAudioIsQueuedAfterTheGraceAndKept(t *testing.T) {
	track := seedReadyTrack(t)
	queue := &recordingOrphanQueue{}
	grace := 168 * time.Hour
	svc := track.serviceStaged(noStages(orphaningInto(queue)), withTestSupersededGrace(grace))

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: track.userID, TrackID: track.trackID}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	recorded := queue.entries()
	if len(recorded) != 1 {
		t.Fatalf("recorded = %+v, want exactly one orphan", recorded)
	}
	want := core.OrphanedAudio{AudioRef: track.originalRef, UserId: track.userID, TrackId: track.trackID, NotBefore: pipelineNow.Add(grace)}
	if recorded[0] != want {
		t.Errorf("recorded = %+v, want the superseded audio %+v", recorded[0], want)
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
