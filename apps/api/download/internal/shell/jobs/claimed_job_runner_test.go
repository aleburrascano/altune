package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/evidence"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/jobs"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestScheduler_TheHeartbeatCarriesTheCorrelationIDAndABudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		queue := &callRecordingQueue{Queue: memory.NewQueueOfAnyTrack(make(chan struct{}, 1), clock.Now), beatCh: make(chan queueCall, 8)}
		acquirer := &holdingAcquirer{release: make(chan struct{})}
		scheduler := newTestScheduler(t, acquirer,
			withTestQueue(queue), withTestHeartbeatInterval(time.Second))

		defer scheduler.Shutdown(t.Context())
		defer close(acquirer.release)
		ctx := logging.ContextWithCorrelationID(t.Context(), "corr-beat")

		if outcome, err := scheduler.Schedule(ctx, ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		for range 3 {
			<-queue.beatCh
		}

		_, beats := queue.calls()
		want := queueCall{corrID: "corr-beat", hasDeadline: true, live: true}
		if len(beats) == 0 {
			t.Fatal("no heartbeat reached the queue")
		}
		for _, beat := range beats {
			if beat != want {
				t.Fatalf("heartbeat call = %+v, want %+v", beat, want)
			}
		}
	})
}

type correlationNotingAcquirer struct {
	mu       sync.Mutex
	corrIDs  []string
	retries  int
	finished chan struct{}
}

func (a *correlationNotingAcquirer) Execute(ctx context.Context, job core.AcquisitionJob) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.corrIDs = append(a.corrIDs, logging.CorrelationIDFromContext(ctx).String())
	if len(a.corrIDs) <= a.retries {
		return pipeline.ErrAcquisitionRetryable
	}
	close(a.finished)
	return nil
}

func (a *correlationNotingAcquirer) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	return a.Execute(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID})
}

func (a *correlationNotingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error {
	return nil
}

func (a *correlationNotingAcquirer) seen() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.corrIDs)
}

func TestScheduler_EveryRetryOfAJobRunsUnderTheRequestsCorrelationID(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acquirer := &correlationNotingAcquirer{retries: 2, finished: make(chan struct{})}
		scheduler := newTestScheduler(t, acquirer)
		defer scheduler.Shutdown(t.Context())
		ctx := logging.ContextWithCorrelationID(t.Context(), "corr-retries")

		if outcome, err := scheduler.Schedule(ctx, ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
		}
		<-acquirer.finished

		want := []string{"corr-retries", "corr-retries", "corr-retries"}
		if got := acquirer.seen(); !slices.Equal(got, want) {
			t.Fatalf("correlation ids seen by the runs = %q, want %q: a retry must stay tied to its request", got, want)
		}
	})
}

func TestBackgroundScheduler_RunsTheStubbedAcquirerEntryPoint(t *testing.T) {
	cases := map[string]struct {
		schedule func(*jobs.BackgroundAcquisitionScheduler, ids.UserId, ids.TrackId) (core.ScheduleOutcome, error)
		want     string
	}{
		"Schedule runs Execute": {
			schedule: func(s *jobs.BackgroundAcquisitionScheduler, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
				return s.Schedule(t.Context(), userId, trackId)
			},
			want: "Execute",
		},
		"ScheduleReplace runs ExecuteReplace": {
			schedule: func(s *jobs.BackgroundAcquisitionScheduler, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error) {
				return s.ScheduleReplace(t.Context(), userId, trackId)
			},
			want: "ExecuteReplace",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				acq := &stubAcquirer{}
				scheduler := newTestScheduler(t, acq)
				defer scheduler.Shutdown(timingtest.CleanupContext(t))

				mustSchedule(t)(tc.schedule(scheduler, ids.NewUserId(ids.Real()), ids.NewTrackId()))
				awaitIdle(t, scheduler, time.Sleep)

				got := acq.entryPointsRun()
				if len(got) != 1 || got[0] != tc.want {
					t.Errorf("entry points run = %v, want [%s]", got, tc.want)
				}
			})
		})
	}
}

func TestBackgroundScheduler_ThreadsCorrelationIDIntoJobContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ledger := &corrCapturingLedger{Ledger: memory.NewLedger()}
		svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{}))
		scheduler := newTestScheduler(t, svc)
		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		const wantCorrID = "corr-xyz-345"
		ctx := logging.ContextWithCorrelationID(t.Context(), wantCorrID)
		mustSchedule(t)(scheduler.Schedule(ctx, ids.NewUserId(ids.Real()), ids.NewTrackId()))

		awaitIdle(t, scheduler, time.Sleep)

		ledger.mu.Lock()
		defer ledger.mu.Unlock()
		if !ledger.seen {
			t.Fatal("acquisition service was never invoked by the scheduled job")
		}
		if ledger.corrID != wantCorrID {
			t.Fatalf("job context lost the request correlation id: got %q, want %q", ledger.corrID, wantCorrID)
		}
	})
}

func TestBackgroundScheduler_DispatchesToTheMatchingServiceEntryPoint(t *testing.T) {
	cases := []struct {
		name       string
		wantSearch bool
	}{
		{
			name:       "Schedule runs Execute",
			wantSearch: false,
		},
		{
			name:       "ScheduleReplace runs ExecuteReplace",
			wantSearch: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				userId := ids.NewUserId(ids.Real())
				ledger := memory.NewLedger()
				track := readyBlindingLights(userId, "u/a/b/c.mp3")
				ledger.Seed(track)
				store := storeHolding(t, "u/a/b/c.mp3")
				searcher := &downloadtest.FakeAudioSearcher{}
				svc := newTestAcquirer(ledger, pipeline.NewSourceRegistry(searcher), storingIn(store))
				scheduler := newTestScheduler(t, svc)
				defer scheduler.Shutdown(timingtest.CleanupContext(t))
				switch {
				case tc.wantSearch:
					mustSchedule(t)(scheduler.ScheduleReplace(t.Context(), userId, track.ID))
				default:
					mustSchedule(t)(scheduler.Schedule(t.Context(), userId, track.ID))
				}
				awaitIdle(t, scheduler, time.Sleep)

				if searcher.Searched != tc.wantSearch {
					t.Errorf("search called = %v, want %v", searcher.Searched, tc.wantSearch)
				}
			})
		})
	}
}

func TestBackgroundScheduler_HeartbeatFailuresOutlastingTheLease_CancelsTheJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acq := &ctxCapturingAcquirer{started: make(chan struct{}), release: make(chan struct{})}
		wake := make(chan struct{}, 1)
		queue := &flakyHeartbeatQueue{memJobQueue: newMemJobQueue(wake), heartbeatErr: errors.New("db blip")}
		scheduler := newTestScheduler(t, acq,
			withTestQueue(queue),
			withTestHeartbeatInterval(5*time.Millisecond),
			withTestLeaseDuration(20*time.Millisecond))

		t.Cleanup(func() {
			close(acq.release)
			scheduler.Shutdown(timingtest.CleanupContext(t))
		})

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		<-acq.started

		jobCtx, ok := acq.ctx.Load().(context.Context)
		if !ok {
			t.Fatal("acquirer never observed a job context")
		}

		select {
		case <-jobCtx.Done():
		case <-timingtest.After(2 * time.Second):
			t.Fatal("job context was never cancelled once heartbeat errors outlasted the lease duration")
		}
	})
}

type beatingQueue struct {
	*memJobQueue
	beats chan struct{}
}

func (q *beatingQueue) Heartbeat(context.Context, ids.TrackId, core.ClaimNumber, time.Duration) error {
	select {
	case q.beats <- struct{}{}:
	default:
	}
	return nil
}

func TestBackgroundScheduler_TheHeartbeatBeatsOnTheInjectedTicker(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		acq := &ctxCapturingAcquirer{started: make(chan struct{}), release: make(chan struct{})}
		queue := &beatingQueue{memJobQueue: newMemJobQueue(make(chan struct{}, 1)), beats: make(chan struct{}, 1)}
		manual := clocktest.NewManual(time.Unix(0, 0))
		useManualTicker := schedulerPortsOption(func(p *jobs.SchedulerPorts) { p.Ticker = manual.Ticker() })
		scheduler := newTestScheduler(t, acq,
			withTestQueue(queue),
			useManualTicker,
			withTestHeartbeatInterval(time.Hour))

		t.Cleanup(func() {
			close(acq.release)
			scheduler.Shutdown(timingtest.CleanupContext(t))
		})

		if outcome, err := scheduler.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
		<-acq.started

		manual.BlockUntil(t, 1)
		manual.Advance(time.Hour)
		select {
		case <-queue.beats:
		case <-timingtest.After(5 * time.Second):
			t.Fatal("no heartbeat was sent after the injected ticker fired an hour-long interval")
		}
	})
}

func TestBackgroundScheduler_AClaimedJobRecordsItsQueueWait(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		job := core.Job{TrackID: ids.NewTrackId(), UserID: ids.NewUserId(ids.Real()), Waited: 3 * time.Second}
		queue := newScriptedClaimQueue(job)
		scheduler := newTestScheduler(t, outcomeAcquirer{},
			withTestQueue(queue), withTestPollInterval(time.Millisecond))

		defer scheduler.Shutdown(timingtest.CleanupContext(t))

		recent := awaitRecent(t, scheduler)

		if got := recent[0].StageMs["queue"]; got != 3000 {
			t.Errorf("queue stage = %dms, want 3000", got)
		}
	})
}

type committingUpgrader struct {
	stubAcquirer
	step       *pipeline.UpdateTrackStep
	started    chan struct{}
	proceed    chan struct{}
	commitErr  chan error
	startedOne sync.Once
}

func (u *committingUpgrader) ExecuteUpgrade(ctx context.Context, job core.AcquisitionJob) error {
	u.startedOne.Do(func() { close(u.started) })
	<-u.proceed
	_, err := u.step.Execute(ctx, &pipeline.AcquisitionContext{Job: job, AudioRef: "upgraded.mp3"}, pipeline.AfterStore{Kept: downloadtest.Candidate("https://www.youtube.com/watch?v=upgradedAAA")})
	u.commitErr <- err
	return errtest.Surface(err)
}

func TestBackgroundScheduler_AnUpgradeTakenOverByAReplaceDuringItsDownloadNeverCommits(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		userId := ids.NewUserId(ids.Real())
		track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
		ledger := memory.NewLedger()
		ledger.Seed(track)
		acq := &committingUpgrader{
			step:      pipeline.NewUpdateTrackStep(pipeline.UpdateTrackDeps{Ledger: ledger, Evidence: evidence.NewCodec(), Now: clock.Now}, userId, track.ID),
			started:   make(chan struct{}),
			proceed:   make(chan struct{}),
			commitErr: make(chan error, 1),
		}
		scheduler := newTestScheduler(t, acq, withTestWorkers(2),
			withTestPollInterval(5*time.Millisecond),
			withTestUpgrades(acq, 1))

		t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })
		ctx := t.Context()
		if outcome, err := scheduler.ScheduleUpgrade(ctx, userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("ScheduleUpgrade: %v, %v", outcome, err)
		}
		<-acq.started

		if outcome, err := scheduler.ScheduleReplace(ctx, userId, track.ID); err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("ScheduleReplace over a running upgrade: %v, %v", outcome, err)
		}
		close(acq.proceed)

		if commitErr := <-acq.commitErr; !errors.Is(commitErr, core.ErrLeaseLost) {
			t.Errorf("upgrade commit = %v, want ErrLeaseLost", commitErr)
		}
		if status := downloadtest.CommittedTrack(t, ledger, track.ID).Status; status != core.TrackPending {
			t.Errorf("track status = %v, want the upgrade to have written nothing", status)
		}
	})
}
