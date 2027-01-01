package shell_test

import (
	"altune/api/platform/leader"
	"altune/api/platform/leader/leadertest"
	"altune/api/shared/dbtest"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"runtime"
	"sync"
	"testing"
	"testing/synctest"
	"time"
	"weak"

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

const heldContexts = 100

type parentMark struct{ _ [16]byte }

type parentMarkKey struct{}

func markedParent(base context.Context) (context.Context, weak.Pointer[parentMark]) {
	mark := &parentMark{}
	return context.WithValue(base, parentMarkKey{}, mark), weak.Make(mark)
}

func issueOn(t *testing.T, e *leader.Election, parent context.Context) context.CancelFunc {
	t.Helper()
	_, release, ok := e.LeaderContext(parent)
	if !ok {
		t.Fatal("a settled leader was refused a LeaderContext")
	}
	return release
}

func stillHeld(marks []weak.Pointer[parentMark]) int {
	runtime.GC()
	runtime.GC()
	held := 0
	for _, m := range marks {
		if m.Value() != nil {
			held++
		}
	}
	return held
}

func TestElection_ReleasedLeaderContextsLeaveNothingHeldForTheTerm(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := startLeader(t, leadertest.Deps(storeOf(newSession()).locks(), every(fastInterval)))
		marks := make([]weak.Pointer[parentMark], 0, heldContexts)
		for range heldContexts {
			parent, mark := markedParent(t.Context())
			issueOn(t, e, parent)()
			marks = append(marks, mark)
		}

		if held := stillHeld(marks); held != 0 {
			t.Fatalf("%d of %d released leader contexts are still held by the term", held, heldContexts)
		}
		runtime.KeepAlive(e)
	})
}

func TestElection_LeaderContextsWhoseParentsEndWithoutAReleaseLeaveNothingHeldForTheTerm(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		e := startLeader(t, leadertest.Deps(storeOf(newSession()).locks(), every(fastInterval)))
		marks := make([]weak.Pointer[parentMark], 0, heldContexts)
		for range heldContexts {
			base, endBase := context.WithCancel(t.Context())
			parent, mark := markedParent(base)
			issueOn(t, e, parent)
			marks = append(marks, mark)
			endBase()
		}
		synctest.Wait()

		if held := stillHeld(marks); held != 0 {
			t.Fatalf("%d of %d leader contexts whose parents ended without a release are still held by the term", held, heldContexts)
		}
		runtime.KeepAlive(e)
	})
}

type contextAtGiveBack struct {
	err, cause error
}

func mustIssue(t *testing.T, e *leader.Election, parent context.Context) (context.Context, context.CancelFunc) {
	t.Helper()
	ctx, release, ok := e.LeaderContext(parent)
	if !ok {
		t.Fatal("a settled leader was refused a LeaderContext")
	}
	return ctx, release
}

func issueMany(t *testing.T, e *leader.Election, n int) (ctxs []context.Context, releases, endParents []context.CancelFunc) {
	t.Helper()
	for range n {
		parent, endParent := context.WithCancel(t.Context())
		ctx, release := mustIssue(t, e, parent)
		t.Cleanup(endParent)
		ctxs, releases, endParents = append(ctxs, ctx), append(releases, release), append(endParents, endParent)
	}
	return ctxs, releases, endParents
}

func snapshot(ctxs []context.Context) []contextAtGiveBack {
	seen := make([]contextAtGiveBack, 0, len(ctxs))
	for _, ctx := range ctxs {
		seen = append(seen, contextAtGiveBack{ctx.Err(), context.Cause(ctx)})
	}
	return seen
}

type wantEnded struct {
	what  string
	cause error
}

func checkAllEnded(t *testing.T, seen []contextAtGiveBack, want wantEnded) {
	t.Helper()
	for i, s := range seen {
		if s.err == nil || (want.cause != nil && !errors.Is(s.cause, want.cause)) {
			t.Errorf("%s context %d when the lock was given back: err %v, cause %v, want it ended (cause %v)", want.what, i, s.err, s.cause, want.cause)
		}
	}
}

func TestElection_EveryLeaderContextHasEndedBeforeALostHoldGivesTheLockBack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		session := newSession()
		e := startLeader(t, leadertest.Deps(storeOf(session).locks(), every(fastInterval)))
		endedFirst, _, endParents := issueMany(t, e, 4)
		for _, endParent := range endParents {
			endParent()
		}
		live, liveReleases, _ := issueMany(t, e, 4)
		releasing, racingReleases, _ := issueMany(t, e, 64)
		var seenEnded, seenLive, seenReleasing []contextAtGiveBack
		var once sync.Once
		givenBack := make(chan struct{})
		session.whenGivenBack(func() {
			once.Do(func() {
				seenEnded, seenLive, seenReleasing = snapshot(endedFirst), snapshot(live), snapshot(releasing)
				close(givenBack)
			})
		})
		t.Cleanup(func() {
			for _, release := range liveReleases {
				release()
			}
		})

		for _, release := range racingReleases {
			go release()
		}
		session.fail(errors.New("session terminated"))
		waitFor(t, givenBack, "the unlock or discard of the lost hold")
		synctest.Wait()

		checkAllEnded(t, seenEnded, wantEnded{what: "a parent-ended"})
		checkAllEnded(t, seenLive, wantEnded{what: "a live", cause: leadertest.ErrLeadershipLost})
		checkAllEnded(t, seenReleasing, wantEnded{what: "a released-while-lost"})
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

func TestElection_LeaderContextsIssuedWhileTheTermEndsAreAllEnded(t *testing.T) {
	const callers = 8
	session := newSession()
	e, hand := startOnAManualClock(t, storeOf(session).locks())
	hand.settle(t)
	if !isLeader(t, e) {
		t.Fatal("election never settled into leadership")
	}
	stop := make(chan struct{})
	kept := make(chan []issuedContext, callers)
	for range callers {
		go func() { kept <- issueUntil(e, t.Context(), stop) }()
	}

	session.fail(errors.New("session terminated"))
	hand.tickAfter(t, manualInterval)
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

	a, aHand := startOnAManualClock(t, databaseLocks(dbtest.Pool(t)), ownKey(t))
	aHand.settle(t)
	staleCtx, releaseStale, ok := a.LeaderContext(ctx)
	if !ok {
		t.Fatal("leader A was refused a LeaderContext")
	}
	defer releaseStale()

	terminateLockHolder(t, admin)
	b, bHand := startOnAManualClock(t, databaseLocks(dbtest.Pool(t)), ownKey(t))
	aHand.tickAfter(t, manualInterval)
	bHand.settle(t)

	if !isLeader(t, b) {
		t.Fatalf("instance B never took over after A's session died: B's counters %+v", b.Counters())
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

type keptSessions struct {
	mu   sync.Mutex
	last leader.LockSession
}

func (k *keptSessions) of(acquire acquireFunc) acquireFunc {
	return func(ctx context.Context, key leader.LockKey) (leader.LockSession, error) {
		session, err := acquire(ctx, key)
		if err == nil {
			k.mu.Lock()
			k.last = session
			k.mu.Unlock()
		}
		return session, err
	}
}

func (k *keptSessions) lastOne() leader.LockSession {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.last
}

func TestElection_TheTermEndsWhenTheLockGoesAwayWhileItsConnectionLives(t *testing.T) {
	sessions := &keptSessions{}
	e, hand := startOnAManualClock(t, sessions.of(databaseLocks(dbtest.Pool(t))), ownKey(t))
	hand.settle(t)
	job, release, ok := e.LeaderContext(t.Context())
	if !ok {
		t.Fatal("the settled leader was refused a LeaderContext")
	}
	defer release()

	if err := sessions.lastOne().Unlock(t.Context()); err != nil {
		t.Fatalf("taking the lock away under the leader's live connection: %v", err)
	}
	hand.tickAfter(t, manualInterval)

	if got := e.Counters().HoldsLost; got != 1 {
		t.Fatalf("HoldsLost = %d after the lock went away under a live connection, want 1: the verify must see the key is no longer held", got)
	}
	if cause := context.Cause(job); !errors.Is(cause, leadertest.ErrLeadershipLost) {
		t.Errorf("the job context's cause = %v after the lock went away, want ErrLeadershipLost", cause)
	}
	if isLeader(t, e) {
		t.Error("LeaderContext is still granted after the lock went away")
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
	dbtest.TerminateLockHolder(t, admin, dbtest.LockKey(t))
}
