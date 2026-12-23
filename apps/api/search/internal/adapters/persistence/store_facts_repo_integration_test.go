package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"altune/api/shared/dbtest"
	"testing"
)

func TestPostgresStoreFacts_KeepsTheStoreFactsContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	contracttest.StoreFactsContract(t, func(t *testing.T) ports.StoreFacts {
		emptyStoreTables(t, pool)
		return persistence.NewPostgresStoreFacts(pool)
	})
}
