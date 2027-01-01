package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/ports"
	"altune/api/shared/dbtest"
	"testing"
)

func TestPostgresGeniusDetails_KeepsTheGeniusDetailsContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	contracttest.GeniusDetailsContract(t, func(t *testing.T) ports.GeniusDetails {
		emptyUnreleasedTables(t, pool)
		return persistence.NewPostgresGeniusDetails(pool)
	})
	emptyUnreleasedTables(t, pool)
}
