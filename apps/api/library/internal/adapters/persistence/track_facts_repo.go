package persistence

import (
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.TrackFactsReader = (*PostgresTrackFactsRepository)(nil)

type PostgresTrackFactsRepository struct {
	pool    *pgxpool.Pool
	metrics ports.DBCallMetrics
}

func NewPostgresTrackFactsRepository(pool *pgxpool.Pool, metrics ports.DBCallMetrics) *PostgresTrackFactsRepository {
	requireDBCallMetrics("NewPostgresTrackFactsRepository", metrics)
	return &PostgresTrackFactsRepository{pool: pool, metrics: metrics}
}

const latestAcquisitionFactsSQL = `
SELECT completed_at, elapsed_ms, stage_ms, source_codec, COALESCE(source_kbps, 0),
	COALESCE(target_seconds, 0), COALESCE(measured_seconds, 0), COALESCE(stored_bytes, 0)
FROM download_outcomes
WHERE (track_uuid = $1 OR (track_uuid IS NULL AND track_id = $1::uuid::text)) AND outcome = 'succeeded'
ORDER BY completed_at DESC, id DESC
LIMIT 1`

func (r *PostgresTrackFactsRepository) LatestAcquisitionFacts(ctx context.Context, trackId domain.TrackId) (domain.AcquisitionFacts, bool, error) {
	ctx, cancel := withDBTimeout(ctx, r.metrics)
	defer cancel()

	var facts domain.AcquisitionFacts
	var stageMs map[string]int64
	err := r.pool.QueryRow(ctx, latestAcquisitionFactsSQL, trackId.UUID()).Scan(
		&facts.CompletedAt, &facts.ElapsedMs, &stageMs, &facts.SourceCodec, &facts.SourceKbps,
		&facts.TargetSeconds, &facts.MeasuredSeconds, &facts.StoredBytes)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AcquisitionFacts{}, false, nil
	}
	if err != nil {
		return domain.AcquisitionFacts{}, false, fmt.Errorf("read the latest acquisition facts: %w", classifyDBError(err))
	}
	facts.StageMs = make(map[domain.StageName]int64, len(stageMs))
	for name, ms := range stageMs {
		facts.StageMs[domain.StageName(name)] = ms
	}
	return facts, true, nil
}
