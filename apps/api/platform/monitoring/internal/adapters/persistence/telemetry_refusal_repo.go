package persistence

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"context"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.RefusalStore = (*PostgresRefusalStore)(nil)

type PostgresRefusalStore struct {
	pool *pgxpool.Pool
}

func NewPostgresRefusalStore(pool *pgxpool.Pool) *PostgresRefusalStore {
	if pool == nil {
		panic("persistence.NewPostgresRefusalStore: a pool is required")
	}
	return &PostgresRefusalStore{pool: pool}
}

const addTelemetryRefusalsSQL = `INSERT INTO telemetry_refusals (hour, channel, platform, reason, count)
	SELECT t.hour, t.channel, t.platform, t.reason, t.count
	FROM unnest($1::timestamptz[], $2::text[], $3::text[], $4::text[], $5::bigint[])
		AS t(hour, channel, platform, reason, count)
	ON CONFLICT (hour, channel, platform, reason) DO UPDATE SET
		count = telemetry_refusals.count + EXCLUDED.count`

func (s *PostgresRefusalStore) Add(ctx context.Context, deltas []domain.RefusalDelta) error {
	n := len(deltas)
	hours, channels, platforms, reasons, counts := make([]time.Time, 0, n), make([]string, 0, n), make([]string, 0, n), make([]string, 0, n), make([]int64, 0, n)
	for _, d := range deltas {
		hours = append(hours, d.Key.Hour)
		channels = append(channels, string(d.Key.Channel))
		platforms = append(platforms, string(d.Key.Platform))
		reasons = append(reasons, string(d.Key.Reason))
		counts = append(counts, int64(min(d.Count, math.MaxInt64)))
	}
	if _, err := s.pool.Exec(ctx, addTelemetryRefusalsSQL, hours, channels, platforms, reasons, counts); err != nil {
		return fmt.Errorf("add telemetry_refusals: %w", err)
	}
	return nil
}

const pruneTelemetryRefusalsSQL = `DELETE FROM telemetry_refusals WHERE hour < $1`

func (s *PostgresRefusalStore) Prune(ctx context.Context, now time.Time) (int64, error) {
	tag, err := s.pool.Exec(ctx, pruneTelemetryRefusalsSQL, now.UTC().Add(-domain.RefusalRetention))
	if err != nil {
		return 0, fmt.Errorf("prune telemetry_refusals: %w", err)
	}
	return tag.RowsAffected(), nil
}
