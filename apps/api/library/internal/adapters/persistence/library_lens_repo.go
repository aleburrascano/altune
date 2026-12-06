package persistence

import (
	"altune/api/library/internal/domain"
	"altune/api/library/internal/ports"
	"altune/api/shared/ids"
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresLibraryLensRepository struct {
	pool    *pgxpool.Pool
	metrics ports.DBCallMetrics
}

func NewPostgresLibraryLensRepository(pool *pgxpool.Pool, metrics ports.DBCallMetrics) *PostgresLibraryLensRepository {
	requireDBCallMetrics("NewPostgresLibraryLensRepository", metrics)
	return &PostgresLibraryLensRepository{pool: pool, metrics: metrics}
}

const (
	albumGroupKey  = `lower(t.album) || '|||' || lower(coalesce(t.album_artist, t.artist))`
	artistGroupKey = `lower(t.artist)`

	lensArgCapacity = 4
)

const albumSelect = `
	SELECT ` + albumGroupKey + ` AS group_key,
		min(t.album) AS album,
		min(coalesce(t.album_artist, t.artist)) AS artist,
		(array_agg(t.artwork_url ORDER BY t.added_at DESC) FILTER (WHERE t.artwork_url IS NOT NULL))[1] AS artwork_url,
		(array_agg(t.year ORDER BY t.added_at DESC) FILTER (WHERE t.year IS NOT NULL))[1] AS year,
		count(*) AS track_count,
		max(t.added_at) AS most_recent_added_at
	FROM tracks t
	WHERE t.user_id = $1 AND t.album IS NOT NULL AND t.album <> ''`

const artistSelect = `
	SELECT ` + artistGroupKey + ` AS group_key,
		min(t.artist) AS artist,
		(array_agg(t.artwork_url ORDER BY t.added_at DESC) FILTER (WHERE t.artwork_url IS NOT NULL))[1] AS artwork_url,
		count(*) AS track_count,
		max(t.added_at) AS most_recent_added_at
	FROM tracks t
	WHERE t.user_id = $1`

func likePattern(search string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(search)
	return "%" + escaped + "%"
}

func limitOffsetClause(query domain.LibraryQuery, args *[]any) string {
	clause := ""
	if query.Limit > 0 {
		*args = append(*args, query.Limit)
		clause += ` LIMIT $` + strconv.Itoa(len(*args))
	}
	if query.Offset > 0 {
		*args = append(*args, query.Offset)
		clause += ` OFFSET $` + strconv.Itoa(len(*args))
	}
	return clause
}

func albumOrderBy(sort domain.LibrarySort) string {
	switch sort {
	case domain.SortAlphabetical:
		return ` ORDER BY min(t.album) ASC, ` + albumGroupKey
	case domain.SortYear:
		return ` ORDER BY (array_agg(t.year ORDER BY t.added_at DESC) FILTER (WHERE t.year IS NOT NULL))[1] DESC NULLS LAST, ` + albumGroupKey
	case domain.SortRecent:
		return ` ORDER BY max(t.added_at) DESC, ` + albumGroupKey
	}
	return ` ORDER BY max(t.added_at) DESC, ` + albumGroupKey
}

func artistOrderBy(sort domain.LibrarySort) string {
	if sort == domain.SortAlphabetical {
		return ` ORDER BY min(t.artist) ASC, ` + artistGroupKey
	}
	return ` ORDER BY max(t.added_at) DESC, ` + artistGroupKey
}

func (r *PostgresLibraryLensRepository) ListAlbumsForUser(
	ctx context.Context,
	userId ids.UserId,
	query domain.LibraryQuery,
) ([]domain.AlbumGroup, error) {
	ctx, cancel := withDBTimeout(ctx, r.metrics)
	defer cancel()

	sql := albumSelect
	args := []any{userId.UUID()}
	if query.Search != "" {
		sql += ` AND (t.album ILIKE $2 OR t.artist ILIKE $2 OR t.album_artist ILIKE $2)`
		args = append(args, likePattern(query.Search))
	}
	ownerWhere, err := r.albumOwnerClause(ctx, userId, query, &args)
	if err != nil {
		return nil, fmt.Errorf("list library albums: %w", classifyDBError(err))
	}
	sql += ownerWhere
	sql += ` GROUP BY ` + albumGroupKey + albumOrderBy(query.Sort)
	sql += limitOffsetClause(query, &args)

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list library albums: %w", classifyDBError(err))
	}
	albums, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.AlbumGroup, error) {
		var g domain.AlbumGroup
		err := row.Scan(&g.Key, &g.Album, &g.Artist, &g.ArtworkURL, &g.Year, &g.TrackCount, &g.MostRecentAddedAt)
		if err != nil {
			return g, fmt.Errorf("scan library album row: %w", err)
		}
		return g, nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan library albums: %w", classifyDBError(err))
	}
	return albums, nil
}

func (r *PostgresLibraryLensRepository) albumOwnerClause(
	ctx context.Context,
	userId ids.UserId,
	query domain.LibraryQuery,
	args *[]any,
) (string, error) {
	if query.ArtistKey == "" {
		return "", nil
	}
	owned, err := r.trackIDsWhere(ctx, userId, func(_, albumArtist, artist string) bool {
		return query.MatchesAlbumOwner(albumArtist, artist)
	})
	if err != nil {
		return "", err
	}
	*args = append(*args, owned)
	return ` AND t.id = ANY($` + strconv.Itoa(len(*args)) + `::uuid[])`, nil
}

func (r *PostgresLibraryLensRepository) ListArtistsForUser(
	ctx context.Context,
	userId ids.UserId,
	query domain.LibraryQuery,
) ([]domain.ArtistGroup, error) {
	ctx, cancel := withDBTimeout(ctx, r.metrics)
	defer cancel()

	sql := artistSelect
	args := []any{userId.UUID()}
	if query.Search != "" {
		sql += ` AND t.artist ILIKE $2`
		args = append(args, likePattern(query.Search))
	}
	sql += ` GROUP BY ` + artistGroupKey + artistOrderBy(query.Sort)
	sql += limitOffsetClause(query, &args)

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("list library artists: %w", classifyDBError(err))
	}
	artists, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.ArtistGroup, error) {
		var g domain.ArtistGroup
		err := row.Scan(&g.Key, &g.Artist, &g.ArtworkURL, &g.TrackCount, &g.MostRecentAddedAt)
		if err != nil {
			return g, fmt.Errorf("scan library artist row: %w", err)
		}
		return g, nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan library artists: %w", classifyDBError(err))
	}
	return artists, nil
}

func trackOrderBy(sort domain.LibrarySort) string {
	switch sort {
	case domain.SortAlphabetical:
		return ` ORDER BY lower(title) ASC, id DESC`
	case domain.SortYear:
		return ` ORDER BY year DESC NULLS LAST, id DESC`
	case domain.SortRecent:
		return ` ORDER BY added_at DESC, id DESC`
	}
	return ` ORDER BY added_at DESC, id DESC`
}

func (r *PostgresLibraryLensRepository) identityClause(
	ctx context.Context,
	userId ids.UserId,
	query domain.LibraryQuery,
	placeholder func(any) string,
) (clause string, matchesNothing bool, err error) {
	if !query.HasIdentityKey() {
		return "", false, nil
	}
	matching, err := r.trackIDsWhere(ctx, userId, query.MatchesIdentity)
	if err != nil {
		return "", false, err
	}
	if len(matching) == 0 {
		return "", true, nil
	}
	return ` AND id = ANY(` + placeholder(matching) + `::uuid[])`, false, nil
}

func (r *PostgresLibraryLensRepository) trackIDsWhere(
	ctx context.Context,
	userId ids.UserId,
	keep func(album, albumArtist, artist string) bool,
) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id::text, coalesce(album, ''), coalesce(album_artist, ''), artist FROM tracks WHERE user_id = $1`,
		userId.UUID())
	if err != nil {
		return nil, fmt.Errorf("list track identities: %w", err)
	}
	defer rows.Close()
	matching := []string{}
	for rows.Next() {
		var id, album, albumArtist, artist string
		if err := rows.Scan(&id, &album, &albumArtist, &artist); err != nil {
			return nil, fmt.Errorf("scan track identity: %w", err)
		}
		if keep(album, albumArtist, artist) {
			matching = append(matching, id)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read track identities: %w", err)
	}
	return matching, nil
}

func (r *PostgresLibraryLensRepository) ListFilteredForUser(
	ctx context.Context,
	userId ids.UserId,
	query domain.LibraryQuery,
) ([]*domain.Track, int, error) {
	ctx, cancel := withDBTimeout(ctx, r.metrics)
	defer cancel()

	args := make([]any, 0, lensArgCapacity)
	placeholder := func(v any) string {
		args = append(args, v)
		return "$" + strconv.Itoa(len(args))
	}

	where := ` FROM tracks WHERE user_id = ` + placeholder(userId.UUID())
	if query.Search != "" {
		p := placeholder(likePattern(query.Search))
		where += ` AND (title ILIKE ` + p + ` OR artist ILIKE ` + p + ` OR album ILIKE ` + p + `)`
	}
	identityWhere, matchesNothing, err := r.identityClause(ctx, userId, query, placeholder)
	if err != nil {
		return nil, 0, classifyDBError(err)
	}
	if matchesNothing {
		return []*domain.Track{}, 0, nil
	}
	where += identityWhere
	filterArgs := len(args)
	sql := `SELECT ` + trackColumns + where + trackOrderBy(query.Sort)
	sql += ` LIMIT ` + placeholder(query.Limit) + ` OFFSET ` + placeholder(query.Offset)

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list filtered tracks: %w", classifyDBError(err))
	}
	tracks, err := collectTracks(rows)
	if err != nil {
		return nil, 0, classifyDBError(err)
	}
	total, err := pageTotal(ctx, r.pool, query.Limit, query.Offset, len(tracks),
		`SELECT count(*)`+where, args[:filterArgs]...)
	if err != nil {
		return nil, 0, classifyDBError(err)
	}
	if err := loadFeaturedForTracks(ctx, r.pool, tracks); err != nil {
		return nil, 0, classifyDBError(err)
	}
	return tracks, total, nil
}
