package wiring_test

import (
	"altune/api/app/internal/shutdown"
	"altune/api/app/internal/wiring"
	"altune/api/platform/auth"
	"altune/api/platform/requestmetrics"
	"altune/api/platform/requestmetrics/requestmetricstest"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"altune/api/shared/telemetry"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const allShutdownSteps = 6

func byComponent(outcomes []shutdown.Outcome) map[string]shutdown.Outcome {
	got := make(map[string]shutdown.Outcome, len(outcomes))
	for _, o := range outcomes {
		got[o.Component] = o
	}
	return got
}

func TestAssemblyShutdown_ADetachedTaskHeldOpenTimesOutOnlyTheDetachedStep(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.BackgroundDrainBudgetSeconds = 5
	cfg.DetachedDrainBudgetSeconds = 1
	tracker := testTracker(t)
	held := make(chan struct{})
	started := make(chan struct{})
	t.Cleanup(func() { close(held) })
	if !tracker.LaunchWithin(t.Context(), "held-for-shutdown-test", time.Minute, func(context.Context) {
		close(started)
		<-held
	}) {
		t.Fatal("the tracker refused the held task")
	}
	<-started
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	assembly, err := wiring.Assemble(ctx, cfg, wiring.Handles{Pool: unreachablePool(t), Transport: refuseEgress{}, Tracker: tracker})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}

	cancel()
	outcomes := assembly.Shutdown(t.Context())

	if len(outcomes) != allShutdownSteps {
		t.Fatalf("Shutdown reported %d steps, want %d", len(outcomes), allShutdownSteps)
	}
	got := byComponent(outcomes)
	if got[shutdown.DetachedTasks].Status != shutdown.TimedOut {
		t.Errorf("%q = %v, want TimedOut: the held task is drained by the detached step", shutdown.DetachedTasks, got[shutdown.DetachedTasks].Status)
	}
	for _, name := range []string{shutdown.EventFeed, shutdown.Scheduler, shutdown.Background, shutdown.LeaderElection} {
		if got[name].Status != shutdown.Completed {
			t.Errorf("%q = %v, want Completed: it does not wait on detached tasks", name, got[name].Status)
		}
	}
	if b := got[shutdown.DetachedTasks].Budget; b != 1*time.Second {
		t.Errorf("%q ran with budget %v, want DETACHED_DRAIN_BUDGET_SECONDS (1s)", shutdown.DetachedTasks, b)
	}
	if b := got[shutdown.Background].Budget; b != 5*time.Second {
		t.Errorf("%q ran with budget %v, want BACKGROUND_DRAIN_BUDGET_SECONDS (5s)", shutdown.Background, b)
	}
}

const shutdownProbeRoute = "/v1/shutdown-flush-probe"

func storedRequests(t *testing.T, pool *pgxpool.Pool, row string) int64 {
	t.Helper()
	var n int64
	if err := pool.QueryRow(t.Context(), `SELECT COALESCE(sum(count_2xx + count_4xx + count_5xx), 0)::bigint FROM route_outcomes WHERE route = $1`, row).Scan(&n); err != nil {
		t.Fatalf("read route_outcomes of %s: %v", row, err)
	}
	return n
}

func TestAssemblyShutdown_WritesTheRouteOutcomesRecordedSinceTheLastFlush(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	row := "GET " + shutdownProbeRoute
	clearRow := func(ctx context.Context) {
		if _, err := pool.Exec(ctx, `DELETE FROM route_outcomes WHERE route = $1`, row); err != nil {
			t.Errorf("clear route_outcomes of %s: %v", row, err)
		}
	}
	clearRow(t.Context())
	t.Cleanup(func() { clearRow(timingtest.CleanupContext(t)) })
	servedAt := time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)
	now := func() time.Time { return servedAt }
	requestMetrics := requestmetrics.New(requestmetrics.Deps{Now: now, Database: requestmetrics.NewDatabase(pool), Metrics: telemetry.NewRegistry(), CarriedToken: auth.CarriedToken})
	flush, err := wiring.StartRouteOutcomeFlush(t.Context(), jwksConfig(t), pool, requestMetrics, testTracker(t))
	if err != nil {
		t.Fatalf("StartRouteOutcomeFlush: %v", err)
	}
	timingtest.Until(t, 10*time.Second, "the first route outcome flush", flush.FirstFlushDone)
	router := chi.NewRouter()
	router.Use(httpserver.ObserveRequests(now, requestMetrics.Observe))
	router.Get(shutdownProbeRoute, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, shutdownProbeRoute, nil))

	flush.Shutdown(t.Context())

	if got := storedRequests(t, pool, row); got != 1 {
		t.Errorf("requests of %s stored after shutdown = %d, want 1: the last minute is flushed on the way out", row, got)
	}
}

func TestFinalOutcomeFlush_SaysWhatTheLastFlushLost(t *testing.T) {
	ten := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	cases := map[string]struct {
		module func(t *testing.T, now clock.Func) *requestmetrics.Module
		hours  int
		want   string
	}{
		"the store is down": {
			module: func(t *testing.T, now clock.Func) *requestmetrics.Module {
				return requestmetrics.New(requestmetrics.Deps{Now: now, Database: requestmetrics.NewDatabase(unreachablePool(t)), Metrics: telemetry.NewRegistry(), CarriedToken: auth.CarriedToken})
			},
			hours: 1,
			want:  "final route outcome flush wrote none of its rows, and no flush comes after it, so they are lost",
		},
		"the ledger dropped an hour before the store wrote the rest": {
			module: func(_ *testing.T, now clock.Func) *requestmetrics.Module {
				return requestmetricstest.New(requestmetricstest.Deps{Now: now})
			},
			hours: 39,
			want:  "final route outcome flush wrote its rows, but the ledger had dropped the older hours the error names",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			logs := logging.CaptureText(t, slog.LevelInfo)
			var now time.Time
			at := func() time.Time { return now }
			requestMetrics := c.module(t, at)
			router := chi.NewRouter()
			router.Use(httpserver.ObserveRequests(at, requestMetrics.Observe))
			router.Get(shutdownProbeRoute, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
			for h := range c.hours {
				now = ten.Add(time.Duration(h) * time.Hour)
				router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, shutdownProbeRoute, nil))
			}

			wiring.FinalOutcomeFlush(requestMetrics.Flush)(t.Context())

			if got := logs.String(); !strings.Contains(got, c.want) {
				t.Errorf("the last flush of %d hours logged %q, want %q", c.hours, got, c.want)
			}
		})
	}
}

func TestFinalOutcomeFlush_LogsAnErrorItHasNoCaseForWithNoClaimAboutWhatWasLost(t *testing.T) {
	logs := logging.CaptureText(t, slog.LevelInfo)
	broke := errors.New("the flush broke in a way no case names")

	wiring.FinalOutcomeFlush(func(context.Context) error { return broke })(t.Context())

	got := logs.String()
	if want := "final route outcome flush failed"; !strings.Contains(got, want) || !strings.Contains(got, broke.Error()) || strings.Contains(got, "dropped") {
		t.Errorf("the last flush that failed with %q logged %q, want %q with the error, and no claim about dropped hours", broke, got, want)
	}
}

func TestAssemblyShutdown_JobLoopsStillRunningTimeOutOnlyTheBackgroundStepAndKeepTheLeaderLock(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.BackgroundDrainBudgetSeconds = 1
	cfg.DetachedDrainBudgetSeconds = 5
	ctx, cancel := context.WithCancel(t.Context())
	assembly, err := wiring.Assemble(ctx, cfg, wiring.Handles{Pool: unreachablePool(t), Transport: refuseEgress{}, Tracker: testTracker(t)})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		assembly.Jobs().Wait()
	})

	outcomes := assembly.Shutdown(t.Context())

	if len(outcomes) != allShutdownSteps {
		t.Fatalf("Shutdown reported %d steps, want %d", len(outcomes), allShutdownSteps)
	}
	got := byComponent(outcomes)
	if got[shutdown.Background].Status != shutdown.TimedOut {
		t.Errorf("%q = %v, want TimedOut: the job loops were never cancelled", shutdown.Background, got[shutdown.Background].Status)
	}
	if got[shutdown.LeaderElection].Status != shutdown.Skipped {
		t.Errorf("%q = %v, want Skipped: the lock is kept while jobs may still run", shutdown.LeaderElection, got[shutdown.LeaderElection].Status)
	}
	if got[shutdown.DetachedTasks].Status != shutdown.Completed {
		t.Errorf("%q = %v, want Completed: no detached task is held", shutdown.DetachedTasks, got[shutdown.DetachedTasks].Status)
	}
	if b := got[shutdown.Background].Budget; b != 1*time.Second {
		t.Errorf("%q ran with budget %v, want BACKGROUND_DRAIN_BUDGET_SECONDS (1s)", shutdown.Background, b)
	}
	if b := got[shutdown.DetachedTasks].Budget; b != 5*time.Second {
		t.Errorf("%q ran with budget %v, want DETACHED_DRAIN_BUDGET_SECONDS (5s)", shutdown.DetachedTasks, b)
	}
}
