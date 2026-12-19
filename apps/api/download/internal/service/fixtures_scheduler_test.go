package service_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/service"
	"altune/api/download/internal/service/pipeline"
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

func (q *firstOutcomeQueue) Claim(ctx context.Context, lease time.Duration) (domain.Job, error) {
	job, err := q.Queue.Claim(ctx, lease)
	if err == nil && q.run != nil {
		job.Run = *q.run
	}
	return job, errtest.Surface(err)
}

func (q *firstOutcomeQueue) Release(ctx context.Context, trackID ids.TrackId, fence domain.ClaimNumber, delay time.Duration) error {
	q.once.Do(func() { q.outcome <- jobOutcome{released: true, delay: delay} })
	return errtest.Surface(q.Queue.Release(ctx, trackID, fence, delay))
}

func (q *firstOutcomeQueue) Settle(ctx context.Context, trackID ids.TrackId, fence domain.ClaimNumber) error {
	q.once.Do(func() { q.outcome <- jobOutcome{settled: true} })
	return errtest.Surface(q.Queue.Settle(ctx, trackID, fence))
}

type jobRunner interface {
	Execute(ctx context.Context, job domain.AcquisitionJob) error
	ExecuteReplace(ctx context.Context, job domain.AcquisitionJob) error
	RefuseQueued(ctx context.Context, job domain.AcquisitionJob)
}

func newTestAcquirer(ledger ports.LibraryTracks, sources *pipeline.SourceRegistry, store ports.AudioWriter, mods ...func(*pipeline.StagePorts)) *downloadtest.AcquisitionServices {
	stages := downloadtest.StagePorts()
	stages.Orphans = pipeline.MustDirectDeleteOrphans(store)
	for _, mod := range mods {
		mod(&stages)
	}
	return downloadtest.NewAcquisitionServices(ledger, sources, store, scratchfiles.New(), downloadtest.VerificationPorts(), stages, pipeline.DefaultAcquireSettings())
}

func publishingTo(pub events.Publisher) func(*pipeline.StagePorts) {
	return func(stages *pipeline.StagePorts) { stages.Events = pub }
}

func runOneJob(t *testing.T, acquirer jobRunner, track memory.LedgerTrack) jobOutcome {
	t.Helper()
	return scheduleOnce(t, acquirer, track, nil)
}

func runOneJobAs(t *testing.T, acquirer jobRunner, track memory.LedgerTrack, run int) jobOutcome {
	t.Helper()
	return scheduleOnce(t, acquirer, track, &run)
}

func scheduleOnce(t *testing.T, acquirer jobRunner, track memory.LedgerTrack, run *int, opts ...any) jobOutcome {
	t.Helper()
	queue := &firstOutcomeQueue{Queue: memory.New(make(chan struct{}, 1), clock.Now), run: run, outcome: make(chan jobOutcome, 1)}
	opts = append([]any{withTestQueue(queue)}, opts...)
	scheduler := newTestScheduler(t, acquirer, 1, clock.Now, opts...)
	defer scheduler.Shutdown(t.Context())
	if err := scheduler.Schedule(t.Context(), track.UserId, track.ID); err != nil {
		t.Fatalf("Schedule = %v, want nil", err)
	}
	return <-queue.outcome
}

type schedulerPortsOption func(*service.SchedulerPorts)

func testSchedulerPorts() service.SchedulerPorts {
	return service.SchedulerPorts{
		Queue:               memory.NewQueueFactory(),
		Upgrades:            service.NoUpgradeLane(),
		Notifier:            memory.NewDatabase(clock.Now).JobNotifier(clock.Sleep),
		Outcomes:            memory.NewDatabase(clock.Now).Outcomes(),
		Events:              events.NoopPublisher(),
		VerifySkips:         func() uint64 { return 0 },
		FingerprintVerified: func() bool { return false },
		Timer:               clock.NewTimer,
		Ticker:              clock.NewTicker,
		Unit:                randomtest.Fixed(0.5),
		Verification:        domain.Verification{Ffprobe: true, Ffmpeg: true, Fpcalc: true, YtDlp: true},
	}
}

func newTestScheduler(t *testing.T, acquirer jobRunner, workers int, now func() time.Time, opts ...any) *service.BackgroundAcquisitionScheduler {
	wiring := testSchedulerPorts()
	var settings service.SchedulerSettings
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
	return service.MustNewBackgroundAcquisitionScheduler(t.Context(), acquirer, workers, now, wiring, settings)
}

type schedulerSettingsOption func(*service.SchedulerSettings)

func withTestPollInterval(d time.Duration) schedulerSettingsOption {
	return func(s *service.SchedulerSettings) { s.PollInterval = d }
}

func withTestDrainBudget(d time.Duration) schedulerSettingsOption {
	return func(s *service.SchedulerSettings) { s.DrainBudget = d }
}

func withTestHeartbeatInterval(d time.Duration) schedulerSettingsOption {
	return func(s *service.SchedulerSettings) { s.HeartbeatInterval = d }
}

func withTestLeaseDuration(d time.Duration) schedulerSettingsOption {
	return func(s *service.SchedulerSettings) { s.LeaseDuration = d }
}

func withTestSchedulerPaused(paused bool) schedulerSettingsOption {
	return func(s *service.SchedulerSettings) { s.Paused = paused }
}

func withTestOutcomes(r ports.OutcomeRecorder) schedulerPortsOption {
	return func(wiring *service.SchedulerPorts) { wiring.Outcomes = r }
}

func withTestToolsPresent(v domain.Verification) schedulerPortsOption {
	return func(wiring *service.SchedulerPorts) { wiring.Verification = v }
}

func withTestUnit(unit random.Unit) schedulerPortsOption {
	return func(wiring *service.SchedulerPorts) { wiring.Unit = unit }
}

func withTestSchedulerEvents(pub events.Publisher) schedulerPortsOption {
	return func(wiring *service.SchedulerPorts) { wiring.Events = pub }
}

func withTestNotifier(n ports.JobNotifier) schedulerPortsOption {
	return func(wiring *service.SchedulerPorts) { wiring.Notifier = n }
}

func withTestVerification(skips func() uint64, fingerprinted func() bool) schedulerPortsOption {
	return func(wiring *service.SchedulerPorts) {
		wiring.VerifySkips = skips
		wiring.FingerprintVerified = fingerprinted
	}
}

func withTestQueue(q ports.DownloadQueue) schedulerPortsOption {
	return func(wiring *service.SchedulerPorts) { wiring.Queue = service.QueueOf(q) }
}

func withTestUpgrades(runner upgradeRunner, workers int) schedulerPortsOption {
	return func(wiring *service.SchedulerPorts) { wiring.Upgrades = service.MustUpgradeLaneOf(runner, workers) }
}

type upgradeRunner interface {
	ExecuteUpgrade(ctx context.Context, job domain.AcquisitionJob) error
}

func pendingBlindingLightsOfKnownLength() memory.LedgerTrack {
	track := downloadtest.PendingTrack(ids.NewUserId(ids.Real()), "Blinding Lights", "The Weeknd", "After Hours")
	track.CatalogDuration = music.KnownTrackLength(200)
	return track
}
