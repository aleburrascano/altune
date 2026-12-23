package persistence

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.StoreQueue = (*PostgresStoreQueue)(nil)

var errUnknownStoreKind = errors.New("search store: unknown item kind")

type PostgresStoreQueue struct {
	pool     *pgxpool.Pool
	capacity int
}

func NewPostgresStoreQueue(pool *pgxpool.Pool, capacity int) *PostgresStoreQueue {
	return &PostgresStoreQueue{pool: pool, capacity: capacity}
}

func storeKindText(kind find.Kind) string {
	switch kind {
	case find.KindArtist:
		return "artist"
	case find.KindTrack:
		return "track"
	case find.KindAlbum:
		return "album"
	default:
		return ""
	}
}

func storeKindOf(text string) (find.Kind, error) {
	switch text {
	case "artist":
		return find.KindArtist, nil
	case "track":
		return find.KindTrack, nil
	case "album":
		return find.KindAlbum, nil
	default:
		return 0, fmt.Errorf("%w %q", errUnknownStoreKind, text)
	}
}

func millisOf(length music.TrackLength) int64 {
	if !length.Known() {
		return 0
	}
	return int64(math.Round(length.Seconds() * 1000))
}

func lengthOfMillis(millis int64) music.TrackLength {
	if millis <= 0 {
		return music.TrackLength{}
	}
	return music.TrackLengthFromMillis(millis)
}

const wantSQL = `
	WITH incoming AS (
		SELECT * FROM unnest($1::text[], $2::text[], $3::text[], $4::text[], $5::bigint[], $6::text[])
			WITH ORDINALITY AS w(kind, youtube_id, title, artist, length_ms, release_type, ord)
	), fresh AS (
		SELECT i.* FROM incoming i
		WHERE NOT EXISTS (SELECT 1 FROM search_store_wanted q WHERE q.kind = i.kind AND q.youtube_id = i.youtube_id)
	), kept AS (
		SELECT * FROM fresh ORDER BY ord
		LIMIT GREATEST($7::bigint - (SELECT count(*) FROM search_store_wanted), 0)
	), added AS (
		INSERT INTO search_store_wanted (kind, youtube_id, title, artist, length_ms, release_type, wanted_at, next_try_at)
		SELECT kind, youtube_id, title, artist, NULLIF(length_ms, 0), release_type, $8, $8 FROM kept ORDER BY ord
		ON CONFLICT (kind, youtube_id) DO NOTHING
		RETURNING 1
	)
	SELECT (SELECT count(*) FROM fresh) - (SELECT count(*) FROM added)`

func (r *PostgresStoreQueue) Want(ctx context.Context, wanted []store.Wanted, now time.Time) (int, error) {
	seen := make(map[store.Key]bool, len(wanted))
	var kinds, ids, titles, artists, releases []string
	var lengths []int64
	for _, w := range wanted {
		kind := storeKindText(w.Key.Kind)
		if seen[w.Key] || kind == "" || w.Key.YouTube == "" || w.Title == "" {
			continue
		}
		seen[w.Key] = true
		kinds, ids, titles, artists = append(kinds, kind), append(ids, string(w.Key.YouTube)), append(titles, w.Title), append(artists, w.Artist)
		lengths, releases = append(lengths, millisOf(w.Length)), append(releases, string(w.Release))
	}
	if len(kinds) == 0 {
		return 0, nil
	}
	var refused int
	if err := r.pool.QueryRow(ctx, wantSQL, kinds, ids, titles, artists, lengths, releases, r.capacity, now).Scan(&refused); err != nil {
		return 0, fmt.Errorf("queue wanted store items: %w", err)
	}
	return refused, nil
}

const dueSQL = `
	SELECT kind, youtube_id, title, artist, COALESCE(length_ms, 0), release_type, tries, channel_checked
	FROM search_store_wanted
	WHERE next_try_at <= $1
	ORDER BY wanted_at, wanted_order
	LIMIT $2`

func (r *PostgresStoreQueue) Due(ctx context.Context, now time.Time, limit int) ([]store.Queued, error) {
	rows, err := r.pool.Query(ctx, dueSQL, now, limit)
	if err != nil {
		return nil, fmt.Errorf("read due store items: %w", err)
	}
	due, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (store.Queued, error) {
		var kind, id, release string
		var q store.Queued
		var millis int64
		if err := row.Scan(&kind, &id, &q.Wanted.Title, &q.Wanted.Artist, &millis, &release, &q.Tries, &q.ChannelChecked); err != nil {
			return store.Queued{}, fmt.Errorf("scan a due store item: %w", err)
		}
		k, err := storeKindOf(kind)
		if err != nil {
			return store.Queued{}, err
		}
		q.Wanted.Key = store.Key{Kind: k, YouTube: core.ProviderExternalID(id)}
		q.Wanted.Length, q.Wanted.Release = lengthOfMillis(millis), core.ParseRecordType(release)
		return q, nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan due store items: %w", err)
	}
	return due, nil
}

const postponeSQL = `UPDATE search_store_wanted SET next_try_at = $3, tries = $4 WHERE kind = $1 AND youtube_id = $2`

func (r *PostgresStoreQueue) Postpone(ctx context.Context, key store.Key, at time.Time, tries int) error {
	if _, err := r.pool.Exec(ctx, postponeSQL, storeKindText(key.Kind), string(key.YouTube), at, tries); err != nil {
		return fmt.Errorf("postpone a store item: %w", err)
	}
	return nil
}

const checkedChannelSQL = `UPDATE search_store_wanted SET channel_checked = true WHERE kind = $1 AND youtube_id = $2`

func (r *PostgresStoreQueue) CheckedChannel(ctx context.Context, key store.Key) error {
	if _, err := r.pool.Exec(ctx, checkedChannelSQL, storeKindText(key.Kind), string(key.YouTube)); err != nil {
		return fmt.Errorf("mark a store item's channel checked: %w", err)
	}
	return nil
}

const finishSQL = `DELETE FROM search_store_wanted WHERE kind = $1 AND youtube_id = $2`

func (r *PostgresStoreQueue) Finish(ctx context.Context, key store.Key) error {
	if _, err := r.pool.Exec(ctx, finishSQL, storeKindText(key.Kind), string(key.YouTube)); err != nil {
		return fmt.Errorf("finish a store item: %w", err)
	}
	return nil
}
