package shell_test

import (
	"altune/api/platform/leader"
	"altune/api/platform/leader/leadertest"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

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

func every(interval time.Duration) func(*leader.Deps) {
	return func(d *leader.Deps) { d.Interval = interval }
}

func onClock(manual *clocktest.Manual) func(*leader.Deps) {
	return func(d *leader.Deps) {
		d.Now, d.NewTicker, d.Timeout = manual.Func(), manual.Ticker(), manual.Timeout()
	}
}

func newElection(t *testing.T, d leader.Deps) *leader.Election {
	t.Helper()
	e, err := leader.New(d)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func startElection(t *testing.T, d leader.Deps) *leader.Election {
	t.Helper()
	e := newElection(t, d)
	e.Start(t.Context())
	t.Cleanup(func() { e.Shutdown(timingtest.CleanupContext(t)) })
	return e
}

func startLeader(t *testing.T, d leader.Deps) *leader.Election {
	t.Helper()
	e := startElection(t, d)
	if !awaitLeader(t, e, 5*time.Second) {
		t.Fatal("election never settled into leadership")
	}
	return e
}

func startOnDatabase(t *testing.T, pool *pgxpool.Pool) *leader.Election {
	t.Helper()
	return startElection(t, leadertest.Deps(databaseLocks(pool), every(databaseInterval), ownKey(t)))
}

func databaseKey(t *testing.T) leader.LockKey {
	return leader.LockKey(dbtest.LockKey(t))
}

func ownKey(t *testing.T) func(*leader.Deps) {
	return func(d *leader.Deps) { d.Key = databaseKey(t) }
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

func (s *signal) wait(t *testing.T, what string) {
	t.Helper()
	waitFor(t, s.ch, what)
}

const waitLimit = 10 * time.Second

func waitFor(t *testing.T, done <-chan struct{}, what string) {
	t.Helper()
	expired, stop := clock.NewTimer(waitLimit)
	defer stop()
	select {
	case <-done:
	case <-expired:
		t.Fatalf("%s did not happen within %v", what, waitLimit)
	}
}

type store struct {
	session  leader.LockSession
	err      error
	hangs    bool
	heldBack <-chan struct{}
	acquired *signal
}

func storeOf(session leader.LockSession) *store {
	return &store{session: session, acquired: newSignal()}
}

func failingStore(err error) *store {
	return &store{err: err, acquired: newSignal()}
}

func hungStore() *store {
	return &store{hangs: true, acquired: newSignal()}
}

func heldBackStore(session leader.LockSession, until <-chan struct{}) *store {
	return &store{session: session, heldBack: until, acquired: newSignal()}
}

func (s *store) acquire(ctx context.Context, _ leader.LockKey) (leader.LockSession, error) {
	s.acquired.fire()
	switch {
	case s.hangs:
		<-ctx.Done()
		return nil, ctx.Err()
	case s.err != nil:
		return nil, s.err
	case s.heldBack != nil:
		<-s.heldBack
	}
	return s.session, nil
}

func (s *store) locks() leader.LockStore { return acquireFunc(s.acquire) }

type sessionCalls struct{ unlocks, releases, discards int }

type fakeSession struct {
	mu                     sync.Mutex
	lockLost               bool
	lockErr                error
	pingErr                error
	pingWaitsForDeadline   bool
	pingHeldUntil          chan struct{}
	lockWaitsForDeadline   bool
	unlockWaitsForDeadline bool
	unlockCtxErr           error
	unlockErr              error
	unlockDeadline         time.Time
	unlockValue            any
	calls                  sessionCalls
	unlocked               bool

	locked     *signal
	pinged     *signal
	releasedAt *signal
}

func newSession() *fakeSession {
	return &fakeSession{locked: newSignal(), pinged: newSignal(), releasedAt: newSignal()}
}

func (s *fakeSession) TryLock(ctx context.Context) (bool, error) {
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

func (s *fakeSession) Ping(ctx context.Context) error {
	s.pinged.fire()
	s.mu.Lock()
	waits, held, err := s.pingWaitsForDeadline, s.pingHeldUntil, s.pingErr
	s.mu.Unlock()
	if held != nil {
		<-held
	}
	if waits {
		<-ctx.Done()
		return ctx.Err()
	}
	return err
}

func (s *fakeSession) Unlock(ctx context.Context) error {
	s.mu.Lock()
	waits := s.unlockWaitsForDeadline
	s.mu.Unlock()
	if waits {
		<-ctx.Done()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls.unlocks++
	if deadline, ok := ctx.Deadline(); ok {
		s.unlockDeadline = deadline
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

func (s *fakeSession) Release() {
	s.mu.Lock()
	s.calls.releases++
	s.mu.Unlock()
	s.releasedAt.fire()
}

func (s *fakeSession) Discard(context.Context) error {
	s.mu.Lock()
	s.calls.discards++
	s.mu.Unlock()
	s.releasedAt.fire()
	return nil
}

func (s *fakeSession) wasReleased() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls.releases > 0
}

func (s *fakeSession) wasDiscarded() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls.discards > 0
}

func (s *fakeSession) fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pingErr = err
	s.lockLost = true
}

func (s *fakeSession) hang() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pingWaitsForDeadline = true
	s.lockLost = true
}

func (s *fakeSession) heal() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pingErr = nil
	s.lockLost = false
}

func (s *fakeSession) state() (unlockAttempted, unlocked, released bool, unlockCtxErr error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls.unlocks > 0, s.unlocked, s.calls.releases > 0, s.unlockCtxErr
}

func (s *fakeSession) callsMade() sessionCalls {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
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
	d := leadertest.Deps(s.locks(), changes...)
	d.Interval = singleTick
	e := newElection(t, d)
	e.Start(t.Context())
	s.acquired.wait(t, "the first lock attempt")
	synctest.Wait()
	e.Shutdown(t.Context())
	return e
}

type acquireCase struct {
	name    string
	session *fakeSession
	store   *store
	event   string
	stage   string
	cause   string
	failed  string
	calls   map[string]int64
}

func acquireCases() []acquireCase {
	won, lost, refused := newSession(), newSession(), newSession()
	lost.lockLost = true
	refused.lockErr = errors.New("connection reset by peer")
	return []acquireCase{
		{name: "a win held until shutdown", session: won, store: storeOf(won), event: "leader.lock_won", calls: map[string]int64{"acquire.ok": 1, "try_lock.ok": 1, "unlock.ok": 1}},
		{name: "a lost race", session: lost, store: storeOf(lost), event: "leader.lock_contended", calls: map[string]int64{"acquire.ok": 1, "try_lock.contended": 1}},
		{name: "a failed lock query", session: refused, store: storeOf(refused), event: "leader.acquire_failed", stage: "advisory_lock", cause: "connection reset by peer", failed: "try_lock", calls: map[string]int64{"acquire.ok": 1, "try_lock.error": 1}},
		{name: "a failed pool acquire", store: failingStore(errors.New("pool exhausted")), event: "leader.acquire_failed", stage: "pool_acquire", cause: "pool exhausted", failed: "acquire", calls: map[string]int64{"acquire.error": 1}},
	}
}

func acquireErrors() []acquireCase {
	var errs []acquireCase
	for _, c := range acquireCases() {
		if c.stage != "" {
			errs = append(errs, c)
		}
	}
	return errs
}

func TestElection_OnlyOneInstanceWins(t *testing.T) {
	pool := dbtest.Pool(t)

	first := startOnDatabase(t, pool)
	if !awaitLeader(t, first, 5*time.Second) {
		t.Fatal("first election never acquired the lock")
	}

	lost := newTally(func(lost, _ int) bool { return lost >= settleSpanningAttempts })
	second := startElection(t, leadertest.Deps(watchTries(databaseLocks(pool), lost.add), every(databaseInterval), ownKey(t)))
	lost.enough.wait(t, fmt.Sprintf("%d lost lock attempts by the second election", settleSpanningAttempts))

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

	outgoing := newElection(t, leadertest.Deps(databaseLocks(pool), every(databaseInterval), ownKey(t)))
	outgoing.Start(ctx)
	t.Cleanup(func() { outgoing.Shutdown(timingtest.CleanupContext(t)) })
	if !awaitLeader(t, outgoing, 5*time.Second) {
		t.Fatal("outgoing election never acquired the lock")
	}

	incoming := startOnDatabase(t, pool)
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
	holder := startOnDatabase(t, dbtest.Pool(t))
	if !awaitLeader(t, holder, 5*time.Second) {
		t.Fatal("the holder never acquired the lock")
	}
	small, err := database.NewPool(t.Context(), dbtest.DatabaseURL(t), poolSize)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeWithin(t, small, 5*time.Second) })
	tries := newTally(func(lost, failed int) bool { return lost > poolSize && failed > poolSize })
	contender := startElection(t, leadertest.Deps(watchTries(failFirstLockQueries(poolSize+1, databaseLocks(small)), tries.add), every(databaseInterval), ownKey(t)))

	tries.enough.wait(t, "more failed and lost lock attempts than the pool holds")
	holder.Shutdown(t.Context())

	if !awaitLeader(t, contender, 5*time.Second) {
		t.Fatalf("after %+v the contender never won the freed lock: its pool of %d ran out of connections", contender.Counters(), poolSize)
	}
}

func TestElection_AwaitUnblocksOnAcquire(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := startElection(t, leadertest.Deps(storeOf(newSession()).locks(), every(fastInterval)))

		if !awaitLeader(t, e, 5*time.Second) {
			t.Fatal("Await did not unblock after the lock was acquired")
		}
	})
}

func TestElection_AwaitReturnsFalseWhenNeverLeader(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		standbySession := newSession()
		standbySession.lockLost = true
		standby := startElection(t, leadertest.Deps(storeOf(standbySession).locks(), every(fastInterval)))

		if awaitLeader(t, standby, 200*time.Millisecond) {
			t.Fatal("Await reported leadership the standby never held")
		}
	})
}

func TestElection_ShutdownWithoutStartReturnsAtOnceWithoutWarning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		session := newSession()
		s := storeOf(session)
		e := newElection(t, leadertest.Deps(s.locks(), every(singleTick), logTo, func(d *leader.Deps) { d.Timeout = spentAtOnce }))

		e.Shutdown(t.Context())

		if strings.Contains(logged.String(), "leader.release_skipped") {
			t.Errorf("Shutdown without Start warned, got: %q", logged.String())
		}
		if attempted, unlocked, released, _ := session.state(); attempted || unlocked || released || session.wasDiscarded() {
			t.Error("Shutdown without Start touched a session")
		}
		if c := e.Counters(); c != (leader.Counters{}) {
			t.Errorf("counters = %+v after Shutdown without Start, want all zero", c)
		}
	})
}

func TestElection_LogsTheLockKeyUnderANameTheSharedRedactionKeeps(t *testing.T) {
	for _, tc := range acquireCases() {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				logged := &logging.Capture{}
				logger := slog.New(slog.NewJSONHandler(logged, &slog.HandlerOptions{Level: slog.LevelDebug}))

				runOneTick(t, tc.store, func(d *leader.Deps) { d.Logger = logger })

				checkLockKeyKept(t, logged.String(), tc.event)
			})
		})
	}
}

func checkLockKeyKept(t *testing.T, lines, event string) {
	t.Helper()
	for line := range strings.Lines(lines) {
		var record map[string]any
		if err := json.Unmarshal([]byte(line), &record); err != nil || record[slog.MessageKey] != event {
			continue
		}
		for name, value := range record {
			if value == float64(leadertest.Key) && !redact.IsSecretKey(name) {
				return
			}
		}
		t.Fatalf("%s carries the lock key %d under no name the shared redaction keeps: %s", event, leadertest.Key, line)
	}
	t.Fatalf("no %s line was logged, got: %q", event, lines)
}

func TestElection_LogsToTheLoggerItIsHandedAndNotToTheDefault(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first, logToFirst := captureWarnings()
		second, logToSecond := captureWarnings()

		runOneTick(t, failingStore(errors.New("first pool exhausted")), logToFirst)
		runOneTick(t, failingStore(errors.New("second pool exhausted")), logToSecond)

		if got := strings.Count(first.String(), "leader.acquire_failed"); got != 1 || !strings.Contains(first.String(), "first pool exhausted") {
			t.Errorf("the first election's logger got %d acquire warnings, want its 1, got: %q", got, first.String())
		}
		if strings.Contains(second.String(), "first pool exhausted") || !strings.Contains(second.String(), "second pool exhausted") {
			t.Errorf("the second election's logger did not get only its own warning, got: %q", second.String())
		}
	})
}

func TestElection_AFailedAcquireIsWarnedWithItsStageAndCauseAndCounted(t *testing.T) {
	for _, tc := range acquireErrors() {
		t.Run(tc.stage, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				logged, logTo := captureWarnings()

				e := runOneTick(t, tc.store, logTo)

				checkAcquireWarning(t, logged.String(), tc)
				if got, want := e.Counters(), (leader.Counters{Attempts: 1, Failures: 1}); got != want {
					t.Errorf("counters = %+v, want %+v: one attempt counted as a failure, not as contention", got, want)
				}
				if tc.session != nil && !tc.session.wasReleased() {
					t.Error("the session was not handed back to the pool after the lock query failed")
				}
			})
		})
	}
}

func checkAcquireWarning(t *testing.T, logged string, tc acquireCase) {
	t.Helper()
	for _, part := range []string{"leader.acquire_failed", "stage=" + tc.stage, tc.cause, "lock_key=8246113907441099"} {
		if !strings.Contains(logged, part) {
			t.Errorf("the acquire warning does not hold %q, got: %q", part, logged)
		}
	}
}

type hungAcquire struct {
	stage   string
	locks   leader.LockStore
	started *signal
}

func hungAcquires() []hungAcquire {
	pool := hungStore()
	session := newSession()
	session.lockWaitsForDeadline = true
	return []hungAcquire{
		{stage: "pool_acquire", locks: pool.locks(), started: pool.acquired},
		{stage: "advisory_lock", locks: storeOf(session).locks(), started: session.locked},
	}
}

func TestElection_ShutdownDuringAHungAcquireIsNeitherCountedNorWarned(t *testing.T) {
	for _, hung := range hungAcquires() {
		t.Run(hung.stage, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				logged, logTo := captureWarnings()
				e := newElection(t, leadertest.Deps(hung.locks, every(singleTick), logTo))
				e.Start(t.Context())
				hung.started.wait(t, "the hung lock attempt")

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
				e := startElection(t, leadertest.Deps(hung.locks, every(fastInterval), logTo))

				time.Sleep(fastInterval)
				synctest.Wait()
				if !strings.Contains(logged.String(), "leader.acquire_failed") {
					t.Fatalf("no warning one interval into an acquire that hangs, got: %q", logged.String())
				}
				if got := logged.String(); !strings.Contains(got, "stage="+hung.stage) || !strings.Contains(got, "deadline exceeded") {
					t.Errorf("an acquire cut by its deadline was not warned with stage %s and the deadline, got: %q", hung.stage, got)
				}
				if c := e.Counters(); c.Failures != 1 {
					t.Errorf("counters = %+v, want Failures 1: the acquire its deadline cut, counted once", c)
				}
			})
		})
	}
}

func TestElection_LostRaceIsCountedWithoutWarning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		session := newSession()
		session.lockLost = true

		e := runOneTick(t, storeOf(session), logTo)

		if logged.String() != "" {
			t.Errorf("losing the race to another instance warned, got: %q", logged.String())
		}
		if c := e.Counters(); c.Attempts != 1 || c.Contended != 1 || c.Failures != 0 || c.Wins != 0 {
			t.Errorf("counters = %+v, want the lost race counted as contention, not as a failure", c)
		}
		if _, _, released, _ := session.state(); !released {
			t.Error("the session was not handed back to the pool after losing the race")
		}
	})
}

type budgetKey struct{}

func TestElection_ShutdownReleaseKeepsTheCallersValuesOnALiveContext(t *testing.T) {
	session := newSession()
	e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(singleTick)))
	e.Start(t.Context())
	session.locked.wait(t, "winning the lock")
	parent, cancel := context.WithCancel(context.WithValue(t.Context(), budgetKey{}, "caller"))
	cancel()

	e.Shutdown(parent)

	session.mu.Lock()
	value, unlockErr := session.unlockValue, session.unlockCtxErr
	session.mu.Unlock()
	if unlockErr != nil {
		t.Fatalf("release ran on an expired context: %v", unlockErr)
	}
	if value != "caller" {
		t.Fatalf("release context value = %v, want the caller's value", value)
	}
}

var manualStart = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

func TestElection_AnOperationDeadlineRunsOnTheClockItIsHanded(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		manual := clocktest.NewManual(manualStart)
		logged, logTo := captureWarnings()
		e := startElection(t, leadertest.Deps(hungStore().locks(), every(time.Hour), logTo, onClock(manual)))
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
		session := newSession()
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(time.Hour), onClock(manual)))
		e.Start(t.Context())
		session.locked.wait(t, "winning the lock")

		e.Shutdown(t.Context())

		session.mu.Lock()
		deadline := session.unlockDeadline
		session.mu.Unlock()
		if want := manualStart.Add(5 * time.Second); !deadline.Equal(want) {
			t.Fatalf("release deadline on the handed clock = %v, want %v: exactly the 5s shutdownReleaseBudget after shutdown began", deadline, want)
		}
	})
}

func TestElection_ShutdownReleasesLockWithFreshDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		s := storeOf(session)
		e := newElection(t, leadertest.Deps(s.locks(), every(singleTick)))
		e.Start(t.Context())
		session.locked.wait(t, "winning the lock")

		expired, cancel := context.WithCancel(t.Context())
		cancel()
		e.Shutdown(expired)

		attempted, unlocked, released, unlockErr := session.state()
		if !attempted {
			t.Fatal("shutdown never attempted to release the advisory lock")
		}
		if unlockErr != nil {
			t.Fatalf("unlock ran on an already-expired context: %v", unlockErr)
		}
		if !unlocked {
			t.Fatal("advisory lock not released before the session went back to the pool")
		}
		if !released {
			t.Fatal("the session was not handed back to the pool")
		}
	})
}

func TestElection_VerifyDoesNotFreezeOnStuckPing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		e := startLeader(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))

		session.hang()

		session.releasedAt.wait(t, "giving up on the unresponsive session")
		if isLeader(t, e) {
			t.Fatal("the election kept leadership despite an unresponsive session")
		}
		if got := e.Counters().HoldsLost; got != 1 {
			t.Fatalf("HoldsLost = %d, want 1", got)
		}
	})
}

func TestElection_AHungUnlockAfterALostHoldDoesNotFreezeTheLoop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		session.unlockWaitsForDeadline = true
		e := startLeader(t, leadertest.Deps(storeOf(session).locks(), every(databaseInterval)))
		attemptsWhileLeading := e.Counters().Attempts

		session.fail(errors.New("session terminated"))

		time.Sleep(3 * databaseInterval)
		synctest.Wait()
		if got := e.Counters().Attempts; got <= attemptsWhileLeading {
			t.Fatalf("attempts = %d three intervals after the unlock hung, want more than the %d made while leading", got, attemptsWhileLeading)
		}
		if !session.wasDiscarded() {
			t.Error("the session whose unlock ran out of time was not closed")
		}
	})
}

type blockingPingSession struct {
	pinging *signal
	unblock chan struct{}

	mu             sync.Mutex
	midPing        bool
	touchedMidPing bool
	unlocked       bool
	released       bool
}

func newBlockingPingSession() *blockingPingSession {
	return &blockingPingSession{pinging: newSignal(), unblock: make(chan struct{})}
}

func (s *blockingPingSession) TryLock(context.Context) (bool, error) { return true, nil }

func (s *blockingPingSession) Ping(context.Context) error {
	s.setMidPing(true)
	defer s.setMidPing(false)
	s.pinging.fire()
	<-s.unblock
	return nil
}

func (s *blockingPingSession) Unlock(context.Context) error {
	s.touch(&s.unlocked)
	return nil
}

func (s *blockingPingSession) Release() { s.touch(&s.released) }

func (s *blockingPingSession) Discard(context.Context) error {
	s.touch(&s.released)
	return nil
}

func (s *blockingPingSession) setMidPing(inFlight bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.midPing = inFlight
}

func (s *blockingPingSession) touch(call *bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	*call = true
	s.touchedMidPing = s.touchedMidPing || s.midPing
}

func (s *blockingPingSession) usedWhilePinging() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.touchedMidPing
}

func (s *blockingPingSession) releasedLock() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.unlocked && s.released
}

func (s *blockingPingSession) touchedAtAll() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.unlocked || s.released
}

func TestElection_ShutdownReleasesOnlyAfterInFlightVerifyFinishes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newBlockingPingSession()
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))
		e.Start(t.Context())
		session.pinging.wait(t, "the first verify ping")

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
		if session.usedWhilePinging() {
			t.Fatal("the held session went back to the pool while verify's Ping still owned it")
		}

		close(session.unblock)

		waitFor(t, returned, "Shutdown returning after the in-flight verify finished")
		if session.usedWhilePinging() {
			t.Fatal("the held session went back to the pool while verify's Ping still owned it")
		}
		if !session.releasedLock() {
			t.Fatal("shutdown left the advisory lock held although the loop had finished")
		}
	})
}

func TestElection_ShutdownReleasesALockWonWhileItWasRunning(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		unblock := make(chan struct{})
		late := heldBackStore(session, unblock)
		e := newElection(t, leadertest.Deps(late.locks(), every(fastInterval)))
		e.Start(t.Context())
		late.acquired.wait(t, "the first lock attempt")

		budget, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
		defer cancel()
		go func() { <-budget.Done(); close(unblock) }()
		e.Shutdown(budget)

		if _, unlocked, released, _ := session.state(); !unlocked || !released {
			t.Fatal("a lock won while shutdown was under way was left held, with no loop left to release it")
		}
	})
}

func TestElection_ShutdownKeepsTheLockWhenTheLoopNeverStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		session := newBlockingPingSession()
		t.Cleanup(func() { close(session.unblock) })
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval), logTo))
		e.Start(t.Context())
		session.pinging.wait(t, "the verify ping that wedges the loop")

		budget, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()
		start := clock.Now()
		e.Shutdown(budget)

		if waited := clock.Now().Sub(start); waited < shutdownLoopBudget {
			t.Fatalf("Shutdown gave up after %v, before the loop had its %v", waited, shutdownLoopBudget)
		}
		if session.touchedAtAll() {
			t.Fatal("shutdown released a session the loop goroutine may still be using")
		}
		if !strings.Contains(logged.String(), "leader.release_skipped") || !strings.Contains(logged.String(), "duration_ms=2000") {
			t.Errorf("a retained lock was not reported to operators with the 2000ms it waited, got: %q", logged.String())
		}
	})
}

func TestElection_ShutdownEndsWithinItsShutdownBudgetOnItsSlowestPath(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		held := make(chan struct{})
		session.pingHeldUntil = held
		session.unlockWaitsForDeadline = true
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(5*time.Second)))
		e.Start(t.Context())
		session.pinged.wait(t, "the verify ping that holds the loop")
		start := clock.Now()
		go func() {
			time.Sleep(shutdownLoopBudget - time.Nanosecond)
			close(held)
		}()

		e.Shutdown(t.Context())

		if took := clock.Now().Sub(start); took > leader.ShutdownBudget || session.callsMade().unlocks != 1 {
			t.Fatalf("Shutdown waited out a loop that stopped at the end of its wait and an unlock that used its whole budget in %v (unlocks %d), want one unlock within the %v ShutdownBudget", took, session.callsMade().unlocks, leader.ShutdownBudget)
		}
	})
}

func TestElection_ShutdownGivesAStuckLoopOnlyItsOwnBudgetWhateverTheCallerAllows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newBlockingPingSession()
		defer close(session.unblock)
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))
		e.Start(t.Context())
		session.pinging.wait(t, "the verify ping that wedges the loop")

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
		session := newSession()
		e := startElection(t, leadertest.Deps(storeOf(session).locks(), every(interval)))
		session.locked.wait(t, "winning the lock")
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
		e := newElection(t, leadertest.Deps(storeOf(newSession()).locks(), every(fastInterval), func(d *leader.Deps) { d.Logger = logger }))
		e.Start(t.Context())
		if !awaitLeader(t, e, 5*time.Second) {
			t.Fatal("election never settled into leadership")
		}
		e.Shutdown(t.Context())

		won := jsonRecord(t, logged.String(), "leader.lock_won")
		if won["lock_key"] != json.Number("8246113907441099") {
			t.Errorf("the leader.lock_won record names lock_key %v, want the election's lock key 8246113907441099", won["lock_key"])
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
				session := newSession()
				e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval), logTo))
				e.Start(t.Context())
				session.locked.wait(t, "winning the lock")
				if tc.settled && !awaitLeader(t, e, 5*time.Second) {
					t.Fatal("election never settled into leadership")
				}

				session.fail(errors.New("connection reset by peer"))
				session.releasedAt.wait(t, "releasing the failed session")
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
		session := newSession()
		session.pingWaitsForDeadline = true
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(interval), logTo))
		e.Start(t.Context())
		session.pinged.wait(t, "the first verify ping")

		e.Shutdown(t.Context())

		if _, unlocked, _, unlockErr := session.state(); !unlocked {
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
		session := newSession()
		session.unlockErr = errors.New("unlock refused")

		runOneTick(t, storeOf(session), logTo)

		if !strings.Contains(logged.String(), "leader.unlock_failed") || !strings.Contains(logged.String(), "unlock refused") {
			t.Errorf("a failed unlock at shutdown was not warned with its cause, got: %q", logged.String())
		}
	})
}

func TestElection_FailedUnlockKeepsTheConnectionOutOfThePool(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		session.unlockErr = errors.New("unlock refused")

		runOneTick(t, storeOf(session))

		if _, _, released, _ := session.state(); released {
			t.Fatal("a session whose unlock failed went back to the pool, where it may still hold the lock")
		}
		if !session.wasDiscarded() {
			t.Fatal("a session whose unlock failed was not closed, so it may keep the lock")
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
		session := newSession()
		manual := clocktest.NewManual(manualStart)
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval), onClock(manual), func(d *leader.Deps) { d.NewTicker = ticker.start }))
		e.Start(t.Context())
		session.locked.wait(t, "the first lock attempt")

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
		session := newSession()
		e := startLeader(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))
		session.fail(errors.New("session terminated"))
		session.releasedAt.wait(t, "releasing the dead session")

		session.heal()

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
		session := newSession()
		e := startLeader(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))
		session.fail(errors.New("session terminated"))
		session.releasedAt.wait(t, "releasing the dead session")

		if awaitLeader(t, e, time.Second) {
			t.Fatal("Await said leader after the term ended, while LeaderContext refuses")
		}
		session.heal()
		if !awaitLeader(t, e, 5*time.Second) {
			t.Fatal("Await did not see the second term")
		}
	})
}

func TestElection_StartTwiceStillReleasesTheLockAtShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		session := newSession()
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(singleTick), logTo))
		e.Start(t.Context())
		session.locked.wait(t, "winning the lock")

		e.Start(t.Context())
		e.Shutdown(t.Context())

		if _, unlocked, released, _ := session.state(); !unlocked || !released {
			t.Errorf("after a second Start, shutdown left the lock held: unlocked %v, released %v", unlocked, released)
		}
		if strings.Contains(logged.String(), "leader.release_skipped") {
			t.Errorf("a second Start made shutdown skip the release, got: %q", logged.String())
		}
	})
}

func TestElection_ASecondShutdownMakesNoSecondUnlockReleaseOrDiscard(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(singleTick)))
		e.Start(t.Context())
		session.locked.wait(t, "winning the lock")
		e.Shutdown(t.Context())

		e.Shutdown(t.Context())

		if got, want := session.callsMade(), (sessionCalls{unlocks: 1, releases: 1}); got != want {
			t.Errorf("after two Shutdowns the session saw %+v, want %+v: the second Shutdown must touch it no more", got, want)
		}
	})
}

func TestElection_WhenItsStartContextEndsTheTermEndsAndTheLockWaitsForShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))
		startCtx, stopServing := context.WithCancel(t.Context())
		e.Start(startCtx)
		if !awaitLeader(t, e, time.Minute) {
			t.Fatal("election never settled into leadership")
		}
		job, release, ok := e.LeaderContext(t.Context())
		if !ok {
			t.Fatal("the leader was refused a LeaderContext")
		}
		defer release()

		stopServing()
		synctest.Wait()

		if job.Err() == nil || !errors.Is(context.Cause(job), leadertest.ErrLeadershipLost) {
			t.Errorf("a job context still runs after the loop that verifies the lock stopped: err %v, cause %v", job.Err(), context.Cause(job))
		}
		if isLeader(t, e) {
			t.Error("LeaderContext is still granted after the loop that verifies the lock stopped")
		}
		if calls := session.callsMade(); calls.unlocks != 0 {
			t.Errorf("the lock was given back before Shutdown: %+v", calls)
		}
		e.Shutdown(t.Context())
		if calls := session.callsMade(); calls.unlocks != 1 || calls.releases != 1 {
			t.Errorf("Shutdown after the loop stopped made %+v, want one unlock and one release", calls)
		}
	})
}

func TestElection_StartAfterShutdownStartsNoLoop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureWarnings()
		session := newSession()
		e := newElection(t, leadertest.Deps(storeOf(session).locks(), every(singleTick), logTo))
		e.Start(t.Context())
		session.locked.wait(t, "winning the lock")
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

func TestElection_LogsTheStartOfATermAsTermStartedNotAsAcquired(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		logged, logTo := captureLogs(slog.LevelInfo)
		e := startElection(t, leadertest.Deps(storeOf(newSession()).locks(), every(fastInterval), logTo))
		if !awaitLeader(t, e, 5*time.Second) {
			t.Fatal("election never settled into leadership")
		}

		synctest.Wait()

		if !strings.Contains(logged.String(), "msg=leader.term_started lock_key=8246113907441099") || strings.Contains(logged.String(), "msg=leader.acquired") {
			t.Errorf("the start of the term was logged as %q, want leader.term_started with the key, since leader.lock_won already names the win", logged.String())
		}
	})
}
