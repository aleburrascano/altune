package persistence_test

import (
	"altune/api/platform/monitoring/internal/adapters/persistence"
	"altune/api/platform/monitoring/internal/contracttest"
	"altune/api/platform/monitoring/internal/ports"
	"altune/api/shared/dbtest"
	"testing"
)

func TestPostgresSLOStore_KeepsTheStoreContract(t *testing.T) {
	contracttest.SLOStoreContract(t, func(t *testing.T) ports.SLOStore {
		dbtest.RequireIntegration(t)
		pool := dbtest.Pool(t)
		if _, err := pool.Exec(t.Context(), `DELETE FROM slo_daily WHERE slo LIKE $1`, contracttest.ContractSLOPrefix+"%"); err != nil {
			t.Fatalf("clear the contract rows of slo_daily: %v", err)
		}
		return persistence.NewPostgresSLOStore(pool)
	})
}
