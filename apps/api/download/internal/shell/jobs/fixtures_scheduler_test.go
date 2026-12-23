package jobs_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/scratchfiles"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/jobs"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"altune/api/shared/random"
	"altune/api/shared/random/randomtest"
	"altune/api/shared/timingtest"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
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

func (q *firstOutcomeQueue) Release(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, delay time.Duration, cause core.ReleaseCause) error {
	q.once.Do(func() { q.outcome <- jobOutcome{released: true, delay: delay} })
	return errtest.Surface(q.Queue.Release(ctx, trackID, claimNumber, delay, cause))
}

func (q *firstOutcomeQueue) Settle(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber) error {
	q.once.Do(func() { q.outcome <- jobOutcome{settled: true} })
	return errtest.Surface(q.Queue.Settle(ctx, trackID, claimNumber))
}

type jobRunner interface {
	Execute(ctx context.Context, job core.AcquisitionJob) error
	ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error
	RefuseQueued(ctx context.Context, job core.AcquisitionJob) error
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

type ranTracks struct {
	mu  sync.Mutex
	ran []ids.TrackId
}

func (r *ranTracks) record(id ids.TrackId) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ran = append(r.ran, id)
}

func (r *ranTracks) has(id ids.TrackId) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Contains(r.ran, id)
}

type recordingAcquirer struct{ ranTracks }

func (a *recordingAcquirer) Execute(_ context.Context, job core.AcquisitionJob) error {
	a.record(job.TrackID)
	return nil
}

func (a *recordingAcquirer) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	return nil
}

func (a *recordingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error { return nil }

func (r *ranTracks) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.ran)
}

type holdingAcquirer struct {
	ranTracks
	release chan struct{}
}

func (a *holdingAcquirer) Execute(_ context.Context, job core.AcquisitionJob) error {
	a.record(job.TrackID)
	<-a.release
	return nil
}

func (a *holdingAcquirer) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	return nil
}

func (a *holdingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error { return nil }

type queueCall struct {
	corrID      string
	hasDeadline bool
	live        bool
}

func callOf(ctx context.Context) queueCall {
	_, hasDeadline := ctx.Deadline()
	return queueCall{corrID: logging.CorrelationIDFromContext(ctx).String(), hasDeadline: hasDeadline, live: ctx.Err() == nil}
}

type callRecordingQueue struct {
	*memory.Queue
	mu         sync.Mutex
	settles    []queueCall
	heartbeats []queueCall
	releases   []queueCall
	releasedCh chan queueCall
	settledCh  chan queueCall
	beatCh     chan queueCall
}

func signal(ch chan queueCall, call queueCall) {
	select {
	case ch <- call:
	default:
	}
}

func (q *callRecordingQueue) Release(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, delay time.Duration, cause core.ReleaseCause) error {
	call := callOf(ctx)
	q.mu.Lock()
	q.releases = append(q.releases, call)
	q.mu.Unlock()
	signal(q.releasedCh, call)
	return errtest.Surface(q.Queue.Release(ctx, trackID, claimNumber, delay, cause))
}

func (q *callRecordingQueue) released() []queueCall {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]queueCall(nil), q.releases...)
}

func (q *callRecordingQueue) Settle(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber) error {
	call := callOf(ctx)
	q.mu.Lock()
	q.settles = append(q.settles, call)
	q.mu.Unlock()
	signal(q.settledCh, call)
	return errtest.Surface(q.Queue.Settle(ctx, trackID, claimNumber))
}

func (q *callRecordingQueue) Heartbeat(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, lease time.Duration) error {
	call := callOf(ctx)
	q.mu.Lock()
	q.heartbeats = append(q.heartbeats, call)
	q.mu.Unlock()
	signal(q.beatCh, call)
	return errtest.Surface(q.Queue.Heartbeat(ctx, trackID, claimNumber, lease))
}

func (q *callRecordingQueue) calls() (settles, heartbeats []queueCall) {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]queueCall(nil), q.settles...), append([]queueCall(nil), q.heartbeats...)
}

type memJobQueue = memory.Queue

func newMemJobQueue(wake chan<- struct{}) *memJobQueue {
	return memory.NewQueueOfAnyTrack(wake, clock.Now)
}

type emptyLedger struct{ contracttest.Rules }

func (emptyLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	return errtest.SurfaceValue(memory.NewLedger().Get(ctx, id, userId))
}

func (emptyLedger) Requeue(context.Context, ids.TrackId) error {
	return nil
}

func (emptyLedger) AudioRefInUse(context.Context, core.AudioRef, ids.TrackId) (bool, error) {
	return false, nil
}

func (emptyLedger) Complete(context.Context, core.TrackClaim, core.Completion) error {
	return core.ErrTrackNotFound
}

func (emptyLedger) Fail(context.Context, core.TrackClaim, string) error {
	return core.ErrTrackNotFound
}

func (emptyLedger) Refuse(context.Context, core.TrackClaim) error {
	return core.ErrTrackNotFound
}

func (emptyLedger) RevertAt(context.Context, core.TrackSnapshot) error {
	return core.ErrTrackNotFound
}

const jobSettleTimeout = 2 * time.Second

type startedAcquirer struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
	calls   atomic.Int32
}

func (a *startedAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	a.calls.Add(1)
	a.once.Do(func() { close(a.started) })
	<-a.release
	return nil
}

func (a *startedAcquirer) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	return a.Execute(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID})
}

func (a *startedAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error { return nil }

func awaitSettledJob(t *testing.T, s *jobs.BackgroundAcquisitionScheduler, trackID string) core.JobRecord {
	t.Helper()
	synctest.Wait()
	job, settled := settledJob(t, s, trackID)
	if !settled {
		t.Fatalf("job %s is still waiting for a worker slot with every goroutine blocked, want settled", trackID)
	}
	return job
}

func settledJob(t *testing.T, s *jobs.BackgroundAcquisitionScheduler, trackID string) (core.JobRecord, bool) {
	t.Helper()
	recent := s.Status(t.Context()).Recent
	for _, job := range recent {
		if job.TrackID.String() == trackID {
			return job, true
		}
	}
	return core.JobRecord{}, false
}

type stubAcquirer struct {
	mu  sync.Mutex
	ran []string
}

func (s *stubAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	s.record("Execute")
	return nil
}

func (s *stubAcquirer) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	s.record("ExecuteReplace")
	return nil
}

func (s *stubAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error { return nil }

func (s *stubAcquirer) record(entryPoint string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ran = append(s.ran, entryPoint)
}

func (s *stubAcquirer) entryPointsRun() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.ran...)
}

type burstLedger struct {
	emptyLedger
	tracks  *memory.Ledger
	started chan struct{}
	release chan struct{}
	once    sync.Once
	calls   atomic.Int32
}

func (r *burstLedger) enter() {
	r.calls.Add(1)
	r.once.Do(func() { close(r.started) })
	<-r.release
}

func (r *burstLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	r.enter()
	if r.tracks != nil {
		return errtest.SurfaceValue(r.tracks.Get(ctx, id, userId))
	}
	return r.emptyLedger.Get(ctx, id, userId)
}

func (r *burstLedger) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion) error {
	r.enter()
	if r.tracks != nil {
		return errtest.Surface(r.tracks.Complete(ctx, claim, c))
	}
	return r.emptyLedger.Complete(ctx, claim, c)
}

func (r *burstLedger) Fail(ctx context.Context, claim core.TrackClaim, reason string) error {
	r.enter()
	return r.emptyLedger.Fail(ctx, claim, reason)
}

func (r *burstLedger) RevertAt(ctx context.Context, track core.TrackSnapshot) error {
	r.enter()
	return r.emptyLedger.RevertAt(ctx, track)
}

type corrCapturingLedger struct {
	*memory.Ledger
	mu     sync.Mutex
	corrID string
	seen   bool
}

func (r *corrCapturingLedger) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	r.mu.Lock()
	r.corrID = logging.CorrelationIDFromContext(ctx).String()
	r.seen = true
	r.mu.Unlock()
	return errtest.SurfaceValue(r.Ledger.Get(ctx, id, userId))
}

type scriptedClaimQueue struct {
	*memJobQueue
	job      core.Job
	claimed  atomic.Bool
	released atomic.Int32
	settled  atomic.Int32
	mu       sync.Mutex
	delays   []time.Duration
	causes   []core.ReleaseCause
	outcome  chan struct{}
}

func newScriptedClaimQueue(job core.Job) *scriptedClaimQueue {
	return &scriptedClaimQueue{memJobQueue: newMemJobQueue(make(chan struct{}, 1)), job: job, outcome: make(chan struct{}, 4)}
}

func (q *scriptedClaimQueue) Claim(ctx context.Context, lease time.Duration) (core.Job, error) {
	if q.job.Kind != core.JobKindUpgrade && q.claimed.CompareAndSwap(false, true) {
		return q.job, nil
	}
	return errtest.SurfaceValue(q.memJobQueue.Claim(ctx, lease))
}

func (q *scriptedClaimQueue) ClaimUpgrade(ctx context.Context, lease time.Duration) (core.Job, error) {
	if q.job.Kind == core.JobKindUpgrade && q.claimed.CompareAndSwap(false, true) {
		return q.job, nil
	}
	return errtest.SurfaceValue(q.memJobQueue.ClaimUpgrade(ctx, lease))
}

func (q *scriptedClaimQueue) Heartbeat(context.Context, ids.TrackId, core.ClaimNumber, time.Duration) error {
	return nil
}

func (q *scriptedClaimQueue) VerifyLease(context.Context, ids.TrackId, core.ClaimNumber) error {
	return nil
}

func (q *scriptedClaimQueue) Release(_ context.Context, _ ids.TrackId, _ core.ClaimNumber, delay time.Duration, cause core.ReleaseCause) error {
	q.mu.Lock()
	q.delays = append(q.delays, delay)
	q.causes = append(q.causes, cause)
	q.mu.Unlock()
	q.released.Add(1)
	q.outcome <- struct{}{}
	return nil
}

func (q *scriptedClaimQueue) Settle(context.Context, ids.TrackId, core.ClaimNumber) error {
	q.settled.Add(1)
	q.outcome <- struct{}{}
	return nil
}

func (q *scriptedClaimQueue) releaseDelays() []time.Duration {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]time.Duration(nil), q.delays...)
}

func (q *scriptedClaimQueue) releaseCauses() []core.ReleaseCause {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]core.ReleaseCause(nil), q.causes...)
}

func (q *scriptedClaimQueue) awaitLeaving(t *testing.T) {
	t.Helper()
	select {
	case <-q.outcome:
	case <-timingtest.After(jobSettleTimeout):
		t.Fatal("the claimed job neither left the queue nor was released")
	}
}

func readyBlindingLights(userId ids.UserId, audioRef core.AudioRef) memory.LedgerTrack {
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"})
	downloadtest.MakeReady(&track, audioRef)
	sourceURL := "https://www.youtube.com/watch?v=currentAAAA"
	track.AudioSourceURL = &sourceURL
	return track
}

func fetchableTrack(ledger *memory.Ledger, userId ids.UserId) ids.TrackId {
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Fell In Love", Artist: "Lil Tecca"})
	track.CatalogDuration = music.KnownTrackLength(215)
	ledger.Seed(track)
	return track.ID
}

func fetchingSource(t *testing.T) *pipeline.SourceRegistry {
	t.Helper()
	audio := filepath.Join(t.TempDir(), "song.mp3")
	if err := os.WriteFile(audio, []byte("audio"), 0o600); err != nil {
		t.Fatalf("write the fetched audio: %v", err)
	}
	found := downloadtest.Candidate("https://youtube.com/watch?v=abcdefghijk",
		downloadtest.WithTitle("Lil Tecca - Fell In Love"), downloadtest.WithSource("fake"), downloadtest.WithDuration(214))
	return pipeline.NewSourceRegistry(&downloadtest.FakeAudioSearcher{Results: []core.AudioCandidate{found}, DownloadPath: audio})
}

func storeHolding(t *testing.T, audioRef core.AudioRef) *memory.AudioStore {
	t.Helper()
	original := filepath.Join(t.TempDir(), "original.mp3")
	if err := os.WriteFile(original, []byte("original bytes"), 0o600); err != nil {
		t.Fatalf("write the original audio: %v", err)
	}
	store := memory.NewAudioStore()
	if err := store.Store(t.Context(), original, audioRef); err != nil {
		t.Fatalf("store the original audio: %v", err)
	}
	return store
}

type holdOneLibraryTracks struct {
	*memory.Ledger
	hold     ids.TrackId
	holding  chan struct{}
	release  chan struct{}
	holdOnce sync.Once
}

func (r *holdOneLibraryTracks) Get(ctx context.Context, id ids.TrackId, userId ids.UserId) (*core.TrackSnapshot, error) {
	if id == r.hold {
		r.holdOnce.Do(func() { close(r.holding) })
		<-r.release
	}
	return errtest.SurfaceValue(r.Ledger.Get(ctx, id, userId))
}

func newPendingTrack(t *testing.T, userId ids.UserId, ledger *memory.Ledger) memory.LedgerTrack {
	t.Helper()
	track := downloadtest.PendingTrack(core.TrackSnapshot{UserId: userId, Title: "Song", Artist: "Artist", Album: "Album"})
	ledger.Seed(track)
	return track
}

func claimableTracks(t *testing.T, q *memJobQueue) map[string]struct{} {
	t.Helper()
	tracks := make(map[string]struct{})
	for {
		job, err := q.Claim(t.Context(), time.Minute)
		if err != nil {
			return tracks
		}
		tracks[job.TrackID.String()] = struct{}{}
	}
}

type outcomeAcquirer struct{ err error }

func (a outcomeAcquirer) Execute(context.Context, core.AcquisitionJob) error { return a.err }

func (a outcomeAcquirer) ExecuteReplace(context.Context, core.AcquisitionJob) error {
	return a.err
}

func (outcomeAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error { return nil }

func finishOneJob(t *testing.T, s *jobs.BackgroundAcquisitionScheduler, sleep func(time.Duration)) {
	t.Helper()
	if outcome, err := s.Schedule(t.Context(), ids.NewUserId(ids.Real()), ids.NewTrackId()); err != nil || outcome != core.ScheduleAccepted {
		t.Fatalf("schedule: %v, %v", outcome, err)
	}
	awaitIdle(t, s, sleep)
}

func newOutcomeScheduler(t *testing.T, err error) *jobs.BackgroundAcquisitionScheduler {
	t.Helper()
	s := newTestScheduler(t, outcomeAcquirer{err: err})
	t.Cleanup(func() { s.Shutdown(timingtest.CleanupContext(t)) })
	return s
}

func awaitOutcome(t *testing.T, calls chan core.AcquisitionOutcome) core.AcquisitionOutcome {
	t.Helper()
	select {
	case o := <-calls:
		return o
	case <-timingtest.After(jobSettleTimeout):
		t.Fatal("outcome recorder never received a Record call")
		return core.AcquisitionOutcome{}
	}
}

func assertExactlyOneOutcome(t *testing.T, calls chan core.AcquisitionOutcome) core.AcquisitionOutcome {
	t.Helper()
	first := awaitOutcome(t, calls)
	synctest.Wait()
	select {
	case extra := <-calls:
		t.Fatalf("recorder received a second Record call %+v, want exactly one", extra)
	default:
	}
	return first
}

type ctxCapturingAcquirer struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
	ctx     atomic.Value
}

func (a *ctxCapturingAcquirer) Execute(ctx context.Context, job core.AcquisitionJob) error {
	a.ctx.Store(ctx)
	a.once.Do(func() { close(a.started) })
	select {
	case <-a.release:
	case <-ctx.Done():
	}
	return ctx.Err()
}

func (a *ctxCapturingAcquirer) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	return a.Execute(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID})
}

func (a *ctxCapturingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error { return nil }

type flakyHeartbeatQueue struct {
	*memJobQueue
	heartbeatErr error
}

func (q *flakyHeartbeatQueue) Heartbeat(context.Context, ids.TrackId, core.ClaimNumber, time.Duration) error {
	return q.heartbeatErr
}

func awaitRecent(t *testing.T, s *jobs.BackgroundAcquisitionScheduler) []core.JobRecord {
	t.Helper()
	synctest.Wait()
	recent := s.Status(t.Context()).Recent
	if len(recent) == 0 {
		t.Fatal("the claimed job never finished")
	}
	return recent
}

func mustSchedule(t *testing.T) func(core.ScheduleOutcome, error) {
	t.Helper()
	return func(outcome core.ScheduleOutcome, err error) {
		t.Helper()
		if err != nil || outcome != core.ScheduleAccepted {
			t.Fatalf("schedule: %v, %v", outcome, err)
		}
	}
}

func awaitIdle(t *testing.T, s *jobs.BackgroundAcquisitionScheduler, advance func(time.Duration)) {
	t.Helper()
	awaitUntil(t, advance, "the scheduler to run nothing with nothing queued", func() bool {
		status := s.Status(t.Context())
		return status.InFlight == 0 && status.QueueDepth == 0
	})
}

func awaitNothingInFlight(t *testing.T, s *jobs.BackgroundAcquisitionScheduler, advance func(time.Duration)) {
	t.Helper()
	awaitUntil(t, advance, "the scheduler to run nothing", func() bool { return s.Status(t.Context()).InFlight == 0 })
}

func awaitUntil(t *testing.T, advance func(time.Duration), what string, done func() bool) {
	t.Helper()
	const rounds = 120
	for range rounds {
		synctest.Wait()
		if done() {
			return
		}
		advance(time.Second)
	}
	t.Fatalf("waited %d simulated seconds for %s", rounds, what)
}
