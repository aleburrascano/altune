package persistence

import (
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.UnreleasedBuilds = (*PostgresUnreleasedBuilds)(nil)

type PostgresUnreleasedBuilds struct {
	pool *pgxpool.Pool
}

func NewPostgresUnreleasedBuilds(pool *pgxpool.Pool) *PostgresUnreleasedBuilds {
	return &PostgresUnreleasedBuilds{pool: pool}
}

func (r *PostgresUnreleasedBuilds) Want(ctx context.Context, channel artist.Channel, now time.Time) error {
	return nil
}

func (r *PostgresUnreleasedBuilds) Build(ctx context.Context, channel artist.Channel) (unreleased.Build, bool, error) {
	return unreleased.Build{}, false, nil
}

func (r *PostgresUnreleasedBuilds) Songs(ctx context.Context, channel artist.Channel) ([]unreleased.Song, error) {
	return nil, nil
}

func (r *PostgresUnreleasedBuilds) Due(ctx context.Context, now time.Time) (artist.Channel, unreleased.Build, bool, error) {
	return artist.Channel{}, unreleased.Build{}, false, nil
}

func (r *PostgresUnreleasedBuilds) SaveBuild(ctx context.Context, channel artist.Channel, build unreleased.Build, songs []unreleased.Song) error {
	return nil
}

func (r *PostgresUnreleasedBuilds) SaveTry(ctx context.Context, channel artist.Channel, build unreleased.Build) error {
	return nil
}

func (r *PostgresUnreleasedBuilds) Search(ctx context.Context, query string, limit int) ([]unreleased.Hit, error) {
	return nil, nil
}
