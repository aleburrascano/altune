package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type liveTrackRejections struct {
	*persistence.PostgresRejectionStore
	pool *pgxpool.Pool
}

func (r liveTrackRejections) AddTrack(t *testing.T) ids.TrackId {
	return insertFailedTrack(t, r.pool).ID
}

func (liveTrackRejections) Now() time.Time { return clock.Now() }

func TestPostgresRejectionStore_KeepsTheRejectionRepoContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	contracttest.RejectionRepoContract(t, func(*testing.T) contracttest.RejectionRepoUnderTest {
		return liveTrackRejections{PostgresRejectionStore: persistence.NewPostgresRejectionStore(pool), pool: pool}
	})
}
