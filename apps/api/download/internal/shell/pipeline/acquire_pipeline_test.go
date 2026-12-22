package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
)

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

func executeAfterOwnTimeBudget(t *testing.T, attempt int) (ledgerTrack, *downloadtest.RecordingPublisher, error) {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	ledger := memory.NewLedger()
	ledger.Seed(track)
	pub := downloadtest.NewRecordingPublisher()
	manual := clocktest.NewManual(downloadtest.FixedNow())
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(stalledSource{}), AudioStore: newFakeAudioStore()}, withServiceEvents(pub), withServiceTimeout(manual.Timeout()))
	done := make(chan error, 1)

	go func() {
		done <- svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID, Attempt: attempt, Claim: 1, SchedulerOwned: true})
	}()
	manual.BlockUntil(t, 1)
	manual.Advance(pipeline.AcquireTimeout)

	select {
	case execErr := <-done:
		return storedTrack(t, ledger, track), pub, execErr
	case <-timingtest.After(runLimit):
		t.Fatalf("Execute never ended within %s of its spent budget", runLimit)
		return ledgerTrack{}, nil, nil
	}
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

func TestExecuteAndReplace_ATrackDeletedBeforeTheRunReadsItEndsAsALostLeaseAndPublishesNothing(t *testing.T) {
	runs := map[string]func(*downloadtest.AcquisitionServices, context.Context, core.AcquisitionJob) error{
		"acquire": (*downloadtest.AcquisitionServices).Execute,
		"replace": (*downloadtest.AcquisitionServices).ExecuteReplace,
	}
	for kind, run := range runs {
		t.Run(kind, func(t *testing.T) {
			logs := logging.CaptureText(t, slog.LevelInfo)
			published, searcher := downloadtest.NewRecordingPublisher(), &downloadtest.FakeAudioSearcher{}
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: memory.NewLedger(), Sources: fakeRegistry(searcher), AudioStore: newFakeAudioStore()}, withServiceEvents(published))
			gone := ids.NewTrackId()

			err := run(svc, t.Context(), core.AcquisitionJob{UserID: ids.NewUserId(ids.Real()), TrackID: gone})

			if !errors.Is(err, core.ErrLeaseLost) || searcher.Searched || len(published.ByType) != 0 {
				t.Errorf("run = %v after %d searches and events %v, want ErrLeaseLost and nothing done for a deleted track", err, len(searcher.Requests), published.ByType)
			}
			if logged := logs.String(); strings.Contains(logged, "level=WARN") || !strings.Contains(logged, "level=INFO msg=acquire_track_not_found track_id="+gone.String()) {
				t.Errorf("logged %q, want the missing track at info: the job's end warns once for it", logged)
			}
		})
	}
}
