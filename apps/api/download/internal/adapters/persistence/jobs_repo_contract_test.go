package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type contractPgxJobQueue struct {
	*persistence.PostgresJobQueue
	pool      *pgxpool.Pool
	requeuing *contractRequeuer
}

type contractRequeuer struct {
	tracksRequeuer
	broken atomic.Bool
}

func (r *contractRequeuer) RequeueStep(trackIDs []ids.TrackId) database.Step {
	if r.broken.Load() {
		return database.StepOf(func(context.Context, pgx.Tx) error { return errors.New("the library is down") })
	}
	return r.tracksRequeuer.RequeueStep(trackIDs)
}

func (q contractPgxJobQueue) FailRequeues(*testing.T) { q.requeuing.broken.Store(true) }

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
		requeuer := &contractRequeuer{tracksRequeuer: tracksRequeuer{pool: pool}}
		return contractPgxJobQueue{PostgresJobQueue: persistence.MustNewPostgresJobQueue(pool, requeuer), pool: pool, requeuing: requeuer}
	})
}
