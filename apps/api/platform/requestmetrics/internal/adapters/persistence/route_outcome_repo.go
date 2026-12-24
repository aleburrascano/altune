package persistence

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.OutcomeStore = (*PostgresOutcomeStore)(nil)

type PostgresOutcomeStore struct {
	pool *pgxpool.Pool
}

func NewPostgresOutcomeStore(pool *pgxpool.Pool) *PostgresOutcomeStore {
	if pool == nil {
		panic("persistence.NewPostgresOutcomeStore: a pool is required")
	}
	return &PostgresOutcomeStore{pool: pool}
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

func signed(n uint64) int64 {
	return int64(min(n, math.MaxInt64))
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
		latency_buckets = (
			SELECT COALESCE(jsonb_object_agg(k, v), '{}'::jsonb) FROM (
				SELECT k, sum(v)::bigint AS v FROM (
					SELECT key AS k, value::bigint AS v FROM jsonb_each_text(route_outcomes.latency_buckets)
					UNION ALL
					SELECT key, value::bigint FROM jsonb_each_text(EXCLUDED.latency_buckets)
				) u GROUP BY k
			) s),
		reject_reasons = (
			SELECT COALESCE(jsonb_object_agg(k, v), '{}'::jsonb) FROM (
				SELECT k, sum(v)::bigint AS v FROM (
					SELECT key AS k, value::bigint AS v FROM jsonb_each_text(route_outcomes.reject_reasons)
					UNION ALL
					SELECT key, value::bigint FROM jsonb_each_text(EXCLUDED.reject_reasons)
				) u GROUP BY k
			) s)`

func (s *PostgresOutcomeStore) Add(ctx context.Context, deltas []core.OutcomeDelta) error {
	n := len(deltas)
	hours, routes := make([]time.Time, 0, n), make([]string, 0, n)
	c2, c4, c5, sums := make([]int64, 0, n), make([]int64, 0, n), make([]int64, 0, n), make([]int64, 0, n)
	buckets, reasons := make([]string, 0, n), make([]string, 0, n)
	for _, d := range deltas {
		b, err := encodeCounts(d.Buckets)
		if err != nil {
			return fmt.Errorf("encode latency buckets of %s: %w", d.Route, err)
		}
		r, err := encodeCounts(d.Reasons)
		if err != nil {
			return fmt.Errorf("encode reject reasons of %s: %w", d.Route, err)
		}
		hours, routes = append(hours, core.HourOf(d.Hour)), append(routes, d.Route)
		c2, c4, c5, sums = append(c2, signed(d.Count2xx)), append(c4, signed(d.Count4xx)), append(c5, signed(d.Count5xx)), append(sums, signed(d.SumMs))
		buckets, reasons = append(buckets, string(b)), append(reasons, string(r))
	}
	if _, err := s.pool.Exec(ctx, addRouteOutcomesSQL, hours, routes, c2, c4, c5, sums, buckets, reasons); err != nil {
		return fmt.Errorf("add route_outcomes: %w", err)
	}
	return nil
}

const countRouteOutcomesSQL = `SELECT
		COALESCE(sum(count_2xx + count_4xx + count_5xx), 0)::bigint,
		COALESCE(sum((reject_reasons ->> $4)::bigint), 0)::bigint
	FROM route_outcomes WHERE route = $1 AND hour >= $2 AND hour < $3`

func (s *PostgresOutcomeStore) Counts(ctx context.Context, q core.OutcomeQuery) (core.OutcomeCounts, error) {
	var total, bad int64
	err := s.pool.QueryRow(ctx, countRouteOutcomesSQL, q.Route, core.HourOf(q.Since), q.Until.UTC(), q.BadReason()).Scan(&total, &bad)
	if err != nil {
		return core.OutcomeCounts{}, fmt.Errorf("count route_outcomes: %w", err)
	}
	return core.OutcomeCounts{Total: uint64(max(total, 0)), Bad: uint64(max(bad, 0))}, nil
}
