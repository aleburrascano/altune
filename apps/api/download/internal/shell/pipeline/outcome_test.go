package pipeline_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const runLimit = 10 * time.Second

type resolverDeletingTheTrack struct {
	pinnedRecordingResolver
	golden itsOnlyLoveTrack
}

func (r resolverDeletingTheTrack) Resolve(ctx context.Context, q music.RecordingIdentity) (core.ResolvedRecording, error) {
	r.golden.book.DeleteTrack(r.golden.trackId)
	return r.pinnedRecordingResolver.Resolve(ctx, q)
}

func TestATrackDeletedDuringARunThatThenFailsEndsItAsALostLeaseWithNoFailureEvent(t *testing.T) {
	runs := map[string]struct {
		storedSeconds float64
		execute       func(*downloadtest.AcquisitionServices, context.Context, core.AcquisitionJob) error
		failure       events.EventType
	}{
		"acquire": {0, (*downloadtest.AcquisitionServices).Execute, events.TypeTrackAcquisitionFailed},
		"replace": {292, (*downloadtest.AcquisitionServices).ExecuteReplace, events.TypeTrackReplaceFailed},
	}
	failures := map[string]struct {
		sources *itsOnlyLoveSources
		finder  *stubRerecordingFinder
	}{
		"no source has it":                  {&itsOnlyLoveSources{}, &stubRerecordingFinder{}},
		"the second pass fails to download": {&itsOnlyLoveSources{rerecordingBroken: true}, findsGoldenRerecording()},
		"the second pass fails to commit":   {&itsOnlyLoveSources{}, findsGoldenRerecording()},
	}
	for kind, run := range runs {
		for name, failure := range failures {
			t.Run(kind+"/"+name, func(t *testing.T) {
				logs, published := logging.CaptureText(t, slog.LevelInfo), downloadtest.NewRecordingPublisher()
				golden := seedItsOnlyLove(t, run.storedSeconds, nil)
				svc := golden.service(failure.sources, failure.finder, withServiceResolver(resolverDeletingTheTrack{golden: golden}), withServiceEvents(published))

				err := run.execute(svc, t.Context(), core.AcquisitionJob{UserID: golden.userId, TrackID: golden.trackId})

				if !errors.Is(err, core.ErrLeaseLost) {
					t.Errorf("run = %v, want ErrLeaseLost: the claim went with the track", err)
				}
				if got := published.Count(run.failure); got != 0 {
					t.Errorf("published %d failure events, want none for a deleted track", got)
				}
				if unexpected := errorsBesidesTheStep(logs.String()); unexpected != "" {
					t.Errorf("logged %q, want no error but the step's own", unexpected)
				}
			})
		}
	}
}

func TestALeaseLostInTheSecondPassIsNotReportedAsTheOriginalsFailure(t *testing.T) {
	published := downloadtest.NewRecordingPublisher()
	golden := seedItsOnlyLove(t, 292, nil)
	svc := golden.service(&itsOnlyLoveSources{}, findsGoldenRerecording(), withServiceEvents(published))

	err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{
		UserID: golden.userId, TrackID: golden.trackId,
		CommitCheck: func(context.Context) error { return core.ErrLeaseLost },
	})

	if !errors.Is(err, core.ErrLeaseLost) || published.Count(events.TypeTrackReplaceFailed) != 0 {
		t.Errorf("ExecuteReplace = %v with %d failure events, want ErrLeaseLost and none: another worker has the job", err, published.Count(events.TypeTrackReplaceFailed))
	}
}

type ledgerGoingDown struct {
	*memory.Ledger
	down atomic.Bool
}

func (l *ledgerGoingDown) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	if l.down.Load() {
		return nil, errors.New("database unavailable")
	}
	return errtest.SurfaceValue(l.Ledger.Get(ctx, id, userId))
}

func TestExecuteReplace_AFailureIsStillPublishedWhenTheTrackCannotBeLookedUp(t *testing.T) {
	track, published := seedReadyTrack(t), downloadtest.NewRecordingPublisher()
	ledger := &ledgerGoingDown{Ledger: track.ledger}
	nothingFound := &searchSource{name: "quiet", onFind: func() { ledger.down.Store(true) }}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(nothingFound), AudioStore: track.store}, withServiceEvents(published))

	err := svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: track.userID, TrackID: track.trackID})

	if err == nil || errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("ExecuteReplace = %v, want the search failure: a failed lookup does not say the track is gone", err)
	}
	if got := published.Count(events.TypeTrackReplaceFailed); got != 1 {
		t.Errorf("published %d failure events, want 1", got)
	}
}

func TestATransientFailureIsRetriedUnlessItsTrackWasDeleted(t *testing.T) {
	runs := map[string]struct {
		seed func(*testing.T) servedTrack
		run  func(*downloadtest.AcquisitionServices, context.Context, core.AcquisitionJob) error
	}{
		"acquire": {seedPendingTrack, (*downloadtest.AcquisitionServices).Execute},
		"replace": {seedReadyTrack, (*downloadtest.AcquisitionServices).ExecuteReplace},
	}
	endings := map[string]struct {
		meanwhile func(*ledgerGoingDown, ids.TrackId)
		want      error
		notWant   error
		wantLog   string
	}{
		"the track still exists":           {func(*ledgerGoingDown, ids.TrackId) {}, pipeline.ErrAcquisitionRetryable, core.ErrLeaseLost, ""},
		"the track cannot be looked up":    {func(l *ledgerGoingDown, _ ids.TrackId) { l.down.Store(true) }, pipeline.ErrAcquisitionRetryable, core.ErrLeaseLost, ""},
		"the track was deleted mid-search": {func(l *ledgerGoingDown, id ids.TrackId) { l.DeleteTrack(id) }, core.ErrLeaseLost, pipeline.ErrAcquisitionRetryable, "level=INFO msg=acquisition.track_missing"},
	}
	for kind, kindRun := range runs {
		for name, ending := range endings {
			t.Run(kind+"/"+name, func(t *testing.T) {
				logs, published := logging.CaptureText(t, slog.LevelInfo), downloadtest.NewRecordingPublisher()
				track := kindRun.seed(t)
				ledger := &ledgerGoingDown{Ledger: track.ledger}
				outage := &searchSource{name: "outage", err: &core.SourceUnavailableError{Source: "outage", Err: errors.New("http error 503")}, onFind: func() { ending.meanwhile(ledger, track.trackID) }}
				svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(outage), AudioStore: &objectStore{objects: map[core.AudioRef]string{}}}, withServiceEvents(published))

				err := kindRun.run(svc, t.Context(), core.AcquisitionJob{UserID: track.userID, TrackID: track.trackID, Attempt: 1})

				if !errors.Is(err, ending.want) || errors.Is(err, ending.notWant) {
					t.Errorf("run = %v, want %v and not %v", err, ending.want, ending.notWant)
				}
				failures := published.Count(events.TypeTrackAcquisitionFailed) + published.Count(events.TypeTrackReplaceFailed)
				if failures != 0 || !strings.Contains(logs.String(), ending.wantLog) {
					t.Errorf("published %d failure events and logged %q, want no event and %q", failures, logs.String(), ending.wantLog)
				}
			})
		}
	}
}

func TestRefuseQueued_ATrackThatIsGoneOrClaimedAgainIsALostLeaseThatWritesAndPublishesNothing(t *testing.T) {
	endings := map[string]struct {
		claimedSince core.ClaimNumber
		gone         bool
		wantLog      string
	}{
		"the track is gone":                           {gone: true, wantLog: "level=INFO msg=acquisition.track_missing"},
		"the track still exists but is claimed again": {claimedSince: 2, wantLog: "level=INFO msg=\"mark_failed: lease lost, failure not persisted\""},
	}
	for name, ending := range endings {
		t.Run(name, func(t *testing.T) {
			logs, published := logging.CaptureText(t, slog.LevelInfo), downloadtest.NewRecordingPublisher()
			userId := ids.NewUserId(ids.Real())
			track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist"})
			track.ClaimNumber = ending.claimedSince
			ledger := memory.NewLedger()
			if !ending.gone {
				ledger.Seed(track)
			}
			svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: pipeline.NewSourceRegistry(), AudioStore: newFakeAudioStore()}, withServiceEvents(published))

			err := svc.RefuseQueued(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID, Claim: 1})

			if !errors.Is(err, core.ErrLeaseLost) {
				t.Fatalf("RefuseQueued = %v, want %v: nothing was written", err, core.ErrLeaseLost)
			}
			if errorsBesidesTheStep(logs.String()) != "" || !strings.Contains(logs.String(), ending.wantLog) {
				t.Errorf("logged %q, want %q and no error", logs.String(), ending.wantLog)
			}
			wantNothingWrittenOrPublished(t, ledger, track, published)
		})
	}
}

func wantNothingWrittenOrPublished(t *testing.T, ledger *memory.Ledger, track ledgerTrack, published *downloadtest.RecordingPublisher) {
	t.Helper()
	if got := published.Count(events.TypeTrackAcquisitionFailed); got != 0 {
		t.Errorf("published %d failure events, want none", got)
	}
	if stored, ok := ledger.Track(track.ID); ok && (stored.Status != core.TrackPending || stored.Version != track.Version) {
		t.Errorf("track = %s at version %d, want it left pending at version %d", stored.Status, stored.Version, track.Version)
	}
}

type searchingSource struct {
	stalledSource
	searching chan struct{}
	once      *sync.Once
}

func (s searchingSource) Find(ctx context.Context, req core.FindRequest) ([]core.AudioCandidate, error) {
	s.once.Do(func() { close(s.searching) })
	return s.stalledSource.Find(ctx, req)
}

type ledgerHonouringItsContext struct{ *memory.Ledger }

func (l ledgerHonouringItsContext) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("get track: %w", err)
	}
	return errtest.SurfaceValue(l.Ledger.Get(ctx, id, userId))
}

type numberedRun struct {
	run  func(*testing.T, events.Publisher, core.ClaimNumber)
	says []events.EventType
}

func onAPendingTrack(run func(*downloadtest.AcquisitionServices, context.Context, core.AcquisitionJob) error) func(*testing.T, events.Publisher, core.ClaimNumber) {
	return func(t *testing.T, published events.Publisher, claim core.ClaimNumber) {
		t.Helper()
		userId, ledger := ids.NewUserId(ids.Real()), memory.NewLedger()
		track := seedTrackInRepo(ledger, userId, nil)
		svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: fakeRegistry(&downloadtest.FakeAudioSearcher{}), AudioStore: newFakeAudioStore()}, withServiceEvents(published))
		_ = run(svc, t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID, Claim: claim})
	}
}

func replacingFrom(sources func() *pipeline.SourceRegistry) func(*testing.T, events.Publisher, core.ClaimNumber) {
	return func(t *testing.T, published events.Publisher, claim core.ClaimNumber) {
		t.Helper()
		ledger, store, userId, trackId, _ := seedReadyTrackWith(t)
		svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledger, Sources: sources(), AudioStore: store}, withServiceEvents(published))
		_ = svc.ExecuteReplace(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: trackId, Claim: claim})
	}
}

func numberedRuns() map[string]numberedRun {
	return map[string]numberedRun{
		"a run that finds nothing": {
			onAPendingTrack((*downloadtest.AcquisitionServices).Execute),
			[]events.EventType{events.TypeTrackAcquisitionStarted, events.TypeTrackAcquisitionFailed},
		},
		"a queued run that is refused": {
			onAPendingTrack((*downloadtest.AcquisitionServices).RefuseQueued),
			[]events.EventType{events.TypeTrackAcquisitionFailed},
		},
		"a replace that finds the song": {
			replacingFrom(func() *pipeline.SourceRegistry { return pipeline.NewSourceRegistry(downloadtest.FreshAudioSource{}) }),
			[]events.EventType{events.TypeTrackAcquisitionStarted, events.TrackAcquisitionCompleted{}.EventType()},
		},
		"a replace that finds nothing": {
			replacingFrom(func() *pipeline.SourceRegistry { return pipeline.NewSourceRegistry() }),
			[]events.EventType{events.TypeTrackAcquisitionStarted, events.TypeTrackReplaceFailed},
		},
	}
}

func TestEveryStartAndEndNamesTheAttemptItBelongsTo(t *testing.T) {
	for name, tc := range numberedRuns() {
		t.Run(name, func(t *testing.T) {
			published := downloadtest.NewRecordingPublisher()

			tc.run(t, published, 7)

			for _, eventType := range tc.says {
				if got := published.Last[eventType]["attempt"]; got != 7.0 {
					t.Errorf("%s names attempt %v, want 7, the number of the claim", eventType, got)
				}
			}
		})
	}
}

func TestARunWithoutAClaimNamesNoAttempt(t *testing.T) {
	for name, tc := range numberedRuns() {
		for _, claim := range []core.ClaimNumber{0, core.NoClaim} {
			t.Run(fmt.Sprintf("%s/claim %d", name, claim), func(t *testing.T) {
				published := downloadtest.NewRecordingPublisher()

				tc.run(t, published, claim)

				for _, eventType := range tc.says {
					fields, isPublished := published.Last[eventType]
					if attempt, isNamed := fields["attempt"]; !isPublished || isNamed {
						t.Errorf("%s published %v with attempt %v, want it published without one", eventType, isPublished, attempt)
					}
				}
			})
		}
	}
}

func TestExecute_ATrackDeletedDuringARunThatSpentItsOwnTimeBudgetEndsAsALostLease(t *testing.T) {
	logs, published := logging.CaptureText(t, slog.LevelInfo), downloadtest.NewRecordingPublisher()
	userId := ids.NewUserId(ids.Real())
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	ledger := memory.NewLedger(track)
	manual := clocktest.NewManual(downloadtest.FixedNow())
	source := searchingSource{searching: make(chan struct{}), once: &sync.Once{}}
	svc := newTestAcquireService(pipeline.AcquireDeps{Ledger: ledgerHonouringItsContext{ledger}, Sources: pipeline.NewSourceRegistry(source), AudioStore: newFakeAudioStore()}, withServiceEvents(published), withServiceTimeout(manual.Timeout()))
	done := make(chan error, 1)

	go func() {
		done <- svc.Execute(t.Context(), core.AcquisitionJob{UserID: userId, TrackID: track.ID, Attempt: 1, Claim: 1, SchedulerOwned: true})
	}()
	manual.BlockUntil(t, 1)
	select {
	case <-source.searching:
	case err := <-done:
		t.Fatalf("Execute = %v before it searched, want it searching when its budget is spent", err)
	case <-timingtest.After(runLimit):
		t.Fatalf("Execute never searched within %s", runLimit)
	}
	ledger.DeleteTrack(track.ID)
	manual.Advance(pipeline.AcquireTimeout)
	var err error
	select {
	case err = <-done:
	case <-timingtest.After(runLimit):
		t.Fatalf("Execute never ended within %s of its spent budget", runLimit)
	}

	if !errors.Is(err, core.ErrLeaseLost) || errors.Is(err, pipeline.ErrAcquisitionRetryable) || published.Count(events.TypeTrackAcquisitionFailed) != 0 {
		t.Errorf("Execute = %v with %d failure events, want ErrLeaseLost, no retry and no failure event: the track was looked up after the spent budget", err, published.Count(events.TypeTrackAcquisitionFailed))
	}
	wantTrackMissingAtInfo(t, logs.String(), track.ID)
}
