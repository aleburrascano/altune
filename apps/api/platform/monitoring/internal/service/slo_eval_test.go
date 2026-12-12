package service_test

import (
	"altune/api/platform/monitoring/internal/adapters/memory"
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"
)

var sloSpecs = []domain.SLOSpec{
	{Name: "playback-start-1s", Feature: "playback", Tier: "headline", Shape: "timed", Target: 0.95, WindowDays: 28, Policy: "default", Query: "q1", Column: "good_0"},
	{Name: "playback-no-stall", Feature: "playback", Tier: "headline", Shape: "timed", Target: 0.99, WindowDays: 28, Policy: "default", Query: "q1", Column: "good_1"},
	{Name: "search-results-1s", Feature: "search", Tier: "headline", Shape: "instance", Target: 0.995, WindowDays: 28, Policy: "default", Query: "q2", Column: "good_0"},
	{Name: "search-diagnostic", Feature: "search", Tier: "diagnostic", Shape: "instance", Target: 0.95, WindowDays: 28, Query: "q2", Column: "good_1"},
	{Name: "offline-pending", Feature: "offline", Tier: "headline", Shape: "timed", Target: 0.99, WindowDays: 28, Policy: "default", Query: "q3", Column: "good_0", Pending: []string{"save_requested"}},
	{Name: "account-route", Feature: "account", Tier: "headline", Shape: "route", Target: 0.999, WindowDays: 28, Policy: "default"},
}

var sloQueries = []domain.SLOQuery{
	{ID: "q1", GraceMillis: 35000},
	{ID: "q2"},
	{ID: "q3", GraceMillis: 35000},
}

var sloAlerts = []domain.SLOAlertSpec{
	{Name: "default", Threshold: 14.4, LongSeconds: 3600, ShortSeconds: 300, MinTotal: 20, MinBad: 3},
}

func sloEvalNow() time.Time { return testNow.UTC() }

func newEvaluator(t *testing.T, store *memory.SLOStore, clk *clocktest.Manual) *service.SLOEvaluator {
	t.Helper()
	e, err := service.NewSLOEvaluator(service.SLOEvalDeps{Store: store, Clock: clk.Func(), Specs: sloSpecs, Queries: sloQueries, Alerts: sloAlerts})
	if err != nil {
		t.Fatalf("NewSLOEvaluator: %v", err)
	}
	return e
}

func addMany(store *memory.SLOStore, id domain.SLOQueryID, at time.Time, total, good int, goodColumns ...string) {
	for i := range total {
		if i < good {
			store.Add(id, at, "web", "1.0", goodColumns...)
			continue
		}
		store.Add(id, at, "web", "1.0")
	}
}

func statusOf(t *testing.T, e *service.SLOEvaluator, name string) domain.SLOStatus {
	t.Helper()
	for _, st := range e.SLOReport().Statuses {
		if st.Spec.Name == name {
			return st
		}
	}
	t.Fatalf("no status for %s", name)
	return domain.SLOStatus{}
}

func TestSLOEvaluator_RefusesAnIncompleteOrUnknownDefinition(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	cases := map[string]service.SLOEvalDeps{
		"no store":      {Clock: clk.Func(), Specs: sloSpecs, Queries: sloQueries, Alerts: sloAlerts},
		"no clock":      {Store: memory.NewSLOStore(), Specs: sloSpecs, Queries: sloQueries, Alerts: sloAlerts},
		"unknown query": {Store: memory.NewSLOStore(), Clock: clk.Func(), Specs: sloSpecs, Alerts: sloAlerts, Queries: sloQueries[:1]},
		"unknown alert": {Store: memory.NewSLOStore(), Clock: clk.Func(), Specs: sloSpecs, Queries: sloQueries},
	}
	for name, deps := range cases {
		if _, err := service.NewSLOEvaluator(deps); !errors.Is(err, service.ErrSLOEvalConfig) {
			t.Errorf("%s: error = %v, want ErrSLOEvalConfig", name, err)
		}
	}
}

func TestSLOEvaluator_LiveWindowsEndAJudgeLagAgoAndOnlyHeadlineSLOsRun(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	store := memory.NewSLOStore()
	now := sloEvalNow()
	addMany(store, "q1", now.Add(-time.Minute), 10, 10, "good_0", "good_1")
	addMany(store, "q1", now.Add(-10*time.Second), 5, 0)
	e := newEvaluator(t, store, clk)

	if err := e.Live(t.Context()); err != nil {
		t.Fatalf("Live: %v", err)
	}

	long, short, err := e.BurnWindows("playback-start-1s")
	if err != nil {
		t.Fatalf("BurnWindows: %v", err)
	}
	if long.Total != 10 || short.Total != 10 {
		t.Errorf("windows hold %d and %d, want 10 each: the 5 starts newer than the 35 s judge lag must not be read yet", long.Total, short.Total)
	}
	if _, _, err := e.BurnWindows("search-diagnostic"); !errors.Is(err, service.ErrSLONotEvaluated) {
		t.Errorf("a diagnostic SLO has live windows: %v", err)
	}
	if _, _, err := e.BurnWindows("offline-pending"); !errors.Is(err, service.ErrSLONotEvaluated) {
		t.Errorf("a pending SLO has live windows: %v", err)
	}
	if runs := store.QueryRuns(); runs != 4 {
		t.Errorf("%d queries ran, want 4 (two windows for each of the two headline queries)", runs)
	}
}

func TestSLOEvaluator_AStoreFailureKeepsTheLastResultAndMarksItStale(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	store := memory.NewSLOStore()
	addMany(store, "q2", sloEvalNow().Add(-time.Minute), 10, 9, "good_0")
	e := newEvaluator(t, store, clk)
	if err := e.Live(t.Context()); err != nil {
		t.Fatalf("Live: %v", err)
	}
	if err := e.Rollup(t.Context()); err != nil {
		t.Fatalf("Rollup: %v", err)
	}
	before := statusOf(t, e, "search-results-1s")

	store.FailQueries(errors.New("db down"))
	clk.Advance(2 * time.Minute)
	if err := e.Live(t.Context()); err == nil {
		t.Fatal("Live hid a store failure, so the job would never report as failing")
	}

	after := statusOf(t, e, "search-results-1s")
	if after.State != domain.SLOStateStale || after.Counts != before.Counts {
		t.Errorf("status = %+v, want stale with the last counts %+v", after, before.Counts)
	}
	long, _, err := e.BurnWindows("search-results-1s")
	if !errors.Is(err, service.ErrSLOStale) || long.Total != 10 {
		t.Errorf("BurnWindows = (%+v, %v), want the last windows and ErrSLOStale", long, err)
	}

	store.FailQueries(nil)
	clk.Advance(2 * time.Minute)
	if err := e.Live(t.Context()); err != nil {
		t.Fatalf("Live after recovery: %v", err)
	}
	if got := statusOf(t, e, "search-results-1s").State; got == domain.SLOStateStale {
		t.Error("the status stayed stale after a good read")
	}
}

func TestSLOEvaluator_ARollupFailureMarksEveryAffectedSLOStale(t *testing.T) {
	cases := map[string]func(*memory.SLOStore){
		"query":  func(s *memory.SLOStore) { s.FailQueries(errors.New("boom")) },
		"upsert": func(s *memory.SLOStore) { s.FailUpserts(errors.New("boom")) },
		"totals": func(s *memory.SLOStore) { s.FailTotals(errors.New("boom")) },
	}
	for name, fail := range cases {
		t.Run(name, func(t *testing.T) {
			clk := clocktest.NewManual(testNow)
			store := memory.NewSLOStore()
			addMany(store, "q2", sloEvalNow().Add(-time.Hour), 4, 4, "good_0")
			fail(store)
			e := newEvaluator(t, store, clk)

			if err := e.Rollup(t.Context()); err == nil {
				t.Fatal("Rollup hid the failure")
			}

			if got := statusOf(t, e, "search-diagnostic").State; got != domain.SLOStateStale {
				t.Errorf("state = %s, want stale", got)
			}
		})
	}
}

func TestSLOEvaluator_RollupIsIdempotentAndAbsorbsALateEventOnce(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	store := memory.NewSLOStore()
	now := sloEvalNow()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	addMany(store, "q2", today.Add(-23*time.Hour), 10, 8, "good_0")
	addMany(store, "q2", today.Add(time.Hour), 5, 5, "good_0")
	older := today.AddDate(0, 0, -3)
	addMany(store, "q2", older.Add(time.Hour), 7, 7, "good_0")
	e := newEvaluator(t, store, clk)

	for range 2 {
		if err := e.Rollup(t.Context()); err != nil {
			t.Fatalf("Rollup: %v", err)
		}
	}
	st := statusOf(t, e, "search-results-1s")
	if st.Counts.Good != 13 || st.Counts.Total != 15 {
		t.Errorf("counts after two rollups = %+v, want 13 of 15 (yesterday and today only)", st.Counts)
	}

	addMany(store, "q2", today.Add(-23*time.Hour), 1, 0)
	if err := e.Rollup(t.Context()); err != nil {
		t.Fatalf("Rollup: %v", err)
	}
	st = statusOf(t, e, "search-results-1s")
	if st.Counts.Good != 13 || st.Counts.Total != 16 {
		t.Errorf("counts after a late bad event = %+v, want 13 of 16", st.Counts)
	}
	if st.State != domain.SLOStateOK || st.EvaluatedAt.IsZero() {
		t.Errorf("state = %s evaluated at %v, want ok and a time", st.State, st.EvaluatedAt)
	}
}

func TestSLOEvaluator_NeverRewritesADayOlderThanYesterday(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	store := memory.NewSLOStore()
	now := sloEvalNow()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	old := today.AddDate(0, 0, -5)
	if err := store.UpsertDaily(t.Context(), old, []domain.SLODailyRow{{SLO: "search-results-1s", Platform: "web", AppVersion: "1.0", Good: 90, Total: 100}}); err != nil {
		t.Fatal(err)
	}
	addMany(store, "q2", old.Add(time.Hour), 3, 0)
	e := newEvaluator(t, store, clk)

	if err := e.Rollup(t.Context()); err != nil {
		t.Fatalf("Rollup: %v", err)
	}

	if st := statusOf(t, e, "search-results-1s"); st.Counts.Good != 90 || st.Counts.Total != 100 {
		t.Errorf("counts = %+v, want the stored 90 of 100 untouched", st.Counts)
	}
}

func TestSLOEvaluator_StatusSaysPendingNotEvaluatingBurningAndOK(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	store := memory.NewSLOStore()
	now := sloEvalNow()
	addMany(store, "q2", now.Add(-time.Minute), 30, 5, "good_0")
	addMany(store, "q1", now.Add(-time.Minute), 100, 100, "good_0", "good_1")
	e := newEvaluator(t, store, clk)

	if got := statusOf(t, e, "search-results-1s").State; got != domain.SLOStateNotEvaluating {
		t.Errorf("before a pass the state is %s, want not-evaluating", got)
	}
	if err := e.Live(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := e.Rollup(t.Context()); err != nil {
		t.Fatal(err)
	}

	want := map[string]domain.SLOState{
		"search-results-1s": domain.SLOStateBurning,
		"playback-start-1s": domain.SLOStateOK,
		"search-diagnostic": domain.SLOStateOK,
		"offline-pending":   domain.SLOStatePendingEvents,
		"account-route":     domain.SLOStateNotEvaluating,
	}
	for name, state := range want {
		if got := statusOf(t, e, name).State; got != state {
			t.Errorf("%s: state = %s, want %s", name, got, state)
		}
	}
	burning := statusOf(t, e, "search-results-1s")
	if burning.Burn1h < 100 || burning.Counts.Total != 30 {
		t.Errorf("burning status = %+v, want a 1 h burn over 100 and 30 events", burning)
	}
	report := e.SLOReport()
	if !report.Evaluating || report.LiveInterval != time.Minute || report.LastRollupAt.IsZero() {
		t.Errorf("report = %+v", report)
	}
}

type slowStore struct {
	*memory.SLOStore
	clk  *clocktest.Manual
	took time.Duration
}

func (s *slowStore) RunQuery(ctx context.Context, id domain.SLOQueryID, since, until time.Time) ([]domain.SLOQueryRow, error) {
	s.clk.Advance(s.took)
	rows, err := s.SLOStore.RunQuery(ctx, id, since, until)
	if err != nil {
		return nil, fmt.Errorf("memory store: %w", err)
	}
	return rows, nil
}

func TestSLOEvaluator_ASlowHeadlineQueryDropsTheLiveCadenceAndAFastOneRestoresIt(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	inner := memory.NewSLOStore()
	store := &slowStore{SLOStore: inner, clk: clk, took: 60 * time.Millisecond}
	e, err := service.NewSLOEvaluator(service.SLOEvalDeps{Store: store, Clock: clk.Func(), Specs: sloSpecs, Queries: sloQueries, Alerts: sloAlerts})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Live(t.Context()); err != nil {
		t.Fatal(err)
	}
	report := e.SLOReport()
	if !report.LiveCadenceLowered || report.LiveInterval != 5*time.Minute || report.SlowestQueryTook != 60*time.Millisecond || report.SlowestQuery == "" {
		t.Fatalf("report = %+v, want a 5 min cadence and the slowest query measured at 60 ms", report)
	}

	runs := inner.QueryRuns()
	clk.Advance(time.Minute)
	if err := e.Live(t.Context()); err != nil {
		t.Fatal(err)
	}
	if inner.QueryRuns() != runs {
		t.Error("a pass one minute later ran queries while the cadence is 5 min")
	}

	store.took = 10 * time.Millisecond
	clk.Advance(5 * time.Minute)
	if err := e.Live(t.Context()); err != nil {
		t.Fatal(err)
	}
	if inner.QueryRuns() == runs {
		t.Fatal("no pass ran after the 5 min cadence elapsed")
	}
	if e.SLOReport().LiveCadenceLowered {
		t.Error("the cadence stayed lowered after a fast pass")
	}
}

type deadlineStore struct {
	*memory.SLOStore
	deadlines *[]time.Duration
}

func (s deadlineStore) RunQuery(ctx context.Context, id domain.SLOQueryID, since, until time.Time) ([]domain.SLOQueryRow, error) {
	left := -time.Second
	if d, ok := ctx.Deadline(); ok {
		left = d.Sub(clock.Now())
	}
	*s.deadlines = append(*s.deadlines, left)
	rows, err := s.SLOStore.RunQuery(ctx, id, since, until)
	if err != nil {
		return nil, fmt.Errorf("memory store: %w", err)
	}
	return rows, nil
}

func TestSLOEvaluator_EveryQueryRunsUnderAFiveSecondStatementTimeout(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	var deadlines []time.Duration
	store := deadlineStore{SLOStore: memory.NewSLOStore(), deadlines: &deadlines}
	e, err := service.NewSLOEvaluator(service.SLOEvalDeps{Store: store, Clock: clk.Func(), Specs: sloSpecs, Queries: sloQueries, Alerts: sloAlerts})
	if err != nil {
		t.Fatal(err)
	}

	if err := e.Live(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := e.Rollup(t.Context()); err != nil {
		t.Fatal(err)
	}

	if len(deadlines) == 0 {
		t.Fatal("no query ran")
	}
	for _, left := range deadlines {
		if left <= 4*time.Second || left > 5*time.Second {
			t.Errorf("a query ran with %v left, want a deadline of 5 s", left)
		}
	}
}

type fakeRoutes struct {
	counts domain.WindowCounts
	err    error
	asked  []domain.RouteFilter
}

func (f *fakeRoutes) RouteCounts(_ context.Context, filter domain.RouteFilter, _, _ time.Time) (domain.WindowCounts, error) {
	f.asked = append(f.asked, filter)
	return f.counts, f.err
}

var routeSpecs = []domain.SLOSpec{
	{Name: "account-no-expired", Feature: "account", Tier: "headline", Shape: "route", Target: 0.999, WindowDays: 28, Policy: "default", Route: "any authenticated", RouteNotRejectReason: "expired"},
	{Name: "account-not-throttled", Feature: "account", Tier: "diagnostic", Shape: "route", Target: 0.999, WindowDays: 28, Route: "POST /auth/v1/token", RouteNotStatus: 429},
}

func newRouteEvaluator(t *testing.T, routes *fakeRoutes, clk *clocktest.Manual) *service.SLOEvaluator {
	t.Helper()
	deps := service.SLOEvalDeps{Store: memory.NewSLOStore(), Clock: clk.Func(), Specs: routeSpecs, Alerts: sloAlerts}
	if routes != nil {
		deps.Routes = routes
	}
	e, err := service.NewSLOEvaluator(deps)
	if err != nil {
		t.Fatalf("NewSLOEvaluator: %v", err)
	}
	return e
}

func TestSLOEvaluator_ARouteSLOReadsItsCountsFromTheRouteOutcomesAndBurns(t *testing.T) {
	routes := &fakeRoutes{counts: domain.WindowCounts{Good: 70, Total: 100}}
	e := newRouteEvaluator(t, routes, clocktest.NewManual(testNow))

	if err := e.Live(t.Context()); err != nil {
		t.Fatalf("Live: %v", err)
	}
	if err := e.Rollup(t.Context()); err != nil {
		t.Fatalf("Rollup: %v", err)
	}

	long, short, err := e.BurnWindows("account-no-expired")
	if err != nil || long != routes.counts || short != routes.counts {
		t.Fatalf("BurnWindows = %+v, %+v, %v, want the route counts in both windows", long, short, err)
	}
	st := statusOf(t, e, "account-no-expired")
	if attained, ok := domain.Attainment(st.Counts); st.State != domain.SLOStateBurning || !ok || attained != 0.7 {
		t.Errorf("status = %s with %+v, want burning at 70%% of the route counts", st.State, st.Counts)
	}
	if st := statusOf(t, e, "account-not-throttled"); st.State != domain.SLOStateOK {
		t.Errorf("the diagnostic route SLO = %s, want ok", st.State)
	}
	want := domain.RouteFilter{Route: "POST /auth/v1/token", NotStatus: 429}
	if !slices.Contains(routes.asked, want) || !slices.Contains(routes.asked, domain.RouteFilter{Route: "any authenticated", NotRejectReason: "expired"}) {
		t.Errorf("filters asked = %+v, want each SLO's own route, status and reason", routes.asked)
	}
}

func TestSLOEvaluator_ARouteSLOWithoutARouteReaderIsNotEvaluated(t *testing.T) {
	e := newRouteEvaluator(t, nil, clocktest.NewManual(testNow))

	if st := statusOf(t, e, "account-no-expired"); st.State != domain.SLOStateNotEvaluating {
		t.Errorf("status = %s, want not-evaluating", st.State)
	}
}

func TestSLOEvaluator_AFailedRouteReadKeepsTheLastWindowsAndMarksThemStale(t *testing.T) {
	clk := clocktest.NewManual(testNow)
	routes := &fakeRoutes{counts: domain.WindowCounts{Good: 99, Total: 100}}
	e := newRouteEvaluator(t, routes, clk)
	if err := e.Live(t.Context()); err != nil {
		t.Fatalf("first Live: %v", err)
	}
	clk.Advance(2 * time.Minute)
	routes.err = errors.New("database down")

	if err := e.Live(t.Context()); err == nil {
		t.Fatal("Live after a failed read = nil, want the error")
	}

	long, _, err := e.BurnWindows("account-no-expired")
	if !errors.Is(err, service.ErrSLOStale) || long.Total != 100 {
		t.Errorf("BurnWindows = %+v, %v, want the previous 100 and ErrSLOStale", long, err)
	}
}
