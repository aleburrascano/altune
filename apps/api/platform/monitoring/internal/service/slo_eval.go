package service

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	SLOLiveInterval  = time.Minute
	sloSlowInterval  = 5 * time.Minute
	sloSlowQuery     = 50 * time.Millisecond
	sloStatementTime = 5 * time.Second
	sloHour          = time.Hour
	sloDay           = 24 * time.Hour
)

var (
	ErrSLONotEvaluated = errors.New("slo: not evaluated yet")
	ErrSLOStale        = errors.New("slo: the last read failed, so this is the previous result")
	ErrSLOEvalConfig   = errors.New("slo: evaluator misconfigured")
)

type SLOEvalDeps struct {
	Store   ports.SLOStore
	Routes  ports.RouteOutcomeReader
	Clock   clock.Func
	Specs   []domain.SLOSpec
	Queries []domain.SLOQuery
	Alerts  []domain.SLOAlertSpec
}

type sloMember struct {
	spec   domain.SLOSpec
	policy domain.BurnPolicy
}

type liveGroup struct {
	query   domain.SLOQuery
	policy  domain.BurnPolicy
	members []sloMember
}

type rollGroup struct {
	query   domain.SLOQuery
	members []domain.SLOSpec
}

type sloResult struct {
	long, short  domain.WindowCounts
	liveAt       time.Time
	liveStale    bool
	hour, day    domain.WindowCounts
	today        domain.WindowCounts
	finished     domain.WindowCounts
	rollAt       time.Time
	groupFailed  bool
	totalsFailed bool
}

type SLOEvaluator struct {
	store       ports.SLOStore
	routes      ports.RouteOutcomeReader
	readsRoutes bool
	filters     map[domain.SLOQueryID]domain.RouteFilter
	clock       clock.Func
	specs       []domain.SLOSpec
	policies    map[string]domain.BurnPolicy
	live        []liveGroup
	roll        []rollGroup

	mu          sync.Mutex
	results     map[string]*sloResult
	lastLive    time.Time
	lastRollup  time.Time
	lowered     bool
	slowest     domain.SLOQueryID
	slowestTook time.Duration
}

var (
	_ ports.SLOBurnReader   = (*SLOEvaluator)(nil)
	_ ports.SLOReportReader = (*SLOEvaluator)(nil)
)

func NewSLOEvaluator(d SLOEvalDeps) (*SLOEvaluator, error) {
	if d.Store == nil || d.Clock == nil {
		return nil, fmt.Errorf("%w: a store and a clock are required", ErrSLOEvalConfig)
	}
	e := &SLOEvaluator{
		store: d.Store, routes: d.Routes, readsRoutes: d.Routes != nil, filters: map[domain.SLOQueryID]domain.RouteFilter{},
		clock: d.Clock, specs: slices.Clone(d.Specs),
		policies: domain.BurnPolicies(d.Alerts), results: map[string]*sloResult{},
	}
	queries := make(map[domain.SLOQueryID]domain.SLOQuery, len(d.Queries))
	for _, q := range d.Queries {
		queries[q.ID] = q
	}
	if err := e.group(queries); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *SLOEvaluator) group(queries map[domain.SLOQueryID]domain.SLOQuery) error {
	rolls := map[domain.SLOQueryID]*rollGroup{}
	lives := map[string]*liveGroup{}
	for _, declared := range e.specs {
		spec, q, ok, err := e.queryOf(declared, queries)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		e.results[spec.Name] = &sloResult{}
		if rolls[q.ID] == nil {
			rolls[q.ID] = &rollGroup{query: q}
		}
		rolls[q.ID].members = append(rolls[q.ID].members, spec)
		if !domain.IsHeadline(spec) {
			continue
		}
		policy, err := domain.PolicyFor(e.policies, spec)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrSLOEvalConfig, err)
		}
		key := string(q.ID) + "/" + spec.Policy
		if lives[key] == nil {
			lives[key] = &liveGroup{query: q, policy: policy}
		}
		lives[key].members = append(lives[key].members, sloMember{spec: spec, policy: policy})
	}
	for _, g := range rolls {
		e.roll = append(e.roll, *g)
	}
	for _, g := range lives {
		e.live = append(e.live, *g)
	}
	slices.SortFunc(e.roll, func(a, b rollGroup) int { return strings.Compare(string(a.query.ID), string(b.query.ID)) })
	slices.SortFunc(e.live, func(a, b liveGroup) int { return strings.Compare(string(a.query.ID), string(b.query.ID)) })
	return nil
}

func (e *SLOEvaluator) queryOf(spec domain.SLOSpec, queries map[domain.SLOQueryID]domain.SLOQuery) (domain.SLOSpec, domain.SLOQuery, bool, error) {
	if domain.IsRoute(spec) {
		return e.routeQuery(spec)
	}
	if !domain.IsEvaluable(spec) {
		return spec, domain.SLOQuery{}, false, nil
	}
	q, ok := queries[spec.Query]
	if !ok {
		return spec, q, false, fmt.Errorf("%w: %s reads query %s, which is not generated", ErrSLOEvalConfig, spec.Name, spec.Query)
	}
	return spec, q, true, nil
}

func (e *SLOEvaluator) routeQuery(spec domain.SLOSpec) (domain.SLOSpec, domain.SLOQuery, bool, error) {
	if !e.readsRoutes {
		return spec, domain.SLOQuery{}, false, nil
	}
	q := domain.SLOQuery{ID: domain.RouteQueryID(spec)}
	e.filters[q.ID] = domain.RouteFilterOf(spec)
	spec.Column = domain.RouteGoodColumn
	return spec, q, true, nil
}

func (e *SLOEvaluator) fetch(ctx context.Context, id domain.SLOQueryID, since, until time.Time) ([]domain.SLOQueryRow, error) {
	filter, isRoute := e.filters[id]
	if !isRoute {
		return e.store.RunQuery(ctx, id, since, until)
	}
	counts, err := e.routes.RouteCounts(ctx, filter, since, until)
	if err != nil {
		return nil, err
	}
	return []domain.SLOQueryRow{{Total: counts.Total, Good: map[string]uint64{domain.RouteGoodColumn: counts.Good}}}, nil
}

func (e *SLOEvaluator) statement(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, sloStatementTime)
}

func (e *SLOEvaluator) query(ctx context.Context, id domain.SLOQueryID, since, until time.Time) ([]domain.SLOQueryRow, time.Duration, error) {
	stmtCtx, cancel := e.statement(ctx)
	defer cancel()
	start := e.clock()
	rows, err := e.fetch(stmtCtx, id, since, until)
	took := e.clock().Sub(start)
	if err != nil {
		return nil, took, fmt.Errorf("slo query %s: %w", id, err)
	}
	return rows, took, nil
}

func columnCounts(rows []domain.SLOQueryRow, column string) domain.WindowCounts {
	var c domain.WindowCounts
	for _, row := range rows {
		c.Total += row.Total
		c.Good += min(row.Good[column], row.Total)
	}
	return c
}

func (e *SLOEvaluator) liveInterval() time.Duration {
	if e.lowered {
		return sloSlowInterval
	}
	return SLOLiveInterval
}

func (e *SLOEvaluator) Live(ctx context.Context) error {
	now := e.clock().UTC()
	e.mu.Lock()
	skip := !e.lastLive.IsZero() && now.Sub(e.lastLive) < e.liveInterval()-time.Second
	e.mu.Unlock()
	if skip {
		return nil
	}
	var errs []error
	var slowest domain.SLOQueryID
	var slowestTook time.Duration
	for _, g := range e.live {
		took, err := e.liveGroup(ctx, g, now)
		if err != nil {
			errs = append(errs, err)
		}
		if took > slowestTook {
			slowest, slowestTook = g.query.ID, took
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	e.lastLive = now
	e.slowest, e.slowestTook = slowest, slowestTook
	e.lowered = slowestTook > sloSlowQuery
	return errors.Join(errs...)
}

func (e *SLOEvaluator) liveGroup(ctx context.Context, g liveGroup, now time.Time) (time.Duration, error) {
	until := now.Add(-domain.JudgeLag(g.query))
	long, tookLong, errLong := e.query(ctx, g.query.ID, until.Add(-g.policy.Long), until)
	short, tookShort, errShort := e.query(ctx, g.query.ID, until.Add(-g.policy.Short), until)
	err := errors.Join(errLong, errShort)
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, m := range g.members {
		r := e.results[m.spec.Name]
		if err != nil {
			r.liveStale = true
			continue
		}
		r.long, r.short = columnCounts(long, m.spec.Column), columnCounts(short, m.spec.Column)
		r.liveAt, r.liveStale = now, false
	}
	return max(tookLong, tookShort), err
}

func (e *SLOEvaluator) BurnWindows(slo string) (long, short domain.WindowCounts, err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	r := e.results[slo]
	if r == nil || r.liveAt.IsZero() {
		return long, short, ErrSLONotEvaluated
	}
	if r.liveStale {
		return r.long, r.short, ErrSLOStale
	}
	return r.long, r.short, nil
}

func (e *SLOEvaluator) Conditions() []domain.Condition {
	var members []sloMember
	for _, g := range e.live {
		members = append(members, g.members...)
	}
	return featureBurnConditions(members, e, e.clock)
}

func dayStart(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func (e *SLOEvaluator) Rollup(ctx context.Context) error {
	now := e.clock().UTC()
	today := dayStart(now)
	var errs []error
	for _, g := range e.roll {
		err := e.rollGroup(ctx, g, now, today)
		e.mu.Lock()
		for _, m := range g.members {
			e.results[m.Name].groupFailed = err != nil
		}
		e.mu.Unlock()
		if err != nil {
			errs = append(errs, err)
		}
	}
	errs = append(errs, e.refreshFinished(ctx, today))
	e.mu.Lock()
	e.lastRollup = now
	e.mu.Unlock()
	return errors.Join(errs...)
}

func (e *SLOEvaluator) rollGroup(ctx context.Context, g rollGroup, now, today time.Time) error {
	until := now.Add(-domain.JudgeLag(g.query))
	if _, err := e.rollDay(ctx, g, today.AddDate(0, 0, -1), today); err != nil {
		return err
	}
	todayRows, err := e.rollDay(ctx, g, today, until)
	if err != nil {
		return err
	}
	hour, _, err := e.query(ctx, g.query.ID, until.Add(-sloHour), until)
	if err != nil {
		return err
	}
	day, _, err := e.query(ctx, g.query.ID, until.Add(-sloDay), until)
	if err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, m := range g.members {
		r := e.results[m.Name]
		r.today = columnCounts(todayRows, m.Column)
		r.hour, r.day = columnCounts(hour, m.Column), columnCounts(day, m.Column)
		r.rollAt = now
	}
	return nil
}

func (e *SLOEvaluator) rollDay(ctx context.Context, g rollGroup, day, until time.Time) ([]domain.SLOQueryRow, error) {
	if !until.After(day) {
		return nil, nil
	}
	rows, _, err := e.query(ctx, g.query.ID, day, until)
	if err != nil {
		return nil, err
	}
	var daily []domain.SLODailyRow
	for _, m := range g.members {
		for _, row := range rows {
			daily = append(daily, domain.SLODailyRow{
				SLO: m.Name, Platform: row.Platform, AppVersion: row.AppVersion,
				Good: min(row.Good[m.Column], row.Total), Total: row.Total,
			})
		}
	}
	if len(daily) == 0 {
		return rows, nil
	}
	stmtCtx, cancel := e.statement(ctx)
	defer cancel()
	if err := e.store.UpsertDaily(stmtCtx, day, daily); err != nil {
		return nil, fmt.Errorf("slo upsert %s: %w", day.Format(time.DateOnly), err)
	}
	return rows, nil
}

func (e *SLOEvaluator) refreshFinished(ctx context.Context, today time.Time) error {
	byWindow := map[int][]string{}
	for _, g := range e.roll {
		for _, m := range g.members {
			byWindow[m.WindowDays] = append(byWindow[m.WindowDays], m.Name)
		}
	}
	var errs []error
	for days, names := range byWindow {
		errs = append(errs, e.refreshWindow(ctx, today, days, names))
	}
	return errors.Join(errs...)
}

func (e *SLOEvaluator) refreshWindow(ctx context.Context, today time.Time, days int, names []string) error {
	stmtCtx, cancel := e.statement(ctx)
	totals, err := e.store.DailyTotals(stmtCtx, today.AddDate(0, 0, -(days-1)), today)
	cancel()
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, name := range names {
		e.results[name].totalsFailed = err != nil
	}
	if err != nil {
		return fmt.Errorf("slo daily totals: %w", err)
	}
	finished := make(map[string]domain.WindowCounts, len(totals))
	for _, t := range totals {
		finished[t.SLO] = domain.WindowCounts{Good: t.Good, Total: t.Total}
	}
	for _, name := range names {
		e.results[name].finished = finished[name]
	}
	return nil
}

func (e *SLOEvaluator) SLOReport() domain.SLOReport {
	e.mu.Lock()
	defer e.mu.Unlock()
	report := domain.SLOReport{
		Evaluating: true, LiveInterval: e.liveInterval(), LiveCadenceLowered: e.lowered,
		SlowestQuery: e.slowest, SlowestQueryTook: e.slowestTook,
		LastLiveAt: e.lastLive, LastRollupAt: e.lastRollup,
	}
	for _, spec := range e.specs {
		report.Statuses = append(report.Statuses, e.status(spec))
	}
	return report
}

func (e *SLOEvaluator) status(spec domain.SLOSpec) domain.SLOStatus {
	st := domain.SLOStatus{Spec: spec, State: domain.SLOStateNotEvaluating}
	if domain.HasPendingEvents(spec) {
		st.State = domain.SLOStatePendingEvents
		return st
	}
	r := e.results[spec.Name]
	if r == nil {
		return st
	}
	if r.groupFailed || r.totalsFailed {
		st.State = domain.SLOStateStale
	}
	if r.rollAt.IsZero() && r.liveAt.IsZero() {
		return st
	}
	st.Counts = domain.WindowCounts{Good: r.finished.Good + r.today.Good, Total: r.finished.Total + r.today.Total}
	st.Burn24h = domain.BurnRate(r.day, spec.Target)
	st.Burn1h = domain.BurnRate(r.hour, spec.Target)
	st.EvaluatedAt = r.rollAt
	st.State = domain.SLOStateOK
	if domain.IsHeadline(spec) {
		e.applyLive(&st, r)
	}
	if r.groupFailed || r.totalsFailed {
		st.State = domain.SLOStateStale
	}
	return st
}

func (e *SLOEvaluator) applyLive(st *domain.SLOStatus, r *sloResult) {
	policy := e.policies[st.Spec.Policy]
	if r.liveAt.After(st.EvaluatedAt) {
		st.EvaluatedAt = r.liveAt
	}
	if r.liveStale {
		st.State = domain.SLOStateStale
		return
	}
	if r.liveAt.IsZero() {
		return
	}
	if policy.Long == sloHour {
		st.Burn1h = domain.BurnRate(r.long, st.Spec.Target)
	}
	if policy.Burning(r.long, r.short, st.Spec.Target) {
		st.State = domain.SLOStateBurning
	}
}
