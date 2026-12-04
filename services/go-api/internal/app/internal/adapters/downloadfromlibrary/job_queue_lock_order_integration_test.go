package downloadfromlibrary_test

import (
	"altune/go-api/internal/download"
	"altune/go-api/internal/download/downloadtest"
	"altune/go-api/internal/library"
	"altune/go-api/internal/library/librarytest"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/dbtest"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresJobQueue_QueueWritesRacingACatalogWriteNeverDeadlock(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	ops := []lockOrderOp{
		{name: "claim", run: func(ids.TrackId) error {
			_, err := queue.Claim(ctx, time.Minute)
			if errors.Is(err, downloadtest.ErrNoJobAvailable) {
				return nil
			}
			return err
		}},
		{name: "enqueue", run: func(id ids.TrackId) error { return queue.Enqueue(ctx, id, downloadtest.JobKindAcquire, 0) }},
		{name: "heartbeat", needsLease: true, run: func(id ids.TrackId) error { return queue.Heartbeat(ctx, id, 1, time.Minute) }},
		{name: "release", needsLease: true, run: func(id ids.TrackId) error { return queue.Release(ctx, id, 1, time.Second) }},
		{name: "settle", needsLease: true, run: func(id ids.TrackId) error { return queue.Settle(ctx, id, 1) }},
	}
	for _, op := range ops {
		t.Run(op.name, func(t *testing.T) {
			for i := 0; i < 30; i++ {
				raceQueueOpAgainstCatalogWrite(ctx, t, pool, queue, repo, op, i)
			}
		})
	}
}

type lockOrderOp struct {
	name       string
	needsLease bool
	run        func(id ids.TrackId) error
}

func raceQueueOpAgainstCatalogWrite(ctx context.Context, t *testing.T, pool *pgxpool.Pool, queue downloadtest.DownloadQueue, repo *library.PostgresTrackRepository, op lockOrderOp, round int) {
	t.Helper()
	track := insertPendingTrack(ctx, t, pool, clock.Now().Add(-time.Minute))
	if op.needsLease {
		claimLease(ctx, t, queue, round)
	}
	loaded, err := repo.GetByID(ctx, track.ID, track.UserId)
	if err != nil {
		t.Fatalf("GetByID = %v", err)
	}
	changed := clock.Now().Add(-time.Duration(round+1) * time.Second)
	librarytest.AmendTrack(loaded, func(s *librarytest.TrackSnapshot) { s.AcquisitionStartedAt = &changed })

	wg := timingtest.NewGroup(t)
	var opErr, updateErr error
	start := make(chan struct{})
	wg.Go(ctx, func() { <-start; opErr = op.run(track.ID) })
	wg.Go(ctx, func() { <-start; updateErr = repo.Update(ctx, loaded, loaded.Version()) })
	close(start)
	wg.Wait()

	if opErr != nil && !errors.Is(opErr, download.ErrLeaseLost) {
		t.Fatalf("round %d: %s = %v", round, op.name, opErr)
	}
	if updateErr != nil && !errors.Is(updateErr, library.ErrTrackVersionConflict) {
		t.Fatalf("round %d: Update = %v, want nil or a version conflict, never a deadlock", round, updateErr)
	}
	_, _ = pool.Exec(ctx, `DELETE FROM tracks WHERE id = $1`, track.ID.UUID())
}

func claimLease(ctx context.Context, t *testing.T, queue downloadtest.DownloadQueue, round int) {
	t.Helper()
	if _, err := queue.Claim(ctx, time.Minute); err != nil {
		t.Fatalf("round %d: Claim = %v", round, err)
	}
}
