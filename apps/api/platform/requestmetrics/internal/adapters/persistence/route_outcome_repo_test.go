package persistence_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/persistence"
	"altune/api/platform/requestmetrics/internal/contracttest"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/background"
	"altune/api/shared/dbtest"
	"altune/api/shared/redact"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

const testRowPrefix core.RowName = "repo-test-route"

var (
	testHour    = time.Date(2001, 3, 1, 10, 0, 0, 0, time.UTC)
	testRowHour = core.HourOf(testHour)
)

func storeOn(pool *pgxpool.Pool) *persistence.PostgresOutcomeStore {
	return persistence.OutcomesIn(persistence.NewDatabase(pool), func() time.Time { return testHour })
}

func TestNewDatabase_RefusesANilPoolWhenItIsBuilt(t *testing.T) {
	err := background.Try("new database", func() { persistence.NewDatabase(nil) })

	var panicked *background.PanicError
	if !errors.As(err, &panicked) || !strings.Contains(fmt.Sprint(panicked.Value), "a pool is required") {
		t.Errorf("NewDatabase with no pool gave %v, want a panic at build time that says %q", err, "a pool is required")
	}
}

func TestOutcomesIn_RefusesANilClockWhenItIsBuilt(t *testing.T) {
	pool, err := pgxpool.New(t.Context(), "postgres://requestmetrics@127.0.0.1:1/requestmetrics?connect_timeout=1")
	if err != nil {
		t.Fatalf("configure a pool: %v", err)
	}
	t.Cleanup(pool.Close)

	err = background.Try("outcomes in", func() { persistence.OutcomesIn(persistence.NewDatabase(pool), nil) })

	var panicked *background.PanicError
	if !errors.As(err, &panicked) || !strings.Contains(fmt.Sprint(panicked.Value), "a clock is required") {
		t.Errorf("OutcomesIn with no clock gave %v, want a panic at build time that says %q", err, "a clock is required")
	}
}

func unreachableStore(t *testing.T) *persistence.PostgresOutcomeStore {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), "postgres://requestmetrics@127.0.0.1:1/requestmetrics?connect_timeout=1")
	if err != nil {
		t.Fatalf("configure an unreachable pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return storeOn(pool)
}

func storeOnTheTestDatabase(t *testing.T) (*persistence.PostgresOutcomeStore, *pgxpool.Pool) {
	t.Helper()
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	deleteTestRows := func() {
		if _, err := pool.Exec(timingtest.CleanupContext(t), `DELETE FROM route_outcomes WHERE route LIKE $1`, string(testRowPrefix)+"%"); err != nil {
			t.Errorf("delete the test rows of route_outcomes: %v", err)
		}
	}
	deleteTestRows()
	t.Cleanup(deleteTestRows)
	return storeOn(pool), pool
}

func holdsADriverError(err error) bool {
	var pgErr *pgconn.PgError
	var connectErr *pgconn.ConnectError
	return errors.As(err, &pgErr) || errors.As(err, &connectErr)
}

func TestPostgresOutcomeStore_AnUnreachableStoreIsUnavailableAndKeepsTheDriverErrorInside(t *testing.T) {
	store := unreachableStore(t)

	addErr := store.Add(t.Context(), []core.OutcomeDelta{{Hour: testRowHour, Row: testRowPrefix + "-down", Count2xx: 1}})
	_, countsErr := store.Counts(t.Context(), contracttest.QueryOrFail(t, core.OutcomeFilter{Row: testRowPrefix + "-down", Bad: core.BadStatus(500), Since: testHour, Until: testHour.Add(time.Hour)}))

	for call, err := range map[string]error{"Add": addErr, "Counts": countsErr} {
		if !errors.Is(err, core.ErrOutcomeStoreUnavailable) || holdsADriverError(err) {
			t.Errorf("%s on an unreachable store = %v, want ErrOutcomeStoreUnavailable and no pgconn error in the chain", call, err)
		}
	}
}

func TestPostgresOutcomeStore_AnUnreachableStoreNamesTheRoutesSoTheLogKeepsThem(t *testing.T) {
	const route = "/v1/tracks/{trackId}"
	row := core.RowName("GET " + route)
	store := unreachableStore(t)

	addErr := store.Add(t.Context(), []core.OutcomeDelta{{Hour: testRowHour, Row: row, Count2xx: 1}})
	_, countsErr := store.Counts(t.Context(), contracttest.QueryOrFail(t, core.OutcomeFilter{Row: row, Bad: core.BadStatus(500), Since: testHour, Until: testHour.Add(time.Hour)}))

	for call, err := range map[string]error{"Add": addErr, "Counts": countsErr} {
		if logged := redact.LogError(err); !strings.Contains(logged, route) {
			t.Errorf("%s on an unreachable store logs %q, want the route %q kept by the log's redaction", call, logged, route)
		}
	}
}

func TestPostgresOutcomeStore_AnUnreachableStoreNamesItsFirstThreeRowsAndCountsTheRest(t *testing.T) {
	cases := map[string]struct {
		rows []core.RowName
		says string
	}{
		"three rows are each named": {
			rows: []core.RowName{"GET /c", "GET /a", "GET /b"},
			says: `rows ["GET:/a" "GET:/b" "GET:/c"]: `,
		},
		"past three rows, the rest are counted": {
			rows: []core.RowName{"GET /d", "GET /c", "GET /a", "GET /b"},
			says: `rows ["GET:/a" "GET:/b" "GET:/c"] and 1 more: `,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			deltas := make([]core.OutcomeDelta, 0, len(c.rows))
			for _, row := range c.rows {
				deltas = append(deltas, core.OutcomeDelta{Hour: testRowHour, Row: row, Count2xx: 1})
			}

			err := unreachableStore(t).Add(t.Context(), deltas)

			if err == nil || !strings.Contains(err.Error(), c.says) {
				t.Errorf("Add of %d rows to an unreachable store = %v, want an error that says %q", len(c.rows), err, c.says)
			}
		})
	}
}

func TestPostgresOutcomeStore_AnAddOfNoRowIsDoneWithoutAskingTheStore(t *testing.T) {
	store := unreachableStore(t)

	for name, deltas := range map[string][]core.OutcomeDelta{"nil": nil, "an empty batch": {}} {
		if err := store.Add(t.Context(), deltas); err != nil {
			t.Errorf("Add of %s to a store that cannot be reached = %v, want nil: there is nothing to write, so the store is not asked", name, err)
		}
	}
}

func TestPostgresOutcomeStore_ACountPastTheBigintRangeIsRefusedBeforeTheStoreIsAsked(t *testing.T) {
	store := unreachableStore(t)

	err := store.Add(t.Context(), []core.OutcomeDelta{{Hour: testRowHour, Row: testRowPrefix + "-past-range", Count2xx: math.MaxInt64 + 1}})

	if !errors.Is(err, core.ErrOutcomeRefused) {
		t.Errorf("Add of a count past the bigint range to a store that cannot be reached = %v, want ErrOutcomeRefused: the store refuses it before asking Postgres, so a retry cannot help", err)
	}
}

const (
	shortCallTimeout = 200 * time.Millisecond
	callerPatience   = 5 * time.Second
)

func TestPostgresOutcomeStore_ACallThatGetsNoAnswerInItsTimeLimitIsUnavailable(t *testing.T) {
	_, pool := storeOnTheTestDatabase(t)
	store := persistence.WithCallTimeout(storeOn(pool), shortCallTimeout)
	row := testRowPrefix + "-locked"
	if err := store.Add(t.Context(), []core.OutcomeDelta{{Hour: testRowHour, Row: row, Count2xx: 1}}); err != nil {
		t.Fatalf("seed the row: %v", err)
	}
	holder := dbtest.TxOn(t.Context(), t, pool)
	if _, err := holder.Exec(t.Context(), `LOCK TABLE route_outcomes IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatalf("lock route_outcomes: %v", err)
	}
	caller, cancel := context.WithTimeout(t.Context(), callerPatience)
	defer cancel()

	addErr := store.Add(caller, []core.OutcomeDelta{{Hour: testRowHour, Row: row, Count2xx: 1}})
	_, countsErr := store.Counts(caller, contracttest.QueryOrFail(t, core.OutcomeFilter{Row: row, Bad: core.BadStatus(500), Since: testHour, Until: testHour.Add(time.Hour)}))

	for call, err := range map[string]error{"Add": addErr, "Counts": countsErr} {
		if !errors.Is(err, core.ErrOutcomeStoreUnavailable) || holdsADriverError(err) {
			t.Errorf("%s on a locked table = %v, want ErrOutcomeStoreUnavailable once its %s limit passed, before the caller's %s", call, err, shortCallTimeout, callerPatience)
		}
	}
	if caller.Err() != nil {
		t.Errorf("the caller's %s passed before the store gave up, want the store's own %s limit to end each call", callerPatience, shortCallTimeout)
	}
}

const insertRouteOutcomeSQL = `INSERT INTO route_outcomes (route, hour, count_4xx, latency_buckets, reject_reasons) VALUES ($1, $2, $3, $4::jsonb, $5::jsonb)`

func TestPostgresOutcomeStore_AStoredReasonCountThatIsNotACountIsUnreadable(t *testing.T) {
	store, pool := storeOnTheTestDatabase(t)
	cases := map[string]string{
		"a negative count":             `{"expired": -2}`,
		"a count that is not a number": `{"expired": "two"}`,
	}
	for name, reasons := range cases {
		t.Run(name, func(t *testing.T) {
			row := testRowPrefix + "-unreadable-" + core.RowName(strings.ReplaceAll(name, " ", "-"))
			if _, err := pool.Exec(t.Context(), insertRouteOutcomeSQL, string(row), testHour, 3, `{}`, reasons); err != nil {
				t.Fatalf("store a row with the reasons %s: %v", reasons, err)
			}

			got, err := store.Counts(t.Context(), contracttest.QueryOrFail(t, core.OutcomeFilter{Row: row, Bad: core.BadRejectReason("expired"), Since: testHour, Until: testHour.Add(time.Hour)}))

			if !errors.Is(err, core.ErrOutcomeUnreadable) || holdsADriverError(err) {
				t.Errorf("Counts over the stored reasons %s = %+v, %v, want ErrOutcomeUnreadable and no pgconn error in the chain", reasons, got, err)
			}
			if err == nil || !strings.Contains(err.Error(), string(row)) || !strings.Contains(err.Error(), `"expired"`) || !strings.Contains(err.Error(), "2001-03-01T11:00:00Z") {
				t.Errorf("Counts over an unreadable row = %v, want the error to name the row, the reason \"expired\" and the window up to 2001-03-01T11:00:00Z", err)
			}
		})
	}
}

const (
	racingRoutes = 100
	racingRounds = 20
)

func TestPostgresOutcomeStore_TwoWritersAtOnceOnTheSameRowsAddUpWhateverOrderTheyComeIn(t *testing.T) {
	store, pool := storeOnTheTestDatabase(t)
	forward := make([]core.OutcomeDelta, 0, racingRoutes)
	for i := range racingRoutes {
		forward = append(forward, core.OutcomeDelta{
			Hour: testRowHour, Row: core.RowName(fmt.Sprintf("%s-race-%03d", testRowPrefix, i)), Count2xx: 1, SumMs: 7,
			Buckets: map[string]uint64{"10": 1}, Reasons: map[string]uint64{"expired": 1},
		})
	}
	backward := slices.Clone(forward)
	slices.Reverse(backward)
	errs := make(chan error, 2*racingRounds)
	writers := timingtest.NewGroup(t)
	for _, batch := range [][]core.OutcomeDelta{forward, backward} {
		writers.Go(t.Context(), func() {
			for range racingRounds {
				if err := store.Add(t.Context(), batch); err != nil {
					errs <- err
				}
			}
		})
	}
	writers.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("an Add of one of two writers at once = %v, want every add written", err)
	}
	got, err := readableStore{PostgresOutcomeStore: store, pool: pool}.Stored(t.Context(), forward[0].Row, testRowHour)
	if err != nil {
		t.Fatalf("read the row back: %v", err)
	}
	if got.Count2xx != 2*racingRounds || got.SumMs != 7*2*racingRounds || got.Buckets["10"] != 2*racingRounds || got.Reasons["expired"] != 2*racingRounds {
		t.Errorf("row after %d adds by each of two writers = %+v, want %d in 2xx, bucket 10 and reason expired, and %d ms", racingRounds, got, 2*racingRounds, 7*2*racingRounds)
	}
}

type upsertCounter struct {
	upserts atomic.Int64
}

func (c *upsertCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if strings.HasPrefix(strings.TrimSpace(data.SQL), "INSERT INTO route_outcomes") {
		c.upserts.Add(1)
	}
	return ctx
}

func (c *upsertCounter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func rowsAt(hour time.Time, rows int) []core.OutcomeDelta {
	deltas := make([]core.OutcomeDelta, 0, rows)
	for i := range rows {
		deltas = append(deltas, core.OutcomeDelta{Hour: core.HourOf(hour), Row: core.RowName(fmt.Sprintf("%s-batch-%04d", testRowPrefix, i)), Count2xx: 1})
	}
	return deltas
}

func TestPostgresOutcomeStore_AnAddWritesAtMost1000RowsPerStatement(t *testing.T) {
	storeOnTheTestDatabase(t)
	counter := &upsertCounter{}
	store := storeOn(dbtest.TracedPool(t, counter))
	cases := []struct {
		name       string
		rows       int
		statements int64
	}{
		{name: "a flush of one full hour, 258 rows", rows: 258, statements: 1},
		{name: "1000 rows", rows: 1000, statements: 1},
		{name: "1001 rows", rows: 1001, statements: 2},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			counter.upserts.Store(0)

			err := store.Add(t.Context(), rowsAt(testHour.Add(time.Duration(i)*time.Hour), c.rows))

			if got := counter.upserts.Load(); err != nil || got != c.statements {
				t.Errorf("an Add of %d rows = %v in %d statements, want it written in %d", c.rows, err, got, c.statements)
			}
		})
	}
}

func TestPostgresOutcomeStore_ARefusedRowInALaterStatementLeavesNothingOfTheAdd(t *testing.T) {
	store, pool := storeOnTheTestDatabase(t)
	deltas := rowsAt(testHour, 1001)
	deltas[1000].Row = testRowPrefix + "-" + core.RowName(strings.Repeat("r", 200))

	err := store.Add(t.Context(), deltas)

	first, readErr := readableStore{PostgresOutcomeStore: store, pool: pool}.Stored(t.Context(), deltas[0].Row, testRowHour)
	if readErr != nil {
		t.Fatalf("read the first row back: %v", readErr)
	}
	if !errors.Is(err, core.ErrOutcomeRefused) || first.Count2xx != 0 {
		t.Errorf("an Add whose row 1001 is refused = %v with %d stored in row 1, want ErrOutcomeRefused and nothing stored", err, first.Count2xx)
	}
}

const (
	sqlStateNotNullViolation = "23502"
	sqlStateUniqueViolation  = "23505"
	sqlStateCheckViolation   = "23514"
)

const insertWholeRouteOutcomeSQL = `INSERT INTO route_outcomes (route, hour, count_2xx, count_4xx, count_5xx, sum_ms, latency_buckets, reject_reasons)
	VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8::jsonb)`

type storedRow struct {
	route                   any
	hour                    any
	count2xx, count4xx      any
	count5xx, sumMs         any
	latencyBuckets, reasons any
}

func validRow() storedRow {
	return storedRow{
		route: testRowPrefix + "-constraint", hour: testHour, count2xx: 1, count4xx: 1, count5xx: 1, sumMs: 1,
		latencyBuckets: `{"5": 3}`, reasons: `{"expired": 1}`,
	}
}

func TestRouteOutcomes_TheTableRefusesEveryRowThatBreaksItsRules(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	cases := map[string]struct {
		change func(*storedRow)
		state  string
	}{
		"an empty route":                     {change: func(r *storedRow) { r.route = "" }, state: sqlStateCheckViolation},
		"a route of 201 characters":          {change: func(r *storedRow) { r.route = strings.Repeat("r", 201) }, state: sqlStateCheckViolation},
		"an hour not on the hour":            {change: func(r *storedRow) { r.hour = testHour.Add(30 * time.Minute) }, state: sqlStateCheckViolation},
		"a negative 2xx count":               {change: func(r *storedRow) { r.count2xx = -1 }, state: sqlStateCheckViolation},
		"a negative 4xx count":               {change: func(r *storedRow) { r.count4xx = -1 }, state: sqlStateCheckViolation},
		"a negative 5xx count":               {change: func(r *storedRow) { r.count5xx = -1 }, state: sqlStateCheckViolation},
		"a negative sum of milliseconds":     {change: func(r *storedRow) { r.sumMs = -1 }, state: sqlStateCheckViolation},
		"latency buckets that are not a map": {change: func(r *storedRow) { r.latencyBuckets = `[3]` }, state: sqlStateCheckViolation},
		"reject reasons that are not a map":  {change: func(r *storedRow) { r.reasons = `"expired"` }, state: sqlStateCheckViolation},
		"no route":                           {change: func(r *storedRow) { r.route = nil }, state: sqlStateNotNullViolation},
		"no hour":                            {change: func(r *storedRow) { r.hour = nil }, state: sqlStateNotNullViolation},
		"no 2xx count":                       {change: func(r *storedRow) { r.count2xx = nil }, state: sqlStateNotNullViolation},
		"no 4xx count":                       {change: func(r *storedRow) { r.count4xx = nil }, state: sqlStateNotNullViolation},
		"no 5xx count":                       {change: func(r *storedRow) { r.count5xx = nil }, state: sqlStateNotNullViolation},
		"no sum of milliseconds":             {change: func(r *storedRow) { r.sumMs = nil }, state: sqlStateNotNullViolation},
		"no latency buckets":                 {change: func(r *storedRow) { r.latencyBuckets = nil }, state: sqlStateNotNullViolation},
		"no reject reasons":                  {change: func(r *storedRow) { r.reasons = nil }, state: sqlStateNotNullViolation},
		"the same route and hour twice":      {change: func(*storedRow) {}, state: sqlStateUniqueViolation},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			tx := dbtest.TxOn(t.Context(), t, pool)
			kept := validRow()
			if _, err := tx.Exec(t.Context(), insertWholeRouteOutcomeSQL, kept.route, kept.hour, kept.count2xx, kept.count4xx, kept.count5xx, kept.sumMs, kept.latencyBuckets, kept.reasons); err != nil {
				t.Fatalf("insert a row that breaks no rule: %v", err)
			}
			row := validRow()
			row.hour = testHour.Add(time.Hour)
			if c.state == sqlStateUniqueViolation {
				row.hour = testHour
			}
			c.change(&row)

			_, err := tx.Exec(t.Context(), insertWholeRouteOutcomeSQL, row.route, row.hour, row.count2xx, row.count4xx, row.count5xx, row.sumMs, row.latencyBuckets, row.reasons)

			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != c.state {
				t.Errorf("insert of a row with %s = %v, want the table to refuse it with SQLSTATE %s", name, err, c.state)
			}
		})
	}
}

func TestPostgresOutcomeStore_AnAddOntoAStoredBucketCountThatIsNotACountIsRefusedAndLeavesTheRow(t *testing.T) {
	store, pool := storeOnTheTestDatabase(t)
	row := testRowPrefix + "-bad-bucket"
	if _, err := pool.Exec(t.Context(), insertRouteOutcomeSQL, row, testHour, 3, `{"5": "three"}`, `{}`); err != nil {
		t.Fatalf("store a row whose bucket count is not a count: %v", err)
	}

	err := store.Add(t.Context(), []core.OutcomeDelta{{Hour: testRowHour, Row: row, Count4xx: 1, Buckets: map[string]uint64{"5": 1}}})

	got, countsErr := store.Counts(t.Context(), contracttest.QueryOrFail(t, core.OutcomeFilter{Row: row, Bad: core.BadStatus(500), Since: testHour, Until: testHour.Add(time.Hour)}))
	if !errors.Is(err, core.ErrOutcomeRefused) || holdsADriverError(err) || countsErr != nil || got.Total() != 3 {
		t.Errorf("an Add onto the stored buckets {\"5\": \"three\"} = %v with %d stored in all (counts: %v), want ErrOutcomeRefused, no pgconn error and the row's 3 kept",
			err, got.Total(), countsErr)
	}
}

const brokenRouteOutcomesSQL = `SELECT route, hour FROM route_outcomes
	WHERE route LIKE $1 AND (EXISTS (
		SELECT 1 FROM jsonb_each_text(latency_buckets) AS e WHERE e.value !~ '^[0-9]+$'
		UNION ALL
		SELECT 1 FROM jsonb_each_text(reject_reasons) AS e WHERE e.value !~ '^[0-9]+$')
	OR (SELECT coalesce(sum(CASE WHEN e.value ~ '^[0-9]+$' THEN e.value::numeric END), 0)
		FROM jsonb_each_text(reject_reasons) AS e) > count_4xx + count_5xx)
	ORDER BY route, hour`

func brokenRows(t *testing.T, pool *pgxpool.Pool) []string {
	t.Helper()
	rows, err := pool.Query(t.Context(), brokenRouteOutcomesSQL, string(testRowPrefix)+"%")
	if err != nil {
		t.Fatalf("run the data check: %v", err)
	}
	broken, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (string, error) {
		var route string
		var hour time.Time
		if err := row.Scan(&route, &hour); err != nil {
			return "", fmt.Errorf("scan a row the data check found: %w", err)
		}
		return route + " at " + hour.UTC().Format(time.RFC3339), nil
	})
	if err != nil {
		t.Fatalf("read the data check: %v", err)
	}
	return broken
}

func TestRouteOutcomes_TheDataCheckFindsNoBrokenCountInRowsTheStoreWrote(t *testing.T) {
	store, pool := storeOnTheTestDatabase(t)
	deltas := []core.OutcomeDelta{
		{Hour: testRowHour, Row: testRowPrefix + "-checked-a", Count2xx: 3, SumMs: 9, Buckets: map[string]uint64{"5": 2, "+Inf": 1}, Reasons: map[string]uint64{}},
		{Hour: testRowHour, Row: testRowPrefix + "-checked-b", Count4xx: 2, Buckets: map[string]uint64{"10": 2}, Reasons: map[string]uint64{"expired": 1, "status_401": 1}},
	}
	for range 2 {
		if err := store.Add(t.Context(), deltas); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	handEdited := map[string]string{"-hand-edited": `{"expired": -1}`, "-hand-edited-past-its-failures": `{"expired": 1, "status_401": 1}`}
	for rowSuffix, reasons := range handEdited {
		if _, err := pool.Exec(t.Context(), insertRouteOutcomeSQL, string(testRowPrefix)+rowSuffix, testHour, 1, `{}`, reasons); err != nil {
			t.Fatalf("store the hand-edited row %s: %v", rowSuffix, err)
		}
	}

	got := brokenRows(t, pool)

	want := []string{string(testRowPrefix) + "-hand-edited at 2001-03-01T10:00:00Z", string(testRowPrefix) + "-hand-edited-past-its-failures at 2001-03-01T10:00:00Z"}
	if !slices.Equal(got, want) {
		t.Errorf("rows the data check finds = %q, want only the hand-edited rows %q: every row the store wrote holds whole counts, and reasons no more than its 4xx and 5xx", got, want)
	}
}

func TestPostgresOutcomeStore_ARefusedRowIsRefusedWithItsRowNameAndHourAndKeepsTheDriverErrorInside(t *testing.T) {
	store, _ := storeOnTheTestDatabase(t)
	tooLong := testRowPrefix + "-" + core.RowName(strings.Repeat("r", 200))

	err := store.Add(t.Context(), []core.OutcomeDelta{{Hour: testRowHour, Row: tooLong, Count2xx: 1}})

	if !errors.Is(err, core.ErrOutcomeRefused) || holdsADriverError(err) {
		t.Errorf("Add of a row name of %d characters = %v, want ErrOutcomeRefused and no pgconn error in the chain", len(tooLong), err)
	}
	if err == nil || !strings.Contains(err.Error(), "2001-03-01T10:00:00Z") || !strings.Contains(err.Error(), string(tooLong)) {
		t.Errorf("Add of a refused row = %v, want the error to name the hour 2001-03-01T10:00:00Z and the row", err)
	}
}

type storeQueries struct {
	mu   sync.Mutex
	sql  []string
	args [][]any
}

func (q *storeQueries) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.sql = append(q.sql, data.SQL)
	q.args = append(q.args, data.Args)
	return ctx
}

func (*storeQueries) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

type recordedQuery struct {
	sql  string
	args []any
}

func (q *storeQueries) one(t *testing.T, holding string) recordedQuery {
	t.Helper()
	q.mu.Lock()
	defer q.mu.Unlock()
	var found []int
	for i, sql := range q.sql {
		if strings.Contains(sql, holding) {
			found = append(found, i)
		}
	}
	if len(found) != 1 {
		t.Fatalf("the store ran %d queries holding %q, want one: %q", len(found), holding, q.sql)
	}
	return recordedQuery{sql: q.sql[found[0]], args: q.args[found[0]]}
}

func planOf(t *testing.T, tx pgx.Tx, q recordedQuery) string {
	t.Helper()
	rows, err := tx.Query(t.Context(), "EXPLAIN (ANALYZE, BUFFERS) "+q.sql, q.args...)
	if err != nil {
		t.Fatalf("explain %q: %v", q.sql, err)
	}
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("read the plan of %q: %v", q.sql, err)
	}
	return strings.Join(lines, "\n")
}

const (
	planRoutes = 100
	planHours  = 28 * 24
)

func TestPostgresOutcomeStore_TheSLOCountAndTheFlushUseTheKeyOn28DaysOfRows(t *testing.T) {
	_, pool := storeOnTheTestDatabase(t)
	recorded := &storeQueries{}
	traced := storeOn(dbtest.TracedPool(t, recorded))
	until := testHour
	row := testRowPrefix + "-plan-17"
	if err := traced.Add(t.Context(), []core.OutcomeDelta{{Hour: testRowHour, Row: row, Count2xx: 1}}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	q := contracttest.QueryOrFail(t, core.OutcomeFilter{Row: row, Bad: core.BadRejectReason("expired"), Since: until.Add(-planHours * time.Hour), Until: until})
	if _, err := traced.Counts(t.Context(), q); err != nil {
		t.Fatalf("Counts: %v", err)
	}
	count := recorded.one(t, "FROM route_outcomes WHERE route = $1")
	add := recorded.one(t, "INSERT INTO route_outcomes")

	tx := dbtest.TxOn(t.Context(), t, pool)
	seeded, err := tx.Exec(t.Context(), `INSERT INTO route_outcomes (route, hour, count_2xx, count_4xx, latency_buckets, reject_reasons)
		SELECT $1 || r, $2::timestamptz - h * interval '1 hour', 40, 2, '{"5": 30, "25": 12}', '{"expired": 1, "status_404": 1}'
		FROM generate_series(1, $3::int) AS r, generate_series(1, $4::int) AS h`,
		string(testRowPrefix)+"-plan-", until, planRoutes, planHours)
	if err != nil || seeded.RowsAffected() != planRoutes*planHours {
		t.Fatalf("seed %d rows: %d seeded, %v", planRoutes*planHours, seeded.RowsAffected(), err)
	}
	if _, err := tx.Exec(t.Context(), `ANALYZE route_outcomes`); err != nil {
		t.Fatalf("analyze route_outcomes: %v", err)
	}

	countPlan, addPlan := planOf(t, tx, count), planOf(t, tx, add)
	t.Logf("the SLO count on %d rows:\n%s\nthe flush's upsert:\n%s", planRoutes*planHours, countPlan, addPlan)

	for query, plan := range map[string]string{"SLO count": countPlan, "flush's upsert": addPlan} {
		if !strings.Contains(plan, "actual time=") || !strings.Contains(plan, "Buffers: shared") {
			t.Errorf("the plan of the %s holds no %q or %q, so it was not read as it ran:\n%s", query, "actual time=", "Buffers: shared", plan)
		}
	}
	if !strings.Contains(countPlan, "route_outcomes_pkey") || strings.Contains(countPlan, "Seq Scan") {
		t.Errorf("the plan of the SLO count of one route over 28 days, on %d rows, reads no key %q:\n%s", planRoutes*planHours, "route_outcomes_pkey", countPlan)
	}
	if !strings.Contains(addPlan, "Conflict Arbiter Indexes: route_outcomes_pkey") {
		t.Errorf("the plan of the flush's upsert finds its conflicts by no key %q:\n%s", "route_outcomes_pkey", addPlan)
	}
}

func recordSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })
	return recorder
}

func spanOf(s sdktrace.ReadOnlySpan) string {
	attrs := make([]string, 0, len(s.Attributes()))
	for _, kv := range s.Attributes() {
		attrs = append(attrs, string(kv.Key)+"="+kv.Value.String())
	}
	slices.Sort(attrs)
	return s.Name() + ": " + strings.Join(attrs, " ")
}

func spanRows(n int) []core.OutcomeDelta {
	deltas := make([]core.OutcomeDelta, n)
	for i := range deltas {
		deltas[i] = core.OutcomeDelta{Hour: testRowHour, Row: core.RowName(fmt.Sprintf("%s-span-%d", testRowPrefix, i)), Count2xx: 1}
	}
	return deltas
}

func spanCount(t *testing.T, store *persistence.PostgresOutcomeStore) error {
	t.Helper()
	_, err := store.Counts(t.Context(), contracttest.QueryOrFail(t, core.OutcomeFilter{Row: testRowPrefix + "-span-0", Bad: core.BadStatus(500), Since: testHour, Until: testHour.Add(time.Hour)}))
	if err != nil {
		return fmt.Errorf("count: %w", err)
	}
	return nil
}

const (
	insertSpan = "INSERT route_outcomes: db.collection.name=route_outcomes db.operation.name=INSERT db.system.name=postgresql"
	selectSpan = "SELECT route_outcomes: db.collection.name=route_outcomes db.operation.name=SELECT db.system.name=postgresql"
)

func TestPostgresOutcomeStore_EachCallIsASpanNamedByTheDatabaseConventions(t *testing.T) {
	cases := map[string]struct {
		call func(*testing.T, *persistence.PostgresOutcomeStore) error
		want string
	}{
		"an add of 3 rows is one INSERT": {
			call: func(t *testing.T, s *persistence.PostgresOutcomeStore) error { return s.Add(t.Context(), spanRows(3)) },
			want: insertSpan,
		},
		"a count is one SELECT": {call: spanCount, want: selectSpan},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			store, _ := storeOnTheTestDatabase(t)
			spans := recordSpans(t)

			if err := c.call(t, store); err != nil {
				t.Fatalf("the store call answered %v, want <nil>", err)
			}

			ended := spans.Ended()
			if len(ended) != 1 || spanOf(ended[0]) != c.want || ended[0].Status().Code == codes.Error {
				got := make([]string, 0, len(ended))
				for _, s := range ended {
					got = append(got, spanOf(s)+" status "+s.Status().Code.String())
				}
				t.Errorf("spans = %q, want one span %q with no error status", got, c.want)
			}
		})
	}
}

func TestPostgresOutcomeStore_ACallTheStoreFailsIsASpanMarkedAnError(t *testing.T) {
	const (
		dbAttrs   = "db.collection.name=route_outcomes db.operation.name=%s"
		failedAt  = "%s route_outcomes: " + dbAttrs + " db.system.name=postgresql error.type=unavailable status Error"
		refusedAt = "%s route_outcomes: " + dbAttrs + " db.response.status_code=%s db.system.name=postgresql error.type=%s status Error"
	)
	cases := map[string]struct {
		call func(*testing.T) error
		want string
	}{
		"an add an unreachable store fails": {
			call: func(t *testing.T) error { return unreachableStore(t).Add(t.Context(), spanRows(2)) },
			want: fmt.Sprintf(failedAt, "INSERT", "INSERT"),
		},
		"a count an unreachable store fails": {
			call: func(t *testing.T) error { return spanCount(t, unreachableStore(t)) },
			want: fmt.Sprintf(failedAt, "SELECT", "SELECT"),
		},
		"an add of a row name Postgres refuses": {
			call: func(t *testing.T) error {
				store, _ := storeOnTheTestDatabase(t)
				long := testRowPrefix + core.RowName(strings.Repeat("a", 201))
				return store.Add(t.Context(), []core.OutcomeDelta{{Hour: testRowHour, Row: long, Count2xx: 1}})
			},
			want: fmt.Sprintf(refusedAt, "INSERT", "INSERT", "23514", "23514"),
		},
		"a count of a stored reason Postgres cannot read": {
			call: func(t *testing.T) error {
				store, pool := storeOnTheTestDatabase(t)
				row := testRowPrefix + "-span-unreadable"
				if _, err := pool.Exec(t.Context(), insertRouteOutcomeSQL, string(row), testHour, 3, `{}`, `{"expired": "two"}`); err != nil {
					t.Fatalf("store a row with an unreadable reason count: %v", err)
				}
				if _, err := store.Counts(t.Context(), contracttest.QueryOrFail(t, core.OutcomeFilter{Row: row, Bad: core.BadRejectReason("expired"), Since: testHour, Until: testHour.Add(time.Hour)})); err != nil {
					return fmt.Errorf("count: %w", err)
				}
				return nil
			},
			want: fmt.Sprintf(refusedAt, "SELECT", "SELECT", "22P02", "22P02"),
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			spans := recordSpans(t)

			if err := c.call(t); err == nil {
				t.Fatalf("the store call answered <nil>, want the store's failure")
			}

			ended := spans.Ended()
			got := make([]string, 0, len(ended))
			for _, s := range ended {
				got = append(got, spanOf(s)+" status "+s.Status().Code.String())
			}
			if !slices.Equal(got, []string{c.want}) {
				t.Errorf("spans = %q, want one span %q", got, c.want)
			}
		})
	}
}
