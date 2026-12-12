package persistence_test

import (
	"altune/api/platform/monitoring/internal/adapters/persistence"
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/dbtest"
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	burstUser    = "00000000-0000-4000-8000-000000000b02"
	burstJourney = 25
	maxBurstLag  = time.Minute

	burstOpenVersion = "burst"

	burstMonitorInterval = 3 * time.Hour
)

var burstNow = time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

func burstSpecs(t *testing.T) []domain.SLOSpec {
	t.Helper()
	graces := map[domain.SLOQueryID]int{}
	for _, q := range domain.SLOQueries() {
		graces[q.ID] = q.GraceMillis
	}
	seen := map[string]bool{}
	var specs []domain.SLOSpec
	for _, spec := range domain.SLOSpecs() {
		if !domain.IsHeadline(spec) || spec.Shape == domain.SLOShapeRoute || seen[spec.Feature] || time.Duration(graces[spec.Query])*time.Millisecond > maxBurstLag {
			continue
		}
		seen[spec.Feature] = true
		spec.Pending = nil
		specs = append(specs, spec)
		if len(specs) == 2 {
			return specs
		}
	}
	t.Fatal("the generated definitions hold no two headline SLOs of different features that judge within a minute")
	return nil
}

func seedBurst(t *testing.T, pool *pgxpool.Pool, journeys synthJourneys, at time.Time) {
	t.Helper()
	for i := range burstJourney {
		for _, event := range journeys.Bad {
			payload, err := json.Marshal(event.Payload)
			if err != nil {
				t.Fatalf("encode payload: %v", err)
			}
			sum := sha1.Sum([]byte(fmt.Sprintf("%s-%d-%d", event.CorrelationID, at.Unix(), i)))
			correlation := fmt.Sprintf("%x-%x-%x-%x-%x", sum[0:4], sum[4:6], sum[6:8], sum[8:10], sum[10:16])
			occurred := at.Add(time.Duration(event.OffsetMs) * time.Millisecond)
			if _, err := pool.Exec(t.Context(), burstInsert(event.Table), burstArguments(event, correlation, string(payload), occurred)...); err != nil {
				t.Fatalf("seed %s %s: %v", event.Table, event.EventType, err)
			}
		}
	}
}

func burstInsert(table string) string {
	if table == openTable {
		return `INSERT INTO open_client_events (event_type, event_id, correlation_id, payload, occurred_at, platform, app_version)
			 VALUES ($1, uuid_generate_v4(), $2, $3::jsonb, $4, $6, $5)`
	}
	return `INSERT INTO ` + table + ` (user_id, event_type, correlation_id, payload, occurred_at, platform, app_version, synced_from_prod)
		 VALUES ($1, $2, $3, $4::jsonb, $5, $6, '1.0', false)`
}

func burstArguments(event synthEvent, correlation, payload string, occurred time.Time) []any {
	if event.Table == openTable {
		return []any{event.EventType, correlation, payload, occurred, burstOpenVersion, event.platformOrWeb()}
	}
	return []any{burstUser, event.EventType, correlation, payload, occurred, event.platformOrWeb()}
}

func clearBurst(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	for _, table := range []string{"client_events", "search_events"} {
		if _, err := pool.Exec(t.Context(), `DELETE FROM `+table+` WHERE user_id = $1`, burstUser); err != nil {
			t.Fatalf("clear %s: %v", table, err)
		}
	}
	if _, err := pool.Exec(t.Context(), `DELETE FROM open_client_events WHERE app_version = $1`, burstOpenVersion); err != nil {
		t.Fatalf("clear open_client_events: %v", err)
	}
}

type pageRecorder struct {
	titles []string
	err    error
}

func (p *pageRecorder) Notify(_ context.Context, a domain.Alert) error {
	p.titles = append(p.titles, a.Title)
	return p.err
}

func (p *pageRecorder) Silent() bool { return false }

func livePass(t *testing.T, eval *service.SLOEvaluator, monitor *service.AlertMonitor) {
	t.Helper()
	if err := eval.Live(t.Context()); err != nil {
		t.Fatalf("Live: %v", err)
	}
	if err := monitor.Pass(t.Context()); err != nil {
		t.Fatalf("Pass: %v", err)
	}
}

func readSLODays(t *testing.T, pool *pgxpool.Pool, slo string) map[string][2]int64 {
	t.Helper()
	rows, err := pool.Query(t.Context(), `SELECT day::text, good, total FROM slo_daily WHERE slo = $1`, slo)
	if err != nil {
		t.Fatalf("read slo_daily: %v", err)
	}
	defer rows.Close()
	days := map[string][2]int64{}
	for rows.Next() {
		var day string
		var counts [2]int64
		if err := rows.Scan(&day, &counts[0], &counts[1]); err != nil {
			t.Fatalf("scan: %v", err)
		}
		days[day] = counts
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read slo_daily: %v", err)
	}
	return days
}

func countTitles(titles []string, feature string) int {
	n := 0
	for _, title := range titles {
		if strings.HasSuffix(title, ": "+feature) {
			n++
		}
	}
	return n
}

func burstRig(t *testing.T) (pool *pgxpool.Pool, specs []domain.SLOSpec, clk *clocktest.Manual, eval *service.SLOEvaluator) {
	t.Helper()
	dbtest.RequireIntegration(t)
	pool = dbtest.Pool(t)
	specs = burstSpecs(t)
	clearBurst(t, pool)
	clk = clocktest.NewManual(burstNow)
	eval, err := service.NewSLOEvaluator(service.SLOEvalDeps{
		Store: persistence.NewPostgresSLOStore(pool), Clock: clk.Func(), Specs: specs,
		Queries: domain.SLOQueries(), Alerts: domain.SLOAlerts(),
	})
	if err != nil {
		t.Fatalf("NewSLOEvaluator: %v", err)
	}
	return pool, specs, clk, eval
}

func TestSLOEvaluator_ABadBurstPagesOncePerFeatureStaysQuietWhileRecoveringAndPagesAgainAfterTheLatch(t *testing.T) {
	pool, specs, clk, eval := burstRig(t)
	journeys := readSynth(t)
	notifier := &pageRecorder{}
	monitor, err := service.NewAlertMonitor(notifier, burstMonitorInterval, clk.Func(), eval.Conditions()...)
	if err != nil {
		t.Fatalf("NewAlertMonitor: %v", err)
	}
	pass := func() {
		t.Helper()
		livePass(t, eval, monitor)
	}
	burst := func() {
		for _, spec := range specs {
			seedBurst(t, pool, journeys[spec.Name], clk.Now().Add(-3*time.Minute))
		}
	}

	burst()
	pass()
	for _, spec := range specs {
		if got := countTitles(notifier.titles, spec.Feature); got != 1 {
			t.Fatalf("%s: %d alerts after the burst, want exactly 1 (titles %v)", spec.Feature, got, notifier.titles)
		}
	}
	clk.Advance(time.Minute)
	pass()
	clk.Advance(20 * time.Minute)
	pass()
	if len(notifier.titles) != len(specs) {
		t.Errorf("%d alerts while the burst was ageing out, want %d (one per feature, none while recovering)", len(notifier.titles), len(specs))
	}

	clk.Advance(61 * time.Minute)
	pass()
	burst()
	clk.Advance(time.Minute)
	pass()
	for _, spec := range specs {
		if got := countTitles(notifier.titles, spec.Feature); got != 2 {
			t.Errorf("%s: %d alerts in all after a second burst past the latch, want 2", spec.Feature, got)
		}
	}
}

func TestSLOEvaluator_ANotifierErrorLeavesTheFeatureUnfiredSoTheNextPassTriesAgain(t *testing.T) {
	pool, specs, clk, eval := burstRig(t)
	journeys := readSynth(t)
	notifier := &pageRecorder{err: errors.New("mail provider down")}
	monitor, err := service.NewAlertMonitor(notifier, burstMonitorInterval, clk.Func(), eval.Conditions()...)
	if err != nil {
		t.Fatalf("NewAlertMonitor: %v", err)
	}
	seedBurst(t, pool, journeys[specs[0].Name], clk.Now().Add(-3*time.Minute))

	livePass(t, eval, monitor)
	clk.Advance(time.Minute)
	livePass(t, eval, monitor)

	if got := countTitles(notifier.titles, specs[0].Feature); got != 2 {
		t.Errorf("%d notify attempts across two passes, want 2: a failed send must not count as fired", got)
	}
	if st := monitor.Status(); st.LastNotifyOK || st.ConsecutiveFailures < 1 {
		t.Errorf("status = %+v, want the failed notify visible", st)
	}
}

func TestSLOEvaluator_HourlyRollupOnTheRealSchemaIsIdempotentAndLeavesOlderDaysAlone(t *testing.T) {
	pool, specs, clk, eval := burstRig(t)
	journeys := readSynth(t)
	spec := specs[0]
	slo := spec.Name
	if _, err := pool.Exec(t.Context(), `DELETE FROM slo_daily WHERE slo = $1`, slo); err != nil {
		t.Fatalf("clear slo_daily: %v", err)
	}
	seedBurst(t, pool, journeys[slo], burstNow.Add(-3*time.Hour))
	old := burstNow.AddDate(0, 0, -5)
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO slo_daily (slo, day, platform, app_version, good, total) VALUES ($1, $2::date, 'web', '1.0', 90, 100)`,
		slo, old.Format(time.DateOnly)); err != nil {
		t.Fatalf("seed an old day: %v", err)
	}

	for range 2 {
		if err := eval.Rollup(t.Context()); err != nil {
			t.Fatalf("Rollup: %v", err)
		}
		clk.Advance(time.Hour)
	}

	days := readSLODays(t, pool, slo)
	if got := days[old.Format(time.DateOnly)]; got != [2]int64{90, 100} {
		t.Errorf("the old day = %v, want it untouched at [90 100]", got)
	}
	today := days[burstNow.Format(time.DateOnly)]
	if today[1] != burstJourney || today[0] != 0 {
		t.Errorf("today = %v, want 0 good of %d after two identical rollups", today, burstJourney)
	}
	if len(days) != 2 {
		t.Errorf("slo_daily holds days %v, want the old day and today only", days)
	}
}
