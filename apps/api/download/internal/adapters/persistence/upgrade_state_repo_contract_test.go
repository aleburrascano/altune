package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type trackedUpgradeState struct {
	*persistence.PostgresUpgradeStore
	pool *pgxpool.Pool
}

func (s trackedUpgradeState) AddTrack(t *testing.T) ids.TrackId {
	t.Helper()
	return insertFailedTrackForUser(t, s.pool, ids.NewUserId(ids.Real()))
}

func (s trackedUpgradeState) DeleteTrack(t *testing.T, trackID ids.TrackId) {
	t.Helper()
	deleteTrack(t, s.pool, trackID)
}

func TestPostgresUpgradeStore_KeepsTheUpgradeStateRepoContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	contracttest.UpgradeStateRepoContract(t, func(*testing.T) contracttest.UpgradeStateRepoUnderTest {
		return trackedUpgradeState{PostgresUpgradeStore: persistence.NewPostgresUpgradeStore(pool), pool: pool}
	})
}
