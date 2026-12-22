package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type contractPgxJobQueue struct {
	*persistence.PostgresJobQueue
	pool *pgxpool.Pool
}

func (q contractPgxJobQueue) AddTrack(t *testing.T, userID ids.UserId) ids.TrackId {
	t.Helper()
	return insertFailedTrackForUser(t, q.pool, userID)
}

func (q contractPgxJobQueue) DeleteTrack(t *testing.T, trackID ids.TrackId) {
	t.Helper()
	deleteTrack(t, q.pool, trackID)
}

func (q contractPgxJobQueue) ExpireLease(t *testing.T, trackID ids.TrackId) {
	expireLease(t, q.pool, trackID)
}

func (q contractPgxJobQueue) MarkReady(t *testing.T, trackID ids.TrackId) {
	t.Helper()
	if _, err := q.pool.Exec(t.Context(), `UPDATE tracks SET acquisition_status = 'ready', audio_ref = 'audio/ready.opus', failure_reason = NULL WHERE id = $1`, trackID.UUID()); err != nil {
		t.Fatalf("mark track %s ready: %v", trackID, err)
	}
}

func TestPostgresJobQueue_KeepsTheDownloadQueueContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	contracttest.JobQueueContract(t, func(*testing.T) contracttest.JobQueueUnderTest {
		return contractPgxJobQueue{PostgresJobQueue: persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool}), pool: pool}
	})
}
