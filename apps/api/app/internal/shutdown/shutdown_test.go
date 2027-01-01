package shutdown_test

import (
	"altune/api/app/internal/shutdown"
	"altune/api/platform/leader"
	"altune/api/platform/leader/leadertest"
	"altune/api/search"
	"altune/api/search/searchtest"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

func captureLogsAt(t *testing.T, level slog.Level) *logging.Capture {
	t.Helper()
	return logging.CaptureText(t, level)
}

func outcomeOf(t *testing.T, outcomes []shutdown.Outcome, component string) shutdown.Outcome {
	t.Helper()
	for _, o := range outcomes {
		if o.Component == component {
			return o
		}
	}
	t.Fatalf("no outcome for %q in %+v", component, outcomes)
	return shutdown.Outcome{}
}

func runOne(t *testing.T, component string, timeout time.Duration, stop func(context.Context)) shutdown.Outcome {
	t.Helper()
	return shutdown.Run(t.Context(), []shutdown.Step{{Component: component, Timeout: timeout, Stop: stop}})[0]
}

type ctxKey struct{}

func TestRun_EachStopReceivesTheCallersContextValuesWithItsOwnDeadline(t *testing.T) {
	parent := context.WithValue(t.Context(), ctxKey{}, "caller")
	var got any
	var hasDeadline bool
	shutdown.Run(parent, []shutdown.Step{{Component: "x", Timeout: time.Second, Stop: func(ctx context.Context) {
		got = ctx.Value(ctxKey{})
		_, hasDeadline = ctx.Deadline()
	}}})

	if got != "caller" || !hasDeadline {
		t.Fatalf("stop saw value %v and deadline %v, want the caller's value and a deadline", got, hasDeadline)
	}
}

func TestRun_ADetachedContextLetsAStopFinishAfterTheSignalContextIsCancelled(t *testing.T) {
	signalCtx, cancel := context.WithCancel(t.Context())
	cancel()
	detached, end := background.DetachCancelable(signalCtx)
	defer end()
	var finished bool

	outcomes := shutdown.Run(detached, []shutdown.Step{{Component: "x", Timeout: time.Second, Stop: func(ctx context.Context) {
		finished = ctx.Err() == nil
	}}})

	if outcomes[0].Status != shutdown.Completed || !finished {
		t.Fatalf("outcome = %+v, finished = %v, want the stop to finish although the signal context was cancelled", outcomes[0], finished)
	}
}

type gatedStore struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (s *gatedStore) Append(ctx context.Context, _ searchtest.InteractionEvent) error {
	s.once.Do(func() { close(s.entered) })
	select {
	case <-s.release:
	case <-ctx.Done():
	}
	return nil
}

func TestDetachedTasksStep_DrainingTheTrackerWaitsForInFlightSearchWork(t *testing.T) {
	bg := searchtest.NewTracker(t)
	drain := func(ctx context.Context) { bg.Drain(ctx) }
	store := &gatedStore{entered: make(chan struct{}), release: make(chan struct{})}
	svc := searchtest.NewSearchServiceWith(t, bg, nil, searchtest.NewCircuitBreaker(clock.Now), func(c *searchtest.Collaborators) { c.Events = store })
	query, err := search.NewSearchQuery("humble", searchtest.AllKinds(), 10)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	_, _ = svc.Execute(ctx, ids.NewUserId(ids.Real()), query)
	<-store.entered

	inFlight := runOne(t, shutdown.DetachedTasks, 50*time.Millisecond, drain)
	if inFlight != (shutdown.Outcome{Component: "detached request tasks", Status: shutdown.TimedOut, Budget: 50 * time.Millisecond}) {
		t.Fatalf("drain with search work in flight = %+v, want detached request tasks timed out", inFlight)
	}

	close(store.release)
	cancel()

	if drained := runOne(t, shutdown.DetachedTasks, 2*time.Second, drain); drained.Status != shutdown.Completed {
		t.Fatalf("drain after the search work finished = %+v, want completed", drained)
	}
}

type countingStopper struct {
	stops atomic.Int32
}

func (c *countingStopper) Shutdown(context.Context) { c.stops.Add(1) }

type countingElection struct {
	stops atomic.Int32
}

func (c *countingElection) Shutdown(context.Context) leader.ShutdownResult {
	c.stops.Add(1)
	return leader.LockReleased
}

type electionFunc func(context.Context) leader.ShutdownResult

func (f electionFunc) Shutdown(ctx context.Context) leader.ShutdownResult { return f(ctx) }

func TestStop_CallsTheComponentsShutdownOrNothingWhenAbsent(t *testing.T) {
	var absent *countingStopper
	if stop := shutdown.Of(absent); stop != nil {
		t.Fatal("an absent component got a shutdown to run")
	}

	present := &countingStopper{}
	shutdown.Of(present)(t.Context())
	if n := present.stops.Load(); n != 1 {
		t.Fatalf("Shutdown called %d times, want 1", n)
	}
}

func TestRun_ATimeoutIsSurfacedDistinctlyFromACleanStop(t *testing.T) {
	started := make(chan struct{})
	outcomes := shutdown.Run(t.Context(), []shutdown.Step{
		{Component: "slow component", Timeout: 30 * time.Millisecond, Stop: func(ctx context.Context) {
			close(started)
			<-ctx.Done()
		}},
		{Component: "fast component", Timeout: 5 * time.Second, Stop: func(context.Context) {}},
	})
	<-started

	want := []shutdown.Outcome{
		{Component: "slow component", Status: shutdown.TimedOut, Budget: 30 * time.Millisecond},
		{Component: "fast component", Status: shutdown.Completed, Budget: 5 * time.Second},
	}
	if len(outcomes) != 2 || outcomes[0] != want[0] || outcomes[1] != want[1] {
		t.Fatalf("outcomes = %+v, want %+v", outcomes, want)
	}
}

func TestRun_EveryOutcomeReportsItsStepsPlannedBudgetEvenWhenTheStepIsSkipped(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	outcomes := shutdown.Run(t.Context(), shutdown.Plan(shutdown.Components{
		Background:     func(context.Context) { <-release },
		LeaderElection: &countingElection{},
	}, shutdown.Budgets{SchedulerSeconds: 20, BackgroundSeconds: 1, DetachedSeconds: 3}))

	want := map[string]time.Duration{shutdown.EventFeed: 2 * time.Second, shutdown.Scheduler: 20 * time.Second, shutdown.Background: 1 * time.Second, shutdown.LeaderElection: 7 * time.Second, shutdown.DetachedTasks: 3 * time.Second}
	if len(outcomes) != len(want) {
		t.Fatalf("got %d outcomes, want %d", len(outcomes), len(want))
	}
	for _, o := range outcomes {
		if o.Budget != want[o.Component] {
			t.Errorf("%s ran with budget %v, want %v (status %v)", o.Component, o.Budget, want[o.Component], o.Status)
		}
	}
	if got := outcomeOf(t, outcomes, shutdown.LeaderElection).Status; got != shutdown.Skipped {
		t.Errorf("leader election = %v, want Skipped after the background step timed out, and still reporting its budget", got)
	}
}

func TestRun_BackgroundDrainTimesOutOnlyWhileWorkIsRunning(t *testing.T) {
	work := timingtest.NewGroup(t)
	wait := func(context.Context) { work.Wait() }
	if clean := runOne(t, shutdown.Background, time.Second, wait); clean.Status != shutdown.Completed {
		t.Fatalf("drain with no outstanding work = %+v, want completed", clean)
	}

	release := make(chan struct{})
	work.Go(t.Context(), func() { <-release })
	defer close(release)

	if timedOut := runOne(t, shutdown.Background, 20*time.Millisecond, wait); timedOut.Status != shutdown.TimedOut {
		t.Fatalf("drain with work still running = %+v, want timed out", timedOut)
	}
}

func TestRun_AStopPastItsBudgetLogsAWarningNamingTheComponent(t *testing.T) {
	logged := captureLogsAt(t, slog.LevelWarn)

	runOne(t, "background tasks", 10*time.Millisecond, func(ctx context.Context) { <-ctx.Done() })

	if got := logged.String(); !strings.Contains(got, "component shutdown exceeded its budget") ||
		!strings.Contains(got, `component="background tasks"`) || !strings.Contains(got, "timeout=10ms") {
		t.Errorf("warning = %q, want the budget-exceeded warning naming background tasks and its 10ms timeout", got)
	}
}

func TestRun_AStopWithinItsBudgetLogsNothing(t *testing.T) {
	logged := captureLogsAt(t, slog.LevelDebug)

	runOne(t, "fast component", time.Second, func(context.Context) {})

	if got := logged.String(); got != "" {
		t.Errorf("logged %q for a clean stop, want nothing", got)
	}
}

func TestPlan_StopsComponentsInThePinnedOrder(t *testing.T) {
	want := []string{
		"event feed",
		"acquisition scheduler",
		"background tasks",
		"leader election",
		"detached request tasks",
	}

	outcomes := shutdown.Run(t.Context(), shutdown.Plan(shutdown.Components{}, shutdown.Budgets{}))

	got := make([]string, 0, len(outcomes))
	for _, o := range outcomes {
		if o.Status != shutdown.Completed {
			t.Errorf("component %q did not complete with nothing to stop", o.Component)
		}
		got = append(got, o.Component)
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("shutdown order:\n got  %v\n want %v", got, want)
	}
}

func TestPlan_RunsEachComponentsOwnStop(t *testing.T) {
	var stopped []string
	stopper := func(name string) func(context.Context) {
		return func(context.Context) { stopped = append(stopped, name) }
	}
	election := electionFunc(func(ctx context.Context) leader.ShutdownResult {
		stopper("leader election")(ctx)
		return leader.LockReleased
	})
	shutdown.Run(t.Context(), shutdown.Plan(shutdown.Components{
		EventFeed:      stopper("event feed"),
		Scheduler:      stopper("acquisition scheduler"),
		Background:     stopper("background tasks"),
		LeaderElection: election,
		DetachedTasks:  stopper("detached request tasks"),
	}, shutdown.Budgets{}))

	want := "event feed,acquisition scheduler,background tasks,leader election,detached request tasks"
	if strings.Join(stopped, ",") != want {
		t.Fatalf("stopped %v, want %s", stopped, want)
	}
}

func timeouts(plan []shutdown.Step) map[string]time.Duration {
	got := make(map[string]time.Duration, len(plan))
	for _, step := range plan {
		got[step.Component] = step.Timeout
	}
	return got
}

func TestPlan_TimeoutsPinned(t *testing.T) {
	want := map[string]time.Duration{
		"event feed":             2 * time.Second,
		"acquisition scheduler":  35 * time.Second,
		"background tasks":       15 * time.Second,
		"leader election":        7 * time.Second,
		"detached request tasks": 10 * time.Second,
	}

	plan := shutdown.Plan(shutdown.Components{}, shutdown.Budgets{})
	if len(plan) != len(want) {
		t.Fatalf("plan has %d components, want %d", len(plan), len(want))
	}
	for name, timeout := range timeouts(plan) {
		if timeout != want[name] {
			t.Errorf("%s timeout: got %v, want %v", name, timeout, want[name])
		}
	}
}

const (
	totalShutdownBudget = 80 * time.Second
	stopGracePeriod     = 90 * time.Second
)

func TestPlan_BudgetsPlusServerDrainFitInsideTheTotal(t *testing.T) {
	if shutdown.ServerDrainTimeout != 10*time.Second {
		t.Fatalf("server drain timeout = %v, want 10s", shutdown.ServerDrainTimeout)
	}
	total := shutdown.ServerDrainTimeout
	for _, timeout := range timeouts(shutdown.Plan(shutdown.Components{}, shutdown.Budgets{SchedulerSeconds: 600, BackgroundSeconds: 600, DetachedSeconds: 600})) {
		total += timeout
	}
	if total > totalShutdownBudget || total >= stopGracePeriod {
		t.Fatalf("worst-case shutdown %v exceeds the %v budget inside the %v stop_grace_period", total, totalShutdownBudget, stopGracePeriod)
	}
}

func TestPlan_SchedulerTimeoutFollowsTheDrainBudgetUpToItsCap(t *testing.T) {
	for budget, want := range map[int]time.Duration{
		20:  20 * time.Second,
		35:  35 * time.Second,
		36:  35 * time.Second,
		600: 35 * time.Second,
		0:   35 * time.Second,
		-5:  35 * time.Second,
	} {
		if got := timeouts(shutdown.Plan(shutdown.Components{}, shutdown.Budgets{SchedulerSeconds: budget}))["acquisition scheduler"]; got != want {
			t.Errorf("drain budget %ds: scheduler timeout %v, want %v", budget, got, want)
		}
	}
}

func TestPlan_BackgroundAndDetachedTimeoutsFollowTheirBudgetsUpToTheirCaps(t *testing.T) {
	cases := []struct {
		background, detached         int
		wantBackground, wantDetached time.Duration
	}{
		{1, 2, 1 * time.Second, 2 * time.Second},
		{7, 3, 7 * time.Second, 3 * time.Second},
		{12, 12, 12 * time.Second, 10 * time.Second},
		{600, 600, 15 * time.Second, 10 * time.Second},
		{0, 4, 15 * time.Second, 4 * time.Second},
		{4, 0, 4 * time.Second, 10 * time.Second},
		{-5, -5, 15 * time.Second, 10 * time.Second},
	}
	for _, tc := range cases {
		plan := timeouts(shutdown.Plan(shutdown.Components{}, shutdown.Budgets{BackgroundSeconds: tc.background, DetachedSeconds: tc.detached}))
		if got := plan["background tasks"]; got != tc.wantBackground {
			t.Errorf("background %ds, detached %ds: background timeout %v, want %v", tc.background, tc.detached, got, tc.wantBackground)
		}
		if got := plan["detached request tasks"]; got != tc.wantDetached {
			t.Errorf("background %ds, detached %ds: detached timeout %v, want %v", tc.background, tc.detached, got, tc.wantDetached)
		}
	}
}

func withBackgroundBudget(plan []shutdown.Step, budget time.Duration) []shutdown.Step {
	for i := range plan {
		if plan[i].Component == shutdown.Background {
			plan[i].Timeout = budget
		}
	}
	return plan
}

func TestRun_ABackgroundDrainTimeoutKeepsTheLeaderLock(t *testing.T) {
	logged := captureLogsAt(t, slog.LevelInfo)
	election := &countingElection{}
	release := make(chan struct{})
	defer close(release)
	blocked := func(context.Context) { <-release }

	outcomes := shutdown.Run(t.Context(), withBackgroundBudget(shutdown.Plan(shutdown.Components{
		Background:     blocked,
		LeaderElection: election,
	}, shutdown.Budgets{}), 20*time.Millisecond))

	if n := election.stops.Load(); n != 0 {
		t.Fatalf("election released %d time(s) although the background drain timed out", n)
	}
	if got := outcomeOf(t, outcomes, shutdown.LeaderElection).Status; got != shutdown.Skipped {
		t.Errorf("leader election outcome = %v, want skipped so the lock is retained", got)
	}
	if got := logged.String(); !strings.Contains(got, "level=ERROR") || !strings.Contains(got, "leadership intentionally NOT released") ||
		!strings.Contains(got, `component="leader election"`) || !strings.Contains(got, `requires="background tasks"`) {
		t.Errorf("missing error log for the retained lock: %q", got)
	}
}

func TestRun_ACleanBackgroundDrainReleasesTheLeaderLock(t *testing.T) {
	election := &countingElection{}

	outcomes := shutdown.Run(t.Context(), shutdown.Plan(shutdown.Components{
		Background:     func(context.Context) {},
		LeaderElection: election,
	}, shutdown.Budgets{}))

	if n := election.stops.Load(); n != 1 {
		t.Fatalf("election released %d time(s) after a clean drain, want 1", n)
	}
	if got := outcomeOf(t, outcomes, shutdown.LeaderElection).Status; got != shutdown.Completed {
		t.Errorf("leader election outcome = %v after a clean drain, want completed", got)
	}
}

func TestDrainServer_AHungHandlerIsClosedAfterTheDeadline(t *testing.T) {
	logged := captureLogsAt(t, slog.LevelDebug)
	started := make(chan struct{})
	cancelled := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
		close(cancelled)
	}))
	go func() {
		if resp, err := timingtest.Get(t, srv.URL); err == nil {
			_ = resp.Body.Close()
		}
	}()
	<-started

	returned := make(chan struct{})
	go func() { shutdown.DrainServer(t.Context(), srv.Config, 50*time.Millisecond); close(returned) }()
	select {
	case <-returned:
	case <-timingtest.After(3 * time.Second):
		t.Fatal("DrainServer did not return with a hung handler")
	}
	select {
	case <-cancelled:
	case <-timingtest.After(3 * time.Second):
		t.Fatal("in-flight handler was not cancelled at drain expiry")
	}
	if got := logged.String(); !strings.Contains(got, "server shutdown error") || strings.Contains(got, "server close error") {
		t.Errorf("forced drain logged %q, want the shutdown error and no close error, since the close succeeded", got)
	}
}

func TestDrainServer_AnIdleServerStopsWithoutBeingForced(t *testing.T) {
	logged := captureLogsAt(t, slog.LevelDebug)
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	shutdown.DrainServer(t.Context(), srv.Config, time.Second)

	if got := logged.String(); got != "" {
		t.Errorf("idle drain logged %q, want nothing", got)
	}
	if resp, err := timingtest.Get(t, srv.URL); err == nil {
		_ = resp.Body.Close()
		t.Error("server still answers after the drain")
	}
}

func lazyPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), "postgres://nobody@127.0.0.1:1/none?connect_timeout=1")
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func redisClient(t *testing.T) *goredis.Client {
	t.Helper()
	client := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func poolClosed(t *testing.T, pool *pgxpool.Pool) bool {
	t.Helper()
	err := pool.Ping(t.Context())
	return err != nil && strings.Contains(err.Error(), "closed pool")
}

func TestCloseDatastores_ACleanShutdownClosesBothWithoutWarning(t *testing.T) {
	logged := captureLogsAt(t, slog.LevelDebug)
	pool, client := lazyPool(t), redisClient(t)
	outcomes := []shutdown.Outcome{
		{Component: shutdown.Background, Status: shutdown.Completed},
		{Component: shutdown.LeaderElection, Status: shutdown.Completed},
	}
	shutdown.CloseDatastores(t.Context(), outcomes, shutdown.Datastores{Pool: pool, Redis: client})

	if !poolClosed(t, pool) {
		t.Error("pool still open after a clean shutdown")
	}
	if err := client.Ping(t.Context()).Err(); !errors.Is(err, goredis.ErrClosed) {
		t.Errorf("redis ping after close = %v, want %v", err, goredis.ErrClosed)
	}
	if got := logged.String(); got != "" {
		t.Errorf("clean shutdown logged %q, want nothing", got)
	}
}

func TestCloseDatastores_UnfinishedComponentsAreNamedInAWarning(t *testing.T) {
	logged := captureLogsAt(t, slog.LevelDebug)
	outcomes := []shutdown.Outcome{
		{Component: shutdown.EventFeed, Status: shutdown.Completed},
		{Component: shutdown.Scheduler, Status: shutdown.TimedOut},
		{Component: shutdown.LeaderElection, Status: shutdown.Skipped},
	}
	shutdown.CloseDatastores(t.Context(), outcomes, shutdown.Datastores{})

	got := logged.String()
	if want := `level=WARN msg="closing DB/Redis while components are still shutting down" components="acquisition scheduler, leader election"`; !strings.Contains(got, want) {
		t.Errorf("log = %q, want %q", got, want)
	}
}

func TestCloseDatastores_OnlyASkippedLeaderElectionKeepsThePoolOpen(t *testing.T) {
	cases := map[string]struct {
		outcomes []shutdown.Outcome
		keepOpen bool
	}{
		"skipped election":     {[]shutdown.Outcome{{Component: shutdown.LeaderElection, Status: shutdown.Skipped}}, true},
		"timed out election":   {[]shutdown.Outcome{{Component: shutdown.LeaderElection, Status: shutdown.TimedOut}}, false},
		"another skipped step": {[]shutdown.Outcome{{Component: shutdown.Background, Status: shutdown.Skipped}}, false},
		"no outcomes":          {nil, false},
		"completed election":   {[]shutdown.Outcome{{Component: shutdown.LeaderElection, Status: shutdown.Completed}}, false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			captureLogsAt(t, slog.LevelDebug)
			pool := lazyPool(t)
			shutdown.CloseDatastores(t.Context(), tc.outcomes, shutdown.Datastores{Pool: pool})

			if open := !poolClosed(t, pool); open != tc.keepOpen {
				t.Errorf("pool open = %v, want %v", open, tc.keepOpen)
			}
		})
	}
}

func TestCloseDatastores_ARetainedLeaderLockKeepsThePoolOpenButClosesRedis(t *testing.T) {
	logged := captureLogsAt(t, slog.LevelDebug)
	pool, client := lazyPool(t), redisClient(t)
	outcomes := []shutdown.Outcome{
		{Component: shutdown.Background, Status: shutdown.TimedOut},
		{Component: shutdown.LeaderElection, Status: shutdown.Skipped},
	}
	shutdown.CloseDatastores(t.Context(), outcomes, shutdown.Datastores{Pool: pool, Redis: client})

	if poolClosed(t, pool) {
		t.Error("pool closed although the leader lock is retained; closing it would release the lock before the process exits")
	}
	if err := client.Ping(t.Context()).Err(); !errors.Is(err, goredis.ErrClosed) {
		t.Errorf("redis ping after close = %v, want %v", err, goredis.ErrClosed)
	}
	if got := logged.String(); !strings.Contains(got, "leaving DB pool open") {
		t.Errorf("log = %q, want it to say the pool is left open", got)
	}
}

func TestCloseDatastores_ARedisCloseErrorIsLogged(t *testing.T) {
	logged := captureLogsAt(t, slog.LevelDebug)
	client := redisClient(t)
	if err := client.Close(); err != nil {
		t.Fatalf("first close: %v", err)
	}
	shutdown.CloseDatastores(t.Context(), nil, shutdown.Datastores{Redis: client})

	if got := logged.String(); !strings.Contains(got, "redis client close error") {
		t.Errorf("log = %q, want the redis close error", got)
	}
}

type slowLockSession struct {
	checkTakes time.Duration
	checking   chan struct{}
	testEnded  chan struct{}
	once       sync.Once
}

func (s *slowLockSession) TryLock(context.Context) (bool, error) { return true, nil }

func (s *slowLockSession) CheckHeld(context.Context) error {
	s.once.Do(func() { close(s.checking) })
	select {
	case <-timingtest.After(s.checkTakes):
	case <-s.testEnded:
	}
	return nil
}

func (s *slowLockSession) Unlock(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func (s *slowLockSession) Release() {}

func (s *slowLockSession) Discard(context.Context) error { return nil }

type slowLockStore struct{ conn *slowLockSession }

func (s slowLockStore) Acquire(context.Context, leader.LockKey) (leader.LockSession, error) {
	return s.conn, nil
}

func TestPlan_TheLeaderStepOutlastsTheElectionsSlowestShutdown(t *testing.T) {
	const wedged = 24 * time.Hour
	for _, checkTakes := range []time.Duration{0, time.Second, 1900 * time.Millisecond, 1999 * time.Millisecond, wedged} {
		t.Run(checkTakes.String(), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				conn := &slowLockSession{checkTakes: checkTakes, checking: make(chan struct{}), testEnded: make(chan struct{})}
				defer close(conn.testEnded)
				e, err := leader.New(leadertest.Deps(slowLockStore{conn}, func(d *leader.Deps) { d.Interval = 10 * time.Second }))
				if err != nil {
					t.Fatal(err)
				}
				e.Start(t.Context())
				<-conn.checking

				outcomes := shutdown.Run(t.Context(), shutdown.Plan(shutdown.Components{LeaderElection: e}, shutdown.Budgets{}))
				time.Sleep(time.Minute)

				want, wantName := shutdown.Completed, "Completed"
				if checkTakes == wedged {
					want, wantName = shutdown.Skipped, "Skipped, as the loop never stopped and the lock is kept"
				}
				if o := outcomeOf(t, outcomes, shutdown.LeaderElection); o.Status != want {
					t.Fatalf("with a check of the hold of %v in flight and an unlock that uses its whole budget, the leader step has status %d, want %d (%s): the app must not close the pool while the election still holds a connection", checkTakes, o.Status, want, wantName)
				}
			})
		})
	}
}

type wedgedLockStore struct {
	pool      *pgxpool.Pool
	acquired  chan struct{}
	testEnded chan struct{}
}

func (s *wedgedLockStore) Acquire(ctx context.Context, _ leader.LockKey) (leader.LockSession, error) {
	conn, err := s.pool.Acquire(ctx)
	if err != nil {
		return nil, fmt.Errorf("check out the wedged connection: %w", err)
	}
	defer conn.Release()
	close(s.acquired)
	<-s.testEnded
	return nil, errors.New("the test ended")
}

func TestCloseDatastores_ReturnsWhenTheElectionLoopNeverStopsAndKeepsItsConnection(t *testing.T) {
	dbtest.RequireIntegration(t)
	captureLogsAt(t, slog.LevelDebug)
	pool := dbtest.Pool(t)
	store := &wedgedLockStore{pool: pool, acquired: make(chan struct{}), testEnded: make(chan struct{})}
	t.Cleanup(func() { close(store.testEnded) })
	e, err := leader.New(leadertest.Deps(store, func(d *leader.Deps) { d.Key = leader.LockKey(dbtest.LockKey(t)) }))
	if err != nil {
		t.Fatal(err)
	}
	e.Start(t.Context())
	select {
	case <-store.acquired:
	case <-timingtest.After(10 * time.Second):
		t.Fatal("the election loop never took a pool connection")
	}

	returned := make(chan struct{})
	go func() {
		defer close(returned)
		outcomes := shutdown.Run(t.Context(), shutdown.Plan(shutdown.Components{LeaderElection: e}, shutdown.Budgets{}))
		shutdown.CloseDatastores(t.Context(), outcomes, shutdown.Datastores{Pool: pool})
	}()

	const patience = 15 * time.Second
	select {
	case <-returned:
	case <-timingtest.After(patience):
		t.Fatalf("shutdown still waits after %v for the pool to close, with the election loop wedged on a checked-out connection: the process never exits, so the lock never frees", patience)
	}
}
