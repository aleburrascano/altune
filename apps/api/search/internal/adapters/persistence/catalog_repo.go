package persistence

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/database"
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	_ ports.CatalogMirror = (*PostgresCatalogMirror)(nil)
	_ ports.LocalCatalog  = (*PostgresCatalogMirror)(nil)
)

type PostgresCatalogMirror struct {
	pool *pgxpool.Pool
}

func NewPostgresCatalogMirror(pool *pgxpool.Pool) *PostgresCatalogMirror {
	return &PostgresCatalogMirror{pool: pool}
}

type mirrorStatements struct {
	upsert string
	remove string
}

const (
	upsertAreaSQL = `INSERT INTO mb_area (id, name) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name`
	deleteAreaSQL   = `DELETE FROM mb_area WHERE id = $1`
	upsertArtistSQL = `INSERT INTO mb_artist (id, gid, name, area) VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET gid = EXCLUDED.gid, name = EXCLUDED.name, area = EXCLUDED.area`
	deleteArtistSQL           = `DELETE FROM mb_artist WHERE id = $1`
	upsertArtistCreditNameSQL = `INSERT INTO mb_artist_credit_name (artist_credit, position, artist, name) VALUES ($1, $2, $3, $4)
		ON CONFLICT (artist_credit, position) DO UPDATE SET artist = EXCLUDED.artist, name = EXCLUDED.name`
	deleteArtistCreditNameSQL = `DELETE FROM mb_artist_credit_name WHERE artist_credit = $1 AND position = $2`
	upsertArtistMetaSQL       = `INSERT INTO mb_artist_meta (id, rating, rating_count) VALUES ($1, $2, $3)
		ON CONFLICT (id) DO UPDATE SET rating = EXCLUDED.rating, rating_count = EXCLUDED.rating_count`
	deleteArtistMetaSQL = `DELETE FROM mb_artist_meta WHERE id = $1`
	upsertArtistTagSQL  = `INSERT INTO mb_artist_tag (artist, tag, count) SELECT $1::bigint, $2::bigint, $3::bigint
		WHERE EXISTS (SELECT 1 FROM mb_tag WHERE id = $2::bigint)
		ON CONFLICT (artist, tag) DO UPDATE SET count = EXCLUDED.count`
	deleteArtistTagSQL = `DELETE FROM mb_artist_tag WHERE artist = $1 AND tag = $2`
	upsertGenreSQL     = `INSERT INTO mb_genre (id, name) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name`
	deleteGenreSQL      = `DELETE FROM mb_genre WHERE id = $1`
	upsertArtistURLLink = `INSERT INTO mb_l_artist_url (id, entity0, entity1) SELECT $1::bigint, $2::bigint, $3::bigint
		WHERE EXISTS (SELECT 1 FROM mb_url WHERE id = $3::bigint)
		ON CONFLICT (id) DO UPDATE SET entity0 = EXCLUDED.entity0, entity1 = EXCLUDED.entity1`
	deleteArtistURLLink   = `DELETE FROM mb_l_artist_url WHERE id = $1`
	upsertReleaseGroupSQL = `INSERT INTO mb_release_group (id, gid, name, artist_credit, type) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET gid = EXCLUDED.gid, name = EXCLUDED.name, artist_credit = EXCLUDED.artist_credit, type = EXCLUDED.type`
	deleteReleaseGroupSQL     = `DELETE FROM mb_release_group WHERE id = $1`
	upsertReleaseGroupMetaSQL = `INSERT INTO mb_release_group_meta (id, first_release_date_year, rating, rating_count) VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET first_release_date_year = EXCLUDED.first_release_date_year, rating = EXCLUDED.rating, rating_count = EXCLUDED.rating_count`
	deleteReleaseGroupMetaSQL = `DELETE FROM mb_release_group_meta WHERE id = $1`
	upsertPrimaryTypeSQL      = `INSERT INTO mb_release_group_primary_type (id, name) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name`
	deletePrimaryTypeSQL   = `DELETE FROM mb_release_group_primary_type WHERE id = $1`
	upsertSecondaryTypeSQL = `INSERT INTO mb_release_group_secondary_type (id, name) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name`
	deleteSecondaryTypeSQL     = `DELETE FROM mb_release_group_secondary_type WHERE id = $1`
	upsertSecondaryTypeJoinSQL = `INSERT INTO mb_release_group_secondary_type_join (release_group, secondary_type) VALUES ($1, $2)
		ON CONFLICT (release_group, secondary_type) DO NOTHING`
	deleteSecondaryTypeJoinSQL = `DELETE FROM mb_release_group_secondary_type_join WHERE release_group = $1 AND secondary_type = $2`
	upsertReleaseGroupTagSQL   = `INSERT INTO mb_release_group_tag (release_group, tag, count) SELECT $1::bigint, $2::bigint, $3::bigint
		WHERE EXISTS (SELECT 1 FROM mb_tag WHERE id = $2::bigint)
		ON CONFLICT (release_group, tag) DO UPDATE SET count = EXCLUDED.count`
	deleteReleaseGroupTagSQL = `DELETE FROM mb_release_group_tag WHERE release_group = $1 AND tag = $2`
	upsertTagSQL             = `INSERT INTO mb_tag (id, name) SELECT $1::bigint, $2::text
		WHERE EXISTS (SELECT 1 FROM mb_genre WHERE name = $2::text)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name`
	deleteTagSQL = `DELETE FROM mb_tag WHERE id = $1`
	upsertURLSQL = `INSERT INTO mb_url (id, url) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET url = EXCLUDED.url`
	deleteURLSQL = `DELETE FROM mb_url WHERE id = $1`
	saveFeedSQL  = `INSERT INTO mb_feed (id, schema_sequence, replication_sequence, source_at, applied_at) VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET schema_sequence = EXCLUDED.schema_sequence, replication_sequence = EXCLUDED.replication_sequence,
			source_at = EXCLUDED.source_at, applied_at = EXCLUDED.applied_at`
)

func applyMirrorWrite(ctx context.Context, tx pgx.Tx, w catalog.Write) error {
	statements, ok := map[string]mirrorStatements{
		"area":                              {upsertAreaSQL, deleteAreaSQL},
		"artist":                            {upsertArtistSQL, deleteArtistSQL},
		"artist_credit_name":                {upsertArtistCreditNameSQL, deleteArtistCreditNameSQL},
		"artist_meta":                       {upsertArtistMetaSQL, deleteArtistMetaSQL},
		"artist_tag":                        {upsertArtistTagSQL, deleteArtistTagSQL},
		"genre":                             {upsertGenreSQL, deleteGenreSQL},
		"l_artist_url":                      {upsertArtistURLLink, deleteArtistURLLink},
		"release_group":                     {upsertReleaseGroupSQL, deleteReleaseGroupSQL},
		"release_group_meta":                {upsertReleaseGroupMetaSQL, deleteReleaseGroupMetaSQL},
		"release_group_primary_type":        {upsertPrimaryTypeSQL, deletePrimaryTypeSQL},
		"release_group_secondary_type":      {upsertSecondaryTypeSQL, deleteSecondaryTypeSQL},
		"release_group_secondary_type_join": {upsertSecondaryTypeJoinSQL, deleteSecondaryTypeJoinSQL},
		"release_group_tag":                 {upsertReleaseGroupTagSQL, deleteReleaseGroupTagSQL},
		"tag":                               {upsertTagSQL, deleteTagSQL},
		"url":                               {upsertURLSQL, deleteURLSQL},
	}[w.Table]
	table, kept := catalog.TableNamed(w.Table)
	if !ok || !kept {
		return fmt.Errorf("%s is no kept table", w.Table)
	}
	switch w.Kind {
	case catalog.WriteDelete:
		if len(w.Key) != len(table.Key) {
			return fmt.Errorf("a key of %s has %d cells for %d key columns", w.Table, len(w.Key), len(table.Key))
		}
		return execCells(ctx, tx, statements.remove, w.Key)
	case catalog.WriteUpsert:
		if w.Row.Table != w.Table || len(w.Row.Cells) != len(table.Columns) {
			return fmt.Errorf("a write to %s carries a row of %s with %d cells", w.Table, w.Row.Table, len(w.Row.Cells))
		}
		return execCells(ctx, tx, statements.upsert, w.Row.Cells)
	}
	return fmt.Errorf("a write to %s of no kind", w.Table)
}

func execCells(ctx context.Context, tx pgx.Tx, sql string, cells []catalog.Cell) error {
	args, err := cellArgs(cells)
	if err != nil {
		return err
	}
	return execIn(ctx, tx, sql, args...)
}

func cellArgs(cells []catalog.Cell) ([]any, error) {
	args := make([]any, len(cells))
	for i, c := range cells {
		switch {
		case c.Null:
			args[i] = nil
		case c.Kind == catalog.ColumnInt:
			args[i] = c.Int
		case c.Kind == catalog.ColumnUUID:
			id, err := uuid.Parse(c.Text)
			if err != nil {
				return nil, fmt.Errorf("a mirror cell is no uuid: %w", err)
			}
			args[i] = pgtype.UUID{Bytes: id, Valid: true}
		default:
			args[i] = c.Text
		}
	}
	return args, nil
}

const (
	shadowSuffix   = "_load"
	mirrorPrefix   = "mb_"
	copyBatch      = 5000
	candidatesCap  = 2000
	lockFeedSQL    = `SELECT schema_sequence, replication_sequence FROM mb_feed WHERE id = 1 FOR UPDATE`
	readFeedSQL    = `SELECT schema_sequence, replication_sequence, source_at, applied_at FROM mb_feed WHERE id = 1`
	liveIndexesSQL = `
		SELECT i.indexname, i.indexdef, COALESCE(c.conname, ''), COALESCE(pg_get_constraintdef(c.oid), '')
		FROM pg_indexes i
		LEFT JOIN pg_constraint c ON c.conindid = (quote_ident(i.schemaname) || '.' || quote_ident(i.indexname))::regclass AND c.contype IN ('p', 'u')
		WHERE i.schemaname = current_schema() AND i.tablename = $1
		ORDER BY i.indexname`
)

var shadowPrunes = []string{
	`DELETE FROM mb_l_artist_url_load l WHERE NOT EXISTS (SELECT 1 FROM mb_url_load u WHERE u.id = l.entity1)`,
	`DELETE FROM mb_tag_load t WHERE NOT EXISTS (SELECT 1 FROM mb_genre_load g WHERE g.name = t.name)`,
	`DELETE FROM mb_artist_tag_load a WHERE NOT EXISTS (SELECT 1 FROM mb_tag_load t WHERE t.id = a.tag)`,
	`DELETE FROM mb_release_group_tag_load r WHERE NOT EXISTS (SELECT 1 FROM mb_tag_load t WHERE t.id = r.tag)`,
}

func liveName(table string) string   { return mirrorPrefix + table }
func shadowName(table string) string { return mirrorPrefix + table + shadowSuffix }

func quoted(name string) string { return pgx.Identifier{name}.Sanitize() }

func (m *PostgresCatalogMirror) Load(ctx context.Context, fill func(put func(catalog.KeptRow) error) (catalog.Origin, error), now time.Time) error {
	if err := m.dropShadows(ctx); err != nil {
		return err
	}
	origin, renames, err := m.fillShadows(ctx, fill)
	if err != nil {
		return errors.Join(err, m.dropShadowsAfter(ctx))
	}
	if err := m.swap(ctx, renames, origin, now); err != nil {
		return errors.Join(err, m.dropShadowsAfter(ctx))
	}
	return nil
}

const (
	shadowDropBudget = 30 * time.Second
	swapLockTimeout  = "SET LOCAL lock_timeout = '5s'"
)

func (m *PostgresCatalogMirror) dropShadowsAfter(ctx context.Context) error {
	detached, cancel := background.Detach(ctx, shadowDropBudget)
	defer cancel()
	return m.dropShadows(detached)
}

func (m *PostgresCatalogMirror) dropShadows(ctx context.Context) error {
	for _, t := range catalog.Tables() {
		if _, err := m.pool.Exec(ctx, "DROP TABLE IF EXISTS "+quoted(shadowName(t.Name))); err != nil {
			return fmt.Errorf("drop the shadow of mb_%s: %w", t.Name, err)
		}
	}
	return nil
}

func (m *PostgresCatalogMirror) fillShadows(ctx context.Context, fill func(put func(catalog.KeptRow) error) (catalog.Origin, error)) (catalog.Origin, []indexRename, error) {
	for _, t := range catalog.Tables() {
		create := "CREATE TABLE " + quoted(shadowName(t.Name)) + " (LIKE " + quoted(liveName(t.Name)) + " INCLUDING DEFAULTS INCLUDING CONSTRAINTS INCLUDING COMMENTS)"
		if _, err := m.pool.Exec(ctx, create); err != nil {
			return catalog.Origin{}, nil, fmt.Errorf("create the shadow of mb_%s: %w", t.Name, err)
		}
	}
	copier := &shadowCopier{pool: m.pool, batches: map[string][][]any{}}
	origin, err := fill(func(row catalog.KeptRow) error { return copier.put(ctx, row) })
	if err != nil {
		return catalog.Origin{}, nil, fmt.Errorf("fill the catalog mirror: %w", err)
	}
	if err := copier.flushAll(ctx); err != nil {
		return catalog.Origin{}, nil, err
	}
	for _, prune := range shadowPrunes {
		if _, err := m.pool.Exec(ctx, prune); err != nil {
			return catalog.Origin{}, nil, fmt.Errorf("prune the loaded mirror: %w", err)
		}
	}
	renames, err := m.indexShadows(ctx)
	if err != nil {
		return catalog.Origin{}, nil, err
	}
	return origin, renames, nil
}

type shadowCopier struct {
	pool    *pgxpool.Pool
	batches map[string][][]any
}

func (c *shadowCopier) put(ctx context.Context, row catalog.KeptRow) error {
	table, ok := catalog.TableNamed(row.Table)
	if !ok || len(row.Cells) != len(table.Columns) {
		return fmt.Errorf("a loaded row of %s with %d cells fits no kept table", row.Table, len(row.Cells))
	}
	args, err := cellArgs(row.Cells)
	if err != nil {
		return err
	}
	c.batches[row.Table] = append(c.batches[row.Table], args)
	if len(c.batches[row.Table]) < copyBatch {
		return nil
	}
	return c.flush(ctx, table)
}

func (c *shadowCopier) flush(ctx context.Context, table catalog.Table) error {
	rows := c.batches[table.Name]
	if len(rows) == 0 {
		return nil
	}
	if _, err := c.pool.CopyFrom(ctx, pgx.Identifier{shadowName(table.Name)}, table.ColumnNames(), pgx.CopyFromRows(rows)); err != nil {
		return fmt.Errorf("copy rows into the shadow of mb_%s: %w", table.Name, err)
	}
	c.batches[table.Name] = rows[:0]
	return nil
}

func (c *shadowCopier) flushAll(ctx context.Context) error {
	for _, t := range catalog.Tables() {
		if err := c.flush(ctx, t); err != nil {
			return err
		}
	}
	return nil
}

type indexRename struct {
	shadow string
	live   string
}

type liveIndex struct {
	name, def, constraint, constraintDef string
}

func (m *PostgresCatalogMirror) liveIndexes(ctx context.Context, table string) ([]liveIndex, error) {
	rows, err := m.pool.Query(ctx, liveIndexesSQL, liveName(table))
	if err != nil {
		return nil, fmt.Errorf("read the indexes of mb_%s: %w", table, err)
	}
	defer rows.Close()
	var out []liveIndex
	for rows.Next() {
		var i liveIndex
		if err := rows.Scan(&i.name, &i.def, &i.constraint, &i.constraintDef); err != nil {
			return nil, fmt.Errorf("scan an index of mb_%s: %w", table, err)
		}
		out = append(out, i)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read the indexes of mb_%s: %w", table, err)
	}
	return out, nil
}

func shadowIndexSQL(table string, i liveIndex) (string, error) {
	if i.constraint != "" {
		return "ALTER TABLE " + quoted(shadowName(table)) + " ADD CONSTRAINT " + quoted(i.constraint+shadowSuffix) + " " + i.constraintDef, nil
	}
	at := strings.Index(i.def, " USING ")
	if at < 0 {
		return "", fmt.Errorf("the index %s of mb_%s has a definition without a method", i.name, table)
	}
	unique := ""
	if strings.HasPrefix(i.def, "CREATE UNIQUE ") {
		unique = "UNIQUE "
	}
	return "CREATE " + unique + "INDEX " + quoted(i.name+shadowSuffix) + " ON " + quoted(shadowName(table)) + i.def[at:], nil
}

func (m *PostgresCatalogMirror) indexShadows(ctx context.Context) ([]indexRename, error) {
	var renames []indexRename
	for _, t := range catalog.Tables() {
		indexes, err := m.liveIndexes(ctx, t.Name)
		if err != nil {
			return nil, err
		}
		for _, i := range indexes {
			sql, err := shadowIndexSQL(t.Name, i)
			if err != nil {
				return nil, err
			}
			if _, err := m.pool.Exec(ctx, sql); err != nil {
				return nil, fmt.Errorf("index the shadow of mb_%s like %s: %w", t.Name, i.name, err)
			}
			name := cmp.Or(i.constraint, i.name)
			renames = append(renames, indexRename{shadow: name + shadowSuffix, live: name})
		}
	}
	return renames, nil
}

func (m *PostgresCatalogMirror) swap(ctx context.Context, renames []indexRename, origin catalog.Origin, now time.Time) error {
	err := database.InTx(ctx, m.pool, func(tx pgx.Tx) error {
		if err := execIn(ctx, tx, swapLockTimeout); err != nil {
			return err
		}
		for _, t := range catalog.Tables() {
			live := quoted(liveName(t.Name))
			for _, sql := range []string{
				"DROP TABLE " + live,
				"ALTER TABLE " + quoted(shadowName(t.Name)) + " RENAME TO " + live,
				"ALTER TABLE " + live + " ENABLE ROW LEVEL SECURITY",
			} {
				if err := execIn(ctx, tx, sql); err != nil {
					return err
				}
			}
		}
		for _, r := range renames {
			if err := execIn(ctx, tx, "ALTER INDEX "+quoted(r.shadow)+" RENAME TO "+quoted(r.live)); err != nil {
				return err
			}
		}
		return execIn(ctx, tx, saveFeedSQL, int64(origin.Schema), int64(origin.Replication), origin.SourceAt, now)
	})
	if err != nil {
		return fmt.Errorf("swap the loaded catalog mirror in: %w", err)
	}
	return nil
}

func (m *PostgresCatalogMirror) Apply(ctx context.Context, applied catalog.Applied, now time.Time) error {
	err := database.InTx(ctx, m.pool, func(tx pgx.Tx) error {
		var schema, replication int64
		err := tx.QueryRow(ctx, lockFeedSQL).Scan(&schema, &replication)
		if errors.Is(err, pgx.ErrNoRows) {
			return catalog.ErrNotLoaded
		}
		if err != nil {
			return fmt.Errorf("lock the catalog feed: %w", err)
		}
		switch {
		case int64(applied.Origin.Replication) == replication:
			return nil
		case int64(applied.Origin.Schema) != schema:
			return fmt.Errorf("%w: packet %d, mirror %d", catalog.ErrSchemaChanged, applied.Origin.Schema, schema)
		case int64(applied.Origin.Replication) != replication+1:
			return fmt.Errorf("%w: packet %d after %d", catalog.ErrOutOfOrder, applied.Origin.Replication, replication)
		}
		for _, w := range applied.Writes {
			if err := applyMirrorWrite(ctx, tx, w); err != nil {
				return err
			}
		}
		return execIn(ctx, tx, saveFeedSQL, int64(applied.Origin.Schema), int64(applied.Origin.Replication), applied.Origin.SourceAt, now)
	})
	if err != nil {
		return fmt.Errorf("apply a catalog packet: %w", err)
	}
	return nil
}

func (m *PostgresCatalogMirror) State(ctx context.Context) (catalog.State, error) {
	var schema, replication int64
	var sourceAt, appliedAt time.Time
	err := m.pool.QueryRow(ctx, readFeedSQL).Scan(&schema, &replication, &sourceAt, &appliedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return catalog.State{}, nil
	}
	if err != nil {
		return catalog.State{}, fmt.Errorf("read the catalog feed: %w", err)
	}
	origin := catalog.Origin{Schema: catalog.Sequence(schema), Replication: catalog.Sequence(replication), SourceAt: sourceAt.UTC()}
	return catalog.State{Loaded: true, Origin: origin, AppliedAt: appliedAt.UTC()}, nil
}

const (
	channelArtistsSQL = `
		SELECT DISTINCT a.gid::text FROM mb_url u
		JOIN mb_l_artist_url l ON l.entity1 = u.id
		JOIN mb_artist a ON a.id = l.entity0
		WHERE u.url = ANY($1::text[])
		LIMIT 2`
	artistsNamedSQL = `SELECT gid::text, name FROM mb_artist WHERE lower(name) = lower($1) ORDER BY id LIMIT $2`
	albumLeadsSQL   = `
		SELECT g.gid::text, g.name, c.name, COALESCE(p.name, ''),
			COALESCE((SELECT array_agg(s.name ORDER BY s.name) FROM mb_release_group_secondary_type_join j
				JOIN mb_release_group_secondary_type s ON s.id = j.secondary_type WHERE j.release_group = g.id), '{}')
		FROM mb_artist_credit_name c
		JOIN mb_release_group g ON g.artist_credit = c.artist_credit
		LEFT JOIN mb_release_group_primary_type p ON p.id = g.type
		WHERE c.position = 0 AND lower(c.name) = lower($1)
		ORDER BY g.id
		LIMIT $2`
)

const feedLoadedSQL = `SELECT EXISTS (SELECT 1 FROM mb_feed WHERE id = 1)`

func (m *PostgresCatalogMirror) requireLoaded(ctx context.Context) error {
	var loaded bool
	if err := m.pool.QueryRow(ctx, feedLoadedSQL).Scan(&loaded); err != nil {
		return fmt.Errorf("read whether the mirror is loaded: %w", err)
	}
	if !loaded {
		return catalog.ErrNotLoaded
	}
	return nil
}

func (m *PostgresCatalogMirror) ArtistOfChannel(ctx context.Context, channel core.ProviderExternalID) (store.Channel, error) {
	if err := m.requireLoaded(ctx); err != nil {
		return store.NoChannel, err
	}
	rows, err := m.pool.Query(ctx, channelArtistsSQL, catalog.ChannelURLs(channel))
	if err != nil {
		return store.NoChannel, fmt.Errorf("read the artists of a channel from the mirror: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return store.NoChannel, fmt.Errorf("read the artists of a channel from the mirror: %w", err)
	}
	if len(ids) != 1 {
		return store.NoChannel, nil
	}
	return store.ChannelOf(core.MusicBrainzID(ids[0])), nil
}

func (m *PostgresCatalogMirror) ArtistsNamed(ctx context.Context, name string) ([]store.Candidate, error) {
	if err := m.requireLoaded(ctx); err != nil {
		return nil, err
	}
	rows, err := m.pool.Query(ctx, artistsNamedSQL, name, candidatesCap)
	if err != nil {
		return nil, fmt.Errorf("read the artists of a name from the mirror: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (store.Candidate, error) {
		var id, title string
		if err := row.Scan(&id, &title); err != nil {
			return store.Candidate{}, fmt.Errorf("scan an artist of the mirror: %w", err)
		}
		return store.Candidate{MusicBrainz: core.MusicBrainzID(id), Title: title}, nil
	})
	if err != nil {
		return nil, fmt.Errorf("read the artists of a name from the mirror: %w", err)
	}
	return out, nil
}

func (m *PostgresCatalogMirror) AlbumCandidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	if err := m.requireLoaded(ctx); err != nil {
		return nil, err
	}
	rows, err := m.pool.Query(ctx, albumLeadsSQL, wanted.Artist, candidatesCap)
	if err != nil {
		return nil, fmt.Errorf("read the release groups an artist leads from the mirror: %w", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (store.Candidate, error) {
		var id, title, lead, primary string
		var secondary []string
		if err := row.Scan(&id, &title, &lead, &primary, &secondary); err != nil {
			return store.Candidate{}, fmt.Errorf("scan a release group of the mirror: %w", err)
		}
		return store.Candidate{MusicBrainz: core.MusicBrainzID(id), Title: title, Artist: lead, Release: catalog.ReleaseTypeOf(primary, secondary)}, nil
	})
	if err != nil {
		return nil, fmt.Errorf("read the release groups an artist leads from the mirror: %w", err)
	}
	return out, nil
}
