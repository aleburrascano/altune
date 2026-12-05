package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/dbtest"
	"testing"
)

func TestPostgresRejectionStore_KeepsTheRejectionRepoContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	contracttest.RejectionRepoContract(t, func(*testing.T) contracttest.RejectionRepoUnderTest {
		return persistence.NewPostgresRejectionStore(pool)
	})
}
