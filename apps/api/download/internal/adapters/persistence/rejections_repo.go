package persistence

import (
	"altune/api/download/internal/domain"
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
INSERT INTO download_rejections (track_id, track_uuid, source_key, reason, detail, expected_seconds, reference_mbid, rejected_at)
SELECT u.track_id, t.id, u.source_key, u.reason, u.detail, u.expected_seconds, u.reference_mbid, now()
FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::double precision[], $6::text[], $7::uuid[])
	AS u(track_id, source_key, reason, detail, expected_seconds, reference_mbid, track_uuid)
JOIN library_track_acquisition t ON t.id = u.track_uuid
FOR KEY SHARE OF t
ON CONFLICT (track_id, source_key) DO UPDATE
	SET track_uuid = EXCLUDED.track_uuid,
		reason = EXCLUDED.reason,
		detail = EXCLUDED.detail,
		expected_seconds = EXCLUDED.expected_seconds,
		reference_mbid = EXCLUDED.reference_mbid,
		rejected_at = EXCLUDED.rejected_at`

type rejectionBatchKey struct {
	trackID   string
	sourceKey string
}

func dedupeLastWins(recs []domain.CandidateRejectionRecord) []domain.CandidateRejectionRecord {
	order := make([]rejectionBatchKey, 0, len(recs))
	byKey := make(map[rejectionBatchKey]domain.CandidateRejectionRecord, len(recs))
	for _, r := range recs {
		key := rejectionBatchKey{trackID: string(r.TrackID), sourceKey: r.SourceKey}
		if _, seen := byKey[key]; !seen {
			order = append(order, key)
		}
		byKey[key] = r
	}
	deduped := make([]domain.CandidateRejectionRecord, len(order))
	for i, key := range order {
		deduped[i] = byKey[key]
	}
	return deduped
}

type rejectionColumns struct {
	trackIDs        []string
	sourceKeys      []string
	reasons         []string
	details         []string
	expectedSeconds []float64
	referenceMBIDs  []string
	trackUUIDs      []uuid.UUID
}

func columnsOf(recs []domain.CandidateRejectionRecord) (rejectionColumns, error) {
	cols := rejectionColumns{
		trackIDs:        make([]string, len(recs)),
		sourceKeys:      make([]string, len(recs)),
		reasons:         make([]string, len(recs)),
		details:         make([]string, len(recs)),
		expectedSeconds: make([]float64, len(recs)),
		referenceMBIDs:  make([]string, len(recs)),
		trackUUIDs:      make([]uuid.UUID, len(recs)),
	}
	for i, r := range recs {
		trackID, err := ids.ParseTrackId(string(r.TrackID))
		if err != nil {
			return rejectionColumns{}, fmt.Errorf("track id %q: %w", r.TrackID, err)
		}
		cols.trackUUIDs[i] = trackID.UUID()
		cols.trackIDs[i] = string(r.TrackID)
		cols.sourceKeys[i] = r.SourceKey
		cols.reasons[i] = r.Reason
		cols.details[i] = r.Detail
		cols.expectedSeconds[i] = r.Basis.ExpectedSeconds
		cols.referenceMBIDs[i] = string(r.Basis.ReferenceMBID)
	}
	return cols, nil
}

func (s *PostgresRejectionStore) Record(ctx context.Context, recs []domain.CandidateRejectionRecord) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	if len(recs) == 0 {
		return nil
	}

	cols, err := columnsOf(dedupeLastWins(recs))
	if err != nil {
		return storeFailure("record acquisition rejections", err)
	}
	_, err = s.pool.Exec(ctx, recordRejectionsSQL,
		cols.trackIDs, cols.sourceKeys, cols.reasons, cols.details, cols.expectedSeconds, cols.referenceMBIDs, cols.trackUUIDs)
	if err != nil {
		return storeFailure("record acquisition rejections", err)
	}
	return nil
}

const activeRejectionsSQL = `
SELECT source_key, expected_seconds, reference_mbid FROM download_rejections
WHERE track_uuid = $1 AND rejected_at >= $2
ORDER BY source_key`

func scanActiveRejection(row pgx.CollectableRow) (domain.PriorRejection, error) {
	var key string
	var expectedSeconds *float64
	var referenceMBID *string
	if err := row.Scan(&key, &expectedSeconds, &referenceMBID); err != nil {
		return domain.PriorRejection{}, fmt.Errorf("scan prior rejection: %w", err)
	}
	return domain.PriorRejection{SourceKey: key, Basis: recordedBasis(expectedSeconds, referenceMBID)}, nil
}

func recordedBasis(expectedSeconds *float64, referenceMBID *string) *domain.RejectionBasis {
	if expectedSeconds == nil || referenceMBID == nil {
		return nil
	}
	return &domain.RejectionBasis{ExpectedSeconds: *expectedSeconds, ReferenceMBID: domain.MBID(*referenceMBID)}
}

func (s *PostgresRejectionStore) Active(ctx context.Context, trackID ids.TrackId, since time.Time) ([]domain.PriorRejection, error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	rows, err := s.pool.Query(ctx, activeRejectionsSQL, trackID.UUID(), since)
	if err != nil {
		return nil, storeFailure("list active acquisition rejections", err)
	}
	defer rows.Close()

	prior, err := pgx.CollectRows(rows, scanActiveRejection)
	if err != nil {
		return nil, storeFailure("read active acquisition rejections", err)
	}
	return prior, nil
}

const RejectionRetention = 60 * 24 * time.Hour

const pruneBatchSize = 1000

const pruneRejectionsSQL = `
DELETE FROM download_rejections
WHERE (track_id, source_key) IN (
	SELECT track_id, source_key FROM download_rejections
	WHERE rejected_at < $1
	LIMIT $2)`

func pruneInBatches(ctx context.Context, pool *pgxpool.Pool, sql string, args ...any) (int64, error) {
	var total int64
	for {
		batchCtx, cancel := context.WithTimeout(ctx, dbCallTimeout)
		tag, err := pool.Exec(batchCtx, sql, append(args, pruneBatchSize)...)
		cancel()
		if err != nil {
			return total, storeFailure("delete a prune batch", err)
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
		return pruned, storeFailure("prune acquisition rejections", err)
	}
	return pruned, nil
}
