package shell_test

import (
	"altune/api/platform/leader"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const testKey int64 = 8_246_113_907_441_099

const (
	fastInterval = 20 * time.Millisecond

	databaseInterval = 100 * time.Millisecond

	singleTick = time.Hour

	shutdownLoopBudget = 2 * time.Second

	predecessorDetectionIntervals = 2
)

func awaitLeader(t *testing.T, e *leader.Election, within time.Duration) bool {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), within)
	defer cancel()
	return e.Await(ctx)
}

func isLeader(t *testing.T, e *leader.Election) bool {
	t.Helper()
	_, release, ok := e.LeaderContext(t.Context())
	if ok {
		release()
	}
	return ok
}

func newElection(t *testing.T, locks leader.LockStore, interval time.Duration) *leader.Election {
	t.Helper()
	e, err := leader.New(leader.Deps{Locks: locks, Key: testKey, Interval: interval, Now: clock.Now, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestNewElection_RefusesAMissingTicker(t *testing.T) {
	e, err := leader.New(leader.Deps{Locks: (&store{}).locks(), Key: testKey, Interval: singleTick, Now: clock.Now, NewTimer: clock.NewTimer})

	if e != nil || err == nil || !strings.Contains(err.Error(), "NewElection") || !strings.Contains(err.Error(), "an election needs a ticker") {
		t.Fatalf("got (%v, %v), want a nil election and an error naming NewElection wrapping the missing-ticker error", e, err)
	}
}

func TestNewElection_RefusesAMissingClock(t *testing.T) {
	e, err := leader.New(leader.Deps{Locks: (&store{}).locks(), Key: testKey, Interval: singleTick, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})

	if e != nil || err == nil || !strings.Contains(err.Error(), "NewElection") || !strings.Contains(err.Error(), "an election needs a clock") {
		t.Fatalf("got (%v, %v), want a nil election and an error naming NewElection wrapping the missing-clock error", e, err)
	}
}

func TestNewElection_RefusesAMissingTimer(t *testing.T) {
	e, err := leader.New(leader.Deps{Locks: (&store{}).locks(), Key: testKey, Interval: singleTick, Now: clock.Now, NewTicker: clock.NewTicker})

	if e != nil || err == nil || !strings.Contains(err.Error(), "NewElection") || !strings.Contains(err.Error(), "an election needs a timer") {
		t.Fatalf("got (%v, %v), want a nil election and an error naming NewElection wrapping the missing-timer error", e, err)
	}
}

func TestNewElection_RefusesAMissingLockStore(t *testing.T) {
	e, err := leader.New(leader.Deps{Key: testKey, Interval: singleTick, Now: clock.Now, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})

	if e != nil || err == nil || !strings.Contains(err.Error(), "an election needs a lock store") {
		t.Fatalf("got (%v, %v), want a nil election and an error saying the lock store is missing", e, err)
	}
}

func TestNewElection_RefusesAnIntervalOfZero(t *testing.T) {
	e, err := leader.New(leader.Deps{Locks: (&store{}).locks(), Key: testKey, Interval: 0, Now: clock.Now, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})

	if e != nil || err == nil || !strings.Contains(err.Error(), "an election needs an interval above zero") {
		t.Fatalf("got (%v, %v), want a nil election and an error saying the interval must be above zero", e, err)
	}
}

func TestNewElection_RefusesAnIntervalAboveAnHour(t *testing.T) {
	e, err := leader.New(leader.Deps{Locks: (&store{}).locks(), Key: testKey, Interval: time.Hour + time.Nanosecond, Now: clock.Now, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})

	if e != nil || err == nil || !strings.Contains(err.Error(), "an election needs an interval of at most 1h0m0s") || !strings.Contains(err.Error(), "1h0m0.000000001s") {
		t.Fatalf("got (%v, %v), want a nil election and an error naming the 1h limit and the interval given", e, err)
	}
}

func TestNewElection_AcceptsTheSmallestInterval(t *testing.T) {
	e, err := leader.New(leader.Deps{Locks: (&store{}).locks(), Key: testKey, Interval: time.Nanosecond, Now: clock.Now, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})

	if e == nil || err != nil {
		t.Fatalf("got (%v, %v), want an election for an interval of 1ns", e, err)
	}
}

func startElection(t *testing.T, locks leader.LockStore, interval time.Duration) *leader.Election {
	t.Helper()
	e := newElection(t, locks, interval)
	e.Start(t.Context())
	t.Cleanup(func() { e.Shutdown(timingtest.CleanupContext(t)) })
	return e
}

func startLeader(t *testing.T, locks leader.LockStore, interval time.Duration) *leader.Election {
	t.Helper()
	e := startElection(t, locks, interval)
	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("election never settled into leadership")
	}
	return e
}

func fastElection(t *testing.T, pool *pgxpool.Pool, interval time.Duration) *leader.Election {
	t.Helper()
	return startElection(t, leader.AdaptLocks(database.NewAdvisoryLocks(pool).Acquire), interval)
}

type signal struct {
	once sync.Once
	ch   chan struct{}
}

func newSignal() *signal { return &signal{ch: make(chan struct{})} }

func (s *signal) fire() { s.once.Do(func() { close(s.ch) }) }

func (s *signal) wait(t *testing.T, within time.Duration, what string) {
	t.Helper()
	select {
	case <-s.ch:
	case <-timingtest.After(within):
		t.Fatalf("%s did not happen within %v", what, within)
	}
}

type lockConn interface {
	TryAdvisoryLock(ctx context.Context, key int64) (bool, error)
	Ping(ctx context.Context) error
	AdvisoryUnlock(ctx context.Context, key int64) error
	Release()
	Discard(ctx context.Context) error
}

type store struct {
	session  lockConn
	err      error
	acquired *signal
}

func storeOf(session lockConn) *store {
	return &store{session: session, acquired: newSignal()}
}

func (s *store) acquire(context.Context) (lockConn, error) {
	defer s.acquired.fire()
	if s.err != nil {
		return nil, s.err
	}
	return s.session, nil
}

func (s *store) locks() leader.LockStore { return leader.AdaptLocks(s.acquire) }

type session struct {
	mu                     sync.Mutex
	lockLost               bool
	lockErr                error
	pingErr                error
	pingWaitsForDeadline   bool
	lockWaitsForDeadline   bool
	unlockWaitsForDeadline bool
	unlockCtxErr           error
	unlockErr              error
	unlockBudget           time.Duration
	unlockValue            any
	unlockAttempted        bool
	unlocked               bool
	released               bool
	discarded              bool

	locked     *signal
	pinged     *signal
	releasedAt *signal
}

func newSession() *session {
	return &session{locked: newSignal(), pinged: newSignal(), releasedAt: newSignal()}
}

func (s *session) TryAdvisoryLock(ctx context.Context, _ int64) (bool, error) {
	s.mu.Lock()
	waits := s.lockWaitsForDeadline
	s.mu.Unlock()
	if waits {
		s.locked.fire()
		<-ctx.Done()
		return false, ctx.Err()
	}
	defer s.locked.fire()
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.lockLost && s.lockErr == nil, s.lockErr
}

func (s *session) Ping(ctx context.Context) error {
	s.pinged.fire()
	s.mu.Lock()
	waits, err := s.pingWaitsForDeadline, s.pingErr
	s.mu.Unlock()
	if waits {
		<-ctx.Done()
		return ctx.Err()
	}
	return err
}

func (s *session) AdvisoryUnlock(ctx context.Context, _ int64) error {
	s.mu.Lock()
	waits := s.unlockWaitsForDeadline
	s.mu.Unlock()
	if waits {
		<-ctx.Done()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.unlockAttempted = true
	if deadline, ok := ctx.Deadline(); ok {
		s.unlockBudget = deadline.Sub(clock.Now())
	}
	s.unlockValue = ctx.Value(budgetKey{})
	if s.unlockErr != nil {
		return s.unlockErr
	}
	if err := ctx.Err(); err != nil {
		s.unlockCtxErr = err
		return err
	}
	s.unlocked = true
	return nil
}

func (s *session) Release() {
	s.mu.Lock()
	s.released = true
	s.mu.Unlock()
	s.releasedAt.fire()
}

func (s *session) Discard(context.Context) error {
	s.mu.Lock()
	s.discarded = true
	s.mu.Unlock()
	s.releasedAt.fire()
	return nil
}

func (s *session) wasDiscarded() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.discarded
}

func (s *session) fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pingErr = err
	s.lockLost = true
}

func (s *session) hang() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pingWaitsForDeadline = true
	s.lockLost = true
}

func (s *session) heal() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pingErr = nil
	s.lockLost = false
}

func (s *session) state() (unlockAttempted, unlocked, released bool, unlockCtxErr error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.unlockAttempted, s.unlocked, s.released, s.unlockCtxErr
}

func captureWarnings(t *testing.T) *logging.Capture {
	t.Helper()
	return captureLogs(t, slog.LevelWarn)
}

func captureLogs(t *testing.T, level slog.Level) *logging.Capture {
	t.Helper()
	return logging.CaptureText(t, level)
}

func runOneTick(t *testing.T, s *store) *leader.Election {
	t.Helper()
	e := newElection(t, s.locks(), singleTick)
	e.Start(t.Context())
	s.acquired.wait(t, 2*time.Second, "the first lock attempt")
	e.Shutdown(t.Context())
	return e
}

func TestElection_OnlyOneInstanceWins(t *testing.T) {
	pool := dbtest.Pool(t)

	first := fastElection(t, pool, databaseInterval)
	if !awaitLeader(t, first, 5*time.Second) {
		t.Fatal("first election never acquired the lock")
	}

	second := fastElection(t, pool, databaseInterval)
	if awaitLeader(t, second, time.Second) {
		t.Fatal("second election acquired a lock the first already holds")
	}
}

func TestElection_SuccessorTakesOverAfterShutdown(t *testing.T) {
	pool := dbtest.Pool(t)
	ctx := t.Context()

	outgoing := newElection(t, leader.AdaptLocks(database.NewAdvisoryLocks(pool).Acquire), databaseInterval)
	outgoing.Start(ctx)
	t.Cleanup(func() { outgoing.Shutdown(timingtest.CleanupContext(t)) })
	if !awaitLeader(t, outgoing, 5*time.Second) {
		t.Fatal("outgoing election never acquired the lock")
	}

	incoming := fastElection(t, pool, databaseInterval)
	if isLeader(t, incoming) {
		t.Fatal("incoming election is leader while the outgoing one still holds the lock")
	}

	outgoing.Shutdown(ctx)

	if !awaitLeader(t, incoming, 5*time.Second) {
		t.Fatal("incoming election never took over after the outgoing one released")
	}
}

type failingLockQuery struct{ lockConn }

func (failingLockQuery) TryAdvisoryLock(context.Context, int64) (bool, error) {
	return false, errors.New("lock query failed")
}

func failFirstLockQueries[S lockConn](n int, acquire func(context.Context) (S, error)) func(context.Context) (lockConn, error) {
	var failed atomic.Int64
	return func(ctx context.Context) (lockConn, error) {
		session, err := acquire(ctx)
		if err != nil {
			return nil, err
		}
		if failed.Add(1) <= int64(n) {
			return failingLockQuery{session}, nil
		}
		return session, nil
	}
}

func closeWithin(t *testing.T, pool *pgxpool.Pool, within time.Duration) {
	t.Helper()
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		pool.Close()
	}()
	select {
	case <-closed:
	case <-timingtest.After(within):
		t.Errorf("the pool could not close within %v: a connection taken from it was never handed back", within)
	}
}

func TestElection_LosingAndFailingMoreTimesThanThePoolHoldsLeaksNoConnection(t *testing.T) {
	const poolSize = 2
	holder := fastElection(t, dbtest.Pool(t), databaseInterval)
	if !awaitLeader(t, holder, 5*time.Second) {
		t.Fatal("the holder never acquired the lock")
	}
	small, err := database.NewPool(t.Context(), dbtest.DatabaseURL(t), poolSize)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeWithin(t, small, 5*time.Second) })
	contender := startElection(t, leader.AdaptLocks(failFirstLockQueries(poolSize+1, database.NewAdvisoryLocks(small).Acquire)), databaseInterval)

	timingtest.Until(t, 10*time.Second, "more failed and lost lock attempts than the pool holds", func() bool {
		c := contender.Counters()
		return c.Failures > poolSize && c.Contended > poolSize
	})
	holder.Shutdown(t.Context())

	if !awaitLeader(t, contender, 5*time.Second) {
		t.Fatalf("after %+v the contender never won the freed lock: its pool of %d ran out of connections", contender.Counters(), poolSize)
	}
}

func TestElection_AwaitUnblocksOnAcquire(t *testing.T) {
	e := startElection(t, storeOf(newSession()).locks(), fastInterval)

	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("Await did not unblock after the lock was acquired")
	}
}

func TestElection_AwaitReturnsFalseWhenNeverLeader(t *testing.T) {
	standbyConn := newSession()
	standbyConn.lockLost = true
	standby := startElection(t, storeOf(standbyConn).locks(), fastInterval)

	if awaitLeader(t, standby, 200*time.Millisecond) {
		t.Fatal("Await reported leadership the standby never held")
	}
}

func TestElection_ShutdownWithoutStartReturnsAtOnceWithoutWarning(t *testing.T) {
	logged := captureWarnings(t)
	conn := newSession()
	s := storeOf(conn)
	timer := &fakeTimer{firesAtOnce: true}
	e, err := leader.New(leader.Deps{Locks: s.locks(), Key: testKey, Interval: singleTick, Now: clock.Now, NewTimer: timer.start, NewTicker: clock.NewTicker})
	if err != nil {
		t.Fatal(err)
	}

	e.Shutdown(t.Context())

	if started, _ := timer.state(); started {
		t.Error("Shutdown without Start waited on the loop's budget timer, though no loop ran")
	}
	if strings.Contains(logged.String(), "leader.release_skipped") {
		t.Errorf("Shutdown without Start warned, got: %q", logged.String())
	}
	if attempted, unlocked, released, _ := conn.state(); attempted || unlocked || released || conn.wasDiscarded() {
		t.Error("Shutdown without Start touched a connection")
	}
	if c := e.Counters(); c != (leader.Counters{}) {
		t.Errorf("counters = %+v after Shutdown without Start, want all zero", c)
	}
}

func TestElection_LockQueryFailureIsLoggedAndCounted(t *testing.T) {
	logged := captureWarnings(t)
	conn := newSession()
	conn.lockErr = errors.New("connection reset by peer")

	e := runOneTick(t, storeOf(conn))

	if !strings.Contains(logged.String(), "leader.acquire_failed") {
		t.Errorf("a failed lock query emitted no warning, got: %q", logged.String())
	}
	if !strings.Contains(logged.String(), "stage=advisory_lock") || !strings.Contains(logged.String(), "connection reset by peer") || !strings.Contains(logged.String(), "key=8246113907441099") {
		t.Errorf("the acquire warning did not name the advisory_lock stage, the cause and the key, got: %q", logged.String())
	}
	if c := e.Counters(); c.Attempts != 1 || c.Failures != 1 || c.Contended != 0 || c.Wins != 0 {
		t.Errorf("counters = %+v, want the failed lock query counted as a failure", c)
	}
	if _, _, released, _ := conn.state(); !released {
		t.Error("the connection was not returned to the pool after the lock query failed")
	}
}

type hungStore struct{ acquiring *signal }

func (s *hungStore) acquire(ctx context.Context) (lockConn, error) {
	s.acquiring.fire()
	<-ctx.Done()
	return nil, ctx.Err()
}

func (s *hungStore) locks() leader.LockStore { return leader.AdaptLocks(s.acquire) }

type hungAcquire struct {
	stage   string
	locks   leader.LockStore
	started *signal
}

func hungAcquires() []hungAcquire {
	pool := &hungStore{acquiring: newSignal()}
	conn := newSession()
	conn.lockWaitsForDeadline = true
	return []hungAcquire{
		{stage: "pool_acquire", locks: pool.locks(), started: pool.acquiring},
		{stage: "advisory_lock", locks: storeOf(conn).locks(), started: conn.locked},
	}
}

func TestElection_ShutdownDuringAHungAcquireIsNeitherCountedNorWarned(t *testing.T) {
	for _, hung := range hungAcquires() {
		t.Run(hung.stage, func(t *testing.T) {
			logged := captureWarnings(t)
			e := newElection(t, hung.locks, singleTick)
			e.Start(t.Context())
			hung.started.wait(t, 2*time.Second, "the hung lock attempt")

			e.Shutdown(t.Context())

			if c := e.Counters(); c.Failures != 0 {
				t.Errorf("counters = %+v, want Failures 0: shutting down is not a failed acquire", c)
			}
			if strings.Contains(logged.String(), "leader.acquire_failed") {
				t.Errorf("a shutdown that cut the acquire short warned leader.acquire_failed, got: %q", logged.String())
			}
		})
	}
}

func TestElection_AnAcquireCutByItsDeadlineIsCountedAndWarned(t *testing.T) {
	for _, hung := range hungAcquires() {
		t.Run(hung.stage, func(t *testing.T) {
			logged := captureWarnings(t)
			e := startElection(t, hung.locks, fastInterval)

			timingtest.Until(t, 2*time.Second, "a warning for the acquire its deadline cut", func() bool {
				return strings.Contains(logged.String(), "leader.acquire_failed")
			})
			if got := logged.String(); !strings.Contains(got, "stage="+hung.stage) || !strings.Contains(got, "deadline exceeded") {
				t.Errorf("an acquire cut by its deadline was not warned with stage %s and the deadline, got: %q", hung.stage, got)
			}
			if c := e.Counters(); c.Failures < 1 {
				t.Errorf("counters = %+v, want the acquire its deadline cut counted as a failure", c)
			}
		})
	}
}

func TestElection_LostRaceIsCountedWithoutWarning(t *testing.T) {
	logged := captureWarnings(t)
	conn := newSession()
	conn.lockLost = true

	e := runOneTick(t, storeOf(conn))

	if logged.String() != "" {
		t.Errorf("losing the race to another instance warned, got: %q", logged.String())
	}
	if c := e.Counters(); c.Attempts != 1 || c.Contended != 1 || c.Failures != 0 || c.Wins != 0 {
		t.Errorf("counters = %+v, want the lost race counted as contention, not as a failure", c)
	}
	if _, _, released, _ := conn.state(); !released {
		t.Error("the connection was not returned to the pool after losing the race")
	}
}

type budgetKey struct{}

func TestElection_ShutdownReleaseKeepsItsFullBudgetAndTheCallersValues(t *testing.T) {
	conn := newSession()
	e := newElection(t, storeOf(conn).locks(), singleTick)
	e.Start(t.Context())
	conn.locked.wait(t, 2*time.Second, "winning the lock")
	parent, cancel := context.WithTimeout(context.WithValue(t.Context(), budgetKey{}, "caller"), time.Nanosecond)
	defer cancel()

	e.Shutdown(parent)

	conn.mu.Lock()
	budget, value, unlockErr := conn.unlockBudget, conn.unlockValue, conn.unlockCtxErr
	conn.mu.Unlock()
	if unlockErr != nil {
		t.Fatalf("release ran on an expired context: %v", unlockErr)
	}
	if budget < 4*time.Second || budget > 5*time.Second {
		t.Fatalf("release budget = %v, want about the full 5s shutdownReleaseBudget", budget)
	}
	if value != "caller" {
		t.Fatalf("release context value = %v, want the caller's value", value)
	}
}

func TestElection_ShutdownReleasesLockWithFreshDeadline(t *testing.T) {
	conn := newSession()
	s := storeOf(conn)
	e := newElection(t, s.locks(), singleTick)
	e.Start(t.Context())
	conn.locked.wait(t, 2*time.Second, "winning the lock")

	expired, cancel := context.WithCancel(t.Context())
	cancel()
	e.Shutdown(expired)

	attempted, unlocked, released, unlockErr := conn.state()
	if !attempted {
		t.Fatal("shutdown never attempted to release the advisory lock")
	}
	if unlockErr != nil {
		t.Fatalf("unlock ran on an already-expired context: %v", unlockErr)
	}
	if !unlocked {
		t.Fatal("advisory lock not released before the connection returned to the pool")
	}
	if !released {
		t.Fatal("connection was not returned to the pool")
	}
}

func TestElection_VerifyDoesNotFreezeOnStuckPing(t *testing.T) {
	conn := newSession()
	e := startLeader(t, storeOf(conn).locks(), fastInterval)

	conn.hang()

	conn.releasedAt.wait(t, 2*time.Second, "giving up on the unresponsive connection")
	if isLeader(t, e) {
		t.Fatal("the election kept leadership despite an unresponsive connection")
	}
	if got := e.Counters().HoldsLost; got != 1 {
		t.Fatalf("HoldsLost = %d, want 1", got)
	}
}

func TestElection_AHungUnlockAfterALostHoldDoesNotFreezeTheLoop(t *testing.T) {
	conn := newSession()
	conn.unlockWaitsForDeadline = true
	e := startLeader(t, storeOf(conn).locks(), databaseInterval)
	attemptsWhileLeading := e.Counters().Attempts

	conn.fail(errors.New("session terminated"))

	timingtest.Until(t, 10*databaseInterval, "the next lock attempt after the unlock hung", func() bool {
		return e.Counters().Attempts > attemptsWhileLeading
	})
	if !conn.wasDiscarded() {
		t.Error("the connection whose unlock ran out of time was not closed")
	}
}

type blockingPingConn struct {
	pinging *signal
	unblock chan struct{}

	mu             sync.Mutex
	midPing        bool
	touchedMidPing bool
	unlocked       bool
	released       bool
}

func newBlockingPingConn() *blockingPingConn {
	return &blockingPingConn{pinging: newSignal(), unblock: make(chan struct{})}
}

func (c *blockingPingConn) TryAdvisoryLock(context.Context, int64) (bool, error) { return true, nil }

func (c *blockingPingConn) Ping(context.Context) error {
	c.setMidPing(true)
	defer c.setMidPing(false)
	c.pinging.fire()
	<-c.unblock
	return nil
}

func (c *blockingPingConn) AdvisoryUnlock(context.Context, int64) error {
	c.touch(&c.unlocked)
	return nil
}

func (c *blockingPingConn) Release() { c.touch(&c.released) }

func (c *blockingPingConn) Discard(context.Context) error {
	c.touch(&c.released)
	return nil
}

func (c *blockingPingConn) setMidPing(inFlight bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.midPing = inFlight
}

func (c *blockingPingConn) touch(call *bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	*call = true
	c.touchedMidPing = c.touchedMidPing || c.midPing
}

func (c *blockingPingConn) usedWhilePinging() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.touchedMidPing
}

func (c *blockingPingConn) releasedLock() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.unlocked && c.released
}

func (c *blockingPingConn) touchedAtAll() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.unlocked || c.released
}

func TestElection_ShutdownReleasesOnlyAfterInFlightVerifyFinishes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := newBlockingPingConn()
		e := newElection(t, storeOf(conn).locks(), fastInterval)
		e.Start(t.Context())
		conn.pinging.wait(t, 2*time.Second, "the first verify ping")

		budget, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()
		returned := make(chan struct{})
		go func() { defer close(returned); e.Shutdown(budget) }()

		time.Sleep(time.Second)
		synctest.Wait()
		select {
		case <-returned:
			t.Fatal("Shutdown returned on a budget the in-flight verify outlasted")
		default:
		}
		if conn.usedWhilePinging() {
			t.Fatal("the held connection went back to the pool while verify's Ping still owned it")
		}

		close(conn.unblock)

		select {
		case <-returned:
		case <-timingtest.After(shutdownLoopBudget):
			t.Fatal("Shutdown never returned after the in-flight verify finished")
		}
		if conn.usedWhilePinging() {
			t.Fatal("the held connection went back to the pool while verify's Ping still owned it")
		}
		if !conn.releasedLock() {
			t.Fatal("shutdown left the advisory lock held although the loop had finished")
		}
	})
}

type lateStore struct {
	conn      lockConn
	acquiring *signal
	unblock   chan struct{}
}

func (s *lateStore) acquire(context.Context) (lockConn, error) {
	s.acquiring.fire()
	<-s.unblock
	return s.conn, nil
}

func (s *lateStore) locks() leader.LockStore { return leader.AdaptLocks(s.acquire) }

func TestElection_ShutdownReleasesALockWonWhileItWasRunning(t *testing.T) {
	conn := newSession()
	db := &lateStore{conn: conn, acquiring: newSignal(), unblock: make(chan struct{})}
	e := newElection(t, db.locks(), fastInterval)
	e.Start(t.Context())
	db.acquiring.wait(t, 2*time.Second, "the first lock attempt")

	budget, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	go func() { <-budget.Done(); close(db.unblock) }()
	e.Shutdown(budget)

	if _, unlocked, released, _ := conn.state(); !unlocked || !released {
		t.Fatal("a lock won while shutdown was under way was left held, with no loop left to release it")
	}
}

func TestElection_ShutdownKeepsTheLockWhenTheLoopNeverStops(t *testing.T) {
	logged := captureWarnings(t)
	conn := newBlockingPingConn()
	t.Cleanup(func() { close(conn.unblock) })
	e := newElection(t, storeOf(conn).locks(), fastInterval)
	e.Start(t.Context())
	conn.pinging.wait(t, 2*time.Second, "the verify ping that wedges the loop")

	budget, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	start := clock.Now()
	e.Shutdown(budget)

	if waited := clock.Now().Sub(start); waited < shutdownLoopBudget {
		t.Fatalf("Shutdown gave up after %v, before the loop had its %v", waited, shutdownLoopBudget)
	}
	if conn.touchedAtAll() {
		t.Fatal("shutdown released a connection the loop goroutine may still be using")
	}
	if !strings.Contains(logged.String(), "leader.release_skipped") {
		t.Errorf("a retained lock was not reported to operators, got: %q", logged.String())
	}
}

func TestElection_ShutdownGivesAStuckLoopOnlyItsOwnBudgetWhateverTheCallerAllows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := newBlockingPingConn()
		defer close(conn.unblock)
		e := newElection(t, storeOf(conn).locks(), fastInterval)
		e.Start(t.Context())
		conn.pinging.wait(t, 2*time.Second, "the verify ping that wedges the loop")

		budget, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		start := clock.Now()
		e.Shutdown(budget)

		if waited := clock.Now().Sub(start); waited > shutdownLoopBudget {
			t.Fatalf("Shutdown waited %v for a loop that never stops, want at most its %v loop budget: the caller's longer budget was spent first", waited, shutdownLoopBudget)
		}
	})
}

func TestElection_WonLockSettlesBeforeLeadership(t *testing.T) {
	const interval = 200 * time.Millisecond
	conn := newSession()
	e := startElection(t, storeOf(conn).locks(), interval)
	conn.locked.wait(t, 2*time.Second, "winning the lock")
	won := clock.Now()

	if _, _, ok := e.LeaderContext(t.Context()); ok {
		t.Fatal("LeaderContext issued inside the settle window")
	}
	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("election never settled into leadership after winning the lock")
	}

	if settled := clock.Now().Sub(won); settled <= predecessorDetectionIntervals*interval {
		t.Fatalf("leadership came %v after the lock, want longer than the predecessor's %v detection window", settled, predecessorDetectionIntervals*interval)
	}
	if !isLeader(t, e) {
		t.Fatal("a settled leader was refused a LeaderContext")
	}
}

var loggedSettle = regexp.MustCompile(`msg=leader\.lock_won .*settle=(\S+)`)

func TestElection_SettleWindowOutlastsPredecessorDetection(t *testing.T) {
	logged := captureLogs(t, slog.LevelInfo)
	e := newElection(t, storeOf(newSession()).locks(), fastInterval)
	e.Start(t.Context())
	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("election never settled into leadership")
	}
	e.Shutdown(t.Context())

	m := loggedSettle.FindStringSubmatch(logged.String())
	if m == nil {
		t.Fatalf("no leader.lock_won record with a settle window in %q", logged.String())
	}
	settle, err := time.ParseDuration(m[1])
	if detection := predecessorDetectionIntervals * fastInterval; err != nil || settle <= detection {
		t.Fatalf("settle window = %q (%v), want longer than the predecessor's %v detection window", m[1], err, detection)
	}
}

func TestElection_FailedPingIsLoggedWithCauseAndCounted(t *testing.T) {
	cases := []struct {
		name    string
		settled bool
	}{
		{"after settle", true},
		{"inside settle window", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			logged := captureWarnings(t)
			conn := newSession()
			e := newElection(t, storeOf(conn).locks(), fastInterval)
			e.Start(t.Context())
			conn.locked.wait(t, 2*time.Second, "winning the lock")
			if tc.settled && !awaitLeader(t, e, 5*time.Second) {
				t.Fatal("election never settled into leadership")
			}

			conn.fail(errors.New("connection reset by peer"))
			conn.releasedAt.wait(t, 2*time.Second, "releasing the failed session")
			e.Shutdown(t.Context())

			if got := e.Counters().HoldsLost; got != 1 {
				t.Errorf("HoldsLost = %d, want 1", got)
			}
			if !strings.Contains(logged.String(), "leader.lost") || !strings.Contains(logged.String(), "connection reset by peer") {
				t.Errorf("leader.lost warning did not carry the ping error, got: %q", logged.String())
			}
		})
	}
}

func TestElection_ShutdownDuringVerifyReleasesLockWithoutLostWarning(t *testing.T) {
	const interval = 500 * time.Millisecond
	warnings := captureWarnings(t)
	conn := newSession()
	conn.pingWaitsForDeadline = true
	e := newElection(t, storeOf(conn).locks(), interval)
	e.Start(t.Context())
	conn.pinged.wait(t, 2*time.Second, "the first verify ping")

	e.Shutdown(t.Context())

	if _, unlocked, _, unlockErr := conn.state(); !unlocked {
		t.Fatalf("advisory lock not unlocked on a live context (unlock error: %v)", unlockErr)
	}
	if strings.Contains(warnings.String(), "leader.lost") {
		t.Fatalf("shutdown was logged as a lost lease: %s", warnings.String())
	}
	if got := e.Counters().HoldsLost; got != 0 {
		t.Fatalf("HoldsLost = %d, want 0: shutting down is not losing the lease", got)
	}
}

func TestElection_FailedUnlockIsLogged(t *testing.T) {
	logged := captureWarnings(t)
	conn := newSession()
	conn.unlockErr = errors.New("unlock refused")

	runOneTick(t, storeOf(conn))

	if !strings.Contains(logged.String(), "leader.unlock_failed") || !strings.Contains(logged.String(), "unlock refused") {
		t.Errorf("a failed unlock at shutdown was not warned with its cause, got: %q", logged.String())
	}
}

func TestElection_FailedUnlockKeepsTheConnectionOutOfThePool(t *testing.T) {
	conn := newSession()
	conn.unlockErr = errors.New("unlock refused")

	runOneTick(t, storeOf(conn))

	if _, _, released, _ := conn.state(); released {
		t.Fatal("a connection whose unlock failed went back to the pool, where it may still hold the lock")
	}
	if !conn.wasDiscarded() {
		t.Fatal("a connection whose unlock failed was not closed, so its session may keep the lock")
	}
}

type fakeTicker struct {
	mu      sync.Mutex
	stopped bool
}

func (f *fakeTicker) start(time.Duration) (<-chan time.Time, func()) {
	return make(chan time.Time), func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.stopped = true
	}
}

func (f *fakeTicker) wasStopped() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.stopped
}

type fakeTimer struct {
	firesAtOnce bool

	mu      sync.Mutex
	started bool
	stopped bool
}

func (f *fakeTimer) start(time.Duration) (<-chan time.Time, func() bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.started = true
	expired := make(chan time.Time, 1)
	if f.firesAtOnce {
		expired <- time.Time{}
	}
	return expired, func() bool {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.stopped = true
		return true
	}
}

func (f *fakeTimer) state() (started, stopped bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.started, f.stopped
}

func TestElection_ShutdownStopsTheTickerAndTheWaitTimer(t *testing.T) {
	ticker, timer := &fakeTicker{}, &fakeTimer{}
	conn := newSession()
	e, err := leader.New(leader.Deps{Locks: storeOf(conn).locks(), Key: testKey, Interval: fastInterval, Now: clock.Now, NewTimer: timer.start, NewTicker: ticker.start})
	if err != nil {
		t.Fatal(err)
	}
	e.Start(t.Context())
	conn.locked.wait(t, 2*time.Second, "the first lock attempt")

	e.Shutdown(t.Context())

	if !ticker.wasStopped() {
		t.Error("shutdown left the election's ticker running")
	}
	if started, stopped := timer.state(); !started || !stopped {
		t.Errorf("shutdown's wait timer: started %v, stopped %v, want both", started, stopped)
	}
}

func TestElection_RegainsLeadershipAfterALostHold(t *testing.T) {
	conn := newSession()
	e := startLeader(t, storeOf(conn).locks(), fastInterval)
	conn.fail(errors.New("session terminated"))
	conn.releasedAt.wait(t, 2*time.Second, "releasing the dead session")

	conn.heal()

	timingtest.Until(t, 5*time.Second, "a second term after the lock was free again", func() bool {
		return isLeader(t, e)
	})
	if c := e.Counters(); c.Wins != 2 || c.HoldsLost != 1 || c.TermEnds != 1 {
		t.Fatalf("counters = %+v, want a second win after one lost hold that ended one term", c)
	}
}

func TestElection_StartTwiceStillReleasesTheLockAtShutdown(t *testing.T) {
	logged := captureWarnings(t)
	conn := newSession()
	e := newElection(t, storeOf(conn).locks(), singleTick)
	e.Start(t.Context())
	conn.locked.wait(t, 2*time.Second, "winning the lock")

	e.Start(t.Context())
	e.Shutdown(t.Context())

	if _, unlocked, released, _ := conn.state(); !unlocked || !released {
		t.Errorf("after a second Start, shutdown left the lock held: unlocked %v, released %v", unlocked, released)
	}
	if strings.Contains(logged.String(), "leader.release_skipped") {
		t.Errorf("a second Start made shutdown skip the release, got: %q", logged.String())
	}
}

func TestElection_StartAfterShutdownStartsNoLoop(t *testing.T) {
	logged := captureWarnings(t)
	conn := newSession()
	e := newElection(t, storeOf(conn).locks(), singleTick)
	e.Start(t.Context())
	conn.locked.wait(t, 2*time.Second, "winning the lock")
	e.Shutdown(t.Context())

	e.Start(t.Context())
	e.Shutdown(t.Context())

	if c := e.Counters(); c.Attempts != 1 {
		t.Errorf("attempts = %d after Start following Shutdown, want 1: a shut-down election must not try again", c.Attempts)
	}
	if strings.Contains(logged.String(), "leader.release_skipped") {
		t.Errorf("Start after Shutdown made the next shutdown warn, got: %q", logged.String())
	}
}
