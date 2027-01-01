package shell_test

import (
	"altune/api/platform/leader/internal/core"
	"altune/api/platform/leader/internal/ports"
	"altune/api/platform/leader/internal/shell"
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
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5"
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

func awaitLeader(t *testing.T, e *shell.Election, within time.Duration) bool {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), within)
	defer cancel()
	return e.Await(ctx)
}

func isLeader(t *testing.T, e *shell.Election) bool {
	t.Helper()
	_, release, ok := e.LeaderContext(t.Context())
	if ok {
		release()
	}
	return ok
}

func newElection(t *testing.T, locks ports.LockStore, key int64, interval time.Duration) *shell.Election {
	t.Helper()
	e, err := shell.NewElection(shell.Deps{Locks: locks, Key: key, Interval: interval, Now: clock.Now, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestNewElection_RefusesAMissingTicker(t *testing.T) {
	e, err := shell.NewElection(shell.Deps{Locks: (&store{}).locks(), Key: testKey, Interval: singleTick, Now: clock.Now, NewTimer: clock.NewTimer})

	if e != nil || err == nil || !strings.Contains(err.Error(), "NewElection") || !strings.Contains(err.Error(), "an election needs a ticker") {
		t.Fatalf("got (%v, %v), want a nil election and an error naming NewElection wrapping the missing-ticker error", e, err)
	}
}

func TestNewElection_RefusesAMissingClock(t *testing.T) {
	e, err := shell.NewElection(shell.Deps{Locks: (&store{}).locks(), Key: testKey, Interval: singleTick, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})

	if e != nil || err == nil || !strings.Contains(err.Error(), "NewElection") || !strings.Contains(err.Error(), "an election needs a clock") {
		t.Fatalf("got (%v, %v), want a nil election and an error naming NewElection wrapping the missing-clock error", e, err)
	}
}

func TestNewElection_RefusesAMissingTimer(t *testing.T) {
	e, err := shell.NewElection(shell.Deps{Locks: (&store{}).locks(), Key: testKey, Interval: singleTick, Now: clock.Now, NewTicker: clock.NewTicker})

	if e != nil || err == nil || !strings.Contains(err.Error(), "NewElection") || !strings.Contains(err.Error(), "an election needs a timer") {
		t.Fatalf("got (%v, %v), want a nil election and an error naming NewElection wrapping the missing-timer error", e, err)
	}
}

func TestNewElection_RefusesAMissingLockStore(t *testing.T) {
	e, err := shell.NewElection(shell.Deps{Key: testKey, Interval: singleTick, Now: clock.Now, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})

	if e != nil || err == nil || !strings.Contains(err.Error(), "an election needs a lock store") {
		t.Fatalf("got (%v, %v), want a nil election and an error saying the lock store is missing", e, err)
	}
}

func TestNewElection_RefusesAnIntervalOfZero(t *testing.T) {
	e, err := shell.NewElection(shell.Deps{Locks: (&store{}).locks(), Key: testKey, Interval: 0, Now: clock.Now, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})

	if e != nil || err == nil || !strings.Contains(err.Error(), "an election needs an interval above zero") {
		t.Fatalf("got (%v, %v), want a nil election and an error saying the interval must be above zero", e, err)
	}
}

func TestNewElection_AcceptsTheSmallestInterval(t *testing.T) {
	e, err := shell.NewElection(shell.Deps{Locks: (&store{}).locks(), Key: testKey, Interval: time.Nanosecond, Now: clock.Now, NewTimer: clock.NewTimer, NewTicker: clock.NewTicker})

	if e == nil || err != nil {
		t.Fatalf("got (%v, %v), want an election for an interval of 1ns", e, err)
	}
}

func startElection(t *testing.T, locks ports.LockStore, interval time.Duration) *shell.Election {
	t.Helper()
	e := newElection(t, locks, testKey, interval)
	e.Start(t.Context())
	t.Cleanup(func() { e.Shutdown(timingtest.CleanupContext(t)) })
	return e
}

func fastElection(t *testing.T, pool *pgxpool.Pool, interval time.Duration) *shell.Election {
	t.Helper()
	return startElection(t, shell.AdaptLocks(database.NewAdvisoryLocks(pool).Acquire), interval)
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

func (s *store) locks() ports.LockStore { return shell.AdaptLocks(s.acquire) }

type session struct {
	mu                   sync.Mutex
	lockLost             bool
	lockErr              error
	pingErr              error
	pingWaitsForDeadline bool
	unlockCtxErr         error
	unlockErr            error
	unlockBudget         time.Duration
	unlockValue          any
	unlockAttempted      bool
	unlocked             bool
	released             bool
	discarded            bool

	locked     *signal
	pinged     *signal
	releasedAt *signal
}

func newSession() *session {
	return &session{locked: newSignal(), pinged: newSignal(), releasedAt: newSignal()}
}

func (s *session) TryAdvisoryLock(context.Context, int64) (bool, error) {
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

func runOneTick(t *testing.T, s *store) *shell.Election {
	t.Helper()
	e := newElection(t, s.locks(), testKey, singleTick)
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

	outgoing := newElection(t, shell.AdaptLocks(database.NewAdvisoryLocks(pool).Acquire), testKey, databaseInterval)
	outgoing.Start(ctx)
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

func TestElection_ShutdownWithoutStartIsSafe(t *testing.T) {
	e := newElection(t, (&store{}).locks(), testKey, singleTick)
	e.Shutdown(t.Context())
}

func TestElection_PoolFailureIsLoggedAndCounted(t *testing.T) {
	logged := captureWarnings(t)

	e := runOneTick(t, &store{err: errors.New("pool exhausted"), acquired: newSignal()})

	if !strings.Contains(logged.String(), "leader.acquire_failed") {
		t.Errorf("a failed pool acquire emitted no warning, got: %q", logged.String())
	}
	if !strings.Contains(logged.String(), "pool exhausted") {
		t.Errorf("the acquire warning did not carry the cause, got: %q", logged.String())
	}
	if !strings.Contains(logged.String(), "stage=pool_acquire") || !strings.Contains(logged.String(), "key=8246113907441099") {
		t.Errorf("the acquire warning did not name the pool_acquire stage and the key, got: %q", logged.String())
	}
	if c := e.Counters(); c.Attempts != 1 || c.Failures != 1 || c.Contended != 0 || c.Wins != 0 {
		t.Errorf("counters = %+v, want one attempt counted as a failure, not as contention", c)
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

func TestElection_WinningTheLockIsCountedAndHeldUntilShutdown(t *testing.T) {
	conn := newSession()

	e := runOneTick(t, storeOf(conn))

	if c := e.Counters(); c.Attempts != 1 || c.Wins != 1 || c.Contended != 0 || c.Failures != 0 {
		t.Errorf("counters = %+v, want one attempt counted as a win", c)
	}
	if _, unlocked, released, _ := conn.state(); !unlocked || !released {
		t.Error("shutdown did not unlock and return the connection it won")
	}
}

func TestElection_CountsWinsAndTermEnds(t *testing.T) {
	conn := newSession()
	e := startElection(t, storeOf(conn).locks(), fastInterval)
	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("election never settled into leadership")
	}

	conn.fail(errors.New("session terminated"))
	conn.releasedAt.wait(t, 2*time.Second, "releasing the dead session")
	e.Shutdown(t.Context())

	if c := e.Counters(); c.Wins != 1 || c.TermEnds != 1 || c.HoldsLost != 1 {
		t.Errorf("counters = %+v, want one win followed by one lost hold that ended the term", c)
	}
}

type budgetKey struct{}

func TestElection_ShutdownReleaseKeepsItsFullBudgetAndTheCallersValues(t *testing.T) {
	conn := newSession()
	e := newElection(t, storeOf(conn).locks(), testKey, singleTick)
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
	e := newElection(t, s.locks(), testKey, singleTick)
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
	e := startElection(t, storeOf(conn).locks(), fastInterval)
	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("election never settled into leadership")
	}

	conn.hang()

	conn.releasedAt.wait(t, 2*time.Second, "giving up on the unresponsive connection")
	if isLeader(t, e) {
		t.Fatal("the election kept leadership despite an unresponsive connection")
	}
	if got := e.Counters().HoldsLost; got != 1 {
		t.Fatalf("HoldsLost = %d, want 1", got)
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
		e := newElection(t, storeOf(conn).locks(), testKey, fastInterval)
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

func (s *lateStore) locks() ports.LockStore { return shell.AdaptLocks(s.acquire) }

func TestElection_ShutdownReleasesALockWonWhileItWasRunning(t *testing.T) {
	conn := newSession()
	db := &lateStore{conn: conn, acquiring: newSignal(), unblock: make(chan struct{})}
	e := newElection(t, db.locks(), testKey, fastInterval)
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
	e := newElection(t, storeOf(conn).locks(), testKey, fastInterval)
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
	e := newElection(t, storeOf(newSession()).locks(), testKey, fastInterval)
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

func TestElection_SessionDeathCancelsInFlightLeaderContext(t *testing.T) {
	conn := newSession()
	e := startElection(t, storeOf(conn).locks(), fastInterval)
	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("election never settled into leadership")
	}
	jobCtx, release, ok := e.LeaderContext(t.Context())
	if !ok {
		t.Fatal("settled leader was refused a LeaderContext")
	}
	defer release()

	conn.fail(errors.New("session terminated"))

	select {
	case <-jobCtx.Done():
	case <-timingtest.After(2 * time.Second):
		t.Fatal("in-flight job context survived the loss of leadership")
	}
	if cause := context.Cause(jobCtx); !errors.Is(cause, core.ErrLeadershipLost) {
		t.Fatalf("job context cause = %v, want ErrLeadershipLost", cause)
	}
	if _, _, ok := e.LeaderContext(t.Context()); ok {
		t.Fatal("a LeaderContext was issued after the term ended")
	}
}

func TestElection_ReleasedLeaderContextEndsOnlyThatJob(t *testing.T) {
	e := startElection(t, storeOf(newSession()).locks(), fastInterval)
	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("election never settled into leadership")
	}

	jobCtx, release, ok := e.LeaderContext(t.Context())
	if !ok {
		t.Fatal("settled leader was refused a LeaderContext")
	}
	otherCtx, releaseOther, ok := e.LeaderContext(t.Context())
	if !ok {
		t.Fatal("settled leader was refused a second LeaderContext")
	}
	defer releaseOther()
	release()

	if !errors.Is(context.Cause(jobCtx), context.Canceled) {
		t.Fatalf("released context cause = %v, want context.Canceled", context.Cause(jobCtx))
	}
	if otherCtx.Err() != nil {
		t.Fatalf("releasing one job context ended another: %v", context.Cause(otherCtx))
	}
	if !isLeader(t, e) {
		t.Fatal("releasing one job context ended the whole term")
	}
}

func TestElection_SessionKilledMidJob_StaleWriteNotApplied(t *testing.T) {
	admin := dbtest.Pool(t)
	ctx := t.Context()
	mustExec(t, admin, "create table if not exists leader_fencing_1016 (writer text not null)")
	mustExec(t, admin, "truncate leader_fencing_1016")
	t.Cleanup(func() {
		_, _ = admin.Exec(timingtest.CleanupContextOf(ctx, t), "drop table if exists leader_fencing_1016")
	})

	a := fastElection(t, dbtest.Pool(t), databaseInterval)
	if !awaitLeader(t, a, 5*time.Second) {
		t.Fatal("instance A never became leader")
	}
	staleCtx, releaseStale, ok := a.LeaderContext(ctx)
	if !ok {
		t.Fatal("leader A was refused a LeaderContext")
	}
	defer releaseStale()

	terminateLockHolder(t, admin)

	b := fastElection(t, dbtest.Pool(t), databaseInterval)
	if !awaitLeader(t, b, 5*time.Second) {
		t.Fatal("instance B never took over after A's session died")
	}
	if staleCtx.Err() == nil {
		t.Fatal("B became leader while A's in-flight job context was still live")
	}

	freshCtx, releaseFresh, ok := b.LeaderContext(ctx)
	if !ok {
		t.Fatal("leader B was refused a LeaderContext")
	}
	defer releaseFresh()
	if _, err := admin.Exec(freshCtx, "insert into leader_fencing_1016 values ('B')"); err != nil {
		t.Fatalf("new leader's write failed: %v", err)
	}

	if _, err := admin.Exec(staleCtx, "insert into leader_fencing_1016 values ('A')"); err == nil {
		t.Fatal("stale leader's write was accepted after the new leader took over")
	}

	rows, err := admin.Query(ctx, "select writer from leader_fencing_1016 order by writer")
	if err != nil {
		t.Fatal(err)
	}
	writers, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if len(writers) != 1 || writers[0] != "B" {
		t.Fatalf("applied writes = %v, want only the new leader's [B]", writers)
	}
}

func mustExec(t *testing.T, pool *pgxpool.Pool, sql string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}

func terminateLockHolder(t *testing.T, admin *pgxpool.Pool) {
	t.Helper()
	var killed bool
	err := admin.QueryRow(t.Context(), `
		select coalesce(bool_or(pg_terminate_backend(pid)), false) from pg_locks
		where locktype = 'advisory' and granted and objsubid = 1
		  and ((classid::bigint << 32) | objid::bigint) = $1`, testKey).Scan(&killed)
	if err != nil || !killed {
		t.Fatalf("could not terminate the lock-holding session (killed=%v): %v", killed, err)
	}
	timingtest.Until(t, 2*time.Second, "the advisory lock to be released after its session was terminated", func() bool {
		var held bool
		err := admin.QueryRow(t.Context(), `
			select exists(select 1 from pg_locks
			where locktype = 'advisory' and granted and objsubid = 1
			  and ((classid::bigint << 32) | objid::bigint) = $1)`, testKey).Scan(&held)
		return err == nil && !held
	})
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
			e := newElection(t, storeOf(conn).locks(), testKey, fastInterval)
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
	e := newElection(t, storeOf(conn).locks(), testKey, interval)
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

type hangingStore struct{}

func (hangingStore) acquire(ctx context.Context) (lockConn, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestElection_StuckAcquireIsCutAtTheIntervalAndCounted(t *testing.T) {
	logged := captureWarnings(t)
	e := startElection(t, shell.AdaptLocks(hangingStore{}.acquire), fastInterval)

	timingtest.Until(t, 2*time.Second, "a hung pool acquire to be cut at its deadline and warned", func() bool {
		return e.Counters().Failures >= 1 && strings.Contains(logged.String(), "leader.acquire_failed")
	})

	if !strings.Contains(logged.String(), "stage=pool_acquire") || !strings.Contains(logged.String(), "deadline exceeded") {
		t.Errorf("the cut acquire was not warned as a pool_acquire deadline, got: %q", logged.String())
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

func TestElection_ShutdownCancelsIssuedLeaderContexts(t *testing.T) {
	e := newElection(t, storeOf(newSession()).locks(), testKey, fastInterval)
	e.Start(t.Context())
	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("election never settled into leadership")
	}
	jobCtx, release, ok := e.LeaderContext(t.Context())
	if !ok {
		t.Fatal("settled leader was refused a LeaderContext")
	}
	defer release()

	e.Shutdown(t.Context())

	if cause := context.Cause(jobCtx); !errors.Is(cause, core.ErrLeadershipLost) {
		t.Fatalf("job context cause after shutdown = %v, want ErrLeadershipLost", cause)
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
	mu      sync.Mutex
	started bool
	stopped bool
}

func (f *fakeTimer) start(time.Duration) (<-chan time.Time, func() bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.started = true
	return make(chan time.Time), func() bool {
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
	e, err := shell.NewElection(shell.Deps{Locks: storeOf(conn).locks(), Key: testKey, Interval: fastInterval, Now: clock.Now, NewTimer: timer.start, NewTicker: ticker.start})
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
	e := startElection(t, storeOf(conn).locks(), fastInterval)
	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("election never settled into leadership")
	}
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
