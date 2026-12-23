package persistence

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRunningJobs struct{ pool *pgxpool.Pool }

var _ ports.RunningJobFinder = (*PostgresRunningJobs)(nil)

func NewPostgresRunningJobs(pool *pgxpool.Pool) *PostgresRunningJobs {
	return &PostgresRunningJobs{pool: pool}
}

func (r *PostgresRunningJobs) FindRunning(context.Context, ids.UserId, int) ([]core.RunningJob, error) {
	return nil, nil
}
