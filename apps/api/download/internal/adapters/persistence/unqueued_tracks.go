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

type PostgresUnqueuedTracks struct{ pool *pgxpool.Pool }

var _ ports.UnqueuedTrackFinder = (*PostgresUnqueuedTracks)(nil)

func NewPostgresUnqueuedTracks(pool *pgxpool.Pool) *PostgresUnqueuedTracks {
	return &PostgresUnqueuedTracks{pool: pool}
}

const findUnqueuedSQL = `
SELECT t.id, t.user_id
FROM library_track_acquisition t
WHERE t.acquisition_status = $1
	AND t.acquisition_started_at < $2
	AND NOT EXISTS (SELECT 1 FROM download_jobs j WHERE j.track_id = t.id)
ORDER BY t.acquisition_started_at
LIMIT $3`

func (u *PostgresUnqueuedTracks) FindUnqueued(ctx context.Context, startedBefore time.Time, limit int) ([]domain.UnqueuedTrack, error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	rows, err := u.pool.Query(ctx, findUnqueuedSQL, domain.TrackPending.String(), startedBefore, limit)
	if err != nil {
		return nil, storeError("find pending tracks with no job", err)
	}
	defer rows.Close()
	found, err := pgx.CollectRows(rows, scanUnqueuedTrack)
	if err != nil {
		return nil, storeError("read pending tracks with no job", err)
	}
	return found, nil
}

func scanUnqueuedTrack(row pgx.CollectableRow) (domain.UnqueuedTrack, error) {
	var trackID, userID uuid.UUID
	if err := row.Scan(&trackID, &userID); err != nil {
		return domain.UnqueuedTrack{}, fmt.Errorf("scan pending track with no job: %w", err)
	}
	return domain.UnqueuedTrack{TrackID: ids.TrackIdFromUUID(trackID), UserID: ids.NewUserId(userID)}, nil
}
