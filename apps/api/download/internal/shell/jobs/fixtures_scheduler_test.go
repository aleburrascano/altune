package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/jobs"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/random"
	"altune/api/shared/random/randomtest"
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

type jobOutcome struct {
	released bool
	settled  bool
	delay    time.Duration
}

type firstOutcomeQueue struct {
	*memory.Queue
	run     *int
	once    sync.Once
	outcome chan jobOutcome
}

func (q *firstOutcomeQueue) Claim(ctx context.Context, lease time.Duration) (core.Job, error) {
	job, err := q.Queue.Claim(ctx, lease)
	if err == nil && q.run != nil {
		job.Run = *q.run
	}
	return job, errtest.Surface(err)
}

func (q *firstOutcomeQueue) Release(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, delay time.Duration) error {
	q.once.Do(func() { q.outcome <- jobOutcome{released: true, delay: delay} })
	return errtest.Surface(q.Queue.Release(ctx, trackID, claimNumber, delay))
}

func (q *firstOutcomeQueue) Settle(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber) error {
	q.once.Do(func() { q.outcome <- jobOutcome{settled: true} })
	return errtest.Surface(q.Queue.Settle(ctx, trackID, claimNumber))
}

type jobRunner interface {
	Execute(ctx context.Context, job core.AcquisitionJob) error
	ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error
	RefuseQueued(ctx context.Context, job core.AcquisitionJob)
}

func newTestAcquirer(ledger ports.LibraryTracks, sources *pipeline.SourceRegistry, mods ...func(*pipeline.AcquireDeps)) *downloadtest.AcquisitionServices {
	deps := pipeline.AcquireDeps{Ledger: ledger, Sources: sources, AudioStore: memory.NewAudioStore(), Workspace: scratchfiles.New(), Verification: downloadtest.VerificationPorts(), Stages: downloadtest.StagePorts()}
	for _, mod := range mods {
		mod(&deps)
	}
	deps.Stages.Orphans = pipeline.MustDirectDeleteOrphans(deps.AudioStore)
	return downloadtest.NewAcquisitionServices(deps, pipeline.DefaultAcquireSettings())
}

func storingIn(store ports.AudioWriter) func(*pipeline.AcquireDeps) {
	return func(deps *pipeline.AcquireDeps) { deps.AudioStore = store }
}

func publishingTo(pub events.Publisher) func(*pipeline.AcquireDeps) {
	return func(deps *pipeline.AcquireDeps) { deps.Stages.Events = pub }
}

type oneJob struct {
	acquirer jobRunner
	track    memory.LedgerTrack
	run      *int
	opts     []any
}

func runOneJob(t *testing.T, acquirer jobRunner, track memory.LedgerTrack) jobOutcome {
	t.Helper()
	return oneJob{acquirer: acquirer, track: track}.outcome(t)
}

func (j oneJob) outcome(t *testing.T) jobOutcome {
	t.Helper()
	queue := &firstOutcomeQueue{Queue: memory.NewQueueOfAnyTrack(make(chan struct{}, 1), clock.Now), run: j.run, outcome: make(chan jobOutcome, 1)}
	scheduler := newTestScheduler(t, j.acquirer, append([]any{withTestQueue(queue)}, j.opts...)...)
	defer scheduler.Shutdown(t.Context())
	if outcome, err := scheduler.Schedule(t.Context(), j.track.UserId, j.track.ID); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("Schedule = %v, %v, want ScheduleAccepted", outcome, err)
	}
	return <-queue.outcome
}

type schedulerPortsOption func(*jobs.SchedulerPorts)

func testSchedulerPorts() jobs.SchedulerPorts {
	return jobs.SchedulerPorts{
		Now: clock.Now,
		Queue: func(wake chan<- struct{}, now clock.Func) ports.DownloadQueue {
			return memory.NewQueueOfAnyTrack(wake, now)
		},
		Upgrades:            jobs.NoUpgradeLane(),
		Notifier:            memory.NewDatabase(clock.Now).JobNotifier(clock.Sleep),
		Outcomes:            memory.NewDatabase(clock.Now).Outcomes(),
		Events:              events.NoopPublisher(),
		VerifySkips:         func() uint64 { return 0 },
		FingerprintVerified: func() bool { return false },
		Timer:               clock.NewTimer,
		Ticker:              clock.NewTicker,
		Timeout:             clock.NewTimeout,
		Unit:                randomtest.Fixed(0.5),
		Verification:        core.Verification{Ffprobe: true, Ffmpeg: true, Fpcalc: true, Downloader: true},
	}
}

func newTestScheduler(t *testing.T, acquirer jobRunner, opts ...any) *jobs.BackgroundAcquisitionScheduler {
	wiring := testSchedulerPorts()
	settings := jobs.SchedulerSettings{Workers: 1}
	for _, opt := range opts {
		switch opt := opt.(type) {
		case schedulerPortsOption:
			opt(&wiring)
		case schedulerSettingsOption:
			opt(&settings)
		default:
			panic(fmt.Sprintf("newTestScheduler: unsupported option %T", opt))
		}
	}
	return jobs.MustNewBackgroundAcquisitionScheduler(t.Context(), acquirer, wiring, settings)
}

type schedulerSettingsOption func(*jobs.SchedulerSettings)

func withTestWorkers(n int) schedulerSettingsOption {
	return func(s *jobs.SchedulerSettings) { s.Workers = n }
}

func withTestNow(now clock.Func) schedulerPortsOption {
	return func(given *jobs.SchedulerPorts) { given.Now = now }
}

func withTestPollInterval(d time.Duration) schedulerSettingsOption {
	return func(s *jobs.SchedulerSettings) { s.PollInterval = d }
}

func withTestDrainBudget(d time.Duration) schedulerSettingsOption {
	return func(s *jobs.SchedulerSettings) { s.DrainBudget = d }
}

func withTestHeartbeatInterval(d time.Duration) schedulerSettingsOption {
	return func(s *jobs.SchedulerSettings) { s.HeartbeatInterval = d }
}

func withTestLeaseDuration(d time.Duration) schedulerSettingsOption {
	return func(s *jobs.SchedulerSettings) { s.LeaseDuration = d }
}

func withTestSchedulerPaused(paused bool) schedulerSettingsOption {
	return func(s *jobs.SchedulerSettings) { s.Paused = paused }
}

func withTestOutcomes(r ports.OutcomeRecorder) schedulerPortsOption {
	return func(wiring *jobs.SchedulerPorts) { wiring.Outcomes = r }
}

func withTestToolsPresent(v core.Verification) schedulerPortsOption {
	return func(wiring *jobs.SchedulerPorts) { wiring.Verification = v }
}

func withTestTimeout(timeout clock.TimeoutFunc) schedulerPortsOption {
	return func(wiring *jobs.SchedulerPorts) { wiring.Timeout = timeout }
}

func withTestUnit(unit random.Unit) schedulerPortsOption {
	return func(wiring *jobs.SchedulerPorts) { wiring.Unit = unit }
}

func withTestSchedulerEvents(pub events.Publisher) schedulerPortsOption {
	return func(wiring *jobs.SchedulerPorts) { wiring.Events = pub }
}

func withTestNotifier(n ports.JobNotifier) schedulerPortsOption {
	return func(wiring *jobs.SchedulerPorts) { wiring.Notifier = n }
}

func withTestVerification(skips func() uint64, fingerprinted func() bool) schedulerPortsOption {
	return func(wiring *jobs.SchedulerPorts) {
		wiring.VerifySkips = skips
		wiring.FingerprintVerified = fingerprinted
	}
}

func withTestQueue(q ports.DownloadQueue) schedulerPortsOption {
	return func(wiring *jobs.SchedulerPorts) { wiring.Queue = jobs.QueueOf(q) }
}

func withTestUpgrades(runner upgradeRunner, workers int) schedulerPortsOption {
	return func(wiring *jobs.SchedulerPorts) { wiring.Upgrades = jobs.MustUpgradeLaneOf(runner, workers) }
}

type upgradeRunner interface {
	ExecuteUpgrade(ctx context.Context, job core.AcquisitionJob) error
}

func pendingBlindingLightsOfKnownLength() memory.LedgerTrack {
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: ids.NewUserId(ids.Real()), Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	track.CatalogDuration = music.KnownTrackLength(200)
	return track
}
