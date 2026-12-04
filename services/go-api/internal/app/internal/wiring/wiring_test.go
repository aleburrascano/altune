package wiring_test

import (
	"altune/go-api/internal/app/internal/jobs"
	"altune/go-api/internal/app/internal/shutdown"
	"altune/go-api/internal/app/internal/wiring"
	"altune/go-api/internal/shared/background"
	"altune/go-api/internal/shared/config"
	"altune/go-api/internal/shared/dbtest"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

func jobHealth(t *testing.T, assembly *wiring.Assembly, name jobs.Name) background.JobHealth {
	t.Helper()
	for _, h := range assembly.Jobs().Health() {
		if h.Name == string(name) {
			return h
		}
	}
	t.Fatalf("job %q not in the assembly's job health", name)
	return background.JobHealth{}
}

func TestStartupSwitches_AcquisitionPausedWithoutAnyScheduler(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.AcquisitionPaused = true

	assembleLogging(t, cfg)
}

func TestStartupSwitches_DisabledJobsDisableEachNamedJob(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.DisabledJobs = []string{string(jobs.AcquisitionPrune), string(jobs.StreamRecovery), string(jobs.UnreleasedRefresh)}

	assembly := assembleLogging(t, cfg).assembly

	for _, name := range cfg.DisabledJobs {
		if jobHealth(t, assembly, jobs.Name(name)).Enabled {
			t.Errorf("job %q enabled, want disabled via DISABLED_JOBS", name)
		}
	}
}

func TestStartupSwitches_AnUnknownDisabledJobFailsAssembly(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.DisabledJobs = []string{"nope"}

	_, err := wiring.Assemble(t.Context(), cfg, wiring.Handles{Pool: unreachablePool(t), Transport: refuseEgress{}, Tracker: testTracker(t)})

	if err == nil || !strings.Contains(err.Error(), "nope") {
		t.Fatalf("Assemble = %v, want an error naming %q", err, "nope")
	}
}

func TestStartupSwitches_ADisabledRankingRefreshSkipsInsteadOfRunning(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.BehavioralRankingEnabled = true
	cfg.DisabledJobs = []string{string(jobs.BehavioralRankingRefresh)}
	assembly := assembleLogging(t, cfg).assembly

	var h background.JobHealth
	timingtest.Within(3*time.Second, func() bool {
		h = jobHealth(t, assembly, jobs.BehavioralRankingRefresh)
		return h.Skipped != 0
	})

	if h.Skipped == 0 || h.Failures != 0 || !h.LastSuccess.IsZero() {
		t.Errorf("ranking refresh health = %+v, want a skipped pass and no run against the store", h)
	}
}

type refuseEgress struct{}

func (refuseEgress) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("test transport: provider egress refused")
}

func testTracker(t *testing.T) *background.Tracker {
	t.Helper()
	tracker, err := wiring.NewTracker(&config.Config{BackgroundMaxInFlight: 64})
	if err != nil {
		t.Fatalf("NewTracker: %v", err)
	}
	t.Cleanup(tracker.Wait)
	return tracker
}

func unreachablePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), "postgres://nobody@127.0.0.1:1/none?connect_timeout=1")
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestAssemble_RefusesMissingHandles(t *testing.T) {
	cases := map[string]struct {
		handles wiring.Handles
		names   string
	}{
		"no pool":      {wiring.Handles{Transport: refuseEgress{}}, "Pool"},
		"no transport": {wiring.Handles{Pool: unreachablePool(t)}, "Transport"},
		"no tracker":   {wiring.Handles{Pool: unreachablePool(t), Transport: refuseEgress{}}, "Tracker"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := wiring.Assemble(t.Context(), jwksConfig(t), tc.handles)

			if err == nil || !strings.Contains(err.Error(), "Handles."+tc.names) {
				t.Fatalf("Assemble = %v, want an error naming Handles.%s", err, tc.names)
			}
		})
	}
}

func TestAssemble_ServesHealthStartsTheJobsAndShutsDownCleanly(t *testing.T) {
	pool := dbtest.Pool(t)
	redisClient := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = redisClient.Close() })
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	assembly, err := wiring.Assemble(ctx, jwksConfig(t), wiring.Handles{Pool: pool, Redis: redisClient, Transport: refuseEgress{}, Tracker: testTracker(t)})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}

	rec := httptest.NewRecorder()
	assembly.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Errorf("GET /health = %d %s, want 200 ok with a reachable database", rec.Code, rec.Body)
	}
	if health := assembly.Jobs().Health(); len(health) == 0 {
		t.Error("the assembly registered no background jobs")
	}

	cancel()
	outcomes := assembly.Shutdown(t.Context())

	if len(outcomes) == 0 {
		t.Fatal("Shutdown reported no components")
	}
	for _, o := range outcomes {
		if o.Status != shutdown.Completed {
			t.Errorf("component %q ended %v, want completed after a clean shutdown", o.Component, o.Status)
		}
	}
}

func TestAssemble_ShutdownWaitsForADetachedTaskBeforeReturning(t *testing.T) {
	pool := dbtest.Pool(t)
	redisClient := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = redisClient.Close() })
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	tracker := testTracker(t)
	assembly, err := wiring.Assemble(ctx, jwksConfig(t), wiring.Handles{Pool: pool, Redis: redisClient, Transport: refuseEgress{}, Tracker: tracker})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	release := make(chan struct{})
	var finished atomic.Bool
	started := make(chan struct{})
	if !tracker.LaunchWithin(ctx, "test.write", time.Minute, func(context.Context) {
		close(started)
		<-release
		finished.Store(true)
	}) {
		t.Fatal("precondition: the task was refused")
	}
	<-started

	cancel()
	returned := make(chan struct{})
	go func() {
		assembly.Shutdown(t.Context())
		close(returned)
	}()

	timingtest.Until(t, 10*time.Second, "Shutdown to reach the drain of detached tasks", func() bool {
		return !tracker.LaunchWithin(ctx, "test.probe", time.Minute, func(context.Context) {})
	})
	select {
	case <-returned:
		t.Fatal("Shutdown returned while a detached task was still running, so the datastores would close under it")
	default:
	}
	close(release)
	timingtest.Until(t, 10*time.Second, "Shutdown to return after the task finished", func() bool {
		select {
		case <-returned:
			return true
		default:
			return false
		}
	})
	if !finished.Load() {
		t.Error("Shutdown returned before the detached task finished")
	}
}

func TestAssemble_AnUnreachableDatabaseDegradesHealth(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	assembly, err := wiring.Assemble(ctx, jwksConfig(t), wiring.Handles{Pool: unreachablePool(t), Transport: refuseEgress{}, Tracker: testTracker(t)})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}

	rec := httptest.NewRecorder()
	assembly.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil))
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), `"status":"degraded"`) {
		t.Errorf("GET /health with an unreachable database = %d %s, want 503 degraded", rec.Code, rec.Body)
	}
	cancel()
	assembly.Shutdown(t.Context())
}
