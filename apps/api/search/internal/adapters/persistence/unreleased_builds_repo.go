package persistence

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"altune/api/shared/database"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.UnreleasedBuilds = (*PostgresUnreleasedBuilds)(nil)

var errUnknownBuildState = errors.New("unknown unreleased build state")

type PostgresUnreleasedBuilds struct {
	pool *pgxpool.Pool
}

func NewPostgresUnreleasedBuilds(pool *pgxpool.Pool) *PostgresUnreleasedBuilds {
	return &PostgresUnreleasedBuilds{pool: pool}
}

type linkRecord struct {
	Provider   string `json:"provider"`
	ExternalID string `json:"external_id"`
	URL        string `json:"url"`
}

type versionRecord struct {
	Title      string       `json:"title"`
	Label      string       `json:"label,omitempty"`
	Quality    string       `json:"quality,omitempty"`
	OpenURL    string       `json:"open_url,omitempty"`
	OpenHost   string       `json:"open_host,omitempty"`
	AudioLinks []linkRecord `json:"audio_links,omitempty"`
}

type songRecord struct {
	Genius       int64           `json:"genius,omitempty"`
	Title        string          `json:"title"`
	GeniusURL    string          `json:"genius_url,omitempty"`
	CoverURL     string          `json:"cover_url,omitempty"`
	Year         int             `json:"year,omitempty"`
	Month        int             `json:"month,omitempty"`
	Day          int             `json:"day,omitempty"`
	Quality      string          `json:"quality,omitempty"`
	OffStreaming bool            `json:"off_streaming,omitempty"`
	OpenURL      string          `json:"open_url,omitempty"`
	OpenHost     string          `json:"open_host,omitempty"`
	AudioLinks   []linkRecord    `json:"audio_links,omitempty"`
	HasMedia     bool            `json:"has_media,omitempty"`
	Sheet        bool            `json:"sheet,omitempty"`
	Versions     []versionRecord `json:"versions,omitempty"`
}

func linkRecords(links []core.AudioLink) []linkRecord {
	if len(links) == 0 {
		return nil
	}
	out := make([]linkRecord, len(links))
	for i, l := range links {
		out[i] = linkRecord{Provider: string(l.Provider), ExternalID: string(l.ExternalID), URL: l.URL}
	}
	return out
}

func audioLinksOf(records []linkRecord) []core.AudioLink {
	if len(records) == 0 {
		return nil
	}
	out := make([]core.AudioLink, len(records))
	for i, r := range records {
		out[i] = core.AudioLink{Provider: core.AudioProvider(r.Provider), ExternalID: core.ProviderExternalID(r.ExternalID), URL: r.URL}
	}
	return out
}

func recordOf(s unreleased.Song) songRecord {
	r := songRecord{
		Genius: int64(s.Genius), Title: s.Title, GeniusURL: s.GeniusURL, CoverURL: s.CoverURL,
		Year: s.Released.Year, Month: s.Released.Month, Day: s.Released.Day, Quality: s.Quality, OffStreaming: s.OffStreaming,
		OpenURL: s.OpenURL, OpenHost: s.OpenHost, AudioLinks: linkRecords(s.AudioLinks), HasMedia: s.HasMedia, Sheet: s.Sheet,
	}
	for _, v := range s.Versions {
		r.Versions = append(r.Versions, versionRecord{
			Title: v.Title, Label: v.Label, Quality: v.Quality, OpenURL: v.OpenURL, OpenHost: v.OpenHost, AudioLinks: linkRecords(v.AudioLinks),
		})
	}
	return r
}

func (r songRecord) song() unreleased.Song {
	s := unreleased.Song{
		Genius: core.GeniusID(r.Genius), Title: r.Title, GeniusURL: r.GeniusURL, CoverURL: r.CoverURL,
		Released: unreleased.Date{Year: r.Year, Month: r.Month, Day: r.Day}, Quality: r.Quality, OffStreaming: r.OffStreaming,
		OpenURL: r.OpenURL, OpenHost: r.OpenHost, AudioLinks: audioLinksOf(r.AudioLinks), HasMedia: r.HasMedia, Sheet: r.Sheet,
	}
	for _, v := range r.Versions {
		s.Versions = append(s.Versions, unreleased.Version{
			Title: v.Title, Label: v.Label, Quality: v.Quality, OpenURL: v.OpenURL, OpenHost: v.OpenHost, AudioLinks: audioLinksOf(v.AudioLinks),
		})
	}
	return s
}

func decodeSong(raw []byte) (unreleased.Song, error) {
	var r songRecord
	if err := json.Unmarshal(raw, &r); err != nil {
		return unreleased.Song{}, fmt.Errorf("decode a stored unreleased song: %w", err)
	}
	return r.song(), nil
}

func stateText(s unreleased.State) string {
	switch s {
	case unreleased.StateWanted:
		return "wanted"
	case unreleased.StateBuilt:
		return "built"
	case unreleased.StateGivenUp:
		return "given_up"
	}
	return "wanted"
}

func stateOf(text string) (unreleased.State, error) {
	switch text {
	case "wanted":
		return unreleased.StateWanted, nil
	case "built":
		return unreleased.StateBuilt, nil
	case "given_up":
		return unreleased.StateGivenUp, nil
	}
	return 0, fmt.Errorf("%w %q", errUnknownBuildState, text)
}

const (
	buildColumns     = `state, COALESCE(name, ''), COALESCE(complete, false), requested_at, built_at, next_at, tries`
	buildColumnCount = 7
)

func scanBuild(row pgx.Row, extra ...any) (unreleased.Build, error) {
	var b unreleased.Build
	var state string
	var builtAt *time.Time
	var tries int64
	dest := make([]any, 0, len(extra)+buildColumnCount)
	dest = append(dest, extra...)
	dest = append(dest, &state, &b.Name, &b.Complete, &b.RequestedAt, &builtAt, &b.NextAt, &tries)
	if err := row.Scan(dest...); err != nil {
		return unreleased.Build{}, fmt.Errorf("scan an unreleased build: %w", err)
	}
	s, err := stateOf(state)
	if err != nil {
		return unreleased.Build{}, err
	}
	b.State, b.Tries = s, int(tries)
	if builtAt != nil {
		b.BuiltAt = *builtAt
	}
	return b, nil
}

const wantBuildSQL = `
	INSERT INTO search_unreleased_artists (channel, state, requested_at, tries, next_at) VALUES ($1, 'wanted', $2, 0, $2)
	ON CONFLICT (channel) DO UPDATE SET requested_at = EXCLUDED.requested_at,
		tries = CASE WHEN search_unreleased_artists.state = 'given_up' THEN 0 ELSE search_unreleased_artists.tries END,
		next_at = CASE WHEN search_unreleased_artists.state = 'given_up' THEN EXCLUDED.next_at ELSE search_unreleased_artists.next_at END,
		state = CASE WHEN search_unreleased_artists.state = 'given_up' THEN 'wanted' ELSE search_unreleased_artists.state END`

func (r *PostgresUnreleasedBuilds) Want(ctx context.Context, channel artist.Channel, now time.Time) error {
	if _, err := r.pool.Exec(ctx, wantBuildSQL, string(channel.ID()), now); err != nil {
		return fmt.Errorf("want the unreleased songs of an artist: %w", err)
	}
	return nil
}

const buildSQL = `SELECT ` + buildColumns + ` FROM search_unreleased_artists WHERE channel = $1`

func (r *PostgresUnreleasedBuilds) Build(ctx context.Context, channel artist.Channel) (unreleased.Build, bool, error) {
	b, err := scanBuild(r.pool.QueryRow(ctx, buildSQL, string(channel.ID())))
	if errors.Is(err, pgx.ErrNoRows) {
		return unreleased.Build{}, false, nil
	}
	if err != nil {
		return unreleased.Build{}, false, fmt.Errorf("read the unreleased build of an artist: %w", err)
	}
	return b, true, nil
}

const songsSQL = `SELECT song FROM search_unreleased_songs WHERE channel = $1 ORDER BY position`

func (r *PostgresUnreleasedBuilds) Songs(ctx context.Context, channel artist.Channel) ([]unreleased.Song, error) {
	rows, err := r.pool.Query(ctx, songsSQL, string(channel.ID()))
	if err != nil {
		return nil, fmt.Errorf("read the unreleased songs of an artist: %w", err)
	}
	songs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (unreleased.Song, error) {
		var raw []byte
		if err := row.Scan(&raw); err != nil {
			return unreleased.Song{}, fmt.Errorf("scan an unreleased song: %w", err)
		}
		return decodeSong(raw)
	})
	if err != nil {
		return nil, fmt.Errorf("scan the unreleased songs of an artist: %w", err)
	}
	return songs, nil
}

const dueBuildSQL = `
	SELECT channel, ` + buildColumns + ` FROM search_unreleased_artists
	WHERE next_at <= $1 AND requested_at > $2
	ORDER BY next_at, channel LIMIT 1`

func (r *PostgresUnreleasedBuilds) Due(ctx context.Context, now time.Time) (artist.Channel, unreleased.Build, bool, error) {
	var id string
	b, err := scanBuild(r.pool.QueryRow(ctx, dueBuildSQL, now, now.Add(-unreleased.WantLasts)), &id)
	if errors.Is(err, pgx.ErrNoRows) {
		return artist.Channel{}, unreleased.Build{}, false, nil
	}
	if err != nil {
		return artist.Channel{}, unreleased.Build{}, false, fmt.Errorf("read the next due unreleased build: %w", err)
	}
	channel, err := artist.NewChannel(id)
	if err != nil {
		return artist.Channel{}, unreleased.Build{}, false, fmt.Errorf("read the next due unreleased build: %w", err)
	}
	return channel, b, true, nil
}

const (
	saveBuildSQL = `
	INSERT INTO search_unreleased_artists (channel, name, state, requested_at, built_at, complete, tries, next_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	ON CONFLICT (channel) DO UPDATE SET name = EXCLUDED.name, state = EXCLUDED.state, requested_at = EXCLUDED.requested_at,
		built_at = EXCLUDED.built_at, complete = EXCLUDED.complete, tries = EXCLUDED.tries, next_at = EXCLUDED.next_at`
	dropSongsSQL = `DELETE FROM search_unreleased_songs WHERE channel = $1`
	addSongsSQL  = `
	INSERT INTO search_unreleased_songs (channel, position, song, search_key)
	SELECT $1, s.position, s.song, s.search_key FROM unnest($2::bigint[], $3::jsonb[], $4::text[]) AS s(position, song, search_key)`
)

func buildArgs(channel artist.Channel, b unreleased.Build) []any {
	var builtAt *time.Time
	var complete *bool
	if !b.BuiltAt.IsZero() {
		at, c := b.BuiltAt, b.Complete
		builtAt, complete = &at, &c
	}
	return []any{string(channel.ID()), nullableText(b.Name), stateText(b.State), b.RequestedAt, builtAt, complete, int64(b.Tries), b.NextAt}
}

func (r *PostgresUnreleasedBuilds) SaveBuild(ctx context.Context, channel artist.Channel, build unreleased.Build, songs []unreleased.Song) error {
	positions := make([]int64, len(songs))
	bodies := make([]string, len(songs))
	keys := make([]string, len(songs))
	for i, s := range songs {
		body, err := json.Marshal(recordOf(s))
		if err != nil {
			return fmt.Errorf("encode an unreleased song: %w", err)
		}
		positions[i], bodies[i], keys[i] = int64(i), string(body), unreleased.SearchKey(s.Title)
	}
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := execIn(ctx, tx, saveBuildSQL, buildArgs(channel, build)...); err != nil {
			return err
		}
		if err := execIn(ctx, tx, dropSongsSQL, string(channel.ID())); err != nil {
			return err
		}
		return execIn(ctx, tx, addSongsSQL, string(channel.ID()), positions, bodies, keys)
	})
	if err != nil {
		return fmt.Errorf("save the unreleased build of an artist: %w", err)
	}
	return nil
}

func (r *PostgresUnreleasedBuilds) SaveTry(ctx context.Context, channel artist.Channel, build unreleased.Build) error {
	if _, err := r.pool.Exec(ctx, saveBuildSQL, buildArgs(channel, build)...); err != nil {
		return fmt.Errorf("save a try of an unreleased build: %w", err)
	}
	return nil
}

const searchBuiltSongsSQL = `
	SELECT s.song, COALESCE(a.name, '') FROM search_unreleased_songs s
	JOIN search_unreleased_artists a ON a.channel = s.channel
	WHERE s.search_key LIKE '%' || replace(replace(replace($1, '\', '\\'), '%', '\%'), '_', '\_') || '%'
	ORDER BY s.channel, s.position LIMIT $2`

func (r *PostgresUnreleasedBuilds) Search(ctx context.Context, query string, limit int) ([]unreleased.Hit, error) {
	rows, err := r.pool.Query(ctx, searchBuiltSongsSQL, query, limit)
	if err != nil {
		return nil, fmt.Errorf("search the unreleased songs: %w", err)
	}
	hits, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (unreleased.Hit, error) {
		var raw []byte
		var name string
		if err := row.Scan(&raw, &name); err != nil {
			return unreleased.Hit{}, fmt.Errorf("scan an unreleased hit: %w", err)
		}
		song, err := decodeSong(raw)
		return unreleased.Hit{Song: song, Artist: name}, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan the unreleased search hits: %w", err)
	}
	return hits, nil
}
