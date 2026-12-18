package persistence

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresOutcomeStore struct {
	pool *pgxpool.Pool
}

var _ ports.OutcomeRecorder = (*PostgresOutcomeStore)(nil)

func NewPostgresOutcomeStore(pool *pgxpool.Pool) *PostgresOutcomeStore {
	return &PostgresOutcomeStore{pool: pool}
}

const recordOutcomeSQL = `
INSERT INTO download_outcomes (
	track_id, track_uuid, outcome, reason, elapsed_ms, stage_ms,
	source_host, source_format_id, source_codec, source_kbps, stored_bytes, stored_codec,
	job_kind, run, provenance, confidence, source_key, target_seconds, measured_seconds)
SELECT $1::text, t.id, $2::text, $3::text, $4::bigint, $5::jsonb, $6::text, $7::text, $8::text,
	NULLIF($9::int, 0), NULLIF($10::bigint, 0), $11::text,
	$12::text, NULLIF($13::int, 0), $14::text, NULLIF($15::double precision, 0), $16::text,
	NULLIF($17::double precision, 0), NULLIF($18::double precision, 0)
FROM library_track_acquisition t
WHERE t.id = $19
FOR KEY SHARE OF t`

func (s *PostgresOutcomeStore) Record(ctx context.Context, o domain.AcquisitionOutcome) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	var stageMs map[string]int64
	if len(o.StageMs) > 0 {
		stageMs = o.StageMs
	}
	_, err := s.pool.Exec(ctx, recordOutcomeSQL, o.TrackID.String(), string(o.Outcome), o.Reason, o.ElapsedMs, stageMs,
		o.SourceHost, o.Source.ID, o.Source.Codec, o.Source.Kbps, o.Stored.Bytes, o.Stored.Codec,
		string(o.Kind), o.Run, o.Provenance, o.Confidence, o.SourceKey, o.TargetSeconds, o.MeasuredSeconds, o.TrackID.UUID())
	if err != nil {
		return storeError("record outcome", err)
	}
	return nil
}

const OutcomeRetention = 90 * 24 * time.Hour

const pruneOutcomesSQL = `
DELETE FROM download_outcomes
WHERE id IN (
	SELECT id FROM download_outcomes
	WHERE completed_at < $1
	LIMIT $2)`

const pruneOrphanOutcomesSQL = `
DELETE FROM download_outcomes
WHERE id IN (
	SELECT o.id FROM download_outcomes o
	WHERE o.track_uuid IS NULL
		AND o.track_id ~* '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'
		AND NOT EXISTS (SELECT 1 FROM library_track_acquisition t WHERE t.id = o.track_id::uuid)
	LIMIT $1)`

func (s *PostgresOutcomeStore) Prune(ctx context.Context, now time.Time) (int64, error) {
	expired, err := s.pruneExpired(ctx, now)
	if err != nil {
		return expired, err
	}
	orphans, err := s.pruneOrphans(ctx)
	return expired + orphans, err
}

func (s *PostgresOutcomeStore) pruneExpired(ctx context.Context, now time.Time) (int64, error) {
	pruned, err := pruneInBatches(ctx, s.pool, pruneOutcomesSQL, now.UTC().Add(-OutcomeRetention))
	if err != nil {
		return pruned, storeError("prune acquisition outcomes", err)
	}
	return pruned, nil
}

func (s *PostgresOutcomeStore) pruneOrphans(ctx context.Context) (int64, error) {
	pruned, err := pruneInBatches(ctx, s.pool, pruneOrphanOutcomesSQL)
	if err != nil {
		return pruned, storeError("prune the outcomes of deleted tracks", err)
	}
	return pruned, nil
}
