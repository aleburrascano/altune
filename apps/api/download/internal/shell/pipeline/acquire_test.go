package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/savedlink"
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/random"
	"context"
	"errors"
	"fmt"
	"path/filepath"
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

func TestExecute_SearchesAndDownloadsNothingWhenNothingIsFound(t *testing.T) {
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

func TestAcquire_StaleFailureDoesNotOverwriteReadyTrack(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := seedTrackInRepo(ledger, userId, readyWith("u/a/b/good.opus"))
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()})

	if err := svc.RefuseQueued(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID}); !errors.Is(err, pipeline.ErrNothingToRefuse) {
		t.Fatalf("RefuseQueued = %v, want %v", err, pipeline.ErrNothingToRefuse)
	}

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

	if err := svc.RefuseQueued(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID}); !errors.Is(err, pipeline.ErrNothingToRefuse) {
		t.Fatalf("RefuseQueued = %v, want %v", err, pipeline.ErrNothingToRefuse)
	}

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

	if err := svc.RefuseQueued(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID}); err != nil {
		t.Fatalf("RefuseQueued = %v, want nil", err)
	}

	got := storedTrack(t, ledger, track)
	if got.Status != core.TrackFailed {
		t.Errorf("status = %v, want failed", got.Status)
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
	rejections := memory.NewRejectionRepo(downloadtest.FixedNow, track.ID)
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
	if got, want := store.LastSince(), pipelineNow.Add(-30*24*time.Hour); !got.Equal(want) {
		t.Errorf("active keys asked since %v, want 30 days back: %v", got, want)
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
	store := memory.NewRejectionRepo(downloadtest.FixedNow, track.ID)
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
	store := memory.NewRejectionRepo(downloadtest.FixedNow, track.ID)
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
	store := memory.NewRejectionRepo(downloadtest.FixedNow, track.ID)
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
	rejections := memory.NewRejectionRepo(downloadtest.FixedNow, track.ID)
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
	rejections := memory.NewRejectionRepo(downloadtest.FixedNow, track.ID)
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
	rejections := memory.NewRejectionRepo(downloadtest.FixedNow, track.ID)
	rejections.Seed(track.ID, priorRejectionOn(drmURL, &core.RejectionBasis{ExpectedSeconds: 150, ReferenceMBID: runMBID})...)
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(searcher), AudioStore: store}, withServiceRejections(rejections), withServiceResolver(&stubResolver{identity: core.ResolvedRecording{MBID: runMBID}}))

	_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID})

	if !slices.Contains(searcher.DownloadURLs, drmURL) {
		t.Errorf("download attempts = %v, want %q retried: its rejection was judged on 150s, the replace run expects 200s", searcher.DownloadURLs, drmURL)
	}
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

func withTestConfidenceFloor(floor float64) acquireTweak {
	return func(s *pipeline.AcquireSettings) { s.ConfidenceFloor = floor }
}

func withTestStoreKeyPrefix(prefix string) acquireTweak {
	return func(s *pipeline.AcquireSettings) { s.StoreKeyPrefix = prefix }
}

func withServiceNow(now clock.Func) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Now = now }
}

func withTestLowBitrateFloor(kbps int) acquireTweak {
	return func(s *pipeline.AcquireSettings) { s.LowBitrateFloorKbps = kbps }
}

func withServiceProber(p ports.AudioProber) portsOption {
	return func(stages *pipeline.StagePorts, wiring *pipeline.VerificationPorts) { stages.Prober = p }
}

func withTestLimit(l *pipeline.ConcurrencyLimit) stepPortsOption {
	return func(w *pipeline.DownloadStepDeps) { w.Limit = l }
}

func withTestSkips(r ports.VerifySkipRecorder) stepPortsOption {
	return func(w *pipeline.DownloadStepDeps) { w.Skips = r }
}

func withTestLookup(l ports.RecordingLookup) stepPortsOption {
	return func(w *pipeline.DownloadStepDeps) { w.Lookup = l }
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
	deps.Timeout, deps.Unit = clock.NewTimeout, random.Real
	if deps.Sleep == nil {
		deps.Sleep = downloadtest.InstantSleep
	}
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
	stored := got.Evidence.Acquisition
	if got.ISRC == nil {
		return "", stored
	}
	return string(*got.ISRC), stored
}

func withCatalogLength(ledger *memory.Ledger, track ledgerTrack, seconds float64) ledgerTrack {
	track.CatalogDuration = music.KnownTrackLength(seconds)
	ledger.Seed(track)
	return track
}

func TestAcquireTrackAudioService_RefuseQueued_AlreadySettledTrack_IsQuietNoOp(t *testing.T) {
	userId := ids.NewUserId(ids.Real())
	ledger := memory.NewLedger()
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	downloadtest.MakeReady(&track, "audio/ref.mp3")
	ledger.Seed(track)

	pub := downloadtest.NewRecordingPublisher()
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()}, withServiceEvents(pub))

	if err := svc.RefuseQueued(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID}); !errors.Is(err, pipeline.ErrNothingToRefuse) {
		t.Fatalf("RefuseQueued = %v, want %v", err, pipeline.ErrNothingToRefuse)
	}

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
