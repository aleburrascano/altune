package persistence

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"context"
	"time"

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
	upsertArtistTagSQL  = `INSERT INTO mb_artist_tag (artist, tag, count) VALUES ($1, $2, $3)
		ON CONFLICT (artist, tag) DO UPDATE SET count = EXCLUDED.count`
	deleteArtistTagSQL = `DELETE FROM mb_artist_tag WHERE artist = $1 AND tag = $2`
	upsertGenreSQL     = `INSERT INTO mb_genre (id, name) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name`
	deleteGenreSQL      = `DELETE FROM mb_genre WHERE id = $1`
	upsertArtistURLLink = `INSERT INTO mb_l_artist_url (id, entity0, entity1) VALUES ($1, $2, $3)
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
	upsertReleaseGroupTagSQL   = `INSERT INTO mb_release_group_tag (release_group, tag, count) VALUES ($1, $2, $3)
		ON CONFLICT (release_group, tag) DO UPDATE SET count = EXCLUDED.count`
	deleteReleaseGroupTagSQL = `DELETE FROM mb_release_group_tag WHERE release_group = $1 AND tag = $2`
	upsertTagSQL             = `INSERT INTO mb_tag (id, name) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET name = EXCLUDED.name`
	deleteTagSQL = `DELETE FROM mb_tag WHERE id = $1`
	upsertURLSQL = `INSERT INTO mb_url (id, url) VALUES ($1, $2)
		ON CONFLICT (id) DO UPDATE SET url = EXCLUDED.url`
	deleteURLSQL = `DELETE FROM mb_url WHERE id = $1`
	saveFeedSQL  = `INSERT INTO mb_feed (id, schema_sequence, replication_sequence, source_at, applied_at) VALUES (1, $1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET schema_sequence = EXCLUDED.schema_sequence, replication_sequence = EXCLUDED.replication_sequence,
			source_at = EXCLUDED.source_at, applied_at = EXCLUDED.applied_at`
)

func mirrorWrites() map[string]mirrorStatements {
	return map[string]mirrorStatements{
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
	}
}

func (m *PostgresCatalogMirror) Load(ctx context.Context, fill func(put func(catalog.KeptRow) error) (catalog.Origin, error), now time.Time) error {
	_ = mirrorWrites()
	_ = saveFeedSQL
	return nil
}

func (m *PostgresCatalogMirror) Apply(ctx context.Context, applied catalog.Applied, now time.Time) error {
	return nil
}

func (m *PostgresCatalogMirror) State(ctx context.Context) (catalog.State, error) {
	return catalog.State{}, nil
}

func (m *PostgresCatalogMirror) ArtistOfChannel(ctx context.Context, channel core.ProviderExternalID) (store.Channel, error) {
	return store.NoChannel, nil
}

func (m *PostgresCatalogMirror) ArtistsNamed(ctx context.Context, name string) ([]store.Candidate, error) {
	return nil, nil
}

func (m *PostgresCatalogMirror) AlbumCandidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	return nil, nil
}
