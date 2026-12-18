package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/timingtest"
	"context"
	"testing"
	"time"
)

func TestPostgresJobNotifier_AJobQueuedBeforeItListensStillWakesIt(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	track := insertFailedTrack(t, pool)
	if err := queue.Enqueue(t.Context(), track.ID, domain.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue = %v", err)
	}

	heldBefore := pool.Stat().AcquiredConns()
	wake := make(chan struct{}, 1)
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		persistence.MustNewPostgresJobNotifier(pool, clock.Sleep).Listen(ctx, wake)
		close(done)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})

	timingtest.Until(t, 5*time.Second, "a wake for a job queued before the notifier's LISTEN began", func() bool {
		select {
		case <-wake:
			return true
		default:
			return false
		}
	})
	if held := pool.Stat().AcquiredConns(); held != heldBefore {
		t.Errorf("pooled connections held while the notifier listens = %d, want %d as before: LISTEN gets its own connection", held, heldBefore)
	}
}
