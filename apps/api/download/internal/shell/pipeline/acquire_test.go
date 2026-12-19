package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/savedlink"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/matching"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/random"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type ctxRecordingPublisher struct {
	mu     sync.Mutex
	onLive map[events.EventType]bool
}

type ledgerTrack = memory.LedgerTrack

func newCtxRecordingPublisher() *ctxRecordingPublisher {
	return &ctxRecordingPublisher{onLive: make(map[events.EventType]bool)}
}

func (p *ctxRecordingPublisher) Publish(ctx context.Context, _ ids.UserId, payload events.Payload) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.onLive[payload.EventType()] = ctx.Err() == nil
}

func (p *ctxRecordingPublisher) publishedOnLiveCtx(eventType events.EventType) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.onLive[eventType]
}

func failureCodeOf(err error) music.FailureCode {
	return music.FailureCode(pipeline.FailureCodeOf(err))
}

func TestAcquireTrackAudioService_Execute_ContextEndsMidSearch_SettlesOnDetachedContext(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	ledger := memory.NewLedger()
	ledger.Seed(track)
	source := downloadtest.NewBlockingSource()
	pub := newCtxRecordingPublisher()
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: downloadtest.LiveContextLedger{Ledger: ledger}, Sources: pipeline.NewSourceRegistry(source), AudioStore: newFakeAudioStore()}, withServiceEvents(pub))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() {
		<-source.Searching
		cancel()
	}()

	_ = svc.Execute(ctx, core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	settled := downloadtest.CommittedTrack(t, ledger, track.ID)
	if settled.Status != core.TrackFailed {
		t.Errorf("status = %v, want %v (failed)", settled.Status, core.TrackFailed)
	}
	if got := settled.FailureReason; got != string(music.FailureAcquisitionCancelled) {
		t.Errorf("persisted failure_reason = %q, want %q", got, music.FailureAcquisitionCancelled)
	}
	if !pub.publishedOnLiveCtx(events.TypeTrackAcquisitionFailed) {
		t.Errorf("%q was not published on a live context", events.TypeTrackAcquisitionFailed)
	}
}

func seedTwinTrack(ledger *memory.Ledger, userId ids.UserId, audioRef core.AudioRef) ids.TrackId {
	twin := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	downloadtest.MakeReady(&twin, audioRef)
	ledger.Seed(twin)
	return twin.ID
}

func loggedAttrs(ring *logging.RingBuffer, msg string) (map[string]string, bool) {
	for _, r := range ring.Snapshot() {
		if r.Message == msg {
			return r.Attrs, true
		}
	}
	return nil, false
}

func TestExecuteReplace_LogsCarryTheUserTheAcquisitionIsFor(t *testing.T) {
	ring := logging.CaptureRing(t, "debug")
	ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store})

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	for _, msg := range []string{"track_acquisition_started", "track_acquisition_completed"} {
		attrs, found := loggedAttrs(ring, msg)
		if !found {
			t.Fatalf("no %q line was logged", msg)
		}
		if attrs[logging.KeyUserID] != userId.String() {
			t.Errorf("%s user_id = %q, want %q", msg, attrs[logging.KeyUserID], userId.String())
		}
	}
}

func TestExecuteReplace_CompletedEventCarriesNoAudioRef(t *testing.T) {
	ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
	pub := downloadtest.NewRecordingPublisher()
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store}, withServiceEvents(pub))

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	completed := events.TrackAcquisitionCompleted{}.EventType()
	if pub.Count(completed) != 1 {
		t.Fatalf("completed events = %d, want 1", pub.Count(completed))
	}
	fields := pub.Last[completed]
	if fields["track_id"] != trackId.String() {
		t.Errorf("completed event fields = %v, want the track id", fields)
	}
	if _, present := fields["audio_ref"]; present {
		t.Errorf("completed event carries audio_ref, which clients fetch through the audio URL route: %v", fields)
	}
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

func TestAcquireTrackAudioService_Execute_TrackNotFound(t *testing.T) {
	ledger := memory.NewLedger()
	searcher := &downloadtest.FakeAudioSearcher{}
	store := newFakeAudioStore()
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store})

	userId := ids.NewUserId(ids.Real())
	trackId := ids.NewTrackId()

	err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId})
	if err != nil {
		t.Fatalf("expected nil for track-not-found (silent no-op), got %v", err)
	}
}

func TestAcquireTrackAudioService_Execute_AlreadyReady_AudioExists_IsLeftAloneWithoutASearch(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	audioRef := core.AudioRef("user/artist/album/song.mp3")
	downloadtest.MakeReady(&track, audioRef)

	ledger := memory.NewLedger()
	ledger.Seed(track)

	store := newFakeAudioStore()
	store.stored[audioRef] = true

	searcher := &downloadtest.FakeAudioSearcher{}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store})

	execErr := svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if execErr != nil {
		t.Fatalf("expected nil for already-ready track with existing audio, got %v", execErr)
	}

	if searcher.Searched {
		t.Error("a ready track whose audio exists was searched for again")
	}

	updated := storedTrack(t, ledger, track)
	if updated.Status != core.TrackReady {
		t.Errorf("track status = %v, want %v (should remain ready)", updated.Status, core.TrackReady)
	}
}

func TestAcquireTrackAudioService_Execute_AlreadyReady_AudioMissing(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	audioRef := core.AudioRef("user/artist/album/song.mp3")
	downloadtest.MakeReady(&track, audioRef)

	ledger := memory.NewLedger()
	ledger.Seed(track)

	store := newFakeAudioStore()

	searcher := &downloadtest.FakeAudioSearcher{}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store})

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	updated := storedTrack(t, ledger, track)
	if updated.Status == core.TrackReady {
		t.Error("track should not remain in 'ready' status when audio file is missing")
	}
}

func TestAcquireTrackAudioService_Execute_FailedStatus_RetriesToAcquire(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	makeFailed(&track, "previous failure reason")

	ledger := memory.NewLedger()
	ledger.Seed(track)

	store := newFakeAudioStore()
	searcher := &downloadtest.FakeAudioSearcher{}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store})

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	updated := storedTrack(t, ledger, track)
	if updated.FailureReason == "previous failure reason" {
		t.Error("expected failure reason to change after retry attempt, but it remained the original")
	}
}

func queuedTrack(t *testing.T, ledger *memory.Ledger, userId ids.UserId) ledgerTrack {
	t.Helper()
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Fell In Love", Artist: "Lil Tecca"})
	ledger.Seed(track)
	return track
}

func TestExecute_AlwaysSearches(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := queuedTrack(t, ledger, userId)

	searcher := &downloadtest.FakeAudioSearcher{}
	store := newFakeAudioStore()
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store})

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if !searcher.Searched {
		t.Error("expected the search pipeline to run")
	}
	if len(searcher.DownloadURLs) != 0 {
		t.Errorf("no direct download should occur; got download URLs %v", searcher.DownloadURLs)
	}
}

func TestExecute_PublishesStartedEvent(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})

	ledger := memory.NewLedger()
	ledger.Seed(track)

	pub := downloadtest.NewRecordingPublisher()
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()}, withServiceEvents(pub))

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	started, ok := pub.Last[events.TypeTrackAcquisitionStarted]
	if !ok {
		t.Fatalf("no track_acquisition_started event published; got %+v", pub.ByType)
	}
	if started["track_id"] != track.ID.String() {
		t.Fatalf("started track_id = %v, want %s", started["track_id"], track.ID.String())
	}
}

func TestExecute_WithoutConfiguredEventsDoesNotPanic(t *testing.T) {
	for name, opts := range map[string][]any{
		"no events option": nil,
	} {
		t.Run(name, func(t *testing.T) {
			userId := ids.NewUserId(ids.Real())
			track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
			ledger := memory.NewLedger()
			ledger.Seed(track)
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()}, opts...)

			if err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID}); err == nil {
				t.Fatalf("Execute with no candidates: want error, got nil")
			}
			if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID}); err == nil {
				t.Fatalf("ExecuteReplace with no candidates: want error, got nil")
			}
		})
	}
}

func TestExecute_FailureReasonResolvesToSpecificMessage(t *testing.T) {
	tests := []struct {
		name       string
		candidates []core.AudioCandidate
	}{
		{"no candidates at all", nil},
		{"every candidate rejected (reason carries a summary)", []core.AudioCandidate{downloadtest.Candidate(
			"yt:cooking",
			downloadtest.WithTitle("Completely Unrelated Cooking Show Full Episode Forty Seven Nonsense"),
			downloadtest.WithChannel("CookingChannel"),
		)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userId := ids.NewUserId(ids.Real())
			track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "I've Been in Love Before", Artist: "Cutting Crew", Album: "Broadcast"})
			ledger := memory.NewLedger()
			ledger.Seed(track)
			searcher := &downloadtest.FakeAudioSearcher{Results: tt.candidates}
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: newFakeAudioStore()})

			_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

			updated := downloadtest.CommittedTrack(t, ledger, track.ID)
			if updated.Status != core.TrackFailed {
				t.Fatalf("track not marked failed: %+v", updated)
				return
			}
			const want = "Couldn't find this track"
			if got := music.FailureMessage(&updated.FailureReason); got != want {
				t.Errorf("FailureMessage(%q) = %q, want %q", updated.FailureReason, got, want)
			}
		})
	}
}

func inPlaceMatch(recordings ...core.LinkedRecording) core.RecordingMatch {
	return core.RecordingMatch{FingerprintID: "ac-1", Results: []core.FingerprintHit{{ID: "ac-1", Score: 0.97, Recordings: recordings}}}
}

type stubResolver struct {
	identity core.ResolvedRecording
	err      error
	queries  []music.RecordingIdentity
}

func (r *stubResolver) Resolve(_ context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	r.queries = append(r.queries, q)
	return r.identity, r.err
}

func TestResolveIdentity_NeverWritesTheMBLengthIntoTheTrack(t *testing.T) {
	tests := []struct {
		name     string
		identity core.ResolvedRecording
		want     float64
	}{
		{"a trusted MB length is the expected length", core.ResolvedRecording{Duration: music.KnownTrackLength(181), ISRC: "USUM71922973"}, 181},
		{"a doubted MB length is never the expected length", core.ResolvedRecording{Duration: music.KnownTrackLength(181), ISRC: "USUM71922973", ReferenceDoubted: true}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolver := &stubResolver{identity: tt.identity}
			ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "Smaxk Or Die", Artist: "Fatt Smaxk"}}

			pipeline.ResolveIdentity(t.Context(), resolver, ac)

			if ac.Track.CatalogDuration.Known() {
				t.Errorf("track duration = %v, want the MB length kept off the track", ac.Track.CatalogDuration.Seconds())
			}
			if ac.ExpectedLength() != music.KnownTrackLength(tt.want) {
				t.Errorf("ExpectedLength() = %v, want %v", ac.ExpectedLength().Seconds(), tt.want)
			}
			if ac.Track.ISRC != "" || ac.Identity.ISRC != "USUM71922973" {
				t.Errorf("track isrc %q, identity isrc %q, want the guess on the identity only", ac.Track.ISRC, ac.Identity.ISRC)
			}
		})
	}
}

func TestResolveIdentity_NeverOverwritesSavedDuration(t *testing.T) {
	resolver := &stubResolver{identity: core.ResolvedRecording{Duration: music.KnownTrackLength(999)}}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "T", Artist: "A", CatalogDuration: music.KnownTrackLength(200)}}

	pipeline.ResolveIdentity(t.Context(), resolver, ac)

	if ac.Track.CatalogDuration != music.KnownTrackLength(200) {
		t.Errorf("duration = %v, want the saved 200 kept", ac.Track.CatalogDuration)
	}
}

func TestResolveIdentity_ResolverErrorIsNonFatal(t *testing.T) {
	resolver := &stubResolver{err: errors.New("discovery down")}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "T", Artist: "A", CatalogDuration: music.KnownTrackLength(200)}}

	pipeline.ResolveIdentity(t.Context(), resolver, ac)

	if ac.Track.CatalogDuration != music.KnownTrackLength(200) || !ac.Identity.IsZero() {
		t.Errorf("a resolver failure must leave the track untouched, got %+v", ac.Track)
	}
}

func TestResolveIdentity_PassesTrackMetadataToResolver(t *testing.T) {
	stub := &stubResolver{}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{
		Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", ISRC: "X",
	}}

	pipeline.ResolveIdentity(t.Context(), stub, ac)

	if len(stub.queries) != 1 {
		t.Fatalf("resolver calls = %d, want 1", len(stub.queries))
	}
	got := stub.queries[0]
	want := music.RecordingIdentity{Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", ISRC: "X"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("query = %+v, want %+v", got, want)
	}
}

func TestExecute_WithoutResolverStillRuns(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	ledger.Seed(track)

	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()})

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})
}

func TestExecute_AnExistsCheckErrorOnAReadyTrackPreservesItsAudioRef(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	audioRef := core.AudioRef("user/artist/album/song.mp3")
	downloadtest.MakeReady(&track, audioRef)

	ledger := memory.NewLedger()
	ledger.Seed(track)

	store := newFakeAudioStore()
	store.err = errors.New("transient s3 hiccup")

	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: store})

	err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if err == nil {
		t.Fatal("expected Execute to return the exists-check error, got nil")
	}
	stored := downloadtest.CommittedTrack(t, ledger, track.ID)
	if stored.Status != core.TrackReady {
		t.Errorf("status = %v, want %v (must stay ready on transient error)", stored.Status, core.TrackReady)
	}
	if stored.AudioRef == nil || *stored.AudioRef != audioRef {
		t.Errorf("AudioRef = %v, want %q preserved (a transient error is not evidence the file is gone)", stored.AudioRef, audioRef)
	}
}

type bytesAudioStore struct {
	objects   map[core.AudioRef]string
	deleteErr error
}

func (s *bytesAudioStore) Exists(_ context.Context, audioRef core.AudioRef) (bool, error) {
	_, ok := s.objects[audioRef]
	return ok, nil
}

func (s *bytesAudioStore) Store(_ context.Context, sourcePath string, audioRef core.AudioRef) error {
	data, err := readFixture(sourcePath)
	if err != nil {
		return err
	}
	s.objects[audioRef] = string(data)
	return nil
}

func (s *bytesAudioStore) Delete(_ context.Context, audioRef core.AudioRef) error {
	if s.deleteErr != nil {
		return s.deleteErr
	}
	delete(s.objects, audioRef)
	return nil
}

func trackRefOf(track ledgerTrack) pipeline.TrackRef {
	return pipeline.TrackRef{
		ID:     track.ID,
		UserID: track.UserId,
		Title:  track.Title,
		Artist: track.Artist,
		Album:  track.Album,
	}
}

func seedReadyTrackWith(t *testing.T) (*memory.Ledger, *bytesAudioStore, ids.UserId, ids.TrackId, core.AudioRef) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	originalRef := pipeline.BuildAudioRef(trackRefOf(track), "audio.mp3")
	downloadtest.MakeReady(&track, originalRef)
	useSource(&track, "https://www.youtube.com/watch?v=currentAAAA")

	ledger := memory.NewLedger(track)
	store := &bytesAudioStore{objects: map[core.AudioRef]string{originalRef: "original bytes"}}
	return ledger, store, userId, track.ID, originalRef
}

func TestExecuteReplace_FailedCommitKeepsTheOriginalAudioIntact(t *testing.T) {
	ledger, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	ledger.FailWrites(errors.New("transient db error"))
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store})

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err == nil {
		t.Fatal("expected the replace to fail when the track update cannot commit")
	}

	if got := store.objects[originalRef]; got != "original bytes" {
		t.Errorf("object at the serving ref = %q, want the original audio untouched", got)
	}
	if len(store.objects) != 1 {
		t.Errorf("objects = %v, want the failed attempt's staged audio rolled back", store.objects)
	}
	row := downloadtest.CommittedTrack(t, ledger, trackId)
	if row.Status != core.TrackReady || row.AudioRef == nil || *row.AudioRef != originalRef {
		t.Errorf("track = %v %v, want it still ready on the original ref", row.Status, row.AudioRef)
	}
}

func TestExecuteReplace_CommittedSwapPointsAtTheNewAudioAndDropsTheOld(t *testing.T) {
	ledger, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store})

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	row := downloadtest.CommittedTrack(t, ledger, trackId)
	if row.AudioRef == nil || *row.AudioRef == originalRef {
		t.Fatalf("audio_ref = %v, want a new per-attempt ref distinct from %q", row.AudioRef, originalRef)
	}
	if got := store.objects[*row.AudioRef]; got != "new bytes" {
		t.Errorf("object at the committed ref = %q, want the replacement audio", got)
	}
	if _, stillThere := store.objects[originalRef]; stillThere {
		t.Error("the superseded audio must be deleted once the swap has committed")
	}
	if filepath.Ext(string(*row.AudioRef)) != ".mp3" {
		t.Errorf("audio_ref %q lost its extension, which drives the served content type", *row.AudioRef)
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

func TestExecute_FreshAcquisitionKeepsTheCanonicalRef(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	ledger := memory.NewLedger(track)
	store := &bytesAudioStore{objects: map[core.AudioRef]string{}}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store})

	if err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID}); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	row := downloadtest.CommittedTrack(t, ledger, track.ID)
	want := pipeline.BuildAudioRef(trackRefOf(track), "audio.mp3")
	if row.AudioRef == nil || *row.AudioRef != want {
		t.Errorf("audio_ref = %v, want the canonical %q", row.AudioRef, want)
	}
}

func readyTrackWithSource(ledger *memory.Ledger, userId ids.UserId, source string) ledgerTrack {
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	downloadtest.MakeReady(&track, "u/a/b/c.mp3")
	useSource(&track, source)
	ledger.Seed(track)
	return track
}

func TestExecuteReplace_ExcludesTheStoredSource(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := readyTrackWithSource(ledger, userId, "https://youtube.com/watch?v=wrongwrong1")

	store := newFakeAudioStore()
	store.stored["u/a/b/c.mp3"] = true
	searcher := &downloadtest.FakeAudioSearcher{}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store})

	_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if !searcher.Searched {
		t.Error("replace must run the search pipeline rather than skipping a ready track")
	}
}

func TestExecuteReplace_FailureLeavesTheTrackReady(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := readyTrackWithSource(ledger, userId, "https://youtube.com/watch?v=wrongwrong1")

	store := newFakeAudioStore()
	store.stored["u/a/b/c.mp3"] = true
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: store})

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID}); err == nil {
		t.Fatal("expected the replace to fail with no candidates")
	}

	updated := storedTrack(t, ledger, track)
	if updated.Status != core.TrackReady {
		t.Errorf("status = %v, want the track left ready", updated.Status)
	}
	if updated.AudioRef == nil || *updated.AudioRef != "u/a/b/c.mp3" {
		t.Errorf("audio_ref = %v, want the original preserved", updated.AudioRef)
	}
	if !store.stored["u/a/b/c.mp3"] {
		t.Error("a failed replace must never delete the audio the user still has")
	}
}

func TestExecute_NonReplaceStillSkipsAReadyTrack(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := readyTrackWithSource(ledger, userId, "")

	store := newFakeAudioStore()
	store.stored["u/a/b/c.mp3"] = true
	searcher := &downloadtest.FakeAudioSearcher{}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store})

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if searcher.Searched {
		t.Error("ordinary acquire must still no-op on a ready track whose audio exists")
	}
}

func TestExecuteReplace_LegacyTrackSkipsTopRankedInsteadOfExcluding(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := readyTrackWithSource(ledger, userId, "")

	store := newFakeAudioStore()
	store.stored["u/a/b/c.mp3"] = true
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: store})

	_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	updated := storedTrack(t, ledger, track)
	if updated.Status != core.TrackReady {
		t.Errorf("status = %v, want the track left ready", updated.Status)
	}
}

type cancellingSource struct {
	*downloadtest.FakeAudioSearcher
	cancel func()
}

func (s *cancellingSource) Find(_ context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	s.cancel()
	return nil, errors.New("upstream closed")
}

func TestExecute_CancelledMidSearch_PersistsCancellation(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	ledger := memory.NewLedger()
	ledger.Seed(track)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	source := &cancellingSource{FakeAudioSearcher: &downloadtest.FakeAudioSearcher{}, cancel: cancel}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(source), AudioStore: newFakeAudioStore()})

	_ = svc.Execute(ctx, core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if got := downloadtest.CommittedTrack(t, ledger, track.ID).FailureReason; got != string(music.FailureAcquisitionCancelled) {
		t.Errorf("persisted failure_reason = %q, want %q", got, music.FailureAcquisitionCancelled)
	}
}

func seedTrackInRepo(ledger *memory.Ledger, userId ids.UserId, settle func(*ledgerTrack)) ledgerTrack {
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	if settle != nil {
		settle(&track)
	}
	ledger.Seed(track)
	return track
}

func storedTrack(t *testing.T, ledger *memory.Ledger, track ledgerTrack) ledgerTrack {
	t.Helper()
	return downloadtest.CommittedTrack(t, ledger, track.ID)
}

func TestAcquire_StaleFailureDoesNotOverwriteReadyTrack(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := seedTrackInRepo(ledger, userId, readyWith("u/a/b/good.opus"))
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()})

	svc.RefuseQueued(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	got := storedTrack(t, ledger, track)
	if got.Status != core.TrackReady {
		t.Fatalf("status = %v, want ready: a stale failure overwrote a completed acquisition", got.Status)
	}
	if got.AudioRef == nil || *got.AudioRef != "u/a/b/good.opus" {
		t.Errorf("AudioRef = %v, want the concurrent success's audio kept", got.AudioRef)
	}
}

func TestAcquire_DuplicateFailureKeepsOriginalReason(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := seedTrackInRepo(ledger, userId, func(tr *ledgerTrack) {
		makeFailed(tr, string(music.FailureDownloadFailed))
	})
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()})

	svc.RefuseQueued(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	got := storedTrack(t, ledger, track)
	if got.FailureReason != string(music.FailureDownloadFailed) {
		t.Errorf("FailureReason = %v, want the first failure's reason kept", got.FailureReason)
	}
}

func TestAcquire_FailureOnPendingTrackStillMarksFailed(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := seedTrackInRepo(ledger, userId, nil)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()})

	svc.RefuseQueued(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	got := storedTrack(t, ledger, track)
	if got.Status != core.TrackFailed {
		t.Errorf("status = %v, want failed", got.Status)
	}
}

func TestResolveIdentity_QueryCarriesTheTracksDuration(t *testing.T) {
	stub := &stubResolver{}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{Title: "Circles", Artist: "Post Malone", CatalogDuration: music.KnownTrackLength(215)}}

	pipeline.ResolveIdentity(t.Context(), stub, ac)

	if len(stub.queries) != 1 || stub.queries[0].DurationSeconds != 215 {
		t.Errorf("queries = %+v, want one carrying a length of 215 seconds", stub.queries)
	}
}

func TestResolveIdentity_QueryCarriesEveryFactTheLibraryKnowsOfTheTrack(t *testing.T) {
	explicit := true
	stub := &stubResolver{}
	ac := &pipeline.AcquisitionContext{Track: pipeline.TrackRef{
		Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", ISRC: "USUM71915000",
		Year: 2019, TrackNumber: 3, CatalogDuration: music.KnownTrackLength(215), CatalogExplicit: &explicit, CatalogMBID: "mbid-1",
		CatalogSources: []core.CatalogSource{{Provider: "deezer", ExternalID: "42", URL: "https://deezer.example/42"}},
	}}

	pipeline.ResolveIdentity(t.Context(), stub, ac)

	want := music.RecordingIdentity{
		Title: "Circles", Artist: "Post Malone", Album: "Hollywood's Bleeding", ISRC: "USUM71915000",
		Year: 2019, Position: music.TrackPosition{Track: 3}, DurationSeconds: 215, Explicit: &explicit, RecordingMBID: "mbid-1",
		Sources: []music.ProviderRef{{Provider: "deezer", ExternalID: "42", URL: "https://deezer.example/42"}},
	}
	if len(stub.queries) != 1 || !reflect.DeepEqual(stub.queries[0], want) {
		t.Errorf("queries = %+v, want one carrying %+v", stub.queries, want)
	}
}

func seeding(prior []core.PriorRejection) func(*memory.RejectionRepo, ids.TrackId) {
	return func(repo *memory.RejectionRepo, trackID ids.TrackId) { repo.Seed(trackID, prior...) }
}

func priorRejectionsOnTheRunsBasis(urls ...string) []core.PriorRejection {
	prior := make([]core.PriorRejection, len(urls))
	for i, u := range urls {
		prior[i] = core.PriorRejection{SourceKey: sourcekey.Of(u), Basis: &core.RejectionBasis{}}
	}
	return prior
}

const (
	drmURL   = "https://soundcloud.com/bran-van-3000/drinking-in-l-a-3"
	otherURL = "https://youtube.com/watch?v=dQw4w9WgXcQ"
)

func namedCandidate(url string) core.AudioCandidate {
	return downloadtest.Candidate(
		url,
		downloadtest.WithTitle("Lil Tecca - Fell In Love"),
		downloadtest.WithSource("fake"),
	)
}

func retryWith(t *testing.T, prepare func(*memory.RejectionRepo, ids.TrackId), urls ...string) (*downloadtest.FakeAudioSearcher, *memory.Ledger, ids.TrackId, *memory.RejectionRepo) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := queuedTrack(t, ledger, userId)
	rejections := memory.NewRejectionRepo(clock.Now, track.ID)
	prepare(rejections, track.ID)
	searcher := &downloadtest.FakeAudioSearcher{DownloadErr: errors.New("boom")}
	for _, u := range urls {
		searcher.Results = append(searcher.Results, namedCandidate(u))
	}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: newFakeAudioStore()}, withServiceRejections(rejections))
	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})
	return searcher, ledger, track.ID, rejections
}

func TestExecute_RetrySkipsAURLRejectedAsDRMTenDaysAgo(t *testing.T) {
	searcher, _, _, store := retryWith(t, seeding(priorRejectionsOnTheRunsBasis(drmURL)), drmURL, otherURL)

	if len(searcher.DownloadURLs) != 1 || searcher.DownloadURLs[0] != otherURL {
		t.Errorf("download attempts = %v, want only %q", searcher.DownloadURLs, otherURL)
	}
	if got := clock.Now().Sub(store.LastSince()); got < 29*24*time.Hour || got > 31*24*time.Hour {
		t.Errorf("active keys asked since %v ago, want about 30 days", got)
	}
}

func TestExecute_RetryAttemptsAPriorRejectionWhenItIsTheOnlyCandidate(t *testing.T) {
	searcher, _, _, _ := retryWith(t, seeding(priorRejectionsOnTheRunsBasis(drmURL)), drmURL)

	if len(searcher.DownloadURLs) != 1 || searcher.DownloadURLs[0] != drmURL {
		t.Errorf("download attempts = %v, want the only candidate %q", searcher.DownloadURLs, drmURL)
	}
}

func TestExecute_ASearchLengthRejectionIsNotRemembered(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := queuedTrack(t, ledger, userId)
	track = withCatalogLength(ledger, track, 200)
	audio := filepath.Join(t.TempDir(), "song.mp3")
	if err := writeFixture(audio, []byte("audio")); err != nil {
		t.Fatalf("write audio: %v", err)
	}
	short := namedCandidate("https://youtube.com/watch?v=shortshort1")
	short.Duration = music.KnownTrackLength(30)
	downloaded := namedCandidate(otherURL)
	searcher := &downloadtest.FakeAudioSearcher{Results: []core.AudioCandidate{short, downloaded}, DownloadPath: audio}
	store := memory.NewRejectionRepo(clock.Now, track.ID)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: newFakeAudioStore()}, withServiceRejections(store), withServiceProber(&queueProber{durations: []float64{30}}))

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if slices.Contains(searcher.DownloadURLs, short.URL) {
		t.Fatalf("download attempts = %v, the search-length candidate must never be downloaded", searcher.DownloadURLs)
	}
	recorded := store.Recorded()
	if len(recorded) != 1 || recorded[0].Reason != "duration" || recorded[0].SourceKey != sourcekey.Of(downloaded.URL) {
		t.Fatalf("recorded = %+v, want only the probed duration rejection for %q", recorded, downloaded.URL)
	}
	if got := recorded[0].TrackID; got != track.ID {
		t.Errorf("recorded track = %q, want the run's own track %q so the next run finds the row", got, track.ID.String())
	}
}

const (
	recordedLength = 200.0
	runMBID        = "11111111-2222-3333-4444-555555555555"
)

func retryOnALength(t *testing.T, prior []core.PriorRejection, urls ...string) (*downloadtest.FakeAudioSearcher, *memory.RejectionRepo) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := queuedTrack(t, ledger, userId)
	track = withCatalogLength(ledger, track, recordedLength)
	searcher := &downloadtest.FakeAudioSearcher{DownloadErr: errors.New("boom")}
	for _, u := range urls {
		searcher.Results = append(searcher.Results, namedCandidate(u))
	}
	store := memory.NewRejectionRepo(clock.Now, track.ID)
	store.Seed(track.ID, prior...)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: newFakeAudioStore()}, withServiceRejections(store), withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: runMBID}}))
	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})
	return searcher, store
}

func priorRejectionOn(url string, basis *core.RejectionBasis) []core.PriorRejection {
	return []core.PriorRejection{{SourceKey: sourcekey.Of(url), Basis: basis}}
}

func TestExecute_APriorRejectionJudgedOnAnotherLengthIsRetried(t *testing.T) {
	prior := priorRejectionOn(drmURL, &core.RejectionBasis{ExpectedSeconds: 150, ReferenceMBID: runMBID})

	searcher, _ := retryOnALength(t, prior, drmURL, otherURL)

	if !slices.Contains(searcher.DownloadURLs, drmURL) {
		t.Errorf("download attempts = %v, want %q retried: its rejection was judged on 150s, the run expects %vs", searcher.DownloadURLs, drmURL, recordedLength)
	}
}

func TestExecute_APriorRejectionOnTheSameBasisIsSkipped(t *testing.T) {
	prior := priorRejectionOn(drmURL, &core.RejectionBasis{ExpectedSeconds: recordedLength, ReferenceMBID: runMBID})

	searcher, _ := retryOnALength(t, prior, drmURL, otherURL)

	if len(searcher.DownloadURLs) != 1 || searcher.DownloadURLs[0] != otherURL {
		t.Errorf("download attempts = %v, want only %q", searcher.DownloadURLs, otherURL)
	}
}

func TestExecute_APriorRejectionWithNoBasisIsIgnored(t *testing.T) {
	searcher, _ := retryOnALength(t, priorRejectionOn(drmURL, nil), drmURL, otherURL)

	if !slices.Contains(searcher.DownloadURLs, drmURL) {
		t.Errorf("download attempts = %v, want %q retried: its rejection has no recorded basis", searcher.DownloadURLs, drmURL)
	}
}

func TestExecute_APriorRejectionJudgedOnAnotherRecordingIsRetried(t *testing.T) {
	prior := priorRejectionOn(drmURL, &core.RejectionBasis{ExpectedSeconds: recordedLength, ReferenceMBID: "another-recording"})

	searcher, _ := retryOnALength(t, prior, drmURL, otherURL)

	if !slices.Contains(searcher.DownloadURLs, drmURL) {
		t.Errorf("download attempts = %v, want %q retried: its rejection was judged against another MBID", searcher.DownloadURLs, drmURL)
	}
}

func TestExecute_RecordsTheBasisWithEachLastingRejection(t *testing.T) {
	audio := filepath.Join(t.TempDir(), "song.mp3")
	if err := writeFixture(audio, []byte("audio")); err != nil {
		t.Fatalf("write audio: %v", err)
	}
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := queuedTrack(t, ledger, userId)
	track = withCatalogLength(ledger, track, recordedLength)
	searcher := &downloadtest.FakeAudioSearcher{Results: []core.AudioCandidate{namedCandidate(otherURL)}, DownloadPath: audio}
	store := memory.NewRejectionRepo(clock.Now, track.ID)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: newFakeAudioStore()}, withServiceRejections(store), withServiceProber(&queueProber{durations: []float64{30}}), withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: runMBID}}))

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	want := core.RejectionBasis{ExpectedSeconds: recordedLength, ReferenceMBID: runMBID}
	if recorded := store.Recorded(); len(recorded) != 1 || recorded[0].Basis != want {
		t.Errorf("recorded = %+v, want one rejection carrying basis %+v", recorded, want)
	}
}

func TestExecute_FailingRejectionStoreNeverChangesTheOutcome(t *testing.T) {
	failing := func(repo *memory.RejectionRepo, _ ids.TrackId) {
		repo.FailActive(errors.New("db down"))
		repo.FailRecord(errors.New("db down"))
	}

	searcher, ledger, trackId, _ := retryWith(t, failing, otherURL)

	if len(searcher.DownloadURLs) != 1 {
		t.Errorf("download attempts = %v, want the candidate still tried", searcher.DownloadURLs)
	}
	if got := downloadtest.CommittedTrack(t, ledger, trackId).Status; got != core.TrackFailed {
		t.Errorf("status = %v, want failed from the download, not the store", got)
	}
}

func TestExecuteReplace_ExcludesStoredKeysAndRejectedSourceKeys(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := readyTrackWithSource(ledger, userId, "https://youtube.com/watch?v=wrongwrong1")
	track.RejectedSourceKeys = []core.SourceKey{sourcekey.Of("https://youtube.com/watch?v=earlier0000")}
	ledger.Seed(track)
	store := newFakeAudioStore()
	store.stored["u/a/b/c.mp3"] = true
	var results []core.AudioCandidate
	for _, u := range []string{"https://youtube.com/watch?v=earlier0000", drmURL, otherURL} {
		results = append(results, downloadtest.Candidate(
			u,
			downloadtest.WithTitle("The Weeknd - Blinding Lights"),
			downloadtest.WithSource("fake"),
		))
	}
	searcher := &downloadtest.FakeAudioSearcher{Results: results, DownloadErr: errors.New("boom")}
	rejections := memory.NewRejectionRepo(clock.Now, track.ID)
	rejections.Seed(track.ID, priorRejectionsOnTheRunsBasis(drmURL)...)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store}, withServiceRejections(rejections))

	_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if len(searcher.DownloadURLs) != 1 || searcher.DownloadURLs[0] != otherURL {
		t.Errorf("download attempts = %v, want only %q", searcher.DownloadURLs, otherURL)
	}
}

func transientSearchError() *downloadtest.FakeAudioSearcher {
	return &downloadtest.FakeAudioSearcher{SearchErr: &core.SourceUnavailableError{Source: "fake", Err: errors.New("http error 503")}}
}

func executeOnAttempt(t *testing.T, searcher *downloadtest.FakeAudioSearcher, attempt int) (ledgerTrack, *downloadtest.RecordingPublisher, error) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	ledger := memory.NewLedger()
	ledger.Seed(track)
	pub := downloadtest.NewRecordingPublisher()
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: newFakeAudioStore()}, withServiceEvents(pub))

	execErr := svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID, Attempt: attempt, Claim: 1, SchedulerOwned: true})

	return storedTrack(t, ledger, track), pub, execErr
}

func TestExecute_TransientFailureBelowTheAttemptCap_ReturnsRetryableAndLeavesTheTrackPending(t *testing.T) {
	for attempt := 1; attempt < pipeline.MaxAcquisitionAttempts; attempt++ {
		stored, pub, execErr := executeOnAttempt(t, transientSearchError(), attempt)
		if pub == nil {
			t.Fatal("no publisher")
		}

		if !errors.Is(execErr, pipeline.ErrAcquisitionRetryable) {
			t.Errorf("attempt %d: err = %v, want ErrAcquisitionRetryable", attempt, execErr)
		}
		if stored.Status != core.TrackPending {
			t.Errorf("attempt %d: status = %v, want pending", attempt, stored.Status)
		}
		if got := pub.Count(events.TypeTrackAcquisitionFailed); got != 0 {
			t.Errorf("attempt %d: failed publishes = %d, want 0", attempt, got)
		}
	}
}

func TestExecute_TransientFailureOnTheLastAttempt_SettlesFailedAsSourceUnavailable(t *testing.T) {
	stored, pub, execErr := executeOnAttempt(t, transientSearchError(), pipeline.MaxAcquisitionAttempts)
	if pub == nil {
		t.Fatal("no publisher")
	}

	if errors.Is(execErr, pipeline.ErrAcquisitionRetryable) {
		t.Errorf("err = %v, want a terminal failure", execErr)
	}
	if stored.Status != core.TrackFailed {
		t.Fatalf("status = %v, want failed", stored.Status)
	}
	if got := stored.FailureReason; got != string(music.FailureSourceUnavailable) {
		t.Errorf("failure reason = %q, want %q", got, music.FailureSourceUnavailable)
	}
	if got := pub.Count(events.TypeTrackAcquisitionFailed); got != 1 {
		t.Errorf("failed publishes = %d, want 1", got)
	}
}

func TestExecute_PermanentFailureOnTheFirstAttempt_SettlesFailedAsNoMatch(t *testing.T) {
	stored, _, execErr := executeOnAttempt(t, &downloadtest.FakeAudioSearcher{}, 1)

	if errors.Is(execErr, pipeline.ErrAcquisitionRetryable) {
		t.Errorf("err = %v, want a terminal failure", execErr)
	}
	if stored.Status != core.TrackFailed {
		t.Fatalf("status = %v, want failed", stored.Status)
	}
	if got := stored.FailureReason; !strings.HasPrefix(got, string(music.FailureNoMatchFound)) {
		t.Errorf("failure reason = %q, want prefix %q", got, music.FailureNoMatchFound)
	}
}

type unknownTopicSource struct{}

func (unknownTopicSource) Name() core.SourceName { return "unknown-topic" }

func (unknownTopicSource) Find(_ context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	return []core.AudioCandidate{downloadtest.Candidate(
		"https://www.youtube.com/watch?v=topicAAAAAA",
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithChannel("The Weeknd - Topic"),
		downloadtest.WithCategories([]string{"Music"}),
		downloadtest.WithDuration(200),
	)}, nil
}

func (unknownTopicSource) Fetch(ctx context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	fetched, err := errtest.SurfaceValue(downloadtest.FreshAudioSource{}.Fetch(ctx, c, outDir))
	fetched.Format = core.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 128}
	return fetched, err
}

func acquireUnknownTopicWithFloor(t *testing.T, opts ...any) (ledgerTrack, error) {
	t.Helper()
	return acquireUnknownTopicIn(t, t.Context(), opts...)
}

func acquireUnknownTopicIn(t *testing.T, ctx context.Context, opts ...any) (ledgerTrack, error) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	track.StoredDuration = music.KnownTrackLength(200)
	ledger.Seed(track)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(unknownTopicSource{}), AudioStore: &bytesAudioStore{objects: map[core.AudioRef]string{}}}, append([]any{
		withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: "mb-blinding"}}),
		withServiceIdentifier(&stubIdentifier{}),
	}, opts...)...)
	err := svc.Execute(ctx, core.AcquisitionJob{UserID: userId, TrackID: track.ID})
	return storedTrack(t, ledger, track), err
}

func TestExecute_FloorAboveTheCandidatesConfidenceFailsAsNoConfidentMatch(t *testing.T) {
	track, err := acquireUnknownTopicWithFloor(t, withTestConfidenceFloor(0.9))
	if !errors.Is(err, pipeline.ErrNoConfidentMatch) {
		t.Fatalf("err = %v, want ErrNoConfidentMatch", err)
	}
	if track.Status != core.TrackFailed {
		t.Errorf("status = %v, want failed", track.Status)
	}
}

func TestExecute_DefaultFloorStoresTheSameCandidate(t *testing.T) {
	track, err := acquireUnknownTopicWithFloor(t)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if track.Status != core.TrackReady {
		t.Errorf("status = %v, want ready", track.Status)
	}
}

type m4aAudioSource struct{ downloadtest.FreshAudioSource }

func (m4aAudioSource) Fetch(_ context.Context, _ core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	path := filepath.Join(outDir, "audio.m4a")
	return fetchedFrom(path, writeFixture(path, []byte("aac bytes")))
}

func TestExecuteReplace_AnM4AReplacesAnOldMP3AndDropsIt(t *testing.T) {
	ledger, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(m4aAudioSource{}), AudioStore: store})

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v", err)
	}

	row := downloadtest.CommittedTrack(t, ledger, trackId)
	if row.AudioRef == nil || filepath.Ext(string(*row.AudioRef)) != ".m4a" {
		t.Fatalf("audio_ref = %v, want an .m4a key", row.AudioRef)
	}
	if got := store.objects[*row.AudioRef]; got != "aac bytes" {
		t.Errorf("object at the committed ref = %q, want the m4a audio", got)
	}
	if _, stillThere := store.objects[originalRef]; stillThere {
		t.Errorf("old mp3 %q still stored, want it deleted after the swap", originalRef)
	}
}

type brokenArtTrackSource struct{ finds int }

func (*brokenArtTrackSource) Name() core.SourceName { return "ytmsearch" }

func (s *brokenArtTrackSource) Find(_ context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	s.finds++
	return []core.AudioCandidate{downloadtest.Candidate(
		"https://music.youtube.com/watch?v=artTrackAAA",
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithKind(core.KindOfficialAudio),
	)}, nil
}

func (*brokenArtTrackSource) Fetch(_ context.Context, _ core.AudioCandidate, _ string) (core.FetchedAudio, error) {
	return core.FetchedAudio{}, errors.New("yt-dlp download: exit status 1")
}

func TestExecuteReplace_AFailedFirstTierDownloadFallsBackToTheTextSearch(t *testing.T) {
	ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
	first := &brokenArtTrackSource{}
	registry := pipeline.NewSourceRegistryWithFallback([]ports.AudioSource{first}, []ports.AudioSource{downloadtest.FreshAudioSource{}})
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: registry, AudioStore: store})

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v, want the fallback candidate to succeed", err)
	}
	row := downloadtest.CommittedTrack(t, ledger, trackId)
	if row.AudioRef == nil || store.objects[*row.AudioRef] != "new bytes" {
		t.Fatalf("stored audio = %v, want the fallback source's audio", row.AudioRef)
	}
	if first.finds != 1 {
		t.Errorf("first tier searched %d times, want 1 (the retry asks only the fallback)", first.finds)
	}
}

func TestExecuteReplace_NoFallbackRetryWhenTheFallbackAlreadyRan(t *testing.T) {
	ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
	unresolvedBroken := &findStubSource{name: "ytdlp", found: []core.AudioCandidate{titledCandidate("https://www.youtube.com/watch?v=brokenAAAAA")}, fetchErr: errors.New("exit status 1")}
	first := &findStubSource{name: "ytmsearch"}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistryWithFallback([]ports.AudioSource{first}, []ports.AudioSource{unresolvedBroken}), AudioStore: store})

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err == nil {
		t.Fatal("ExecuteReplace = nil, want the download failure")
	}
	if unresolvedBroken.finds != 1 {
		t.Errorf("fallback searched %d times, want exactly 1", unresolvedBroken.finds)
	}
}

func TestExecuteReplace_FailsCleanlyWhenNoFactIdentifiesTheCurrentFile(t *testing.T) {
	ledger, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	row := downloadtest.CommittedTrack(t, ledger, trackId)
	row.AudioSourceURL = nil
	row.StoredDuration = music.TrackLength{}
	ledger.Seed(row)
	source := &findStubSource{name: "ytmsearch", found: []core.AudioCandidate{titledCandidate("https://www.youtube.com/watch?v=otherAAAAAA")}}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(source), AudioStore: store})

	err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId})

	if !errors.Is(err, pipeline.ErrReplaceFactMissing) {
		t.Fatalf("ExecuteReplace = %v, want ErrReplaceFactMissing", err)
	}
	if errors.Is(err, pipeline.ErrAcquisitionRetryable) {
		t.Error("a missing fact is not retryable")
	}
	if source.finds != 0 {
		t.Errorf("sources searched %d times, want 0 (the replace must not run blind)", source.finds)
	}
	if got := store.objects[originalRef]; got != "original bytes" || len(store.objects) != 1 {
		t.Errorf("store = %v, want only the original audio untouched", store.objects)
	}
	if got := downloadtest.CommittedTrack(t, ledger, trackId).AudioRef; got == nil || *got != originalRef {
		t.Errorf("track audio ref = %v, want %q kept", got, originalRef)
	}
}

type lengthRecordingSource struct {
	downloadtest.FreshAudioSource
	requested []float64
}

func (s *lengthRecordingSource) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	s.requested = append(s.requested, req.Duration.Seconds())
	return errtest.SurfaceValue(s.FreshAudioSource.Find(ctx, req))
}

func TestExecuteReplace_TheStoredLengthIsNotTheTarget(t *testing.T) {
	ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
	row := downloadtest.CommittedTrack(t, ledger, trackId)
	row.StoredDuration = music.KnownTrackLength(112)
	ledger.Seed(row)
	resolver := &stubResolver{identity: core.ResolvedRecording{MBID: "e7ca1ccd-65cf-43e3-9964-ffb5a0479077", Duration: music.KnownTrackLength(128)}}
	source := &lengthRecordingSource{}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(source), AudioStore: store}, withServiceResolver(resolver))

	_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId})

	if len(resolver.queries) != 1 || resolver.queries[0].DurationSeconds != 0 {
		t.Errorf("resolver queries = %+v, want one with no length: the stored 112 s is not a target", resolver.queries)
	}
	if len(source.requested) == 0 || source.requested[0] != 128 {
		t.Errorf("search lengths = %v, want the MusicBrainz 128 s, not the stored 112 s", source.requested)
	}
}

type storedBytesReader struct {
	store *bytesAudioStore
	err   error
}

func (r storedBytesReader) CopyStored(_ context.Context, audioRef core.AudioRef, dir string) (string, error) {
	if r.err != nil {
		return "", r.err
	}
	path := filepath.Join(dir, "stored"+filepath.Ext(string(audioRef)))
	return path, writeFixture(path, []byte(r.store.objects[audioRef]))
}

type contentRecordingIdentifier struct {
	mu       sync.Mutex
	contents []string
	storedID string
}

func (i *contentRecordingIdentifier) Identify(_ context.Context, path string, _ music.TrackLength) (core.RecordingMatch, error) {
	data, err := readFixture(path)
	if err != nil {
		return core.RecordingMatch{}, err
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	i.contents = append(i.contents, string(data))
	if string(data) == "original bytes" {
		return core.RecordingMatch{FingerprintID: core.FingerprintID(i.storedID)}, nil
	}
	return core.RecordingMatch{}, nil
}

func (i *contentRecordingIdentifier) identifiedStoredFile() int {
	i.mu.Lock()
	defer i.mu.Unlock()
	n := 0
	for _, c := range i.contents {
		if c == "original bytes" {
			n++
		}
	}
	return n
}

func seedUnknownSourceTrack(t *testing.T, ledger *memory.Ledger, trackId ids.TrackId) {
	t.Helper()
	row := downloadtest.CommittedTrack(t, ledger, trackId)
	row.AudioSourceURL = nil
	row.StoredDuration = music.KnownTrackLength(112)
	ledger.Seed(row)
}

func TestExecuteReplace_FingerprintsTheStoredFileOnce(t *testing.T) {
	tests := map[string]struct {
		clearSource bool
		wantCalls   int
		wantLogged  bool
	}{
		"no source url identifies the stored file once": {clearSource: true, wantCalls: 1, wantLogged: true},
		"a known source url does not":                   {clearSource: false, wantCalls: 0, wantLogged: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
			if tt.clearSource {
				seedUnknownSourceTrack(t, ledger, trackId)
			}
			identifier := &contentRecordingIdentifier{storedID: "acoustid-of-the-stored-file"}
			logs := logging.CaptureText(t, slog.LevelInfo)
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store}, withServiceIdentifier(identifier), withServiceStoredAudio(storedBytesReader{store: store}))

			if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
				t.Fatalf("ExecuteReplace: %v", err)
			}

			if got := identifier.identifiedStoredFile(); got != tt.wantCalls {
				t.Errorf("stored file identified %d times, want %d", got, tt.wantCalls)
			}
			logged := strings.Contains(logs.String(), "acquisition.replace_current_file_fingerprinted") &&
				strings.Contains(logs.String(), "stored_acoustid=acoustid-of-the-stored-file")
			if logged != tt.wantLogged {
				t.Errorf("fingerprint of the stored file logged = %v, want %v", logged, tt.wantLogged)
			}
		})
	}
}

func TestExecuteReplace_AFailedStoredCopyIsLoggedAndTheReplaceStillRuns(t *testing.T) {
	ledger, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	seedUnknownSourceTrack(t, ledger, trackId)
	identifier := &contentRecordingIdentifier{storedID: "never-recorded"}
	logs := logging.CaptureText(t, slog.LevelInfo)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store}, withServiceIdentifier(identifier), withServiceStoredAudio(storedBytesReader{store: store, err: errors.New("object storage unavailable")}))

	if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v, want the replace to carry on without the stored fingerprint", err)
	}

	if !strings.Contains(logs.String(), "acquisition.replace_current_file_fingerprint_failed") {
		t.Errorf("logs = %q, want the failed stored copy reported", logs.String())
	}
	if strings.Contains(logs.String(), "acquisition.replace_current_file_fingerprinted") {
		t.Error("a failed copy must not log a fingerprint")
	}
	row := downloadtest.CommittedTrack(t, ledger, trackId)
	if row.AudioRef == nil || *row.AudioRef == originalRef {
		t.Errorf("audio_ref = %v, want the replace to have swapped in the new audio", row.AudioRef)
	}
}

func TestExecuteReplace_TheStoredCopyWorkspaceIsRemovedWhateverTheOutcome(t *testing.T) {
	tests := map[string]error{
		"after a successful identify": nil,
		"after a failed copy":         errors.New("object storage unavailable"),
	}
	for name, copyErr := range tests {
		t.Run(name, func(t *testing.T) {
			ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
			seedUnknownSourceTrack(t, ledger, trackId)
			ws := newCreationRecordingWorkspace()
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store, Workspace: ws}, withServiceIdentifier(&contentRecordingIdentifier{}), withServiceStoredAudio(storedBytesReader{store: store, err: copyErr}))

			if err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}); err != nil {
				t.Fatalf("ExecuteReplace: %v", err)
			}

			if storedDirs := removedStoredCopyDirs(t, ws.createdDirs()); storedDirs != 1 {
				t.Errorf("stored copy dirs created = %d, want 1", storedDirs)
			}
		})
	}
}

func removedStoredCopyDirs(t *testing.T, createdDirs []string) int {
	t.Helper()
	storedDirs := 0
	for _, dir := range createdDirs {
		if !strings.Contains(dir, "stored-") {
			continue
		}
		storedDirs++
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Errorf("stored copy dir %s still exists (stat err = %v)", dir, err)
		}
	}
	return storedDirs
}

type uploadsByBytesSource struct {
	mu      sync.Mutex
	uploads map[string]string
	found   []core.AudioCandidate
	fetched []string
}

func (s *uploadsByBytesSource) Name() core.SourceName { return "uploads" }

func (s *uploadsByBytesSource) Find(_ context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	return s.found, nil
}

func (s *uploadsByBytesSource) Fetch(_ context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	s.mu.Lock()
	s.fetched = append(s.fetched, c.URL)
	s.mu.Unlock()
	path := filepath.Join(outDir, "audio.mp3")
	return fetchedFrom(path, writeFixture(path, []byte(s.uploads[c.URL])))
}

type acoustIDByBytesIdentifier struct {
	byBytes map[string]core.RecordingMatch
}

func (i acoustIDByBytesIdentifier) Identify(_ context.Context, path string, _ music.TrackLength) (core.RecordingMatch, error) {
	data, err := readFixture(path)
	if err != nil {
		return core.RecordingMatch{}, err
	}
	return i.byBytes[string(data)], nil
}

const (
	sameLengthCurrentURL = "https://www.youtube.com/watch?v=currentFile"
	sameLengthOtherURL   = "https://www.youtube.com/watch?v=otherUpload"
	recordingMBID        = "e7ca1ccd-65cf-43e3-9964-ffb5a0479077"
)

func sameLengthUploads() *uploadsByBytesSource {
	return &uploadsByBytesSource{
		uploads: map[string]string{sameLengthCurrentURL: "the current file again", sameLengthOtherURL: "another upload"},
		found: []core.AudioCandidate{
			downloadtest.Candidate(
				sameLengthCurrentURL,
				downloadtest.WithTitle("Blinding Lights"),
				downloadtest.WithChannel("The Weeknd - Topic"),
				downloadtest.WithCategories([]string{"Music"}),
				downloadtest.WithDuration(112),
				downloadtest.WithViewCount(9000000),
			),
			downloadtest.Candidate(
				sameLengthOtherURL,
				downloadtest.WithTitle("Blinding Lights"),
				downloadtest.WithChannel("The Weeknd - Topic"),
				downloadtest.WithCategories([]string{"Music"}),
				downloadtest.WithDuration(112),
				downloadtest.WithViewCount(1000),
			),
		},
	}
}

func replaceOfAnUnknownSource(t *testing.T, source *uploadsByBytesSource, fingerprintsOf func(*bytesAudioStore) []any) (*bytesAudioStore, error) {
	t.Helper()
	ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
	seedUnknownSourceTrack(t, ledger, trackId)
	resolver := &stubResolver{identity: core.ResolvedRecording{MBID: recordingMBID, Duration: music.KnownTrackLength(112)}}
	options := append(fingerprintsOf(store), withServiceResolver(resolver))
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(source), AudioStore: store}, options...)
	return store, errtest.Surface(svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId}))
}

func storesBytes(store *bytesAudioStore, want string) bool {
	for _, stored := range store.objects {
		if stored == want {
			return true
		}
	}
	return false
}

func TestExecuteReplace_TheCurrentFileIsFoundByFingerprint(t *testing.T) {
	source := sameLengthUploads()
	identifier := acoustIDByBytesIdentifier{byBytes: map[string]core.RecordingMatch{
		"original bytes":         {FingerprintID: "acoustid-of-the-stored-file", MBIDs: []core.MBID{recordingMBID}},
		"the current file again": {FingerprintID: "acoustid-of-the-stored-file", MBIDs: []core.MBID{recordingMBID}},
		"another upload":         {FingerprintID: "acoustid-of-another-upload", MBIDs: []core.MBID{recordingMBID}},
	}}

	store, err := replaceOfAnUnknownSource(t, source, func(s *bytesAudioStore) []any {
		return []any{withServiceIdentifier(identifier), withServiceStoredAudio(storedBytesReader{store: s})}
	})
	if err != nil {
		t.Fatalf("ExecuteReplace: %v, want the same-length upload with another fingerprint stored", err)
	}
	if !slices.Contains(source.fetched, sameLengthCurrentURL) || !slices.Contains(source.fetched, sameLengthOtherURL) {
		t.Errorf("fetched %v, want both same-length candidates tried", source.fetched)
	}
	if storesBytes(store, "the current file again") || !storesBytes(store, "another upload") {
		t.Errorf("store = %v, want only the upload with a different fingerprint", store.objects)
	}
}

func TestExecuteReplace_NoFingerprintExcludesNothing(t *testing.T) {
	tests := map[string]struct {
		stored     func(*bytesAudioStore) []any
		wantLogged string
	}{
		"the stored copy fails": {
			stored: func(s *bytesAudioStore) []any {
				return []any{withServiceStoredAudio(storedBytesReader{store: s, err: errors.New("object storage unavailable")})}
			},
			wantLogged: "the stored file could not be fingerprinted",
		},
		"AcoustID has no id for the stored file": {
			stored: func(s *bytesAudioStore) []any {
				return []any{withServiceStoredAudio(storedBytesReader{store: s})}
			},
			wantLogged: "the fingerprint lookup returned no id for the stored file",
		},
		"no stored-audio reader is wired": {
			stored:     func(*bytesAudioStore) []any { return nil },
			wantLogged: "no stored-audio reader or identifier is wired",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			source := sameLengthUploads()
			identifier := acoustIDByBytesIdentifier{byBytes: map[string]core.RecordingMatch{
				"the current file again": {FingerprintID: "acoustid-of-the-stored-file", MBIDs: []core.MBID{recordingMBID}},
				"another upload":         {FingerprintID: "acoustid-of-another-upload", MBIDs: []core.MBID{recordingMBID}},
			}}
			logs := logging.CaptureText(t, slog.LevelInfo)

			store, err := replaceOfAnUnknownSource(t, source, func(s *bytesAudioStore) []any {
				return append(tt.stored(s), withServiceIdentifier(identifier))
			})
			if err != nil {
				t.Fatalf("ExecuteReplace: %v, want the replace to carry on", err)
			}
			if !slices.Contains(source.fetched, sameLengthCurrentURL) {
				t.Errorf("fetched %v, want the same-length top candidate tried, not excluded", source.fetched)
			}
			if !storesBytes(store, "the current file again") {
				t.Errorf("store = %v, want the top candidate stored: nothing is excluded without a fingerprint", store.objects)
			}
			if !strings.Contains(logs.String(), "level=WARN msg=acquisition.replace_current_file_unidentified") ||
				!strings.Contains(logs.String(), tt.wantLogged) {
				t.Errorf("logs = %q, want the missing exclusion warned: %s", logs.String(), tt.wantLogged)
			}
		})
	}
}

func TestExecuteReplace_AnOutageWithOnlyTheCurrentFileLeftIsSourceUnavailableAndRecordsNothing(t *testing.T) {
	ledger, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	seedUnknownSourceTrack(t, ledger, trackId)
	healthy := &uploadsByBytesSource{
		uploads: map[string]string{sameLengthCurrentURL: "the current file again"},
		found: []core.AudioCandidate{
			downloadtest.Candidate(
				sameLengthCurrentURL,
				downloadtest.WithTitle("Blinding Lights"),
				downloadtest.WithChannel("The Weeknd - Topic"),
				downloadtest.WithCategories([]string{"Music"}),
				downloadtest.WithDuration(112),
			),
		},
	}
	rejections := memory.NewRejectionRepo(clock.Now, trackId)
	identifier := acoustIDByBytesIdentifier{byBytes: map[string]core.RecordingMatch{
		"original bytes":         {FingerprintID: "acoustid-of-the-stored-file", MBIDs: []core.MBID{recordingMBID}},
		"the current file again": {FingerprintID: "acoustid-of-the-stored-file", MBIDs: []core.MBID{recordingMBID}},
	}}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(outageSource(), healthy), AudioStore: store}, withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: recordingMBID, Duration: music.KnownTrackLength(112)}}), withServiceIdentifier(identifier), withServiceStoredAudio(storedBytesReader{store: store}), withServiceRejections(rejections))

	err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId})

	if pipeline.FailureCodeOf(err) != string(music.FailureSourceUnavailable) {
		t.Errorf("failure code = %q (%v), want source_unavailable: a source was down and the only candidate left was the current file", pipeline.FailureCodeOf(err), err)
	}
	if recorded := rejections.Recorded(); len(recorded) != 0 {
		t.Errorf("recorded = %+v, want nothing: the current file is not a lasting rejection", recorded)
	}
	if got := store.objects[originalRef]; got != "original bytes" {
		t.Errorf("stored audio = %q, want the original kept", got)
	}
}

func TestExecuteReplace_TheCurrentFileIsFoundWithoutAResolvedRecording(t *testing.T) {
	ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
	seedUnknownSourceTrack(t, ledger, trackId)
	source := sameLengthUploads()
	identifier := acoustIDByBytesIdentifier{byBytes: map[string]core.RecordingMatch{
		"original bytes":         {FingerprintID: "acoustid-of-the-stored-file"},
		"the current file again": {FingerprintID: "acoustid-of-the-stored-file"},
		"another upload":         {FingerprintID: "acoustid-of-another-upload"},
	}}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(source), AudioStore: store}, withServiceResolver(&stubResolver{}), withServiceIdentifier(identifier), withServiceStoredAudio(storedBytesReader{store: store}))

	err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId})
	if err != nil {
		t.Fatalf("ExecuteReplace: %v, want the other upload stored", err)
	}
	if storesBytes(store, "the current file again") || !storesBytes(store, "another upload") {
		t.Errorf("store = %v, want only the upload with a different fingerprint", store.objects)
	}
}

const (
	prodOverRejectedUpload = "https://www.youtube.com/watch?v=FjkkqbEbFOY"
	prodOverCurrentSource  = "https://music.youtube.com/watch?v=NxTPVbk-FZQ"
)

func prodOverTrack(ledger *memory.Ledger, userId ids.UserId, settle func(*ledgerTrack)) ledgerTrack {
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Over", Artist: "LUCKI", Album: "Watch My Back"})
	settle(&track)
	track.RejectedSourceKeys = []core.SourceKey{"youtube:FjkkqbEbFOY"}
	ledger.Seed(track)
	return track
}

func prodOverCandidates() []core.AudioCandidate {
	return []core.AudioCandidate{
		downloadtest.Candidate(
			prodOverRejectedUpload,
			downloadtest.WithTitle("Lucki Ecks -  Over"),
			downloadtest.WithChannel("DatPiff"),
			downloadtest.WithDuration(138),
			downloadtest.WithKind(core.KindUpload),
			downloadtest.WithSource("fake"),
		),
		downloadtest.Candidate(
			prodOverCurrentSource,
			downloadtest.WithTitle("Over"),
			downloadtest.WithChannel("LUCKI"),
			downloadtest.WithDuration(136),
			downloadtest.WithSource("fake"),
		),
	}
}

func TestExecute_ExcludesTheUsersRejectedSources(t *testing.T) {
	missingFile := readyWith("lucki/watch-my-back/over.mp3")
	tests := []struct {
		name   string
		settle func(*ledgerTrack)
	}{
		{"first acquisition", func(*ledgerTrack) {}},
		{"retry after a failure", func(track *ledgerTrack) { makeFailed(track, "no match") }},
		{"reacquire of a missing file", missingFile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userId := ids.NewUserId(ids.Real())
			ledger := memory.NewLedger()
			track := prodOverTrack(ledger, userId, tt.settle)
			searcher := &downloadtest.FakeAudioSearcher{Results: prodOverCandidates(), DownloadErr: errors.New("boom")}
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: newFakeAudioStore()})

			_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

			if len(searcher.DownloadURLs) != 1 || searcher.DownloadURLs[0] != prodOverCurrentSource {
				t.Errorf("download attempts = %v, want only %q", searcher.DownloadURLs, prodOverCurrentSource)
			}
		})
	}
}

func TestExecute_FailsRatherThanDownloadTheOnlyCandidateTheUserRejected(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := prodOverTrack(ledger, userId, func(*ledgerTrack) {})
	searcher := &downloadtest.FakeAudioSearcher{Results: prodOverCandidates()[:1], DownloadErr: errors.New("boom")}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: newFakeAudioStore()})

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if len(searcher.DownloadURLs) != 0 {
		t.Errorf("download attempts = %v, want none: the only candidate is the one the user rejected", searcher.DownloadURLs)
	}
}

func TestExecuteReplace_StillExcludesTheUsersRejectedSourcesAndTheCurrentOne(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := prodOverTrack(ledger, userId, func(track *ledgerTrack) {
		downloadtest.MakeReady(track, "lucki/watch-my-back/over.mp3")
		useSource(track, prodOverCurrentSource)
	})
	store := newFakeAudioStore()
	store.stored["lucki/watch-my-back/over.mp3"] = true
	other := downloadtest.Candidate(
		"https://api.soundcloud.com/tracks/soundcloud%3Atracks%3A321193537",
		downloadtest.WithTitle("Over [prod. Ugly Friend]"),
		downloadtest.WithChannel("LUCKI"),
		downloadtest.WithDuration(136),
		downloadtest.WithKind(core.KindUpload),
		downloadtest.WithSource("fake"),
	)
	searcher := &downloadtest.FakeAudioSearcher{Results: append(prodOverCandidates(), other), DownloadErr: errors.New("boom")}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store})

	_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if len(searcher.DownloadURLs) != 1 || searcher.DownloadURLs[0] != other.URL {
		t.Errorf("download attempts = %v, want only %q", searcher.DownloadURLs, other.URL)
	}
}

type searcherDownloads struct {
	searcher *downloadtest.FakeAudioSearcher
}

func (searcherDownloads) MarkUnplayable(context.Context, []core.AudioCandidate) {}

func (d searcherDownloads) Download(ctx context.Context, url, outDir string) (core.FetchedAudio, error) {
	return fetchedFrom(d.searcher.Download(ctx, url, outDir))
}

func TestExecute_AMissingFileTriesItsStoredSourceFirst(t *testing.T) {
	const storedSource = "https://music.youtube.com/watch?v=NxTPVbk-FZQ"
	rivals := []string{
		"https://music.youtube.com/watch?v=aaaaaaaaaaa",
		"https://music.youtube.com/watch?v=aaaaaaaaaab",
		"https://music.youtube.com/watch?v=aaaaaaaaaac",
	}
	tests := []struct {
		name     string
		rejected []core.SourceKey
		inWindow bool
	}{
		{"the stored source goes in the first window", nil, true},
		{"a rejected stored source is never tried", []core.SourceKey{sourcekey.Of(storedSource)}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userId := ids.NewUserId(ids.Real())
			ledger := memory.NewLedger()
			track := readyTrackWithSource(ledger, userId, storedSource)
			track.RejectedSourceKeys = tt.rejected
			ledger.Seed(track)
			var found []core.AudioCandidate
			for _, u := range rivals {
				found = append(found, downloadtest.Candidate(
					u,
					downloadtest.WithTitle("Blinding Lights"),
					downloadtest.WithChannel("The Weeknd"),
					downloadtest.WithArtists([]string{"The Weeknd"}),
					downloadtest.WithKind(core.KindOfficialAudio),
					downloadtest.WithSource("fake"),
				))
			}
			searcher := &downloadtest.FakeAudioSearcher{Results: found, DownloadErr: errors.New("boom")}
			registry := pipeline.NewSourceRegistry(savedlink.MustNewSource(searcherDownloads{searcher}, savedlink.NoPageReader()), searcher)
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: registry, AudioStore: newFakeAudioStore()})

			_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

			firstWindow := searcher.DownloadURLs[:min(2, len(searcher.DownloadURLs))]
			if got := slices.Contains(firstWindow, storedSource); got != tt.inWindow {
				t.Errorf("first window = %v, stored source in it = %v, want %v", firstWindow, got, tt.inWindow)
			}
			if !tt.inWindow && slices.Contains(searcher.DownloadURLs, storedSource) {
				t.Errorf("download attempts = %v, want the rejected stored source never tried", searcher.DownloadURLs)
			}
		})
	}
}

func TestExecuteReplace_NeverOffersTheCurrentSourceAsTheKnownOne(t *testing.T) {
	const storedSource = "https://music.youtube.com/watch?v=NxTPVbk-FZQ"
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := readyTrackWithSource(ledger, userId, storedSource)
	store := newFakeAudioStore()
	store.stored["u/a/b/c.mp3"] = true
	rival := downloadtest.Candidate(
		"https://music.youtube.com/watch?v=aaaaaaaaaaa",
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithKind(core.KindOfficialAudio),
		downloadtest.WithArtists([]string{"The Weeknd"}),
		downloadtest.WithSource("fake"),
	)
	searcher := &downloadtest.FakeAudioSearcher{Results: []core.AudioCandidate{rival}, DownloadErr: errors.New("boom")}
	registry := pipeline.NewSourceRegistry(savedlink.MustNewSource(searcherDownloads{searcher}, savedlink.NoPageReader()), searcher)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: registry, AudioStore: store})

	_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if len(searcher.DownloadURLs) != 1 || searcher.DownloadURLs[0] != rival.URL {
		t.Errorf("download attempts = %v, want only %q", searcher.DownloadURLs, rival.URL)
	}
}

func TestExecuteReplace_NeverFetchesTheCurrentSourceAgainEvenWhenItRanksFirst(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	wrongURL := "https://youtube.com/watch?v=wrongwrong1"
	track := readyTrackWithSource(ledger, userId, wrongURL)
	store := newFakeAudioStore()
	store.stored["u/a/b/c.mp3"] = true
	var results []core.AudioCandidate
	for _, u := range []string{wrongURL, otherURL} {
		results = append(results, downloadtest.Candidate(
			u,
			downloadtest.WithTitle("The Weeknd - Blinding Lights"),
			downloadtest.WithSource("fake"),
		))
	}
	searcher := &downloadtest.FakeAudioSearcher{Results: results, DownloadErr: errors.New("boom")}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store})

	_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if len(searcher.DownloadURLs) != 1 || searcher.DownloadURLs[0] != otherURL {
		t.Errorf("download attempts = %v, want only %q, never the current source %q", searcher.DownloadURLs, otherURL, wrongURL)
	}
}

type lowConfidenceSource struct{ unknownTopicSource }

func (lowConfidenceSource) Name() core.SourceName { return "low-confidence" }

func (lowConfidenceSource) Find(_ context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	return []core.AudioCandidate{downloadtest.Candidate(
		"https://www.youtube.com/watch?v=reuploadAAA",
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithChannel("chill uploads"),
		downloadtest.WithDuration(220),
	)}, nil
}

func acquireLowConfidence(t *testing.T, opts ...any) (ledgerTrack, error) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	track.StoredDuration = music.KnownTrackLength(200)
	ledger.Seed(track)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(lowConfidenceSource{}), AudioStore: &bytesAudioStore{objects: map[core.AudioRef]string{}}}, append([]any{
		withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: "mb-blinding"}}),
		withServiceIdentifier(&stubIdentifier{}),
	}, opts...)...)
	err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})
	return storedTrack(t, ledger, track), err
}

func TestExecute_AConfiguredZeroFloorIsHonoured(t *testing.T) {
	track, err := acquireLowConfidence(t, withTestConfidenceFloor(0))
	if err != nil {
		t.Fatalf("a floor of 0 should store the held candidate, got %v", err)
	}
	if track.Status != core.TrackReady {
		t.Errorf("status = %v, want ready", track.Status)
	}

	_, err = acquireLowConfidence(t)
	if !errors.Is(err, pipeline.ErrNoConfidentMatch) {
		t.Errorf("with no option err = %v, want ErrNoConfidentMatch at the 0.5 default", err)
	}
}

type runBasis struct {
	catalogSeconds float64
	identity       core.ResolvedRecording
}

func (b runBasis) retry(t *testing.T, prior []core.PriorRejection) *downloadtest.FakeAudioSearcher {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := queuedTrack(t, ledger, userId)
	if b.catalogSeconds > 0 {
		track = withCatalogLength(ledger, track, b.catalogSeconds)
	}
	searcher := &downloadtest.FakeAudioSearcher{
		DownloadErr: errors.New("boom"),
		Results:     []core.AudioCandidate{namedCandidate(drmURL), namedCandidate(otherURL)},
	}
	rejections := memory.NewRejectionRepo(clock.Now, track.ID)
	rejections.Seed(track.ID, prior...)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: newFakeAudioStore()}, withServiceRejections(rejections), withServiceResolver(&stubResolver{identity: b.identity}))
	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})
	return searcher
}

func TestExecute_APriorRejectionJudgedOnTheResolvedLengthIsSkippedWhenTheTrackHasNoCatalogLength(t *testing.T) {
	prior := priorRejectionOn(drmURL, &core.RejectionBasis{ExpectedSeconds: 200, ReferenceMBID: runMBID})

	searcher := runBasis{identity: core.ResolvedRecording{MBID: runMBID, Duration: music.KnownTrackLength(200)}}.retry(t, prior)

	if len(searcher.DownloadURLs) != 1 || searcher.DownloadURLs[0] != otherURL {
		t.Errorf("download attempts = %v, want only %q: the run resolved 200s and %s, the same basis the rejection was judged on", searcher.DownloadURLs, otherURL, runMBID)
	}
}

func TestExecute_APriorRejectionJudgedWithNoLengthIsRetriedOnceTheCatalogLengthIsKnown(t *testing.T) {
	prior := priorRejectionOn(drmURL, &core.RejectionBasis{ExpectedSeconds: 0, ReferenceMBID: runMBID})

	searcher := runBasis{catalogSeconds: 200, identity: core.ResolvedRecording{MBID: runMBID}}.retry(t, prior)

	if !slices.Contains(searcher.DownloadURLs, drmURL) {
		t.Errorf("download attempts = %v, want %q retried: it was judged with no expected length, the run now expects 200s", searcher.DownloadURLs, drmURL)
	}
}

func TestExecute_APriorRejectionJudgedOnALengthIsRetriedWhenTheRunHasNoLength(t *testing.T) {
	prior := priorRejectionOn(drmURL, &core.RejectionBasis{ExpectedSeconds: 200, ReferenceMBID: runMBID})

	searcher := runBasis{identity: core.ResolvedRecording{MBID: runMBID}}.retry(t, prior)

	if !slices.Contains(searcher.DownloadURLs, drmURL) {
		t.Errorf("download attempts = %v, want %q retried: it was judged on 200s, the run knows no length", searcher.DownloadURLs, drmURL)
	}
}

func TestExecute_APriorRejectionJudgedWithNoMBIDIsRetriedOnceTheMBIDIsKnown(t *testing.T) {
	prior := priorRejectionOn(drmURL, &core.RejectionBasis{ExpectedSeconds: 200, ReferenceMBID: ""})

	searcher := runBasis{catalogSeconds: 200, identity: core.ResolvedRecording{MBID: runMBID}}.retry(t, prior)

	if !slices.Contains(searcher.DownloadURLs, drmURL) {
		t.Errorf("download attempts = %v, want %q retried: it was judged with no reference MBID, the run now has %s", searcher.DownloadURLs, drmURL, runMBID)
	}
}

func TestExecute_APriorRejectionJudgedOnAnMBIDIsRetriedWhenTheRunResolvesNone(t *testing.T) {
	prior := priorRejectionOn(drmURL, &core.RejectionBasis{ExpectedSeconds: 200, ReferenceMBID: runMBID})

	searcher := runBasis{catalogSeconds: 200, identity: core.ResolvedRecording{}}.retry(t, prior)

	if !slices.Contains(searcher.DownloadURLs, drmURL) {
		t.Errorf("download attempts = %v, want %q retried: it was judged against %s, the run resolved no MBID", searcher.DownloadURLs, drmURL, runMBID)
	}
}

func TestExecute_APriorRejectionAppliesOnlyWhileTheLengthIsWithinTheAuthoritativeWindow(t *testing.T) {
	cases := []struct {
		name     string
		recorded float64
		skipped  bool
	}{
		{"just inside above", 205.5, true},
		{"just inside below", 194.5, true},
		{"just outside above", 206.5, false},
		{"just outside below", 193.5, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prior := priorRejectionOn(drmURL, &core.RejectionBasis{ExpectedSeconds: tc.recorded, ReferenceMBID: runMBID})

			searcher := runBasis{catalogSeconds: 200, identity: core.ResolvedRecording{MBID: runMBID}}.retry(t, prior)

			if got := slices.Contains(searcher.DownloadURLs, drmURL); got == tc.skipped {
				t.Errorf("recorded %vs vs run 200s: %q downloaded = %v, want %v (attempts %v)", tc.recorded, drmURL, got, !tc.skipped, searcher.DownloadURLs)
			}
		})
	}
}

func TestExecute_AStaleRejectionDoesNotReviveASourceRejectedOnTheSameBasis(t *testing.T) {
	prior := []core.PriorRejection{
		{SourceKey: sourcekey.Of(drmURL), Basis: &core.RejectionBasis{ExpectedSeconds: 200, ReferenceMBID: runMBID}},
		{SourceKey: sourcekey.Of(otherURL), Basis: &core.RejectionBasis{ExpectedSeconds: 150, ReferenceMBID: runMBID}},
	}

	searcher := runBasis{catalogSeconds: 200, identity: core.ResolvedRecording{MBID: runMBID}}.retry(t, prior)

	if len(searcher.DownloadURLs) != 1 || searcher.DownloadURLs[0] != otherURL {
		t.Errorf("download attempts = %v, want only %q: its rejection is stale so not every candidate was skipped", searcher.DownloadURLs, otherURL)
	}
}

func TestExecuteReplace_RetriesAPriorRejectionJudgedOnAnotherLength(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := readyTrackWithSource(ledger, userId, "https://youtube.com/watch?v=wrongwrong1")
	track = withCatalogLength(ledger, track, 200)
	store := newFakeAudioStore()
	store.stored["u/a/b/c.mp3"] = true
	var results []core.AudioCandidate
	for _, u := range []string{drmURL, otherURL} {
		results = append(results, downloadtest.Candidate(
			u,
			downloadtest.WithTitle("The Weeknd - Blinding Lights"),
			downloadtest.WithSource("fake"),
		))
	}
	searcher := &downloadtest.FakeAudioSearcher{Results: results, DownloadErr: errors.New("boom")}
	rejections := memory.NewRejectionRepo(clock.Now, track.ID)
	rejections.Seed(track.ID, priorRejectionOn(drmURL, &core.RejectionBasis{ExpectedSeconds: 150, ReferenceMBID: runMBID})...)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store}, withServiceRejections(rejections), withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: runMBID}}))

	_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if !slices.Contains(searcher.DownloadURLs, drmURL) {
		t.Errorf("download attempts = %v, want %q retried: its rejection was judged on 150s, the replace run expects 200s", searcher.DownloadURLs, drmURL)
	}
}

type stalledSource struct{}

func (stalledSource) Name() core.SourceName { return "stalled" }

func (stalledSource) Find(ctx context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func (stalledSource) Fetch(ctx context.Context, _ core.AudioCandidate, _ string) (core.FetchedAudio, error) {
	<-ctx.Done()
	return core.FetchedAudio{}, ctx.Err()
}

func executeAfterOwnTimeBudget(t *testing.T, attempt int) (ledgerTrack, *downloadtest.RecordingPublisher, error) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	ledger := memory.NewLedger()
	ledger.Seed(track)
	pub := downloadtest.NewRecordingPublisher()
	manual := clocktest.NewManual(clock.Now())
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(stalledSource{}), AudioStore: newFakeAudioStore()}, withServiceEvents(pub), withServiceTimeout(manual.Timeout()))
	done := make(chan error, 1)

	go func() {
		done <- svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID, Attempt: attempt, Claim: 1, SchedulerOwned: true})
	}()
	manual.BlockUntil(t, 1)
	manual.Advance(pipeline.AcquireTimeout)

	execErr := <-done
	return storedTrack(t, ledger, track), pub, execErr
}

type stuckFailLedger struct {
	*memory.Ledger
	stuck chan struct{}
}

func (l stuckFailLedger) Fail(ctx context.Context, _ core.TrackClaim, _ string) error {
	close(l.stuck)
	<-ctx.Done()
	return fmt.Errorf("fail track: %w", ctx.Err())
}

func TestExecute_AFailureWriteOutlivesTheJobAndEndsAtItsOwnBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const settleBudget = 10 * time.Second
		manual := clocktest.NewManual(clock.Now())
		ledger := stuckFailLedger{Ledger: memory.NewLedger(), stuck: make(chan struct{})}
		track := seedTrackInRepo(ledger.Ledger, ids.NewUserId(ids.Real()), nil)
		svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(stalledSource{}), AudioStore: newFakeAudioStore()}, withServiceTimeout(manual.Timeout()))
		jobCtx, cancelJob := context.WithCancel(t.Context())
		done := make(chan error, 1)
		go func() {
			done <- svc.Execute(jobCtx, core.AcquisitionJob{UserID: track.UserId, TrackID: track.ID})
		}()
		synctest.Wait()

		cancelJob()
		<-ledger.stuck
		manual.Advance(settleBudget - time.Nanosecond)
		synctest.Wait()
		select {
		case err := <-done:
			t.Fatalf("Execute = %v before the settle budget was spent, want the write still trying", err)
		default:
		}
		manual.Advance(time.Nanosecond)

		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("Execute = %v, want the job's own cancellation", err)
		}
	})
}

func TestExecute_AnExpiredOwnTimeBudgetIsRetried(t *testing.T) {
	stored, pub, execErr := executeAfterOwnTimeBudget(t, 1)
	if pub == nil {
		t.Fatal("no publisher")
	}

	if !errors.Is(execErr, pipeline.ErrAcquisitionRetryable) {
		t.Errorf("err = %v, want ErrAcquisitionRetryable", execErr)
	}
	if !errors.Is(execErr, pipeline.ErrAcquisitionTimedOut) {
		t.Errorf("err = %v, want ErrAcquisitionTimedOut", execErr)
	}
	if stored.Status != core.TrackPending {
		t.Errorf("status = %v, want pending", stored.Status)
	}
	if got := pub.Count(events.TypeTrackAcquisitionFailed); got != 0 {
		t.Errorf("failed publishes = %d, want 0", got)
	}
}

func TestExecute_AnExpiredOwnTimeBudgetOnTheLastAttemptIsSourceUnavailable(t *testing.T) {
	stored, pub, execErr := executeAfterOwnTimeBudget(t, pipeline.MaxAcquisitionAttempts)
	if pub == nil {
		t.Fatal("no publisher")
	}

	if errors.Is(execErr, pipeline.ErrAcquisitionRetryable) {
		t.Errorf("err = %v, want a terminal failure", execErr)
	}
	if stored.Status != core.TrackFailed {
		t.Fatalf("status = %v, want failed", stored.Status)
	}
	if got := stored.FailureReason; got != string(music.FailureSourceUnavailable) {
		t.Errorf("failure reason = %q, want %q", got, music.FailureSourceUnavailable)
	}
	if got := pub.Count(events.TypeTrackAcquisitionFailed); got != 1 {
		t.Errorf("failed publishes = %d, want 1", got)
	}
}

type replaceFixture struct {
	svc    *downloadtest.AcquisitionServices
	ledger *memory.Ledger
	track  ledgerTrack
	store  *fakeAudioStore
	pub    *downloadtest.RecordingPublisher
	userId ids.UserId
	run    core.AcquisitionJob
}

func newReplaceFixture(t *testing.T, searcher *downloadtest.FakeAudioSearcher, attempt int) replaceFixture {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := readyTrackWithSource(ledger, userId, "https://youtube.com/watch?v=wrongwrong1")
	store := newFakeAudioStore()
	store.stored["u/a/b/c.mp3"] = true
	pub := downloadtest.NewRecordingPublisher()
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store}, withServiceEvents(pub))
	run := core.AcquisitionJob{UserID: userId, TrackID: track.ID, Attempt: attempt, Claim: 1, SchedulerOwned: true}
	return replaceFixture{svc: svc, ledger: ledger, track: track, store: store, pub: pub, userId: userId, run: run}
}

func TestExecuteReplace_ATransientOutageBelowTheCapIsRetried(t *testing.T) {
	for attempt := 1; attempt < pipeline.MaxAcquisitionAttempts; attempt++ {
		f := newReplaceFixture(t, transientSearchError(), attempt)
		err := f.svc.ExecuteReplace(t.Context(), f.run)
		stored, store, pub := storedTrack(t, f.ledger, f.track), f.store, f.pub

		if !errors.Is(err, pipeline.ErrAcquisitionRetryable) {
			t.Errorf("attempt %d: err = %v, want ErrAcquisitionRetryable", attempt, err)
		}
		if stored.Status != core.TrackReady || stored.AudioRef == nil || *stored.AudioRef != "u/a/b/c.mp3" {
			t.Errorf("attempt %d: status = %v, audio_ref = %v, want the track ready with its audio", attempt, stored.Status, stored.AudioRef)
		}
		if !store.stored["u/a/b/c.mp3"] {
			t.Errorf("attempt %d: the user's audio must survive", attempt)
		}
		if got := pub.Count(events.TypeTrackReplaceFailed); got != 0 {
			t.Errorf("attempt %d: replace-failed publishes = %d, want 0", attempt, got)
		}
	}
}

func TestExecuteReplace_ATransientOutageOnTheLastAttemptFails(t *testing.T) {
	f := newReplaceFixture(t, transientSearchError(), pipeline.MaxAcquisitionAttempts)
	err := f.svc.ExecuteReplace(t.Context(), f.run)
	stored, pub := storedTrack(t, f.ledger, f.track), f.pub

	if err == nil || errors.Is(err, pipeline.ErrAcquisitionRetryable) {
		t.Errorf("err = %v, want a terminal failure", err)
	}
	if stored.Status != core.TrackReady {
		t.Errorf("status = %v, want the track left ready", stored.Status)
	}
	if got := pub.Count(events.TypeTrackReplaceFailed); got != 1 {
		t.Errorf("replace-failed publishes = %d, want 1", got)
	}
}

func TestExecute_AWorkerThatLostItsLeaseDoesNotFailTheTrack(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	track.ClaimNumber = 2
	ledger := memory.NewLedger()
	ledger.Seed(track)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()})

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID, Claim: 1})

	if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackPending {
		t.Errorf("status = %v, want pending: the new lease owner is still downloading", got)
	}
}

func TestExecute_AWorkerHoldingTheCurrentLeaseStillFailsTheTrack(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	track.ClaimNumber = 2
	ledger := memory.NewLedger()
	ledger.Seed(track)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()})

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID, Claim: 2})

	if got := downloadtest.CommittedTrack(t, ledger, track.ID).Status; got != core.TrackFailed {
		t.Errorf("status = %v, want failed", got)
	}
}

func TestExecute_AWorkerThatLostItsLeaseCannotLandItsDownload(t *testing.T) {
	cases := []struct {
		name       string
		held       core.ClaimNumber
		wantStatus core.TrackStatus
		wantAudio  bool
	}{
		{"the lease was reclaimed", 1, core.TrackPending, false},
		{"the lease is still held", 2, core.TrackReady, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			userId := ids.NewUserId(ids.Real())
			track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
			track.ClaimNumber = 2
			ledger := memory.NewLedger(track)
			store := &bytesAudioStore{objects: map[core.AudioRef]string{}}
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store})

			_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID, Claim: tc.held})

			row := downloadtest.CommittedTrack(t, ledger, track.ID)
			if row.Status != tc.wantStatus {
				t.Errorf("status = %v, want %v", row.Status, tc.wantStatus)
			}
			if (row.AudioRef != nil) != tc.wantAudio {
				t.Errorf("audio_ref = %v, want set = %v", row.AudioRef, tc.wantAudio)
			}
			if row.FailureReason != "" {
				t.Errorf("failure_reason = %q, want none", row.FailureReason)
			}
		})
	}
}

func TestExecuteReplace_AWorkerThatLostItsLeaseLeavesTheServingAudioInPlace(t *testing.T) {
	ledger, store, userId, trackId, originalRef := seedReadyTrackWith(t)
	row := downloadtest.CommittedTrack(t, ledger, trackId)
	row.ClaimNumber = 2
	ledger.Seed(row)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), AudioStore: store})

	_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId, Claim: 1})

	got := downloadtest.CommittedTrack(t, ledger, trackId)
	if got.Status != core.TrackReady || got.AudioRef == nil || *got.AudioRef != originalRef {
		t.Errorf("track = %v %v, want ready on the original ref %q", got.Status, got.AudioRef, originalRef)
	}
	if store.objects[originalRef] != "original bytes" {
		t.Errorf("object at the serving ref = %q, want the original audio kept", store.objects[originalRef])
	}
}

func TestExecute_TheSourceIsAskedWithTheCatalogFacts(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	explicit := true
	sources := []core.CatalogSource{
		{Provider: "spotify", ExternalID: "4uLU6hMCjMI75M1A2tKUQC", URL: "https://open.spotify.com/track/4uLU6hMCjMI75M1A2tKUQC"},
		{Provider: "deezer", ExternalID: "3135556"},
	}
	track := seedTrackInRepo(ledger, userId, func(tr *ledgerTrack) {
		tr.ISRC = new(core.ISRC("USUM71703861"))
		tr.CatalogDuration = music.KnownTrackLength(214)
		tr.StoredDuration = music.KnownTrackLength(200)
		tr.CatalogExplicit, tr.CatalogSources = &explicit, sources
	})
	searcher := &downloadtest.FakeAudioSearcher{}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: newFakeAudioStore()})

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if len(searcher.Requests) != 1 {
		t.Fatalf("source asked %d times, want 1", len(searcher.Requests))
	}
	req := searcher.Requests[0]
	if req.Title != "Song" || req.Artist != "Artist" || req.Album != "Album" {
		t.Errorf("request title/artist/album = %q/%q/%q, want Song/Artist/Album", req.Title, req.Artist, req.Album)
	}
	if req.ISRC != "USUM71703861" {
		t.Errorf("request ISRC = %q, want USUM71703861", req.ISRC)
	}
	if req.Duration != music.KnownTrackLength(214) {
		t.Errorf("request Duration = %v, want the catalog length 214 (stored length is 200)", req.Duration.Seconds())
	}
	want := []core.CatalogSource{
		{Provider: "spotify", ExternalID: "4uLU6hMCjMI75M1A2tKUQC", URL: "https://open.spotify.com/track/4uLU6hMCjMI75M1A2tKUQC"},
		{Provider: "deezer", ExternalID: "3135556"},
	}
	if !slices.Equal(req.CatalogSources, want) {
		t.Errorf("request CatalogSources = %+v, want %+v", req.CatalogSources, want)
	}
	if req.CatalogExplicit == nil || !*req.CatalogExplicit {
		t.Errorf("request CatalogExplicit = %v, want true", req.CatalogExplicit)
	}
}

type completionRecordingLedger struct {
	ports.LibraryTracks
	completed []core.Completion
}

func (l *completionRecordingLedger) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion) error {
	l.completed = append(l.completed, c)
	return l.LibraryTracks.Complete(ctx, claim, c)
}

const lowBitrateStoredSource = "https://www.youtube.com/watch?v=currentAAAA"

type audioOnlyOfTheStoredSource struct{ downloadtest.FreshAudioSource }

func (audioOnlyOfTheStoredSource) Find(_ context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	return []core.AudioCandidate{downloadtest.Candidate(
		lowBitrateStoredSource,
		downloadtest.WithTitle("Blinding Lights"),
		downloadtest.WithChannel("The Weeknd - Topic"),
		downloadtest.WithCategories([]string{"Music"}),
		downloadtest.WithKind(core.KindOfficialAudio),
		downloadtest.WithDuration(200),
	)}, nil
}

func (s audioOnlyOfTheStoredSource) Fetch(ctx context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	fetched, err := errtest.SurfaceValue(s.FreshAudioSource.Fetch(ctx, c, outDir))
	fetched.Format = core.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 130}
	return fetched, err
}

type fullLengthAlbumCut struct{ downloadtest.FreshAudioSource }

func (fullLengthAlbumCut) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	found, err := errtest.SurfaceValue(downloadtest.FreshAudioSource{}.Find(ctx, req))
	for i := range found {
		found[i].Duration = music.KnownTrackLength(285)
	}
	return found, err
}

const (
	recklessMBID        = "7933a65c-2c66-4ec1-9880-e46b5d2f05de"
	classicVersionURL   = "https://music.youtube.com/watch?v=Ml2N72dMv_8"
	recklessReuploadURL = "https://www.youtube.com/watch?v=reuploadIOL"
	recklessTopicURL    = "https://www.youtube.com/watch?v=recklessIOL"
)

func goldenRerecording() core.TrackLabel {
	return core.TrackLabel{
		MBID:     "25d68187-ee71-4f06-9e58-0b49d66bf8a8",
		Title:    "It’s Only Love (classic version)",
		Album:    "It’s Only Love",
		Year:     2025,
		ISRC:     "IETLH2500023",
		Duration: music.KnownTrackLength(194),
	}
}

type stubRerecordingFinder struct {
	label   core.TrackLabel
	found   bool
	err     error
	queries []core.RerecordingQuery
}

func (f *stubRerecordingFinder) FindRerecording(_ context.Context, q core.RerecordingQuery) (core.TrackLabel, bool, error) {
	f.queries = append(f.queries, q)
	return f.label, f.found, f.err
}

func findsGoldenRerecording() *stubRerecordingFinder {
	return &stubRerecordingFinder{label: goldenRerecording(), found: true}
}

type pinnedRecordingResolver struct{}

func (pinnedRecordingResolver) Resolve(_ context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	return core.ResolvedRecording{MBID: core.MBID(q.RecordingMBID), MBIDs: []core.MBID{core.MBID(q.RecordingMBID)}}, nil
}

type itsOnlyLoveSources struct {
	originalOnTopic    bool
	originalOutage     bool
	rerecordingBroken  bool
	originalFetchFails bool
	requests           []core.FindRequest
}

func (*itsOnlyLoveSources) Name() core.SourceName { return "its-only-love" }

func (s *itsOnlyLoveSources) Find(_ context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	s.requests = append(s.requests, req)
	switch {
	case req.Title == goldenRerecording().Title:
		return []core.AudioCandidate{downloadtest.Candidate(
			classicVersionURL,
			downloadtest.WithTitle(req.Title),
			downloadtest.WithChannel("Bryan Adams - Topic"),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithDuration(194),
		)}, nil
	case s.originalOutage:
		return nil, &core.SourceUnavailableError{Source: "its-only-love", Err: errors.New("http error 503")}
	case s.originalOnTopic:
		return []core.AudioCandidate{downloadtest.Candidate(
			recklessTopicURL,
			downloadtest.WithTitle("It's Only Love"),
			downloadtest.WithChannel("Bryan Adams - Topic"),
			downloadtest.WithCategories([]string{"Music"}),
			downloadtest.WithDuration(195),
		)}, nil
	default:
		return []core.AudioCandidate{
			downloadtest.Candidate(
				recklessReuploadURL,
				downloadtest.WithTitle("It's Only Love"),
				downloadtest.WithChannel("chill uploads"),
				downloadtest.WithDuration(215),
			),
			downloadtest.Candidate(
				recklessDRMURL,
				downloadtest.WithTitle("It's Only Love"),
				downloadtest.WithChannel("Bryan Adams - Topic"),
				downloadtest.WithCategories([]string{"Music"}),
				downloadtest.WithDuration(195),
				downloadtest.WithUnplayable(core.UnplayableDRM),
			),
		}, nil
	}
}

func (s *itsOnlyLoveSources) Fetch(_ context.Context, c core.AudioCandidate, outDir string) (core.FetchedAudio, error) {
	if c.URL == recklessTopicURL && s.originalFetchFails {
		return core.FetchedAudio{}, errors.New("fetch: http error 403")
	}
	if c.URL == classicVersionURL && s.rerecordingBroken {
		return core.FetchedAudio{}, errors.New("fetch: http error 403")
	}
	path := filepath.Join(outDir, "audio.m4a")
	fetched, err := fetchedFrom(path, writeFixture(path, []byte("audio of "+c.URL)))
	fetched.Format = core.SourceFormat{ID: "140", Codec: "mp4a.40.2", Kbps: 128}
	return fetched, err
}

type itsOnlyLoveTrack struct {
	book    *memory.Ledger
	store   *bytesAudioStore
	ledger  *completionRecordingLedger
	userId  ids.UserId
	trackId ids.TrackId
	ref     core.AudioRef
}

func seedItsOnlyLove(t *testing.T, storedSeconds float64, sources []core.CatalogSource) itsOnlyLoveTrack {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "It's Only Love", Artist: "Bryan Adams", Album: "Reckless"})
	isrc, mbid := core.ISRC("USAM18490008"), core.MBID(recklessMBID)
	track.ISRC = &isrc
	track.CatalogDuration = music.KnownTrackLength(195)
	track.CatalogMBID, track.CatalogSources = &mbid, sources
	store := &bytesAudioStore{objects: map[core.AudioRef]string{}}
	var ref core.AudioRef
	if storedSeconds > 0 {
		ref = pipeline.BuildAudioRef(trackRefOf(track), "audio.m4a")
		downloadtest.MakeReady(&track, ref)
		useSource(&track, "https://www.youtube.com/watch?v=storedIOLAA")
		track.StoredDuration = music.KnownTrackLength(storedSeconds)
		store.objects[ref] = "stored bytes"
	}
	ledger := memory.NewLedger(track)
	return itsOnlyLoveTrack{book: ledger, store: store, ledger: &completionRecordingLedger{LibraryTracks: ledger}, userId: userId, trackId: track.ID, ref: ref}
}

func (f itsOnlyLoveTrack) service(sources *itsOnlyLoveSources, finder ports.RerecordingFinder, extra ...any) *downloadtest.AcquisitionServices {
	return newTestAcquireService(pipeline.AcquireDeps{Ledger: f.ledger, Sources: pipeline.NewSourceRegistry(sources), AudioStore: f.store}, append([]any{
		withServiceResolver(pinnedRecordingResolver{}),
		withServiceIdentifier(&stubIdentifier{}),
		withServiceRerecordings(finder),
	}, extra...)...)
}

func (f itsOnlyLoveTrack) row() ledgerTrack {
	row, ok := f.book.Track(f.trackId)
	if !ok {
		panic("the golden track is missing from the ledger")
	}
	return row
}

func TestRerecording_NoConfidentOriginalTakesTheOfficialRerecordingLabelledAsIt(t *testing.T) {
	cases := []struct {
		name          string
		storedSeconds float64
		run           func(*downloadtest.AcquisitionServices, context.Context, core.AcquisitionJob) error
	}{
		{"replace of the 292 s live file", 292, (*downloadtest.AcquisitionServices).ExecuteReplace},
		{"acquire", 0, (*downloadtest.AcquisitionServices).Execute},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			golden := seedItsOnlyLove(t, tc.storedSeconds, nil)
			finder := findsGoldenRerecording()

			if err := tc.run(golden.service(&itsOnlyLoveSources{}, finder), t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId}); err != nil {
				t.Fatalf("run: %v, want the re-recording committed", err)
			}

			if len(finder.queries) != 1 || finder.queries[0].OriginalMBID != recklessMBID {
				t.Errorf("finder queries = %+v, want one for the Reckless recording", finder.queries)
			}
			requireClassicVersionCommitted(t, golden)
		})
	}
}

func requireClassicVersionCommitted(t *testing.T, golden itsOnlyLoveTrack) {
	t.Helper()
	row := golden.row()
	if row.AudioRef == nil || golden.store.objects[*row.AudioRef] != "audio of "+classicVersionURL {
		t.Fatalf("serving audio = %v, want the classic version's audio", row.AudioRef)
	}
	if len(golden.ledger.completed) != 1 || golden.ledger.completed[0].Relabel == nil || *golden.ledger.completed[0].Relabel != goldenRerecording() {
		t.Fatalf("completions = %+v, want one relabelled as the golden re-recording", golden.ledger.completed)
	}
	if row.Title != goldenRerecording().Title || row.CatalogMBID == nil || *row.CatalogMBID != goldenRerecording().MBID {
		t.Errorf("track = %q %v, want it labelled as the classic version", row.Title, row.CatalogMBID)
	}
}

func TestRerecording_AFoundOriginalNeverAsksForARerecording(t *testing.T) {
	golden := seedItsOnlyLove(t, 0, nil)
	finder := findsGoldenRerecording()

	if err := golden.service(&itsOnlyLoveSources{originalOnTopic: true}, finder).Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId}); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if len(finder.queries) != 0 {
		t.Errorf("finder queries = %+v, want none once the original is found", finder.queries)
	}
	if len(golden.ledger.completed) != 1 || golden.ledger.completed[0].Relabel != nil {
		t.Fatalf("completions = %+v, want one with no relabel", golden.ledger.completed)
	}
	if row := golden.row(); row.AudioRef == nil || golden.store.objects[*row.AudioRef] != "audio of "+recklessTopicURL {
		t.Errorf("serving audio = %v, want the Reckless recording", row.AudioRef)
	}
}

func TestRerecording_AFailedRerecordingTierKeepsTheOriginalFailure(t *testing.T) {
	cases := []struct {
		name      string
		sources   *itsOnlyLoveSources
		finder    *stubRerecordingFinder
		wantCode  music.FailureCode
		wantAsked int
	}{
		{"the finder errors", &itsOnlyLoveSources{}, &stubRerecordingFinder{err: errors.New("musicbrainz 503")}, music.FailureNoConfidentMatch, 1},
		{"the finder finds nothing", &itsOnlyLoveSources{}, &stubRerecordingFinder{}, music.FailureNoConfidentMatch, 1},
		{"the re-recording pass fails too", &itsOnlyLoveSources{rerecordingBroken: true}, findsGoldenRerecording(), music.FailureNoConfidentMatch, 1},
		{"the original is found but its download fails", &itsOnlyLoveSources{originalOnTopic: true, originalFetchFails: true}, findsGoldenRerecording(), music.FailureDownloadFailed, 0},
		{"a source outage", &itsOnlyLoveSources{originalOutage: true}, findsGoldenRerecording(), music.FailureSourceUnavailable, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			golden := seedItsOnlyLove(t, 0, nil)

			err := golden.service(tc.sources, tc.finder).Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

			if got := failureCodeOf(err); got != tc.wantCode {
				t.Errorf("failure code = %q (%v), want %q", got, err, tc.wantCode)
			}
			if len(tc.finder.queries) != tc.wantAsked {
				t.Errorf("finder asked %d times, want %d", len(tc.finder.queries), tc.wantAsked)
			}
			if len(golden.ledger.completed) != 0 {
				t.Errorf("completions = %+v, want none", golden.ledger.completed)
			}
			if tc.wantAsked == 0 && searchedForTheRerecording(tc.sources) {
				t.Errorf("searched %q after an outage, want no re-recording pass", goldenRerecording().Title)
			}
		})
	}
}

func searchedForTheRerecording(sources *itsOnlyLoveSources) bool {
	return slices.ContainsFunc(sources.requests, func(req core.FindRequest) bool {
		return req.Title == goldenRerecording().Title
	})
}

func TestRerecording_AReplaceOfAFittingOriginalTakesNoRerecording(t *testing.T) {
	golden := seedItsOnlyLove(t, 195, nil)
	finder := findsGoldenRerecording()

	err := golden.service(&itsOnlyLoveSources{}, finder).ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

	if got := failureCodeOf(err); got != music.FailureNoConfidentMatch {
		t.Errorf("failure code = %q (%v), want no_confident_match", got, err)
	}
	if len(finder.queries) != 0 {
		t.Errorf("finder queries = %+v, want none for a stored file that fits the catalog length", finder.queries)
	}
	if row := golden.row(); row.AudioRef == nil || *row.AudioRef != golden.ref || row.Title != "It's Only Love" {
		t.Errorf("track = %q on %v, want the original kept on %q", row.Title, row.AudioRef, golden.ref)
	}
}

func TestRerecording_AReplaceOfAFileWhoseLengthIsUnknownTakesNoRerecording(t *testing.T) {
	cases := []struct {
		name   string
		forget func(row *ledgerTrack)
	}{
		{"no catalog length beside a stored file far off the old one", func(row *ledgerTrack) {
			row.CatalogDuration, row.StoredDuration = music.TrackLength{}, music.KnownTrackLength(292)
		}},
		{"no stored length beside the catalog length", func(row *ledgerTrack) { row.StoredDuration = music.TrackLength{} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			golden := seedItsOnlyLove(t, 195, nil)
			row := golden.row()
			tc.forget(&row)
			golden.book.Seed(row)
			finder := findsGoldenRerecording()

			err := golden.service(&itsOnlyLoveSources{}, finder).ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

			if got := failureCodeOf(err); got != music.FailureNoConfidentMatch {
				t.Errorf("failure code = %q (%v), want no_confident_match from the search, not an earlier failure", got, err)
			}
			if len(finder.queries) != 0 {
				t.Errorf("finder queries = %+v, want none: an unknown length never shows the stored file is wrong", finder.queries)
			}
		})
	}
}

func TestRerecording_AGatedUpgradeNeverTakesARerecording(t *testing.T) {
	for _, storedSeconds := range []float64{195, 292} {
		golden := seedItsOnlyLove(t, storedSeconds, nil)
		finder := findsGoldenRerecording()
		sources := &itsOnlyLoveSources{}
		track, err := golden.ledger.Get(t.Context(), golden.trackId, golden.userId)
		if err != nil || track == nil {
			t.Fatalf("load track: %v %v", track, err)
		}

		_, err = golden.service(sources, finder).ReplaceGated(t.Context(), core.AcquisitionJob{UserID: golden.userId}, track, matching.ReplacementGate{Current: core.GradeD, CatalogLength: music.KnownTrackLength(195), StoredLength: music.KnownTrackLength(storedSeconds)})

		if err == nil {
			t.Errorf("stored %v s: ReplaceGated succeeded, want the stored file kept", storedSeconds)
		}
		if len(finder.queries) != 0 || len(sources.requests) != 1 {
			t.Errorf("stored %v s: finder asked %d times, searched %d times, want no re-recording pass", storedSeconds, len(finder.queries), len(sources.requests))
		}
		if row := golden.row(); row.AudioRef == nil || *row.AudioRef != golden.ref {
			t.Errorf("stored %v s: audio_ref = %v, want the stored %q kept", storedSeconds, row.AudioRef, golden.ref)
		}
	}
}

func TestRerecording_TheSecondSearchCarriesNoPinOrKnownURLOfTheOriginal(t *testing.T) {
	pins := []core.CatalogSource{
		{Provider: "soundcloud", ExternalID: "reckless", URL: "https://soundcloud.com/bryanadams/its-only-love"},
		{Provider: string(youtube.Provider), ExternalID: "recklessIOL"},
	}
	golden := seedItsOnlyLove(t, 0, pins)
	sources := &itsOnlyLoveSources{}
	if err := acquireFromAKnownSourceURL(t.Context(), golden, sources); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	var rerecordingSearches int
	for _, req := range sources.requests {
		if req.Title != goldenRerecording().Title {
			requireCarriesThePinsAndKnownURL(t, req)
			continue
		}
		rerecordingSearches++
		if len(req.CatalogSources) != 0 || req.KnownSourceURL != "" {
			t.Errorf("re-recording request carries pins %+v / known URL %q, want none of the original's", req.CatalogSources, req.KnownSourceURL)
		}
	}
	if rerecordingSearches == 0 {
		t.Fatalf("requests = %+v, want a search for the re-recording", sources.requests)
	}
}

func requireCarriesThePinsAndKnownURL(t *testing.T, req core.FindRequest) {
	t.Helper()
	if len(req.CatalogSources) != 2 || req.KnownSourceURL == "" {
		t.Errorf("original request = %+v, want it to carry the original's pins and known URL", req)
	}
}

func acquireFromAKnownSourceURL(ctx context.Context, golden itsOnlyLoveTrack, sources *itsOnlyLoveSources) error {
	row := golden.row()
	useSource(&row, "https://soundcloud.com/bryanadams/its-only-love")
	golden.book.Seed(row)
	return errtest.Surface(golden.service(sources, findsGoldenRerecording()).Execute(ctx, core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId}))
}

func TestRerecording_AReplaceOfAGradeFFileTakesTheRerecording(t *testing.T) {
	golden := seedItsOnlyLove(t, 195, nil)
	row := golden.row()
	row.Evidence = json.RawMessage(`{"grade":"F"}`)
	golden.book.Seed(row)

	if err := golden.service(&itsOnlyLoveSources{}, findsGoldenRerecording()).ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId}); err != nil {
		t.Fatalf("ExecuteReplace: %v, want the grade F file replaced by the re-recording", err)
	}

	if len(golden.ledger.completed) != 1 || golden.ledger.completed[0].Relabel == nil {
		t.Fatalf("completions = %+v, want one relabelled as the re-recording", golden.ledger.completed)
	}
}

const recklessDRMURL = "https://music.youtube.com/watch?v=drmCopyIOLx"

func TestRerecording_EachPassRemembersItsRejectionsOnItsOwnBasis(t *testing.T) {
	for _, sources := range []*itsOnlyLoveSources{{}, {rerecordingBroken: true}} {
		golden := seedItsOnlyLove(t, 0, nil)
		rejections := memory.NewRejectionRepo(clock.Now, golden.trackId)
		svc := golden.service(sources, findsGoldenRerecording(), withServiceRejections(rejections))

		_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

		var drm []core.CandidateRejectionRecord
		for _, rec := range rejections.Recorded() {
			if rec.SourceKey == sourcekey.Of(recklessDRMURL) {
				drm = append(drm, rec)
			}
		}
		want := core.RejectionBasis{ExpectedSeconds: 195, ReferenceMBID: recklessMBID}
		if len(drm) != 1 || drm[0].Basis != want {
			t.Errorf("re-recording broken %v: DRM copy records = %+v, want one judged on the original's basis %+v", sources.rerecordingBroken, drm, want)
		}
	}
}

func TestRerecording_AFailedSecondPassLeavesTheOriginalsRecordsAsIfNoSecondPassRan(t *testing.T) {
	recordedWith := func(finder *stubRerecordingFinder) []core.CandidateRejectionRecord {
		golden := seedItsOnlyLove(t, 0, nil)
		rejections := memory.NewRejectionRepo(clock.Now, golden.trackId)
		svc := golden.service(&itsOnlyLoveSources{rerecordingBroken: true}, finder, withServiceRejections(rejections))

		_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

		records := rejections.Recorded()
		for i := range records {
			records[i].TrackID = ids.TrackId{}
		}
		return records
	}

	withSecondPass, withoutSecondPass := recordedWith(findsGoldenRerecording()), recordedWith(&stubRerecordingFinder{})

	if len(withoutSecondPass) == 0 {
		t.Fatal("the original pass recorded no rejection, so the comparison proves nothing")
	}
	if !reflect.DeepEqual(withSecondPass, withoutSecondPass) {
		t.Errorf("records after a failed second pass = %+v, want exactly the original's %+v", withSecondPass, withoutSecondPass)
	}
}

type probeOriginalOutageSource struct{ requests []core.FindRequest }

func (*probeOriginalOutageSource) Name() core.SourceName { return "probe-outage" }

func (s *probeOriginalOutageSource) Find(_ context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	s.requests = append(s.requests, req)
	if req.Title == goldenRerecording().Title {
		return nil, nil
	}
	return nil, &core.SourceUnavailableError{Source: "probe-outage", Err: errors.New("http error 503")}
}

func (*probeOriginalOutageSource) Fetch(context.Context, core.AudioCandidate, string) (core.FetchedAudio, error) {
	return core.FetchedAudio{}, errors.New("never fetched")
}

func TestRerecording_AnOutageOnOneSourceWithNoMatchOnTheOthersTakesNoRerecording(t *testing.T) {
	golden := seedItsOnlyLove(t, 0, nil)
	finder := findsGoldenRerecording()
	outage := &probeOriginalOutageSource{}
	others := &itsOnlyLoveSources{}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: golden.ledger, Sources: pipeline.NewSourceRegistry(outage, others), AudioStore: golden.store}, withServiceResolver(pinnedRecordingResolver{}), withServiceIdentifier(&stubIdentifier{}), withServiceRerecordings(finder))

	_ = svc.Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

	if len(finder.queries) != 0 {
		t.Errorf("finder queries = %+v, want none after a source outage", finder.queries)
	}
	for _, req := range others.requests {
		if req.Title == goldenRerecording().Title {
			t.Errorf("searched %q after an outage, want no re-recording pass", req.Title)
		}
	}
	if len(golden.ledger.completed) != 0 {
		t.Errorf("completions = %+v, want none", golden.ledger.completed)
	}
}

func TestRerecording_AReplaceWhoseRerecordingDownloadFailsLeavesTheTrackAsItWas(t *testing.T) {
	golden := seedItsOnlyLove(t, 292, nil)
	sources := &itsOnlyLoveSources{rerecordingBroken: true}
	finder := findsGoldenRerecording()
	svc := golden.service(sources, finder)

	for run := 1; run <= 2; run++ {
		err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

		if got := failureCodeOf(err); got != music.FailureNoConfidentMatch {
			t.Errorf("run %d: failure code = %q (%v), want no_confident_match", run, got, err)
		}
		golden.requireKept(t, finder, run)
	}
	if len(golden.ledger.completed) != 0 {
		t.Errorf("completions = %+v, want none", golden.ledger.completed)
	}
}

func (golden itsOnlyLoveTrack) requireKept(t *testing.T, finder *stubRerecordingFinder, run int) {
	t.Helper()
	row := golden.row()
	if row.Title != "It's Only Love" || row.Album != "Reckless" {
		t.Errorf("run %d: track = %q / %q, want the original's labels kept", run, row.Title, row.Album)
	}
	if row.ISRC == nil || *row.ISRC != "USAM18490008" || row.CatalogMBID == nil || *row.CatalogMBID != recklessMBID {
		t.Errorf("run %d: ISRC %v MBID %v, want the Reckless recording's", run, row.ISRC, row.CatalogMBID)
	}
	if row.AudioRef == nil || *row.AudioRef != golden.ref || golden.store.objects[golden.ref] != "stored bytes" {
		t.Errorf("run %d: audio_ref = %v, want the stored %q kept", run, row.AudioRef, golden.ref)
	}
	if len(finder.queries) != run || finder.queries[run-1].OriginalMBID != recklessMBID {
		t.Errorf("run %d: finder queries = %+v, want each run to ask for the Reckless recording", run, finder.queries)
	}
}

type failingPinDownloads struct{}

func (failingPinDownloads) MarkUnplayable(context.Context, []core.AudioCandidate) {}

func (failingPinDownloads) Download(context.Context, string, string) (core.FetchedAudio, error) {
	return core.FetchedAudio{}, errors.New("fetch: http error 403")
}

func TestRerecording_AnOriginalWhoseSoundCloudPinFailsToDownloadNeverAsksForARerecording(t *testing.T) {
	pins := []core.CatalogSource{{Provider: "soundcloud", ExternalID: "1", URL: "https://soundcloud.com/bryanadams/its-only-love-reckless"}}
	golden := seedItsOnlyLove(t, 0, pins)
	sources := &itsOnlyLoveSources{}
	finder := findsGoldenRerecording()
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: golden.ledger, Sources: pipeline.NewSourceRegistry(savedlink.MustNewSource(failingPinDownloads{}, savedlink.NoPageReader()), sources), AudioStore: golden.store}, withServiceResolver(pinnedRecordingResolver{}), withServiceIdentifier(&stubIdentifier{}), withServiceRerecordings(finder))

	err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

	if got := failureCodeOf(err); got != music.FailureDownloadFailed {
		t.Errorf("failure code = %q (%v), want the original's download_failed kept", got, err)
	}
	if len(finder.queries) != 0 {
		t.Errorf("finder queries = %+v, want none: a source has the original", finder.queries)
	}
	if row := golden.row(); row.AudioRef != nil {
		t.Errorf("audio ref = %v, want none stored", row.AudioRef)
	}
}

func TestRerecording_ALabelNamingTheTrackItselfRunsNoSecondPass(t *testing.T) {
	golden := seedItsOnlyLove(t, 0, nil)
	row := golden.row()
	same := goldenRerecording().MBID
	row.CatalogMBID = &same
	golden.book.Seed(row)
	sources := &itsOnlyLoveSources{}

	err := golden.service(sources, findsGoldenRerecording()).Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

	if got := failureCodeOf(err); got != music.FailureNoConfidentMatch {
		t.Errorf("failure code = %q (%v), want no_confident_match", got, err)
	}
	for _, req := range sources.requests {
		if req.Title == goldenRerecording().Title {
			t.Errorf("searched %q for a track already on that recording, want no second pass", req.Title)
		}
	}
	if len(golden.ledger.completed) != 0 {
		t.Errorf("completions = %+v, want none", golden.ledger.completed)
	}
}

type probeCancellingSource struct {
	*itsOnlyLoveSources
	cancel context.CancelFunc
}

func (s probeCancellingSource) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	s.requests = append(s.requests, req)
	s.cancel()
	return nil, nil
}

func TestRerecording_AJobCancelledDuringTheFirstPassNeverAsksForARerecording(t *testing.T) {
	golden := seedItsOnlyLove(t, 0, nil)
	finder := findsGoldenRerecording()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	sources := probeCancellingSource{&itsOnlyLoveSources{}, cancel}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: golden.ledger, Sources: pipeline.NewSourceRegistry(sources), AudioStore: golden.store}, withServiceResolver(pinnedRecordingResolver{}), withServiceIdentifier(&stubIdentifier{}), withServiceRerecordings(finder))

	_ = svc.Execute(ctx, core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

	if len(finder.queries) != 0 {
		t.Errorf("finder queries = %+v, want none once the job is cancelled", finder.queries)
	}
	if len(golden.ledger.completed) != 0 {
		t.Errorf("completions = %+v, want none", golden.ledger.completed)
	}
}

func TestRerecording_TheRerecordingIsTaggedAndStoredUnderItsOwnLabels(t *testing.T) {
	golden := seedItsOnlyLove(t, 0, nil)
	var tags core.TrackTags
	svc := golden.service(&itsOnlyLoveSources{}, findsGoldenRerecording(), withServiceTagger(&capturingTagger{tags: &tags}))

	if err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId}); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if tags.Title != "It’s Only Love (classic version)" || tags.Album != "It’s Only Love" || tags.Year != 2025 || tags.ISRC != "IETLH2500023" {
		t.Errorf("tags = %+v, want the classic version's title, album, year and ISRC", tags)
	}
	row := golden.row()
	if row.Album != "It’s Only Love" || row.Year == nil || *row.Year != 2025 || row.ISRC == nil || *row.ISRC != "IETLH2500023" {
		t.Errorf("track album %q year %v ISRC %v, want the classic version's", row.Album, row.Year, row.ISRC)
	}
}

type probeBlockingRerecordingSource struct{ *itsOnlyLoveSources }

func (s probeBlockingRerecordingSource) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	if req.Title == goldenRerecording().Title {
		s.requests = append(s.requests, req)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return s.itsOnlyLoveSources.Find(ctx, req)
}

func TestRerecording_ASecondPassThatRunsOutOfTimeFailsAsATimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		golden := seedItsOnlyLove(t, 292, nil)
		sources := probeBlockingRerecordingSource{&itsOnlyLoveSources{}}
		svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: golden.ledger, Sources: pipeline.NewSourceRegistry(sources), AudioStore: golden.store}, withServiceResolver(pinnedRecordingResolver{}), withServiceIdentifier(&stubIdentifier{}), withServiceRerecordings(findsGoldenRerecording()))
		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()

		err := svc.ExecuteReplace(ctx, core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId, Attempt: pipeline.MaxAcquisitionAttempts})

		reached := false
		for _, req := range sources.requests {
			reached = reached || req.Title == goldenRerecording().Title
		}
		if !reached {
			t.Fatalf("requests = %+v, want the deadline to land in the re-recording pass", sources.requests)
		}
		if got := failureCodeOf(err); got != music.FailureAcquisitionCancelled && got != music.FailureSourceUnavailable {
			t.Errorf("failure code = %q (%v), want a timeout, not the original's no_confident_match", got, err)
		}
		if row := golden.row(); row.AudioRef == nil || *row.AudioRef != golden.ref || row.Title != "It's Only Love" {
			t.Errorf("track = %q on %v, want the stored file and labels kept", row.Title, row.AudioRef)
		}
	})
}

type capturingTagger struct{ tags *core.TrackTags }

func (r *capturingTagger) Tag(_ context.Context, _ string, tags core.TrackTags) error {
	*r.tags = tags
	return nil
}

type findStubSource struct {
	name     core.SourceName
	found    []core.AudioCandidate
	fetchErr error
	finds    int
}

func (s *findStubSource) Name() core.SourceName { return s.name }

func (s *findStubSource) Find(_ context.Context, _ core.FindRequest) ([]core.AudioCandidate, error) {
	s.finds++
	return s.found, nil
}

func (s *findStubSource) Fetch(_ context.Context, _ core.AudioCandidate, _ string) (core.FetchedAudio, error) {
	return fetchedFrom("", s.fetchErr)
}

func titledCandidate(url string) core.AudioCandidate {
	return downloadtest.Candidate(url, downloadtest.WithTitle("Blinding Lights"))
}

func fetchedFrom(path string, err error) (core.FetchedAudio, error) {
	return core.FetchedAudio{Path: path}, err
}

type portsOption func(*pipeline.StagePorts, *pipeline.VerificationPorts)

func newTestAcquireService(deps pipeline.AcquireDeps, opts ...any) *downloadtest.AcquisitionServices {
	deps.Stages = downloadtest.StagePorts()
	deps.Stages.Orphans = pipeline.MustDirectDeleteOrphans(deps.AudioStore)
	deps.Verification = downloadtest.VerificationPorts()
	if deps.Workspace == nil {
		deps.Workspace = osWorkspace{}
	}
	var tweaks []acquireTweak
	for _, opt := range opts {
		switch opt := opt.(type) {
		case portsOption:
			opt(&deps.Stages, &deps.Verification)
		case acquireTweak:
			tweaks = append(tweaks, opt)
		default:
			panic(fmt.Sprintf("newTestAcquireService: unsupported option %T", opt))
		}
	}
	return mustAcquisitionServices(deps, tweaks...)
}

func mustAcquisitionServices(deps pipeline.AcquireDeps, opts ...acquireTweak) *downloadtest.AcquisitionServices {
	return downloadtest.NewAcquisitionServices(deps, tweakedAcquireSettings(opts))
}

type acquireTweak func(*pipeline.AcquireSettings)

func tweakedAcquireSettings(tweaks []acquireTweak) pipeline.AcquireSettings {
	settings := pipeline.DefaultAcquireSettings()
	for _, tweak := range tweaks {
		tweak(&settings)
	}
	return settings
}

func withTestConfidenceFloor(floor float64) acquireTweak {
	return func(s *pipeline.AcquireSettings) { s.ConfidenceFloor = floor }
}

func withTestSupersededGrace(d time.Duration) acquireTweak {
	return func(s *pipeline.AcquireSettings) { s.SupersededAudioGrace = d }
}

func withTestStoreKeyPrefix(prefix string) acquireTweak {
	return func(s *pipeline.AcquireSettings) { s.StoreKeyPrefix = prefix }
}

func withTestProvenMax(rate float64) acquireTweak {
	return func(s *pipeline.AcquireSettings) { s.ProvenMaxBitErrorRate = rate }
}

type discardingDeleter struct{}

func (discardingDeleter) Delete(context.Context, core.AudioRef) error { return nil }

func withServiceNow(now clock.Func) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Now = now }
}

func withServiceTimeout(timeout clock.TimeoutFunc) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Timeout = timeout }
}

func withTestLowBitrateFloor(kbps int) acquireTweak {
	return func(s *pipeline.AcquireSettings) { s.LowBitrateFloorKbps = kbps }
}

func withServiceEvents(pub events.Publisher) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Events = pub }
}

func withServiceResolver(r ports.RecordingResolver) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { wiring.Recordings = r }
}

func withServiceProber(p ports.AudioProber) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Prober = p }
}

func withServiceTagger(t ports.AudioTagger) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Tagger = t }
}

func withServiceRejections(r ports.RejectionStore) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Rejections = r }
}

func withServiceStoredAudio(r ports.StoredAudioReader) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.StoredAudio = r }
}

func withServiceIdentifier(i ports.AudioIdentifier) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { wiring.Identifier = i }
}

func withServiceRerecordings(f ports.RerecordingFinder) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { wiring.Rerecordings = f }
}

type stepPortsOption func(*pipeline.DownloadStepDeps)

type fetcherPort interface {
	Fetch(ctx context.Context, candidate core.AudioCandidate, outDir string) (core.FetchedAudio, error)
}

func newTestDownloadStep(fetcher fetcherPort, opts ...any) *pipeline.DownloadStep {
	wired := pipeline.DownloadStepDeps{Fetcher: previewingOrPlain(fetcher), Workspace: osWorkspace{}}
	var tweaks []downloadTweak
	for _, opt := range opts {
		switch opt := opt.(type) {
		case stepPortsOption:
			opt(&wired)
		case downloadTweak:
			tweaks = append(tweaks, opt)
		default:
			panic(fmt.Sprintf("newTestDownloadStep: unsupported option %T", opt))
		}
	}
	return mustNewDownloadStep(wired, tweaks...)
}

func withTestLimit(l *pipeline.ConcurrencyLimit) stepPortsOption {
	return func(w *pipeline.DownloadStepDeps) { w.Limit = l }
}

func withTestProber(p ports.AudioProber) stepPortsOption {
	return func(w *pipeline.DownloadStepDeps) { w.Prober = p }
}

func withTestSkips(r ports.VerifySkipRecorder) stepPortsOption {
	return func(w *pipeline.DownloadStepDeps) { w.Skips = r }
}

func withTestIdentifier(i ports.AudioIdentifier) stepPortsOption {
	return func(w *pipeline.DownloadStepDeps) { w.Identifier = i }
}

func withTestLookup(l ports.RecordingLookup) stepPortsOption {
	return func(w *pipeline.DownloadStepDeps) { w.Lookup = l }
}

type creationRecordingWorkspace struct {
	inner ports.ScratchFolder

	mu       sync.Mutex
	patterns []string
	created  []string
	removed  []string
}

func newCreationRecordingWorkspace() *creationRecordingWorkspace {
	return &creationRecordingWorkspace{inner: osWorkspace{}}
}

func (r *creationRecordingWorkspace) Create(pattern string) (string, error) {
	dir, err := r.inner.Create(pattern)
	if err == nil {
		r.mu.Lock()
		r.patterns = append(r.patterns, pattern)
		r.created = append(r.created, dir)
		r.mu.Unlock()
	}
	return dir, err
}

func (r *creationRecordingWorkspace) Remove(path string) error {
	r.mu.Lock()
	r.removed = append(r.removed, path)
	r.mu.Unlock()
	return r.inner.Remove(path)
}

func (r *creationRecordingWorkspace) SweepAbandoned(ctx context.Context, t time.Time) int {
	return r.inner.SweepAbandoned(ctx, t)
}

func (r *creationRecordingWorkspace) Size(path string) (int64, error) { return r.inner.Size(path) }

func (r *creationRecordingWorkspace) createdDirs() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.created...)
}

func (r *creationRecordingWorkspace) removedPaths() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.removed...)
}

func (r *creationRecordingWorkspace) removedCount(path string) int {
	n := 0
	for _, p := range r.removedPaths() {
		if p == path {
			n++
		}
	}
	return n
}

func (r *creationRecordingWorkspace) liveDirs() []string {
	var live []string
	for _, dir := range r.createdDirs() {
		if r.removedCount(dir) == 0 {
			live = append(live, dir)
		}
	}
	return live
}

func outageSource() findOnlySource {
	return findOnlySource{name: "down", err: &core.SourceUnavailableError{Source: "down", Err: errors.New("429")}}
}

func mustNewDownloadStep(deps pipeline.DownloadStepDeps, tweaks ...downloadTweak) *pipeline.DownloadStep {
	deps.Identifier = cmp.Or(deps.Identifier, memory.NoopAudioIdentifier())
	deps.Lookup = cmp.Or(deps.Lookup, memory.NoopRecordingLookup())
	deps.Prober = cmp.Or(deps.Prober, downloadtest.SilentAudioProber())
	deps.Skips = cmp.Or(deps.Skips, memory.NoopVerifySkipRecorder())
	deps.Limit = cmp.Or(deps.Limit, pipeline.Unlimited())
	deps.Now, deps.Timeout = clock.Now, clock.NewTimeout
	step, err := pipeline.NewDownloadStep(deps, tweakedDownloadSettings(tweaks))
	if err != nil {
		panic(err)
	}
	return step
}

func previewingOrPlain(fetcher fetcherPort) downloadtest.PreviewingFetcher {
	if fetcher == nil {
		return nil
	}
	if previewing, ok := fetcher.(downloadtest.PreviewingFetcher); ok {
		return previewing
	}
	return downloadtest.PlainFetcher(fetcher)
}

func mustNewStoreStep(deps pipeline.StoreStepDeps, tweaks ...storeTweak) *pipeline.StoreStep {
	var settings pipeline.StoreSettings
	for _, tweak := range tweaks {
		tweak(&settings)
	}
	if deps.Prober == nil {
		deps.Prober = downloadtest.SilentAudioProber()
	}
	if deps.Refs == nil {
		deps.Refs = downloadtest.SilentAudioRefLookup()
	}
	deps.Timeout, deps.Sleep, deps.Unit = clock.NewTimeout, clock.Sleep, random.Real
	step, err := pipeline.NewStoreStep(deps, settings)
	if err != nil {
		panic(err)
	}
	return step
}

type storeTweak func(*pipeline.StoreSettings)

func withTestStoreOwner(userID ids.UserId, ownTrackID ids.TrackId) storeTweak {
	return func(s *pipeline.StoreSettings) {
		s.OwnerID = userID
		s.OwnTrackID = ownTrackID
	}
}

type downloadTweak func(*pipeline.DownloadSettings)

func tweakedDownloadSettings(tweaks []downloadTweak) pipeline.DownloadSettings {
	settings := pipeline.DefaultDownloadSettings()
	for _, tweak := range tweaks {
		tweak(&settings)
	}
	return settings
}

func withTestVerifyWidth(n int) downloadTweak {
	return func(s *pipeline.DownloadSettings) { s.VerifyWidth = n }
}

func withTestCandidateTimeout(d time.Duration) downloadTweak {
	return func(s *pipeline.DownloadSettings) { s.CandidateTimeout = d }
}

func withTestStepFloor(floor float64) downloadTweak {
	return func(s *pipeline.DownloadSettings) { s.ConfidenceFloor = floor }
}

func mustNewTagStep(tagger ports.AudioTagger) *pipeline.TagStep {
	step, err := pipeline.NewTagStep(tagger)
	if err != nil {
		panic(err)
	}
	return step
}

func TestExecute_WritesBackOnlyAProvenISRCAndStoresWhereItCameFrom(t *testing.T) {
	const resolvedISRC, recording, catalogLength = "USUG11904206", "blinding-lights-single", 200.0
	catalogISRC, pin := core.ISRC("USUG11904999"), core.MBID(recording)
	identity := core.ResolvedRecording{ISRC: resolvedISRC, MBID: recording, MBIDs: []core.MBID{recording}}
	doubtedIdentity := identity
	doubtedIdentity.ReferenceDoubted = true
	fingerprinted := func() *identifier {
		return &identifier{match: core.RecordingMatch{FingerprintID: "ac-1", Results: []core.FingerprintHit{
			{Score: 0.97, Recordings: []core.LinkedRecording{{MBID: recording}}},
		}}}
	}
	tests := []struct {
		name        string
		catalogISRC *core.ISRC
		catalogMBID *core.MBID
		identity    core.ResolvedRecording
		identifier  *identifier
		probed      float64
		wantVerdict string
		wantISRC    string
		wantSource  core.ProofSource
	}{
		{"the catalog's own ISRC is kept over a proven one", &catalogISRC, nil, identity, fingerprinted(), 0, "hard", string(catalogISRC), core.ProofCatalog},
		{"the pinned recording's ISRC", nil, &pin, identity, nil, 0, "", resolvedISRC, core.ProofPinnedRecording},
		{"a fingerprint-proven ISRC", nil, nil, identity, fingerprinted(), 0, "hard", resolvedISRC, core.ProofFingerprint},
		{"a fingerprint the length demotes to soft proves nothing", nil, nil, identity, fingerprinted(), catalogLength + 10, "soft", "", core.ProofUnproven},
		{"a fingerprint on a doubted reference is only soft, so it proves nothing", nil, nil, doubtedIdentity, fingerprinted(), 0, "soft", "", core.ProofUnproven},
		{"an unproven resolver ISRC", nil, nil, identity, nil, 0, "", "", core.ProofUnproven},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			track := pendingBlindingLights()
			track.ISRC, track.CatalogMBID, track.CatalogDuration = tt.catalogISRC, tt.catalogMBID, music.KnownTrackLength(catalogLength)
			wiring := downloadtest.VerificationPorts()
			if tt.identifier != nil {
				wiring = verifiedBy(tt.identifier)
			}
			wiring = resolving(&resolver{identity: tt.identity}, wiring)
			stages := noStages()
			if tt.probed > 0 {
				stages = noStages(probedBy(lengthProber(tt.probed)))
			}

			ledger, err := acquireTrack(t, track, pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}), Verification: wiring, Stages: stages})

			requireReady(t, downloadtest.CommittedTrack(t, ledger, track.ID), err)
			isrc, stored := storedISRCAndEvidence(t, ledger, track.ID)
			if stored.Verdict != tt.wantVerdict {
				t.Fatalf("verdict = %q, want %q: the row must reach the path it names", stored.Verdict, tt.wantVerdict)
			}
			if isrc != tt.wantISRC || stored.ISRCSource != tt.wantSource {
				t.Errorf("stored ISRC %q with isrc_source %q, want %q with %q", isrc, stored.ISRCSource, tt.wantISRC, tt.wantSource)
			}
		})
	}
}

func TestExecute_DrinkingInLAWritesNoGuessedISRC(t *testing.T) {
	const (
		drinkingISRC  = "CAA509814003"
		drinkingAlbum = "5d6efd30-23c6-4a9b-85af-706ea2df9022"
		drinkingRemix = "d3dc2825-20c0-4a4f-a963-baa589049146"
	)
	recorded := downloadtest.RecordedResolver(
		[]music.RecordingIdentity{{Title: "Drinking in L.A.", Artist: "Bran Van 3000", ISRC: drinkingISRC, RecordingMBID: drinkingRemix, DurationSeconds: 236}},
		[]core.ISRCRecording{{MBID: drinkingAlbum, Duration: music.KnownTrackLength(236)}}, nil)
	track := pendingBlindingLights()
	track.Title, track.Artist, track.Album, track.CatalogDuration = "Drinking in L.A.", "Bran Van 3000", "Glee", music.KnownTrackLength(236)
	source := &offeringSource{found: []core.AudioCandidate{downloadtest.Candidate(
		"https://www.youtube.com/watch?v=-_5yNLsZ5Pk",
		downloadtest.WithTitle("Drinking in L.A."),
		downloadtest.WithChannel("Bran Van 3000 - Topic"),
		downloadtest.WithCategories([]string{"Music"}),
	)}}
	var resolved core.ResolvedRecording
	stages := noStages()
	stages.Observer = func(ac *pipeline.AcquisitionContext) { resolved = ac.Identity }

	ledger, err := acquireTrack(t, track, pipeline.AcquireDeps{Sources: pipeline.NewSourceRegistry(source), Verification: resolving(recorded, downloadtest.VerificationPorts()), Stages: stages})

	requireReady(t, downloadtest.CommittedTrack(t, ledger, track.ID), err)
	if resolved.ISRC != drinkingISRC {
		t.Fatalf("resolver identity ISRC = %q, want the search hit's guess %q", resolved.ISRC, drinkingISRC)
	}
	if isrc, stored := storedISRCAndEvidence(t, ledger, track.ID); isrc != "" || stored.ISRCSource != core.ProofUnproven {
		t.Errorf("stored ISRC %q with isrc_source %q, want none with %q: the search hit's ISRC was never proven", isrc, stored.ISRCSource, core.ProofUnproven)
	}
}

func storedISRCAndEvidence(t *testing.T, ledger *memory.Ledger, id ids.TrackId) (string, core.AcquisitionEvidence) {
	t.Helper()
	got, _ := ledger.Track(id)
	stored, err := evidence.NewCodec().Decode(got.Evidence)
	if err != nil {
		t.Fatalf("evidence not stored as JSON: %v (%q)", err, got.Evidence)
	}
	if got.ISRC == nil {
		return "", stored
	}
	return string(*got.ISRC), stored
}

func makeFailed(track *ledgerTrack, reason string) {
	track.Status, track.AudioRef, track.FailureReason = core.TrackFailed, nil, reason
}

func useSource(track *ledgerTrack, url string) { track.AudioSourceURL = &url }

func withCatalogLength(ledger *memory.Ledger, track ledgerTrack, seconds float64) ledgerTrack {
	track.CatalogDuration = music.KnownTrackLength(seconds)
	ledger.Seed(track)
	return track
}

func readyWith(ref core.AudioRef) func(*ledgerTrack) {
	return func(track *ledgerTrack) { downloadtest.MakeReady(track, ref) }
}

func fakeRegistry(s *downloadtest.FakeAudioSearcher) *pipeline.SourceRegistry {
	return pipeline.NewSourceRegistry(s)
}

type fakeAudioStore struct {
	stored map[core.AudioRef]bool
	err    error
}

func newFakeAudioStore() *fakeAudioStore {
	return &fakeAudioStore{stored: make(map[core.AudioRef]bool)}
}

func (s *fakeAudioStore) Exists(_ context.Context, audioRef core.AudioRef) (bool, error) {
	if s.err != nil {
		return false, s.err
	}
	return s.stored[audioRef], nil
}

func (s *fakeAudioStore) Store(_ context.Context, _ string, audioRef core.AudioRef) error {
	if s.err != nil {
		return s.err
	}
	s.stored[audioRef] = true
	return nil
}

func (s *fakeAudioStore) Delete(_ context.Context, audioRef core.AudioRef) error {
	delete(s.stored, audioRef)
	return nil
}

func TestAcquireTrackAudioService_RefuseQueued_AlreadySettledTrack_IsQuietNoOp(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	downloadtest.MakeReady(&track, "audio/ref.mp3")
	ledger.Seed(track)

	pub := downloadtest.NewRecordingPublisher()
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()}, withServiceEvents(pub))

	svc.RefuseQueued(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	stored := downloadtest.CommittedTrack(t, ledger, track.ID)
	if stored.Status != core.TrackReady {
		t.Errorf("already-ready track status = %v, want %v (untouched)", stored.Status, core.TrackReady)
	}
	if got := pub.Count(events.TypeTrackAcquisitionFailed); got != 0 {
		t.Errorf("track_acquisition_failed publishes = %d, want 0 (quiet no-op)", got)
	}
}

func TestExecute_ALedgerRefusalForAStaleClaimSurfacesErrLeaseLostWithTheCause(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	track.ClaimNumber = 2
	ledger := memory.NewLedger()
	ledger.Seed(track)
	cause := errors.New("boom")
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{SearchErr: cause}), AudioStore: newFakeAudioStore()})

	err := svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID, Claim: 1})

	if !errors.Is(err, core.ErrLeaseLost) || !errors.Is(err, cause) {
		t.Errorf("err = %v, want both ErrLeaseLost and the pipeline's cause", err)
	}
}
