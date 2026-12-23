package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"altune/api/shared/dbtest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func emptyStoreTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	const empty = `TRUNCATE search_store_wanted, search_youtube_links, search_youtube_link_members,
		musicbrainz_artists, musicbrainz_release_groups, musicbrainz_recordings, musicbrainz_isrcs,
		musicbrainz_credits, musicbrainz_tags, musicbrainz_composers,
		listenbrainz_counts, coverart_covers, apple_copyrights`
	if _, err := pool.Exec(t.Context(), empty); err != nil {
		t.Fatalf("empty the store tables: %v", err)
	}
}

func TestPostgresStoreQueue_KeepsTheStoreQueueContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	contracttest.StoreQueueContract(t, func(t *testing.T, capacity int) ports.StoreQueue {
		emptyStoreTables(t, pool)
		return persistence.NewPostgresStoreQueue(pool, capacity)
	})
}
