package persistence

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/telemetry"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/attribute"
)

var _ ports.OutcomeStore = (*PostgresOutcomeStore)(nil)

const defaultCallTimeout = 5 * time.Second

type PostgresOutcomeStore struct {
	pool        *pgxpool.Pool
	callTimeout time.Duration
	now         clock.Func
}

type Database struct {
	outcomes *PostgresOutcomeStore
}

func NewDatabase(pool *pgxpool.Pool) Database {
	if pool == nil {
		panic("persistence.NewDatabase: a pool is required")
	}
	return Database{outcomes: &PostgresOutcomeStore{pool: pool, callTimeout: defaultCallTimeout}}
}

func OutcomesIn(db Database, now clock.Func) *PostgresOutcomeStore {
	if now == nil {
		panic("persistence.OutcomesIn: a clock is required")
	}
	if db.outcomes == nil {
		return nil
	}
	store := *db.outcomes
	store.now = now
	return &store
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

const outcomeTable = "route_outcomes"

const unansweredErrorType = "unavailable"

func errorAttributesOf(err error) []attribute.KeyValue {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return []attribute.KeyValue{attribute.String("error.type", unansweredErrorType)}
	}
	return []attribute.KeyValue{
		attribute.String("db.response.status_code", pgErr.Code),
		attribute.String("error.type", pgErr.Code),
	}
}

func spanOf(operation string) (string, []attribute.KeyValue) {
	return operation + " " + outcomeTable, []attribute.KeyValue{
		attribute.String("db.system.name", "postgresql"),
		attribute.String("db.collection.name", outcomeTable),
		attribute.String("db.operation.name", operation),
	}
}

func (s *PostgresOutcomeStore) Add(ctx context.Context, deltas []core.OutcomeDelta) error {
	n := len(deltas)
	if n == 0 {
		return nil
	}
	hours, rowNames := make([]time.Time, 0, n), make([]string, 0, n)
	c2, c4, c5, sums := make([]int64, 0, n), make([]int64, 0, n), make([]int64, 0, n), make([]int64, 0, n)
	buckets, reasons := make([]string, 0, n), make([]string, 0, n)
	for _, d := range slices.SortedFunc(slices.Values(deltas), core.ByHourThenRow) {
		if !d.Storable() {
			return fmt.Errorf("add route outcomes: row %q at %s holds a count past the largest bigint: %w", d.Row.InError(), d.Hour, core.ErrOutcomeRefused)
		}
		b, err := encodeCounts(d.Buckets)
		if err != nil {
			return fmt.Errorf("encode latency buckets of %s: %w", d.Row.InError(), err)
		}
		r, err := encodeCounts(d.Reasons)
		if err != nil {
			return fmt.Errorf("encode reject reasons of %s: %w", d.Row.InError(), err)
		}
		hours, rowNames = append(hours, d.Hour.Start()), append(rowNames, string(d.Row))
		c2, c4, c5, sums = append(c2, int64(d.Count2xx)), append(c4, int64(d.Count4xx)), append(c5, int64(d.Count5xx)), append(sums, int64(d.SumMs))
		buckets, reasons = append(buckets, string(b)), append(reasons, string(r))
	}
	callCtx, cancel := context.WithTimeout(ctx, s.callTimeout)
	defer cancel()
	name, attrs := spanOf("INSERT")
	callCtx, span := telemetry.StartStage(callCtx, s.now, name, attrs...)
	err := database.InTx(callCtx, s.pool, func(tx pgx.Tx) error {
		for from := 0; from < n; from += maxRowsPerStatement {
			to := min(from+maxRowsPerStatement, n)
			_, err := tx.Exec(callCtx, addRouteOutcomesSQL, hours[from:to], rowNames[from:to], c2[from:to], c4[from:to], c5[from:to], sums[from:to], buckets[from:to], reasons[from:to])
			if err != nil {
				return fmt.Errorf("rows %d to %d: %w", from+1, to, err)
			}
		}
		return nil
	})
	span.Annotate(errorAttributesOf(err)...)
	span.End(err)
	if err != nil {
		first, last := core.HoursOf(deltas)
		return fmt.Errorf("add %d rows to route_outcomes, hours %s to %s, rows %s: %w", n, first, last, namedRows(rowNames),
			storeError(ctx, err, core.ErrOutcomeRefused))
	}
	return nil
}

func utcText(at time.Time) string {
	return at.UTC().Format(time.RFC3339)
}

const rowsNamedInAnError = 3

func namedRows(rowNames []string) string {
	named := make([]string, 0, min(len(rowNames), rowsNamedInAnError))
	for _, row := range rowNames[:min(len(rowNames), rowsNamedInAnError)] {
		named = append(named, core.RowName(row).InError())
	}
	if len(rowNames) <= rowsNamedInAnError {
		return fmt.Sprintf("%q", named)
	}
	return fmt.Sprintf("%q and %d more", named, len(rowNames)-rowsNamedInAnError)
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
	name, attrs := spanOf("SELECT")
	callCtx, span := telemetry.StartStage(callCtx, s.now, name, attrs...)
	err := s.pool.QueryRow(callCtx, countRouteOutcomesSQL, string(q.Row()), q.FirstHour().Start(), q.Until(), q.BadReason()).Scan(&total, &bad)
	span.Annotate(errorAttributesOf(err)...)
	span.End(err)
	if err != nil {
		return core.OutcomeCounts{}, countError(q, storeError(ctx, err, core.ErrOutcomeUnreadable))
	}
	counts, err := core.NewOutcomeCounts(uint64(total), uint64(bad))
	if err != nil {
		return core.OutcomeCounts{}, countError(q, err)
	}
	return counts, nil
}

func countError(q core.OutcomeQuery, err error) error {
	return fmt.Errorf("count route_outcomes of %q from %s to %s, bad by %q: %w", q.Row().InError(), q.FirstHour(), utcText(q.Until()), q.BadReason(), err)
}
