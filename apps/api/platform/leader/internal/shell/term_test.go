package shell_test

import (
	"altune/api/platform/leader"
	"altune/api/platform/leader/leadertest"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/dbtest"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestElection_SessionDeathCancelsInFlightLeaderContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		e := startLeader(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))
		jobCtx, release, ok := e.LeaderContext(t.Context())
		if !ok {
			t.Fatal("settled leader was refused a LeaderContext")
		}
		defer release()

		session.fail(errors.New("session terminated"))

		waitFor(t, jobCtx.Done(), "the end of the in-flight job context after the loss of leadership")
		if cause := context.Cause(jobCtx); !errors.Is(cause, leadertest.ErrLeadershipLost) {
			t.Fatalf("job context cause = %v, want ErrLeadershipLost", cause)
		}
		if _, _, ok := e.LeaderContext(t.Context()); ok {
			t.Fatal("a LeaderContext was issued after the term ended")
		}
	})
}

func TestElection_ReleasedLeaderContextEndsOnlyThatJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := startLeader(t, leadertest.Deps(storeOf(newSession()).locks(), every(fastInterval)))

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
	})
}

func TestElection_ReleasingALeaderContextTwiceOrAfterItsTermEndedEndsNoOtherContext(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		e := startLeader(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))
		_, releaseTwice, _ := e.LeaderContext(t.Context())
		lastTermCtx, releaseLate, _ := e.LeaderContext(t.Context())
		releaseTwice()
		releaseTwice()
		session.fail(errors.New("session terminated"))
		waitFor(t, lastTermCtx.Done(), "the end of the term")
		session.heal()
		if !awaitLeader(t, e, 5*time.Second) {
			t.Fatal("no second term after the lock was free again")
		}
		nextTermCtx, releaseNext, ok := e.LeaderContext(t.Context())
		if !ok {
			t.Fatal("the second term refused a LeaderContext")
		}
		defer releaseNext()

		releaseLate()
		releaseLate()
		releaseTwice()

		if cause := context.Cause(lastTermCtx); !errors.Is(cause, leadertest.ErrLeadershipLost) {
			t.Errorf("a release after the term ended changed its cause to %v, want ErrLeadershipLost", cause)
		}
		if nextTermCtx.Err() != nil {
			t.Errorf("releasing contexts of the last term twice ended a context of the next term: %v", context.Cause(nextTermCtx))
		}
	})
}

func heapInUse() uint64 {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

func TestElection_ReleasedLeaderContextsLeaveNothingHeldForTheTerm(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const contexts = 50_000
		const allowedGrowth = 1 << 20
		e := startLeader(t, leadertest.Deps(storeOf(newSession()).locks(), every(fastInterval)))
		before := heapInUse()

		for range contexts {
			_, release, ok := e.LeaderContext(t.Context())
			if !ok {
				t.Fatal("a settled leader was refused a LeaderContext")
			}
			release()
		}

		if grown := int64(heapInUse()) - int64(before); grown > allowedGrowth {
			t.Fatalf("issuing and releasing %d leader contexts left %d bytes held by the term, want at most %d", contexts, grown, allowedGrowth)
		}
	})
}

func TestElection_ARefusedLeaderContextIsAlreadyEndedAndSafeToRelease(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		standbySession := newSession()
		standbySession.lockLost = true
		standby := startElection(t, leadertest.Deps(storeOf(standbySession).locks(), every(fastInterval)))

		ctx, release, ok := standby.LeaderContext(t.Context())

		if ok {
			t.Fatal("a standby was handed a LeaderContext")
		}
		if ctx == nil || release == nil {
			t.Fatalf("a refused LeaderContext handed out ctx %v and release %v, want an ended context and a release that can be called", ctx, release)
		}
		release()
		if ctx.Err() == nil {
			t.Fatal("a refused LeaderContext is live, so a caller that skips ok would run as leader")
		}
	})
}

type issuedContext struct {
	cause   func() error
	release context.CancelFunc
}

const keptByEach = 64

func issueUntil(e *leader.Election, parent context.Context, stop <-chan struct{}) []issuedContext {
	var last []issuedContext
	for {
		select {
		case <-stop:
			return last
		default:
		}
		ctx, release, ok := e.LeaderContext(parent)
		if !ok {
			continue
		}
		if len(last) == keptByEach {
			last[0].release()
			last = last[1:]
		}
		last = append(last, issuedContext{cause: func() error { return context.Cause(ctx) }, release: release})
	}
}

const manualInterval = time.Hour

type handTicked struct {
	manual *clocktest.Manual
	ticks  chan time.Time
}

func (h handTicked) tickAfter(d time.Duration) {
	h.manual.Advance(d)
	h.ticks <- h.manual.Now()
}

func startOnAManualClock(t *testing.T, locks leader.LockStore) (*leader.Election, handTicked) {
	t.Helper()
	hand := handTicked{manual: clocktest.NewManual(manualStart), ticks: make(chan time.Time)}
	handTicker := func(time.Duration) (<-chan time.Time, func()) { return hand.ticks, func() {} }
	e := newElection(t, leadertest.Deps(locks, every(manualInterval), onClock(hand.manual), func(d *leader.Deps) { d.NewTicker = handTicker }))
	e.Start(t.Context())
	t.Cleanup(func() { e.Shutdown(timingtest.CleanupContext(t)) })
	hand.tickAfter(0)
	return e, hand
}

func TestElection_LeaderContextsIssuedWhileTheTermEndsAreAllEnded(t *testing.T) {
	const callers = 8
	session := newSession()
	e, hand := startOnAManualClock(t, storeOf(session).locks())
	hand.tickAfter(3 * manualInterval)
	hand.tickAfter(0)
	if !isLeader(t, e) {
		t.Fatal("election never settled into leadership")
	}
	stop := make(chan struct{})
	kept := make(chan []issuedContext, callers)
	for range callers {
		go func() { kept <- issueUntil(e, t.Context(), stop) }()
	}

	session.fail(errors.New("session terminated"))
	hand.tickAfter(manualInterval)
	hand.tickAfter(0)
	close(stop)
	if _, _, released, _ := session.state(); !released && !session.wasDiscarded() {
		t.Fatal("the dead session was not handed back after the verify that found it")
	}

	var all []issuedContext
	for range callers {
		all = append(all, <-kept...)
	}
	for _, issued := range all {
		if cause := issued.cause(); !errors.Is(cause, leadertest.ErrLeadershipLost) {
			t.Errorf("a leader context issued while the term ended has cause %v, want ErrLeadershipLost", cause)
		}
	}
	for _, issued := range all {
		issued.release()
	}
}

func TestElection_ShutdownCancelsIssuedLeaderContexts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := newElection(t, leadertest.Deps(storeOf(newSession()).locks(), every(fastInterval)))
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

		if cause := context.Cause(jobCtx); !errors.Is(cause, leadertest.ErrLeadershipLost) {
			t.Fatalf("job context cause after shutdown = %v, want ErrLeadershipLost", cause)
		}
	})
}

func TestElection_SessionKilledMidJob_StaleWriteNotApplied(t *testing.T) {
	admin := dbtest.Pool(t)
	ctx := t.Context()
	mustExec(t, admin, "create table if not exists leader_fencing_1016 (writer text not null)")
	mustExec(t, admin, "truncate leader_fencing_1016")
	t.Cleanup(func() {
		_, _ = admin.Exec(timingtest.CleanupContextOf(ctx, t), "drop table if exists leader_fencing_1016")
	})

	a := startLeader(t, leadertest.Deps(winOnlyOnce(databaseLocks(dbtest.Pool(t))), every(databaseInterval), ownKey(t)))
	staleCtx, releaseStale, ok := a.LeaderContext(ctx)
	if !ok {
		t.Fatal("leader A was refused a LeaderContext")
	}
	defer releaseStale()

	terminateLockHolder(t, admin)

	b := startOnDatabase(t, dbtest.Pool(t))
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
		  and ((classid::bigint << 32) | objid::bigint) = $1`, int64(databaseKey(t))).Scan(&killed)
	if err != nil || !killed {
		t.Fatalf("could not terminate the session that holds this run's lock (killed=%v): %v", killed, err)
	}
}

func winOnlyOnce(acquire acquireFunc) acquireFunc {
	var won atomic.Bool
	refuseOnceWon := func(ctx context.Context, key leader.LockKey) (leader.LockSession, error) {
		if won.Load() {
			return nil, errors.New("this instance may win the lock only once")
		}
		return acquire(ctx, key)
	}
	return watchTries(refuseOnceWon, func(ok bool, err error) {
		if ok && err == nil {
			won.Store(true)
		}
	})
}
