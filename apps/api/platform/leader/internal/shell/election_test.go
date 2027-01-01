package shell_test

import (
	"altune/api/platform/leader"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/logging"
	"altune/api/shared/telemetry"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

const testKey leader.LockKey = 8_246_113_907_441_099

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

func testDeps(locks leader.LockStore, interval time.Duration, changes ...func(*leader.Deps)) leader.Deps {
	d := leader.Deps{Locks: locks, Key: testKey, Interval: interval, Now: clock.Now, NewTicker: clock.NewTicker, Timeout: clock.NewTimeout, Logger: slog.New(slog.DiscardHandler), Metrics: telemetry.NewRegistry()}
	for _, change := range changes {
		change(&d)
	}
	return d
}

func onClock(manual *clocktest.Manual) func(*leader.Deps) {
	return func(d *leader.Deps) {
		d.Now, d.NewTicker, d.Timeout = manual.Func(), manual.Ticker(), manual.Timeout()
	}
}

func newElection(t *testing.T, locks leader.LockStore, interval time.Duration, changes ...func(*leader.Deps)) *leader.Election {
	t.Helper()
	e, err := leader.New(testDeps(locks, interval, changes...))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func startElection(t *testing.T, locks leader.LockStore, interval time.Duration, changes ...func(*leader.Deps)) *leader.Election {
	t.Helper()
	e := newElection(t, locks, interval, changes...)
	e.Start(t.Context())
	t.Cleanup(func() { e.Shutdown(timingtest.CleanupContext(t)) })
	return e
}

func startLeader(t *testing.T, locks leader.LockStore, interval time.Duration, changes ...func(*leader.Deps)) *leader.Election {
	t.Helper()
	e := startElection(t, locks, interval, changes...)
	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("election never settled into leadership")
	}
	return e
}

func fastElection(t *testing.T, pool *pgxpool.Pool, interval time.Duration) *leader.Election {
	t.Helper()
	return startElection(t, databaseLocks(pool), interval)
}

type acquireFunc func(ctx context.Context, key leader.LockKey) (leader.LockSession, error)

func (f acquireFunc) Acquire(ctx context.Context, key leader.LockKey) (leader.LockSession, error) {
	return f(ctx, key)
}

func databaseLocks(pool *pgxpool.Pool) acquireFunc {
	locks := database.NewAdvisoryLocks(pool)
	return func(ctx context.Context, key leader.LockKey) (leader.LockSession, error) {
		session, err := locks.Acquire(ctx, database.LockKey(key))
		if err != nil {
			return nil, fmt.Errorf("database locks: %w", err)
		}
		return session, nil
	}
}

type signal struct {
	once sync.Once
	ch   chan struct{}
}

func newSignal() *signal { return &signal{ch: make(chan struct{})} }

func (s *signal) fire() { s.once.Do(func() { close(s.ch) }) }

func (s *signal) wait(t *testing.T, within time.Duration, what string) {
	t.Helper()
	waitFor(t, s.ch, within, what)
}

func waitFor(t *testing.T, done <-chan struct{}, within time.Duration, what string) {
	t.Helper()
	expired, stop := clock.NewTimer(within)
	defer stop()
	select {
	case <-done:
	case <-expired:
		t.Fatalf("%s did not happen within %v", what, within)
	}
}

type store struct {
	session  leader.LockSession
	err      error
	acquired *signal
}

func storeOf(session leader.LockSession) *store {
	return &store{session: session, acquired: newSignal()}
}

func (s *store) acquire(context.Context, leader.LockKey) (leader.LockSession, error) {
	defer s.acquired.fire()
	if s.err != nil {
		return nil, s.err
	}
	return s.session, nil
}

func (s *store) locks() leader.LockStore { return acquireFunc(s.acquire) }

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
	now                    clock.Func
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

func (s *session) TryLock(ctx context.Context) (bool, error) {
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

func (s *session) Unlock(ctx context.Context) error {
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
		s.unlockBudget = deadline.Sub(s.clock()())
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

func (s *session) clock() clock.Func {
	if s.now == nil {
		return clock.Now
	}
	return s.now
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

func captureWarnings() (*logging.Capture, func(*leader.Deps)) {
	return captureLogs(slog.LevelWarn)
}

func captureLogs(level slog.Level) (*logging.Capture, func(*leader.Deps)) {
	logged := &logging.Capture{}
	logger := slog.New(slog.NewTextHandler(logged, &slog.HandlerOptions{Level: level}))
	return logged, func(d *leader.Deps) { d.Logger = logger }
}

func runOneTick(t *testing.T, s *store, changes ...func(*leader.Deps)) *leader.Election {
	t.Helper()
	e := newElection(t, s.locks(), singleTick, changes...)
	e.Start(t.Context())
	s.acquired.wait(t, 2*time.Second, "the first lock attempt")
	synctest.Wait()
	e.Shutdown(t.Context())
	return e
}

func TestElection_OnlyOneInstanceWins(t *testing.T) {
	pool := dbtest.Pool(t)

	first := fastElection(t, pool, databaseInterval)
	if !awaitLeader(t, first, 5*time.Second) {
		t.Fatal("first election never acquired the lock")
	}

	lost := newTally(func(lost, _ int) bool { return lost >= settleSpanningAttempts })
	second := startElection(t, watchTries(databaseLocks(pool), lost.add), databaseInterval)
	lost.enough.wait(t, 5*time.Second, fmt.Sprintf("%d lost lock attempts by the second election", settleSpanningAttempts))

	if isLeader(t, second) {
		t.Fatal("second election acquired a lock the first already holds")
	}
	if c := second.Counters(); c.Wins != 0 {
		t.Fatalf("second election counters = %+v, want no win", c)
	}
}

const settleSpanningAttempts = 4

type watchedSession struct {
	leader.LockSession
	watch func(won bool, err error)
}

func (s watchedSession) TryLock(ctx context.Context) (bool, error) {
	won, err := s.LockSession.TryLock(ctx)
	s.watch(won, err)
	return won, err
}

func watchTries(acquire acquireFunc, watch func(won bool, err error)) acquireFunc {
	return func(ctx context.Context, key leader.LockKey) (leader.LockSession, error) {
		session, err := acquire(ctx, key)
		if err != nil {
			return nil, err
		}
		return watchedSession{LockSession: session, watch: watch}, nil
	}
}

type tally struct {
	mu           sync.Mutex
	lost, failed int
	reached      func(lost, failed int) bool
	enough       *signal
}

func newTally(reached func(lost, failed int) bool) *tally {
	return &tally{reached: reached, enough: newSignal()}
}

func (c *tally) add(won bool, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case err != nil:
		c.failed++
	case !won:
		c.lost++
	}
	if c.reached(c.lost, c.failed) {
		c.enough.fire()
	}
}

func TestElection_SuccessorTakesOverAfterShutdown(t *testing.T) {
	pool := dbtest.Pool(t)
	ctx := t.Context()

	outgoing := newElection(t, databaseLocks(pool), databaseInterval)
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

type failingLockQuery struct{ leader.LockSession }

func (failingLockQuery) TryLock(context.Context) (bool, error) {
	return false, errors.New("lock query failed")
}

func failFirstLockQueries(n int, acquire acquireFunc) acquireFunc {
	var failed atomic.Int64
	return func(ctx context.Context, key leader.LockKey) (leader.LockSession, error) {
		session, err := acquire(ctx, key)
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
	expired, stop := clock.NewTimer(within)
	defer stop()
	select {
	case <-closed:
	case <-expired:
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
	tries := newTally(func(lost, failed int) bool { return lost > poolSize && failed > poolSize })
	contender := startElection(t, watchTries(failFirstLockQueries(poolSize+1, databaseLocks(small)), tries.add), databaseInterval)

	tries.enough.wait(t, 10*time.Second, "more failed and lost lock attempts than the pool holds")
	holder.Shutdown(t.Context())

	if !awaitLeader(t, contender, 5*time.Second) {
		t.Fatalf("after %+v the contender never won the freed lock: its pool of %d ran out of connections", contender.Counters(), poolSize)
	}
}

func TestElection_AwaitUnblocksOnAcquire(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := startElection(t, storeOf(newSession()).locks(), fastInterval)

		if !awaitLeader(t, e, 5*time.Second) {
			t.Fatal("Await did not unblock after the lock was acquired")
		}
	})
}

func TestElection_AwaitReturnsFalseWhenNeverLeader(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		standbyConn := newSession()
		standbyConn.lockLost = true
		standby := startElection(t, storeOf(standbyConn).locks(), fastInterval)

		if awaitLeader(t, standby, 200*time.Millisecond) {
			t.Fatal("Await reported leadership the standby never held")
		}
	})
}

func TestElection_ShutdownWithoutStartReturnsAtOnceWithoutWarning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		conn := newSession()
		s := storeOf(conn)
		e := newElection(t, s.locks(), singleTick, logTo, func(d *leader.Deps) { d.Timeout = spentAtOnce })

		e.Shutdown(t.Context())

		if strings.Contains(logged.String(), "leader.release_skipped") {
			t.Errorf("Shutdown without Start warned, got: %q", logged.String())
		}
		if attempted, unlocked, released, _ := conn.state(); attempted || unlocked || released || conn.wasDiscarded() {
			t.Error("Shutdown without Start touched a connection")
		}
		if c := e.Counters(); c != (leader.Counters{}) {
			t.Errorf("counters = %+v after Shutdown without Start, want all zero", c)
		}
	})
}

func TestElection_LogsToTheLoggerItIsHandedAndNotToTheDefault(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first, logToFirst := captureWarnings()
		second, logToSecond := captureWarnings()

		runOneTick(t, &store{err: errors.New("first pool exhausted"), acquired: newSignal()}, logToFirst)
		runOneTick(t, &store{err: errors.New("second pool exhausted"), acquired: newSignal()}, logToSecond)

		if got := strings.Count(first.String(), "leader.acquire_failed"); got != 1 || !strings.Contains(first.String(), "first pool exhausted") {
			t.Errorf("the first election's logger got %d acquire warnings, want its 1, got: %q", got, first.String())
		}
		if strings.Contains(second.String(), "first pool exhausted") || !strings.Contains(second.String(), "second pool exhausted") {
			t.Errorf("the second election's logger did not get only its own warning, got: %q", second.String())
		}
	})
}

func recordSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })
	return recorder
}

func TestElection_EachLockCallIsASpanWithItsDurationAndResult(t *testing.T) {
	lost, refused := newSession(), newSession()
	lost.lockLost = true
	refused.lockErr = errors.New("connection reset by peer")
	cases := []struct {
		name  string
		store *store
		calls map[string]int64
	}{
		{"a win held until shutdown", storeOf(newSession()), map[string]int64{"acquire.ok": 1, "try_lock.ok": 1, "unlock.ok": 1}},
		{"a lost race", storeOf(lost), map[string]int64{"acquire.ok": 1, "try_lock.contended": 1}},
		{"a failed lock query", storeOf(refused), map[string]int64{"acquire.ok": 1, "try_lock.error": 1}},
		{"a failed pool acquire", &store{err: errors.New("pool exhausted"), acquired: newSignal()}, map[string]int64{"acquire.error": 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spans := recordSpans(t)
			synctest.Test(t, func(t *testing.T) {
				metrics := telemetry.NewRegistry()

				runOneTick(t, tc.store, func(d *leader.Deps) { d.Metrics = metrics })

				checkLockCalls(t, spans, metrics, tc.calls)
			})
		})
	}
}

func checkLockCalls(t *testing.T, spans *tracetest.SpanRecorder, metrics *telemetry.Registry, want map[string]int64) {
	t.Helper()
	if got := metrics.LabeledCounter("leader_lock_calls_total").Values(); !maps.Equal(got, want) {
		t.Errorf("lock calls by result = %v, want %v", got, want)
	}
	ended := map[string]int64{}
	for _, span := range spans.Ended() {
		ended[span.Name()]++
	}
	for call, n := range want {
		name, _, _ := strings.Cut(call, ".")
		if ended["leader.lock."+name] != n {
			t.Errorf("spans = %v, want %d leader.lock.%s", ended, n, name)
		}
		if timed := metrics.Histogram("leader_lock_"+name+"_ms", nil).Snapshot().Count; timed != uint64(n) {
			t.Errorf("leader_lock_%s_ms timed %d calls, want %d", name, timed, n)
		}
	}
}

func TestElection_LockQueryFailureIsLoggedAndCounted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		conn := newSession()
		conn.lockErr = errors.New("connection reset by peer")

		e := runOneTick(t, storeOf(conn), logTo)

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
	})
}

type hungStore struct{ acquiring *signal }

func (s *hungStore) acquire(ctx context.Context, _ leader.LockKey) (leader.LockSession, error) {
	s.acquiring.fire()
	<-ctx.Done()
	return nil, ctx.Err()
}

func (s *hungStore) locks() leader.LockStore { return acquireFunc(s.acquire) }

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
			synctest.Test(t, func(t *testing.T) {
				logged, logTo := captureWarnings()
				e := newElection(t, hung.locks, singleTick, logTo)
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
		})
	}
}

func TestElection_AnAcquireCutByItsDeadlineIsCountedAndWarned(t *testing.T) {
	for _, hung := range hungAcquires() {
		t.Run(hung.stage, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				logged, logTo := captureWarnings()
				e := startElection(t, hung.locks, fastInterval, logTo)

				time.Sleep(fastInterval)
				synctest.Wait()
				if !strings.Contains(logged.String(), "leader.acquire_failed") {
					t.Fatalf("no warning one interval into an acquire that hangs, got: %q", logged.String())
				}
				if got := logged.String(); !strings.Contains(got, "stage="+hung.stage) || !strings.Contains(got, "deadline exceeded") {
					t.Errorf("an acquire cut by its deadline was not warned with stage %s and the deadline, got: %q", hung.stage, got)
				}
				if c := e.Counters(); c.Failures < 1 {
					t.Errorf("counters = %+v, want the acquire its deadline cut counted as a failure", c)
				}
			})
		})
	}
}

func TestElection_LostRaceIsCountedWithoutWarning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		conn := newSession()
		conn.lockLost = true

		e := runOneTick(t, storeOf(conn), logTo)

		if logged.String() != "" {
			t.Errorf("losing the race to another instance warned, got: %q", logged.String())
		}
		if c := e.Counters(); c.Attempts != 1 || c.Contended != 1 || c.Failures != 0 || c.Wins != 0 {
			t.Errorf("counters = %+v, want the lost race counted as contention, not as a failure", c)
		}
		if _, _, released, _ := conn.state(); !released {
			t.Error("the connection was not returned to the pool after losing the race")
		}
	})
}

type budgetKey struct{}

func TestElection_ShutdownReleaseKeepsItsFullBudgetAndTheCallersValues(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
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
	})
}

var manualStart = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

func TestElection_AnOperationDeadlineRunsOnTheClockItIsHanded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		manual := clocktest.NewManual(manualStart)
		logged, logTo := captureWarnings()
		e := startElection(t, acquireFunc(hangingStore{}.acquire), time.Hour, logTo, onClock(manual))
		synctest.Wait()

		manual.Advance(time.Hour)
		synctest.Wait()

		if c := e.Counters(); c.Failures != 1 || !strings.Contains(logged.String(), "deadline exceeded") {
			t.Fatalf("after the handed clock moved one interval: counters %+v, log %q, want the hung acquire cut and warned", c, logged.String())
		}
	})
}

func TestElection_ShutdownReleaseBudgetRunsOnTheClockItIsHanded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		manual := clocktest.NewManual(manualStart)
		conn := newSession()
		conn.now = manual.Func()
		e := newElection(t, storeOf(conn).locks(), time.Hour, onClock(manual))
		e.Start(t.Context())
		conn.locked.wait(t, 2*time.Second, "winning the lock")

		e.Shutdown(t.Context())

		conn.mu.Lock()
		budget := conn.unlockBudget
		conn.mu.Unlock()
		if budget != 5*time.Second {
			t.Fatalf("release budget on the handed clock = %v, want exactly the 5s shutdownReleaseBudget", budget)
		}
	})
}

func TestElection_ShutdownReleasesLockWithFreshDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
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
	})
}

func TestElection_VerifyDoesNotFreezeOnStuckPing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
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
	})
}

func TestElection_AHungUnlockAfterALostHoldDoesNotFreezeTheLoop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := newSession()
		conn.unlockWaitsForDeadline = true
		e := startLeader(t, storeOf(conn).locks(), databaseInterval)
		attemptsWhileLeading := e.Counters().Attempts

		conn.fail(errors.New("session terminated"))

		time.Sleep(3 * databaseInterval)
		synctest.Wait()
		if got := e.Counters().Attempts; got <= attemptsWhileLeading {
			t.Fatalf("attempts = %d three intervals after the unlock hung, want more than the %d made while leading", got, attemptsWhileLeading)
		}
		if !conn.wasDiscarded() {
			t.Error("the connection whose unlock ran out of time was not closed")
		}
	})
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

func (c *blockingPingConn) TryLock(context.Context) (bool, error) { return true, nil }

func (c *blockingPingConn) Ping(context.Context) error {
	c.setMidPing(true)
	defer c.setMidPing(false)
	c.pinging.fire()
	<-c.unblock
	return nil
}

func (c *blockingPingConn) Unlock(context.Context) error {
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

		waitFor(t, returned, shutdownLoopBudget, "Shutdown returning after the in-flight verify finished")
		if conn.usedWhilePinging() {
			t.Fatal("the held connection went back to the pool while verify's Ping still owned it")
		}
		if !conn.releasedLock() {
			t.Fatal("shutdown left the advisory lock held although the loop had finished")
		}
	})
}

type lateStore struct {
	conn      leader.LockSession
	acquiring *signal
	unblock   chan struct{}
}

func (s *lateStore) acquire(context.Context, leader.LockKey) (leader.LockSession, error) {
	s.acquiring.fire()
	<-s.unblock
	return s.conn, nil
}

func (s *lateStore) locks() leader.LockStore { return acquireFunc(s.acquire) }

func TestElection_ShutdownReleasesALockWonWhileItWasRunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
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
	})
}

func TestElection_ShutdownKeepsTheLockWhenTheLoopNeverStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		conn := newBlockingPingConn()
		t.Cleanup(func() { close(conn.unblock) })
		e := newElection(t, storeOf(conn).locks(), fastInterval, logTo)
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
		if !strings.Contains(logged.String(), "leader.release_skipped") || !strings.Contains(logged.String(), "duration_ms=2000") {
			t.Errorf("a retained lock was not reported to operators with the 2000ms it waited, got: %q", logged.String())
		}
	})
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
	synctest.Test(t, func(t *testing.T) {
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
	})
}

func jsonRecord(t *testing.T, lines, event string) map[string]any {
	t.Helper()
	for line := range strings.Lines(lines) {
		decoder := json.NewDecoder(strings.NewReader(line))
		decoder.UseNumber()
		var record map[string]any
		if err := decoder.Decode(&record); err != nil {
			t.Fatalf("a log line is not JSON (%v): %q", err, line)
		}
		if record["msg"] == event {
			return record
		}
	}
	t.Fatalf("no %s record in %q", event, lines)
	return nil
}

func TestElection_SettleWindowOutlastsPredecessorDetection(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged := &logging.Capture{}
		logger := slog.New(slog.NewJSONHandler(logged, &slog.HandlerOptions{Level: slog.LevelInfo}))
		e := newElection(t, storeOf(newSession()).locks(), fastInterval, func(d *leader.Deps) { d.Logger = logger })
		e.Start(t.Context())
		if !awaitLeader(t, e, 5*time.Second) {
			t.Fatal("election never settled into leadership")
		}
		e.Shutdown(t.Context())

		won := jsonRecord(t, logged.String(), "leader.lock_won")
		if won["key"] != json.Number("8246113907441099") {
			t.Errorf("the leader.lock_won record names key %v, want the election's lock key 8246113907441099", won["key"])
		}
		settleMs, ok := won["settle_ms"].(json.Number)
		settle, err := settleMs.Int64()
		if detection := predecessorDetectionIntervals * fastInterval; !ok || err != nil || time.Duration(settle)*time.Millisecond <= detection {
			t.Fatalf("settle_ms = %v (%v), want a number of milliseconds longer than the predecessor's %v detection window", won["settle_ms"], err, detection)
		}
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
			synctest.Test(t, func(t *testing.T) {
				logged, logTo := captureWarnings()
				conn := newSession()
				e := newElection(t, storeOf(conn).locks(), fastInterval, logTo)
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
		})
	}
}

func TestElection_ShutdownDuringVerifyReleasesLockWithoutLostWarning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const interval = 500 * time.Millisecond
		warnings, logTo := captureWarnings()
		conn := newSession()
		conn.pingWaitsForDeadline = true
		e := newElection(t, storeOf(conn).locks(), interval, logTo)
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
	})
}

func TestElection_FailedUnlockIsLogged(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		conn := newSession()
		conn.unlockErr = errors.New("unlock refused")

		runOneTick(t, storeOf(conn), logTo)

		if !strings.Contains(logged.String(), "leader.unlock_failed") || !strings.Contains(logged.String(), "unlock refused") {
			t.Errorf("a failed unlock at shutdown was not warned with its cause, got: %q", logged.String())
		}
	})
}

func TestElection_FailedUnlockKeepsTheConnectionOutOfThePool(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := newSession()
		conn.unlockErr = errors.New("unlock refused")

		runOneTick(t, storeOf(conn))

		if _, _, released, _ := conn.state(); released {
			t.Fatal("a connection whose unlock failed went back to the pool, where it may still hold the lock")
		}
		if !conn.wasDiscarded() {
			t.Fatal("a connection whose unlock failed was not closed, so its session may keep the lock")
		}
	})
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

func TestElection_ShutdownStopsTheTickerAndEveryDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ticker := &fakeTicker{}
		conn := newSession()
		manual := clocktest.NewManual(manualStart)
		e := newElection(t, storeOf(conn).locks(), fastInterval, onClock(manual), func(d *leader.Deps) { d.NewTicker = ticker.start })
		e.Start(t.Context())
		conn.locked.wait(t, 2*time.Second, "the first lock attempt")

		e.Shutdown(t.Context())

		if !ticker.wasStopped() {
			t.Error("shutdown left the election's ticker running")
		}
		if left := manual.Sleeping(); left != 0 {
			t.Errorf("shutdown left %d deadlines running on the clock, want none", left)
		}
	})
}

func spentAtOnce(ctx context.Context, _ time.Duration, cause error) (context.Context, context.CancelFunc) {
	if cause == nil {
		cause = context.DeadlineExceeded
	}
	spent, cancel := context.WithCancelCause(ctx)
	cancel(cause)
	return spent, func() {}
}

func TestElection_RegainsLeadershipAfterALostHold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := newSession()
		e := startLeader(t, storeOf(conn).locks(), fastInterval)
		conn.fail(errors.New("session terminated"))
		conn.releasedAt.wait(t, 2*time.Second, "releasing the dead session")

		conn.heal()

		if !awaitLeader(t, e, 5*time.Second) || !isLeader(t, e) {
			t.Fatal("no second term after the lock was free again")
		}
		if c := e.Counters(); c.Wins != 2 || c.HoldsLost != 1 || c.TermEnds != 1 {
			t.Fatalf("counters = %+v, want a second win after one lost hold that ended one term", c)
		}
	})
}

func TestElection_AwaitWaitsForTheNextTermOnceATermHasEnded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conn := newSession()
		e := startLeader(t, storeOf(conn).locks(), fastInterval)
		conn.fail(errors.New("session terminated"))
		conn.releasedAt.wait(t, 2*time.Second, "releasing the dead session")

		if awaitLeader(t, e, time.Second) {
			t.Fatal("Await said leader after the term ended, while LeaderContext refuses")
		}
		conn.heal()
		if !awaitLeader(t, e, 5*time.Second) {
			t.Fatal("Await did not see the second term")
		}
	})
}

func TestElection_StartTwiceStillReleasesTheLockAtShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		conn := newSession()
		e := newElection(t, storeOf(conn).locks(), singleTick, logTo)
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
	})
}

func TestElection_StartAfterShutdownStartsNoLoop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		conn := newSession()
		e := newElection(t, storeOf(conn).locks(), singleTick, logTo)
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
	})
}

type hangingStore struct{}

func (hangingStore) acquire(ctx context.Context, _ leader.LockKey) (leader.LockSession, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestElection_PoolFailureIsLoggedAndCounted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()

		e := runOneTick(t, &store{err: errors.New("pool exhausted"), acquired: newSignal()}, logTo)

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
	})
}

func TestElection_StuckAcquireIsCutAtTheIntervalAndCounted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		e := startElection(t, acquireFunc(hangingStore{}.acquire), fastInterval, logTo)

		time.Sleep(fastInterval)
		synctest.Wait()
		if c := e.Counters(); c.Failures != 1 || !strings.Contains(logged.String(), "leader.acquire_failed") {
			t.Fatalf("one interval into a hung pool acquire: counters %+v, log %q, want it cut, counted and warned", c, logged.String())
		}

		if !strings.Contains(logged.String(), "stage=pool_acquire") || !strings.Contains(logged.String(), "deadline exceeded") {
			t.Errorf("the cut acquire was not warned as a pool_acquire deadline, got: %q", logged.String())
		}
	})
}

func TestElection_LogsTheStartOfATermAsTermStartedNotAsAcquired(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureLogs(slog.LevelInfo)
		e := startElection(t, storeOf(newSession()).locks(), fastInterval, logTo)
		if !awaitLeader(t, e, 5*time.Second) {
			t.Fatal("election never settled into leadership")
		}

		synctest.Wait()

		if !strings.Contains(logged.String(), "msg=leader.term_started key=8246113907441099") || strings.Contains(logged.String(), "msg=leader.acquired") {
			t.Errorf("the start of the term was logged as %q, want leader.term_started with the key, since leader.lock_won already names the win", logged.String())
		}
	})
}
