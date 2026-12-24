package persistence

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRunningJobs struct{ pool *pgxpool.Pool }

var _ ports.RunningJobFinder = (*PostgresRunningJobs)(nil)

func NewPostgresRunningJobs(pool *pgxpool.Pool) *PostgresRunningJobs {
	return &PostgresRunningJobs{pool: pool}
}

var findRunningSQL = `
SELECT j.track_id, j.attempts, count(*) OVER ()
FROM download_jobs j JOIN library_track_acquisition t ON t.id = j.track_id
WHERE t.user_id = $1
	AND j.available_at IS NOT NULL
	AND j.job_kind <> 'upgrade'
	AND ` + claimableJobSQL(claimableParam) + `
ORDER BY COALESCE(j.lease_until >= now(), false) DESC, j.available_at, j.track_id
LIMIT $3`

func (r *PostgresRunningJobs) FindRunning(ctx context.Context, userID ids.UserId, limit int) (found []core.RunningJob, total int, err error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	rows, err := r.pool.Query(ctx, findRunningSQL, userID.UUID(), core.StatusWires(music.ClaimableStatuses()), limit)
	if err != nil {
		return nil, 0, storeError("find the running jobs of a user", err)
	}
	found, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (core.RunningJob, error) {
		var trackID uuid.UUID
		var attempts int
		if err := row.Scan(&trackID, &attempts, &total); err != nil {
			return core.RunningJob{}, fmt.Errorf("scan running job: %w", err)
		}
		return core.RunningJob{TrackID: ids.TrackIdFromUUID(trackID), ClaimNumber: core.ClaimNumber(attempts)}, nil
	})
	if err != nil {
		return nil, 0, storeError("read the running jobs of a user", err)
	}
	return found, total, nil
}

func (r *PostgresRunningJobs) AttemptOf(context.Context, ids.TrackId) (core.Attempt, error) {
	return core.Attempt{}, nil
}
