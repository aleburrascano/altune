package persistence

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.StoreFacts = (*PostgresStoreFacts)(nil)

type PostgresStoreFacts struct {
	pool *pgxpool.Pool
}

func NewPostgresStoreFacts(pool *pgxpool.Pool) *PostgresStoreFacts {
	return &PostgresStoreFacts{pool: pool}
}

func (r *PostgresStoreFacts) Recall(ctx context.Context, keys []store.Key) (map[store.Key]store.Recalled, error) {
	return map[store.Key]store.Recalled{}, nil
}

func (r *PostgresStoreFacts) Stored(ctx context.Context, key store.Key) (store.Stored, error) {
	return store.Stored{}, nil
}

func (r *PostgresStoreFacts) SaveLink(ctx context.Context, key store.Key, link store.Link, now time.Time) error {
	return nil
}

func (r *PostgresStoreFacts) SaveArtist(ctx context.Context, artist store.Artist, now time.Time) error {
	return nil
}

func (r *PostgresStoreFacts) SaveReleaseGroup(ctx context.Context, group store.ReleaseGroup, now time.Time) error {
	return nil
}

func (r *PostgresStoreFacts) SaveReleases(ctx context.Context, releaseGroup core.MusicBrainzID, releases store.Releases, now time.Time) error {
	return nil
}

func (r *PostgresStoreFacts) SaveRecording(ctx context.Context, recording store.Recording, now time.Time) error {
	return nil
}

func (r *PostgresStoreFacts) SaveListens(ctx context.Context, counts []store.ListenCount, now time.Time) error {
	return nil
}

func (r *PostgresStoreFacts) SaveCover(ctx context.Context, releaseGroup core.MusicBrainzID, cover store.Cover, now time.Time) error {
	return nil
}

func (r *PostgresStoreFacts) SaveCopyright(ctx context.Context, barcode store.Barcode, copyright store.Copyright, now time.Time) error {
	return nil
}
