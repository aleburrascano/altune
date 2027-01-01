package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"altune/api/shared/dbtest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func emptyStoreTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	empty := "TRUNCATE " + strings.Join(storeTables, ", ")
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
