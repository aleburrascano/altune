package persistence

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"context"
	"encoding/json"
	"fmt"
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

const detailsSQL = `
	SELECT genius_id, released, album_title, album_cover, has_media, audio_links FROM genius_song_details
	WHERE genius_id = ANY($1::bigint[]) AND fetched_at > $2`

func (r *PostgresGeniusDetails) Details(ctx context.Context, songs []core.GeniusID, now time.Time) (map[core.GeniusID]unreleased.Detail, error) {
	ids := make([]int64, len(songs))
	for i, s := range songs {
		ids[i] = int64(s)
	}
	rows, err := r.pool.Query(ctx, detailsSQL, ids, now.Add(-unreleased.DetailsLast))
	if err != nil {
		return nil, fmt.Errorf("read stored Genius details: %w", err)
	}
	defer rows.Close()
	out := map[core.GeniusID]unreleased.Detail{}
	for rows.Next() {
		var id int64
		var d unreleased.Detail
		var links []byte
		if err := rows.Scan(&id, &d.Released, &d.Album, &d.AlbumCover, &d.HasMedia, &links); err != nil {
			return nil, fmt.Errorf("scan a stored Genius detail: %w", err)
		}
		var records []linkRecord
		if err := json.Unmarshal(links, &records); err != nil {
			return nil, fmt.Errorf("decode a stored Genius detail: %w", err)
		}
		d.AudioLinks = audioLinksOf(records)
		out[core.GeniusID(id)] = d
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read stored Genius details: %w", err)
	}
	return out, nil
}

const saveDetailSQL = `
	INSERT INTO genius_song_details (genius_id, released, album_title, album_cover, has_media, audio_links, fetched_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7)
	ON CONFLICT (genius_id) DO UPDATE SET released = EXCLUDED.released, album_title = EXCLUDED.album_title,
		album_cover = EXCLUDED.album_cover, has_media = EXCLUDED.has_media, audio_links = EXCLUDED.audio_links,
		fetched_at = EXCLUDED.fetched_at`

func (r *PostgresGeniusDetails) SaveDetail(ctx context.Context, song core.GeniusID, detail unreleased.Detail, now time.Time) error {
	records := linkRecords(detail.AudioLinks)
	if records == nil {
		records = []linkRecord{}
	}
	links, err := json.Marshal(records)
	if err != nil {
		return fmt.Errorf("encode a Genius detail: %w", err)
	}
	if _, err := r.pool.Exec(ctx, saveDetailSQL, int64(song), detail.Released, detail.Album, detail.AlbumCover, detail.HasMedia, string(links), now); err != nil {
		return fmt.Errorf("save a Genius detail: %w", err)
	}
	return nil
}
