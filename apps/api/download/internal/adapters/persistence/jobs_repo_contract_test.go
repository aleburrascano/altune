package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/music"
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

func (q contractPgxJobQueue) MarkFailed(t *testing.T, trackID ids.TrackId) {
	t.Helper()
	if _, err := q.pool.Exec(t.Context(), `UPDATE tracks SET acquisition_status = 'failed', audio_ref = NULL, failure_reason = 'download_failed' WHERE id = $1`, trackID.UUID()); err != nil {
		t.Fatalf("mark track %s failed: %v", trackID, err)
	}
}

func (q contractPgxJobQueue) Status(t *testing.T, trackID ids.TrackId) core.TrackStatus {
	t.Helper()
	var status string
	if err := q.pool.QueryRow(t.Context(), `SELECT acquisition_status FROM tracks WHERE id = $1`, trackID.UUID()).Scan(&status); err != nil {
		t.Fatalf("read the status of track %s: %v", trackID, err)
	}
	parsed, err := music.ParseAcquisitionStatus(status)
	if err != nil {
		t.Fatalf("parse the status of track %s: %v", trackID, err)
	}
	return parsed
}

func TestPostgresJobQueue_KeepsTheDownloadQueueContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	contracttest.JobQueueContract(t, func(*testing.T) contracttest.JobQueueUnderTest {
		return contractPgxJobQueue{PostgresJobQueue: persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool}), pool: pool}
	})
}
