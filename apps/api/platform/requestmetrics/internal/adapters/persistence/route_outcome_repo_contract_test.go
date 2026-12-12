package persistence_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/persistence"
	"altune/api/platform/requestmetrics/internal/contracttest"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/shared/dbtest"
	"testing"
)

func TestPostgresOutcomeStore_KeepsTheStoreContract(t *testing.T) {
	contracttest.OutcomeStoreContract(t, func(t *testing.T) ports.OutcomeStore {
		dbtest.RequireIntegration(t)
		pool := dbtest.Pool(t)
		if _, err := pool.Exec(t.Context(), `DELETE FROM route_outcomes WHERE route LIKE $1`, contracttest.ContractRoutePrefix+"%"); err != nil {
			t.Fatalf("clear the contract rows of route_outcomes: %v", err)
		}
		return persistence.NewPostgresOutcomeStore(pool)
	})
}
