package persistence

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.CoverageReader = (*PostgresCoverageReader)(nil)

type PostgresCoverageReader struct {
	pool *pgxpool.Pool
	now  clock.Func
}

func NewPostgresCoverageReader(pool *pgxpool.Pool, now clock.Func) *PostgresCoverageReader {
	if pool == nil || now == nil {
		panic("persistence.NewPostgresCoverageReader: a pool and a clock are required")
	}
	return &PostgresCoverageReader{pool: pool, now: now}
}

const coverageEventsSQL = `WITH ev AS (
		SELECT 'client_events' AS channel, platform, event_type FROM client_events
			WHERE occurred_at >= $1 AND occurred_at < $2 AND NOT synced_from_prod
		UNION ALL
		SELECT 'search_events', platform, event_type FROM search_events
			WHERE occurred_at >= $1 AND occurred_at < $2 AND NOT synced_from_prod
		UNION ALL
		SELECT 'open_client_events', platform, event_type FROM open_client_events
			WHERE occurred_at >= $1 AND occurred_at < $2
	)
	SELECT channel,
		CASE WHEN platform IN ('web', 'ios', 'synthetic', 'server') THEN platform ELSE 'other' END AS platform,
		count(*)::bigint, count(DISTINCT event_type)::bigint
	FROM ev GROUP BY 1, 2`

const coverageRefusalsSQL = `SELECT platform, reason, sum(count)::bigint
	FROM telemetry_refusals WHERE hour >= $1 AND hour < $2
	GROUP BY 1, 2`

func (r *PostgresCoverageReader) Coverage(ctx context.Context, since, until time.Time) (domain.CoverageReport, error) {
	report := domain.EmptyCoverage(since, until)
	started := r.now()
	events, err := r.pool.Query(ctx, coverageEventsSQL, since.UTC(), until.UTC())
	if err != nil {
		return domain.CoverageReport{}, fmt.Errorf("read event coverage: %w", err)
	}
	defer events.Close()
	for events.Next() {
		var channel, platform string
		var count, types int64
		if err := events.Scan(&channel, &platform, &count, &types); err != nil {
			return domain.CoverageReport{}, fmt.Errorf("scan event coverage: %w", err)
		}
		report.AddEvents(domain.CoveragePlatformOf(platform), domain.RefusalChannel(channel), count, types)
	}
	if err := events.Err(); err != nil {
		return domain.CoverageReport{}, fmt.Errorf("read event coverage: %w", err)
	}
	refusals, err := r.pool.Query(ctx, coverageRefusalsSQL, domain.RefusalHourOf(since), until.UTC())
	if err != nil {
		return domain.CoverageReport{}, fmt.Errorf("read refusal coverage: %w", err)
	}
	defer refusals.Close()
	for refusals.Next() {
		var platform, reason string
		var count int64
		if err := refusals.Scan(&platform, &reason, &count); err != nil {
			return domain.CoverageReport{}, fmt.Errorf("scan refusal coverage: %w", err)
		}
		report.AddRefusals(domain.RefusalPlatformOf(platform), domain.RefusalReason(reason), count)
	}
	if err := refusals.Err(); err != nil {
		return domain.CoverageReport{}, fmt.Errorf("read refusal coverage: %w", err)
	}
	report.QueryMs = r.now().Sub(started).Milliseconds()
	return report, nil
}
