package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"altune/api/shared/dbtest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func emptyUnreleasedTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), "TRUNCATE search_unreleased_artists, search_unreleased_songs, genius_song_details"); err != nil {
		t.Fatalf("empty the unreleased tables: %v", err)
	}
}

func TestPostgresUnreleasedBuilds_KeepsTheUnreleasedBuildsContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	contracttest.UnreleasedBuildsContract(t, func(t *testing.T) ports.UnreleasedBuilds {
		emptyUnreleasedTables(t, pool)
		return persistence.NewPostgresUnreleasedBuilds(pool)
	})
	emptyUnreleasedTables(t, pool)
}
