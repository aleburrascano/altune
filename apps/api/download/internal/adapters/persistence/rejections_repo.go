package persistence

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRejectionStore struct {
	pool *pgxpool.Pool
}

var _ ports.RejectionStore = (*PostgresRejectionStore)(nil)

func NewPostgresRejectionStore(pool *pgxpool.Pool) *PostgresRejectionStore {
	return &PostgresRejectionStore{pool: pool}
}

const recordRejectionsSQL = `
INSERT INTO download_rejections (track_uuid, source_key, reason, detail, expected_seconds, reference_mbid, rejected_at)
SELECT t.id, u.source_key, u.reason, u.detail, u.expected_seconds, u.reference_mbid, now()
FROM unnest($1::uuid[], $2::text[], $3::text[], $4::text[], $5::double precision[], $6::text[])
	AS u(track_uuid, source_key, reason, detail, expected_seconds, reference_mbid)
JOIN library_track_acquisition t ON t.id = u.track_uuid
FOR KEY SHARE OF t
ON CONFLICT (track_uuid, source_key) DO UPDATE
	SET reason = EXCLUDED.reason,
		detail = EXCLUDED.detail,
		expected_seconds = EXCLUDED.expected_seconds,
		reference_mbid = EXCLUDED.reference_mbid,
		rejected_at = EXCLUDED.rejected_at`

type rejectionBatchKey struct {
	trackID   ids.TrackId
	sourceKey core.SourceKey
}

func dedupeLastWins(recs []core.CandidateRejectionRecord) []core.CandidateRejectionRecord {
	order := make([]rejectionBatchKey, 0, len(recs))
	byKey := make(map[rejectionBatchKey]core.CandidateRejectionRecord, len(recs))
	for _, r := range recs {
		key := rejectionBatchKey{trackID: r.TrackID, sourceKey: r.SourceKey}
		if _, seen := byKey[key]; !seen {
			order = append(order, key)
		}
		byKey[key] = r
	}
	deduped := make([]core.CandidateRejectionRecord, len(order))
	for i, key := range order {
		deduped[i] = byKey[key]
	}
	return deduped
}

type rejectionColumns struct {
	trackUUIDs      []uuid.UUID
	sourceKeys      []core.SourceKey
	reasons         []string
	details         []string
	expectedSeconds []float64
	referenceMBIDs  []string
}

func columnsOf(recs []core.CandidateRejectionRecord) rejectionColumns {
	cols := rejectionColumns{
		trackUUIDs:      make([]uuid.UUID, len(recs)),
		sourceKeys:      make([]core.SourceKey, len(recs)),
		reasons:         make([]string, len(recs)),
		details:         make([]string, len(recs)),
		expectedSeconds: make([]float64, len(recs)),
		referenceMBIDs:  make([]string, len(recs)),
	}
	for i, r := range recs {
		cols.trackUUIDs[i] = r.TrackID.UUID()
		cols.sourceKeys[i] = r.SourceKey
		cols.reasons[i] = r.Reason
		cols.details[i] = r.Detail
		cols.expectedSeconds[i] = r.Basis.ExpectedSeconds
		cols.referenceMBIDs[i] = string(r.Basis.ReferenceMBID)
	}
	return cols
}

func (s *PostgresRejectionStore) Record(ctx context.Context, recs []core.CandidateRejectionRecord) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	if len(recs) == 0 {
		return nil
	}

	cols := columnsOf(dedupeLastWins(recs))
	_, err := s.pool.Exec(ctx, recordRejectionsSQL,
		cols.trackUUIDs, cols.sourceKeys, cols.reasons, cols.details, cols.expectedSeconds, cols.referenceMBIDs)
	if err != nil {
		return storeError("record acquisition rejections", err)
	}
	return nil
}

const activeRejectionsSQL = `
SELECT source_key, expected_seconds, reference_mbid FROM download_rejections
WHERE track_uuid = $1 AND rejected_at >= $2
ORDER BY source_key`

func scanActiveRejection(row pgx.CollectableRow) (core.PriorRejection, error) {
	var key core.SourceKey
	var expectedSeconds *float64
	var referenceMBID *string
	if err := row.Scan(&key, &expectedSeconds, &referenceMBID); err != nil {
		return core.PriorRejection{}, fmt.Errorf("scan prior rejection: %w", err)
	}
	return core.PriorRejection{SourceKey: key, Basis: recordedBasis(expectedSeconds, referenceMBID)}, nil
}

func recordedBasis(expectedSeconds *float64, referenceMBID *string) *core.RejectionBasis {
	if expectedSeconds == nil || referenceMBID == nil {
		return nil
	}
	return &core.RejectionBasis{ExpectedSeconds: *expectedSeconds, ReferenceMBID: core.MBID(*referenceMBID)}
}

func (s *PostgresRejectionStore) Active(ctx context.Context, trackID ids.TrackId, since time.Time) ([]core.PriorRejection, error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	rows, err := s.pool.Query(ctx, activeRejectionsSQL, trackID.UUID(), since)
	if err != nil {
		return nil, storeError("list active acquisition rejections", err)
	}
	defer rows.Close()

	prior, err := pgx.CollectRows(rows, scanActiveRejection)
	if err != nil {
		return nil, storeError("read active acquisition rejections", err)
	}
	return prior, nil
}

const RejectionRetention = 60 * 24 * time.Hour

const pruneBatchSize = 1000

const pruneRejectionsSQL = `
DELETE FROM download_rejections
WHERE (track_uuid, source_key) IN (
	SELECT track_uuid, source_key FROM download_rejections
	WHERE rejected_at < $1
	LIMIT $2)`

func pruneInBatches(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) (int64, error) {
	var total int64
	for {
		batchCtx, cancel := context.WithTimeout(ctx, dbCallTimeout)
		tag, err := pool.Exec(batchCtx, sql, append(args, pruneBatchSize)...)
		cancel()
		if err != nil {
			return total, storeError("delete a prune batch", err)
		}
		total += tag.RowsAffected()
		if tag.RowsAffected() < pruneBatchSize {
			return total, nil
		}
	}
}

func (s *PostgresRejectionStore) Prune(ctx context.Context, now time.Time) (int64, error) {
	pruned, err := pruneInBatches(ctx, s.pool, pruneRejectionsSQL, now.UTC().Add(-RejectionRetention))
	if err != nil {
		return pruned, storeError("prune acquisition rejections", err)
	}
	return pruned, nil
}
