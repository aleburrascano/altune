package persistence

import (
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.StoreQueue = (*PostgresStoreQueue)(nil)

type PostgresStoreQueue struct {
	pool     *pgxpool.Pool
	capacity int
}

func NewPostgresStoreQueue(pool *pgxpool.Pool, capacity int) *PostgresStoreQueue {
	return &PostgresStoreQueue{pool: pool, capacity: capacity}
}

func (r *PostgresStoreQueue) Want(ctx context.Context, wanted []store.Wanted, now time.Time) (int, error) {
	return 0, nil
}

func (r *PostgresStoreQueue) Due(ctx context.Context, now time.Time, limit int) ([]store.Queued, error) {
	return nil, nil
}

func (r *PostgresStoreQueue) Postpone(ctx context.Context, key store.Key, at time.Time, tries int) error {
	return nil
}

func (r *PostgresStoreQueue) CheckedChannel(ctx context.Context, key store.Key) error {
	return nil
}

func (r *PostgresStoreQueue) Finish(ctx context.Context, key store.Key) error {
	return nil
}
