package persistence

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/shared/database"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.OutcomeStore = (*PostgresOutcomeStore)(nil)

const defaultCallTimeout = 5 * time.Second

type PostgresOutcomeStore struct {
	pool        *pgxpool.Pool
	callTimeout time.Duration
}

type StoreOption func(*PostgresOutcomeStore)

func WithCallTimeout(timeout time.Duration) StoreOption {
	return func(s *PostgresOutcomeStore) { s.callTimeout = timeout }
}

func NewPostgresOutcomeStore(pool *pgxpool.Pool, opts ...StoreOption) *PostgresOutcomeStore {
	if pool == nil {
		panic("persistence.NewPostgresOutcomeStore: a pool is required")
	}
	s := &PostgresOutcomeStore{pool: pool, callTimeout: defaultCallTimeout}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

type Database struct {
	outcomes *PostgresOutcomeStore
}

func NewDatabase(pool *pgxpool.Pool) Database {
	return Database{outcomes: NewPostgresOutcomeStore(pool)}
}

func OutcomesIn(db Database) *PostgresOutcomeStore {
	return db.outcomes
}

func encodeCounts(counts map[string]uint64) ([]byte, error) {
	if counts == nil {
		counts = map[string]uint64{}
	}
	raw, err := json.Marshal(counts)
	if err != nil {
		return nil, fmt.Errorf("marshal counts: %w", err)
	}
	return raw, nil
}

func pastTheLargestBigint(d core.OutcomeDelta) bool {
	if max(d.Count2xx, d.Count4xx, d.Count5xx, d.SumMs) > math.MaxInt64 {
		return true
	}
	for _, counts := range [...]map[string]uint64{d.Buckets, d.Reasons} {
		for _, n := range counts {
			if n > math.MaxInt64 {
				return true
			}
		}
	}
	return false
}

const addRouteOutcomesSQL = `INSERT INTO route_outcomes (route, hour, count_2xx, count_4xx, count_5xx, sum_ms, latency_buckets, reject_reasons)
	SELECT t.route, t.hour, t.c2, t.c4, t.c5, t.sum_ms, t.buckets::jsonb, t.reasons::jsonb
	FROM unnest($1::timestamptz[], $2::text[], $3::bigint[], $4::bigint[], $5::bigint[], $6::bigint[], $7::text[], $8::text[])
		AS t(hour, route, c2, c4, c5, sum_ms, buckets, reasons)
	ON CONFLICT (route, hour) DO UPDATE SET
		count_2xx = route_outcomes.count_2xx + EXCLUDED.count_2xx,
		count_4xx = route_outcomes.count_4xx + EXCLUDED.count_4xx,
		count_5xx = route_outcomes.count_5xx + EXCLUDED.count_5xx,
		sum_ms = route_outcomes.sum_ms + EXCLUDED.sum_ms,
		(latency_buckets, reject_reasons) = (
			SELECT COALESCE(jsonb_object_agg(merged.key, merged.n) FILTER (WHERE merged.map = 'buckets'), '{}'::jsonb),
				COALESCE(jsonb_object_agg(merged.key, merged.n) FILTER (WHERE merged.map = 'reasons'), '{}'::jsonb)
			FROM (
				SELECT m.map, e.key, sum(e.value::bigint)::bigint AS n
				FROM (VALUES ('buckets', route_outcomes.latency_buckets), ('buckets', EXCLUDED.latency_buckets),
					('reasons', route_outcomes.reject_reasons), ('reasons', EXCLUDED.reject_reasons)) AS m(map, counts),
					jsonb_each_text(m.counts) AS e
				GROUP BY m.map, e.key
			) merged)`

const maxRowsPerStatement = 1000

func (s *PostgresOutcomeStore) Add(ctx context.Context, deltas []core.OutcomeDelta) error {
	n := len(deltas)
	hours, routes := make([]time.Time, 0, n), make([]string, 0, n)
	c2, c4, c5, sums := make([]int64, 0, n), make([]int64, 0, n), make([]int64, 0, n), make([]int64, 0, n)
	buckets, reasons := make([]string, 0, n), make([]string, 0, n)
	for _, d := range slices.SortedFunc(slices.Values(deltas), byHourThenRoute) {
		if pastTheLargestBigint(d) {
			return fmt.Errorf("add route outcomes: route %q at %s holds a count past the largest bigint: %w", d.Row, hourText(d.Hour), core.ErrOutcomeRefused)
		}
		b, err := encodeCounts(d.Buckets)
		if err != nil {
			return fmt.Errorf("encode latency buckets of %s: %w", d.Row, err)
		}
		r, err := encodeCounts(d.Reasons)
		if err != nil {
			return fmt.Errorf("encode reject reasons of %s: %w", d.Row, err)
		}
		hours, routes = append(hours, core.HourOf(d.Hour)), append(routes, string(d.Row))
		c2, c4, c5, sums = append(c2, int64(d.Count2xx)), append(c4, int64(d.Count4xx)), append(c5, int64(d.Count5xx)), append(sums, int64(d.SumMs))
		buckets, reasons = append(buckets, string(b)), append(reasons, string(r))
	}
	callCtx, cancel := context.WithTimeout(ctx, s.callTimeout)
	defer cancel()
	err := database.InTx(callCtx, s.pool, func(tx pgx.Tx) error {
		for from := 0; from < n; from += maxRowsPerStatement {
			to := min(from+maxRowsPerStatement, n)
			_, err := tx.Exec(callCtx, addRouteOutcomesSQL, hours[from:to], routes[from:to], c2[from:to], c4[from:to], c5[from:to], sums[from:to], buckets[from:to], reasons[from:to])
			if err != nil {
				return fmt.Errorf("rows %d to %d: %w", from+1, to, err)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("add %d rows to route_outcomes, %s, routes %s: %w", n, hoursText(hours), namedRoutes(routes),
			storeError(ctx, err, core.ErrOutcomeRefused))
	}
	return nil
}

func byHourThenRoute(a, b core.OutcomeDelta) int {
	if byHour := core.HourOf(a.Hour).Compare(core.HourOf(b.Hour)); byHour != 0 {
		return byHour
	}
	return strings.Compare(string(a.Row), string(b.Row))
}

func hourText(hour time.Time) string {
	return hour.UTC().Format(time.RFC3339)
}

func hoursText(hours []time.Time) string {
	if len(hours) == 0 {
		return "no hour"
	}
	return "hours " + hourText(slices.MinFunc(hours, time.Time.Compare)) + " to " + hourText(slices.MaxFunc(hours, time.Time.Compare))
}

const routesNamedInAnError = 3

func namedRoutes(routes []string) string {
	if len(routes) <= routesNamedInAnError {
		return fmt.Sprintf("%q", routes)
	}
	return fmt.Sprintf("%q and %d more", routes[:routesNamedInAnError], len(routes)-routesNamedInAnError)
}

const (
	sqlStateCardinalityViolation = "21000"
	sqlStateClassDataException   = "22"
	sqlStateClassIntegrity       = "23"
)

func refusedByTheTable(pgErr *pgconn.PgError) bool {
	return pgErr.Code == sqlStateCardinalityViolation || strings.HasPrefix(pgErr.Code, sqlStateClassDataException) ||
		strings.HasPrefix(pgErr.Code, sqlStateClassIntegrity)
}

func storeError(ctx context.Context, err, refusal error) error {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("%w: %s", ctxErr, err.Error())
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return fmt.Errorf("%w: %s", core.ErrOutcomeStoreUnavailable, err.Error())
	}
	kind, text := core.ErrOutcomeStoreUnavailable, err.Error()
	if refusedByTheTable(pgErr) {
		kind = refusal
	}
	if pgErr.Detail != "" {
		text += " (" + pgErr.Detail + ")"
	}
	return fmt.Errorf("%w: %s", kind, text)
}

const countRouteOutcomesSQL = `SELECT
		COALESCE(sum(count_2xx + count_4xx + count_5xx), 0)::bigint,
		COALESCE(sum((reject_reasons ->> $4)::bigint), 0)::bigint
	FROM route_outcomes WHERE route = $1 AND hour >= $2 AND hour < $3`

func (s *PostgresOutcomeStore) Counts(ctx context.Context, q core.OutcomeQuery) (core.OutcomeCounts, error) {
	var total, bad int64
	callCtx, cancel := context.WithTimeout(ctx, s.callTimeout)
	defer cancel()
	err := s.pool.QueryRow(callCtx, countRouteOutcomesSQL, string(q.Row()), q.FirstHour(), q.Until(), q.BadReason()).Scan(&total, &bad)
	if err != nil {
		return core.OutcomeCounts{}, fmt.Errorf("count route_outcomes of %q from %s to %s, bad by %q: %w", q.Row(),
			hourText(q.FirstHour()), hourText(q.Until()), q.BadReason(), storeError(ctx, err, core.ErrOutcomeUnreadable))
	}
	if total < 0 || bad < 0 {
		return core.OutcomeCounts{}, fmt.Errorf("count route_outcomes of %q from %s to %s, bad by %q: %d in all and %d bad: %w", q.Row(),
			hourText(q.FirstHour()), hourText(q.Until()), q.BadReason(), total, bad, core.ErrOutcomeUnreadable)
	}
	counts, err := core.NewOutcomeCounts(uint64(total), uint64(bad))
	if err != nil {
		return core.OutcomeCounts{}, fmt.Errorf("count route_outcomes of %q from %s to %s, bad by %q: %w", q.Row(),
			hourText(q.FirstHour()), hourText(q.Until()), q.BadReason(), err)
	}
	return counts, nil
}
