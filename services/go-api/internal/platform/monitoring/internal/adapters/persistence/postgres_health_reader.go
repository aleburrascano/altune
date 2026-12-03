package persistence

import (
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"altune/go-api/internal/platform/monitoring/internal/ports"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.PostgresHealthReader = (*PostgresHealthStore)(nil)

type PostgresHealthStore struct {
	pool *pgxpool.Pool
}

func NewPostgresHealthStore(pool *pgxpool.Pool) *PostgresHealthStore {
	if pool == nil {
		panic("persistence.NewPostgresHealthStore: a pool is required")
	}
	return &PostgresHealthStore{pool: pool}
}

const postgresHealthSQL = `SELECT
		COALESCE((SELECT sum(size) FROM pg_ls_waldir()), 0)::bigint,
		(SELECT count(*) FROM pg_ls_archive_statusdir() WHERE name LIKE '%.ready')::bigint,
		COALESCE((SELECT last_failed_time > COALESCE(last_archived_time, '-infinity') FROM pg_stat_archiver), false)`

func (s *PostgresHealthStore) PostgresHealth(ctx context.Context) (domain.PostgresHealth, error) {
	var walBytes, ready int64
	var failing bool
	if err := s.pool.QueryRow(ctx, postgresHealthSQL).Scan(&walBytes, &ready, &failing); err != nil {
		return domain.PostgresHealth{}, fmt.Errorf("read postgres health: %w: %w", domain.ErrPostgresHealthUnavailable, err)
	}
	return domain.PostgresHealth{WALBytes: walBytes, ArchiveReady: int(ready), ArchiverFailing: failing}, nil
}
