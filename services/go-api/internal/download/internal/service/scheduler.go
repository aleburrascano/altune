package service

import (
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/ports"
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/events"
	"altune/go-api/internal/shared/random"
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
	Execute(ctx context.Context, job domain.AcquisitionJob) error
	ExecuteReplace(ctx context.Context, job domain.AcquisitionJob) error
	RefuseQueued(ctx context.Context, job domain.AcquisitionJob)
}

type BackgroundAcquisitionScheduler struct {
	*intake
	*statusReporter
	*drainer

	queue    ports.DownloadQueue
	gate     *admission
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
	if err := missingPort("UpgradeLaneOf", "runner", runner); err != nil {
		return UpgradeLane{}, err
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
	return errMissingPort(owner, "Upgrades")
}

func NoUpgradeLane() UpgradeLane { return UpgradeLane{declared: true, none: true} }

type SchedulerPorts struct {
	Queue               QueueFactory
	Upgrades            UpgradeLane
	Notifier            ports.JobNotifier
	Outcomes            ports.OutcomeRecorder
	Events              events.Publisher
	VerifySkips         func() uint64
	FingerprintVerified func() bool
	Timer               clock.TimerFunc
	Ticker              clock.TickerFunc
	Unit                random.Unit
	Verification        domain.Verification
}

func (p SchedulerPorts) validate(owner string) error {
	return errors.Join(
		missingPort(owner, "Queue", p.Queue),
		p.Upgrades.require(owner),
		missingPort(owner, "Notifier", p.Notifier),
		missingPort(owner, "Outcomes", p.Outcomes),
		missingPort(owner, "Events", p.Events),
		missingPort(owner, "VerifySkips", p.VerifySkips),
		missingPort(owner, "FingerprintVerified", p.FingerprintVerified),
		missingPort(owner, "Timer", p.Timer),
		missingPort(owner, "Ticker", p.Ticker),
		missingPort(owner, "Unit", p.Unit),
	)
}

func NewBackgroundAcquisitionScheduler(
	parent context.Context,
	svc acquirer,
	workers int,
	now clock.Func,
	wiring SchedulerPorts,
	settings SchedulerSettings,
) (*BackgroundAcquisitionScheduler, error) {
	const owner = "NewBackgroundAcquisitionScheduler"
	if err := errors.Join(missingPort(owner, "clock", now), wiring.validate(owner)); err != nil {
		return nil, err
	}
	ctx, cancel := background.DetachCancelable(parent)
	timings := schedulerTimingsOf(settings)
	workers = max(workers, 1)
	gate := newAdmission()
	gate.paused.Store(settings.Paused)
	wake := make(chan struct{}, 1)
	log := newJobLog(now)
	pending := newPendingTracker()
	logVerification(ctx, wiring.Verification)
	queue := wiring.Queue(wake, now)
	finisher := newJobFinisher(queue, pending, log, svc, wiring.Outcomes, wiring.Unit)
	runner := &jobRunner{
		svc:               svc,
		events:            wiring.Events,
		queue:             queue,
		log:               log,
		finisher:          finisher,
		upgrades:          wiring.Upgrades,
		ticker:            wiring.Ticker,
		now:               now,
		heartbeatInterval: timings.heartbeatInterval,
		leaseDuration:     timings.leaseDuration,
	}
	runners := &background.Tracker{}
	runners.Track(func() { wiring.Notifier.Listen(ctx, wake) })
	claim := &claimer{
		gate:          gate,
		queue:         queue,
		runner:        runner,
		wake:          wake,
		lanes:         newLaneWakes(),
		timer:         wiring.Timer,
		pollInterval:  timings.pollInterval,
		leaseDuration: timings.leaseDuration,
	}
	runners.Track(claim.fanOutWakes)

	in := newIntake(intakeDeps{Queue: queue, Gate: gate, Pending: pending})
	s := &BackgroundAcquisitionScheduler{
		intake: in,
		statusReporter: newStatusReporter(statusReporterDeps{
			Gate:                gate,
			Log:                 log,
			Pending:             pending,
			Runner:              runner,
			Queue:               queue,
			Intake:              in,
			Verification:        wiring.Verification,
			SkipCount:           wiring.VerifySkips,
			FingerprintVerified: wiring.FingerprintVerified,
			Workers:             workers,
		}),
		drainer: newDrainer(drainerDeps{
			Cancel:      cancel,
			Gate:        gate,
			Claimer:     claim,
			Finisher:    finisher,
			Runners:     runners,
			DrainBudget: timings.drainBudget,
		}),
		queue:    queue,
		gate:     gate,
		wake:     wake,
		runners:  runners,
		claimer:  claim,
		upgrades: wiring.Upgrades,
	}
	for range workers {
		runners.Track(func() { claim.runWorker(ctx, claim.claimJob, claim.lanes.acquire) })
	}
	s.startUpgradeWorkers(ctx)
	return s, nil
}

func MustNewBackgroundAcquisitionScheduler(
	parent context.Context,
	svc acquirer,
	workers int,
	now clock.Func,
	wiring SchedulerPorts,
	settings SchedulerSettings,
) *BackgroundAcquisitionScheduler {
	s, err := NewBackgroundAcquisitionScheduler(parent, svc, workers, now, wiring, settings)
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
