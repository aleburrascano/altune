package persistence

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.GeniusDetails = (*PostgresGeniusDetails)(nil)

type PostgresGeniusDetails struct {
	pool *pgxpool.Pool
}

func NewPostgresGeniusDetails(pool *pgxpool.Pool) *PostgresGeniusDetails {
	return &PostgresGeniusDetails{pool: pool}
}

func (r *PostgresGeniusDetails) Details(ctx context.Context, songs []core.GeniusID, now time.Time) (map[core.GeniusID]unreleased.Detail, error) {
	return map[core.GeniusID]unreleased.Detail{}, nil
}

func (r *PostgresGeniusDetails) SaveDetail(ctx context.Context, song core.GeniusID, detail unreleased.Detail, now time.Time) error {
	return nil
}
