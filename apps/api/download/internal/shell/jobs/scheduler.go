package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/random"
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	defaultLeaseDuration     = 2 * time.Minute
	defaultHeartbeatInterval = 30 * time.Second
	defaultPollInterval      = 5 * time.Second
	defaultDrainBudget       = 60 * time.Second
)

const (
	OutcomeRecordTimeout = 2 * time.Second
	queueCallBudget      = 10 * time.Second
)

type acquirer interface {
	Execute(ctx context.Context, job core.AcquisitionJob) error
	ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error
	RefuseQueued(ctx context.Context, job core.AcquisitionJob)
}

type BackgroundAcquisitionScheduler struct {
	*intake
	*statusReporter
	*drainer

	queue    ports.DownloadQueue
	gate     *intakeGate
	wake     chan struct{}
	runners  *background.Tracker
	claimer  *claimer
	upgrades UpgradeLane
}

type QueueFactory = ports.QueueFactory

func QueueOf(queue ports.DownloadQueue) QueueFactory {
	return func(chan<- struct{}, clock.Func) ports.DownloadQueue { return queue }
}

type UpgradeLane struct {
	runner   upgradeRunner
	workers  int
	declared bool
	none     bool
}

var ErrUpgradeWorkersBelowOne = errors.New("an upgrade lane needs at least one worker")

func UpgradeLaneOf(runner upgradeRunner, workers int) (UpgradeLane, error) {
	if runner == nil {
		return UpgradeLane{}, fmt.Errorf("UpgradeLaneOf: runner: %w; pass an explicit adapter when the wiring has none", pipeline.ErrMissingCollaborator)
	}
	if workers < 1 {
		return UpgradeLane{}, fmt.Errorf("UpgradeLaneOf: %w: got %d", ErrUpgradeWorkersBelowOne, workers)
	}
	return UpgradeLane{runner: runner, workers: workers, declared: true}, nil
}

func MustUpgradeLaneOf(runner upgradeRunner, workers int) UpgradeLane {
	lane, err := UpgradeLaneOf(runner, workers)
	if err != nil {
		panic(err)
	}
	return lane
}

func (l UpgradeLane) require(owner string) error {
	if l.declared {
		return nil
	}
	return pipeline.MissingPort[upgradeRunner](owner, "Upgrades", nil)
}

func NoUpgradeLane() UpgradeLane { return UpgradeLane{declared: true, none: true} }

type SchedulerPorts struct {
	Now                 clock.Func
	Queue               QueueFactory
	Upgrades            UpgradeLane
	Notifier            ports.JobNotifier
	Outcomes            ports.OutcomeRecorder
	Events              events.Publisher
	VerifySkips         func() uint64
	FingerprintVerified func() bool
	Timer               clock.TimerFunc
	Ticker              clock.TickerFunc
	Timeout             clock.TimeoutFunc
	Unit                random.Unit
	Verification        core.Verification
}

func (p SchedulerPorts) validate(owner string) error {
	return errors.Join(
		pipeline.MissingPort(owner, "clock", p.Now),
		pipeline.MissingPort(owner, "Queue", p.Queue),
		p.Upgrades.require(owner),
		pipeline.MissingPort(owner, "Notifier", p.Notifier),
		pipeline.MissingPort(owner, "Outcomes", p.Outcomes),
		pipeline.MissingPort(owner, "Events", p.Events),
		pipeline.MissingPort(owner, "VerifySkips", p.VerifySkips),
		pipeline.MissingPort(owner, "FingerprintVerified", p.FingerprintVerified),
		pipeline.MissingPort(owner, "Timer", p.Timer),
		pipeline.MissingPort(owner, "Ticker", p.Ticker),
		pipeline.MissingPort(owner, "Timeout", p.Timeout),
		pipeline.MissingPort(owner, "Unit", p.Unit),
	)
}

func NewBackgroundAcquisitionScheduler(parent context.Context, svc acquirer, given SchedulerPorts, settings SchedulerSettings) (*BackgroundAcquisitionScheduler, error) {
	const owner = "NewBackgroundAcquisitionScheduler"
	if err := errors.Join(given.validate(owner), settings.validate(owner)); err != nil {
		return nil, err
	}
	ctx, cancel := background.DetachCancelable(parent)
	settings = settings.withDefaults()
	logVerification(ctx, given.Verification)
	parts := newSchedulerParts(svc, given, settings)
	parts.runners.Track(func() { given.Notifier.Listen(ctx, parts.wake) })
	parts.runners.Track(parts.claimer.fanOutWakes)
	s := parts.scheduler(given, settings, cancel)
	for range settings.Workers {
		parts.runners.Track(func() { parts.claimer.runWorker(ctx, parts.claimer.claimJob, parts.claimer.lanes.acquire) })
	}
	s.startUpgradeWorkers(ctx)
	return s, nil
}

type schedulerParts struct {
	gate     *intakeGate
	wake     chan struct{}
	log      *jobLog
	pending  *pendingTracker
	queue    ports.DownloadQueue
	finisher *jobFinisher
	runner   *jobRunner
	claimer  *claimer
	runners  *background.Tracker
}

func newSchedulerParts(svc acquirer, given SchedulerPorts, settings SchedulerSettings) schedulerParts {
	p := schedulerParts{
		gate:    newIntakeGate(),
		wake:    make(chan struct{}, 1),
		log:     newJobLog(given.Now),
		pending: newPendingTracker(),
		runners: &background.Tracker{},
	}
	p.gate.paused.Store(settings.Paused)
	p.queue = given.Queue(p.wake, given.Now)
	p.finisher = &jobFinisher{queue: p.queue, pending: p.pending, log: p.log, refuser: svc, outcomes: given.Outcomes, unit: given.Unit, timeout: given.Timeout}
	p.runner = &jobRunner{
		svc:               svc,
		events:            given.Events,
		queue:             p.queue,
		log:               p.log,
		finisher:          p.finisher,
		pending:           p.pending,
		upgrades:          given.Upgrades,
		ticker:            given.Ticker,
		timeout:           given.Timeout,
		now:               given.Now,
		heartbeatInterval: settings.HeartbeatInterval,
		leaseDuration:     settings.LeaseDuration,
	}
	p.claimer = &claimer{
		gate:          p.gate,
		queue:         p.queue,
		runner:        p.runner,
		wake:          p.wake,
		lanes:         newLaneWakes(),
		timer:         given.Timer,
		pollInterval:  settings.PollInterval,
		leaseDuration: settings.LeaseDuration,
	}
	return p
}

func (p schedulerParts) scheduler(given SchedulerPorts, settings SchedulerSettings, cancel context.CancelFunc) *BackgroundAcquisitionScheduler {
	in := newIntake(intakeDeps{Queue: p.queue, Gate: p.gate, Pending: p.pending})
	return &BackgroundAcquisitionScheduler{
		intake: in,
		statusReporter: newStatusReporter(statusReporterDeps{
			Gate:                p.gate,
			Log:                 p.log,
			Pending:             p.pending,
			Runner:              p.runner,
			Queue:               p.queue,
			Intake:              in,
			Verification:        given.Verification,
			VerifySkips:         given.VerifySkips,
			FingerprintVerified: given.FingerprintVerified,
			Workers:             settings.Workers,
		}),
		drainer: newDrainer(drainerDeps{
			Cancel:      cancel,
			Gate:        p.gate,
			Claimer:     p.claimer,
			Finisher:    p.finisher,
			Runners:     p.runners,
			DrainBudget: settings.DrainBudget,
			Timeout:     given.Timeout,
		}),
		queue:    p.queue,
		gate:     p.gate,
		wake:     p.wake,
		runners:  p.runners,
		claimer:  p.claimer,
		upgrades: given.Upgrades,
	}
}

func MustNewBackgroundAcquisitionScheduler(parent context.Context, svc acquirer, given SchedulerPorts, settings SchedulerSettings) *BackgroundAcquisitionScheduler {
	s, err := NewBackgroundAcquisitionScheduler(parent, svc, given, settings)
	if err != nil {
		panic(err)
	}
	return s
}

func (s *BackgroundAcquisitionScheduler) startUpgradeWorkers(ctx context.Context) {
	if s.upgrades.none {
		return
	}
	claim := func(ctx context.Context) (<-chan struct{}, bool) {
		return s.claimer.claimFrom(ctx, s.queue.ClaimUpgrade)
	}
	for range s.upgrades.workers {
		s.runners.Track(func() { s.claimer.runWorker(ctx, claim, s.claimer.lanes.upgrade) })
	}
}

func (s *BackgroundAcquisitionScheduler) Pause() { s.gate.paused.Store(true) }

func (s *BackgroundAcquisitionScheduler) Resume() {
	s.gate.paused.Store(false)
	notifyWake(s.wake)
}
