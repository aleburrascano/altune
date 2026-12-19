package wiring_test

import (
	"altune/api/download"
	"altune/api/library"
	"altune/api/library/librarytest"
	"altune/api/shared/config"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type flakyRecorder struct {
	inner    download.PipelineEventRecorder
	victim   ids.UserId
	failures atomic.Int32
}

func (f *flakyRecorder) Record(ctx context.Context, events ...download.PipelineEvent) error {
	carriesVictim := slices.ContainsFunc(events, func(e download.PipelineEvent) bool { return e.UserID == f.victim })
	if carriesVictim && f.failures.Add(-1) >= 0 {
		return errors.New("monitoring unavailable")
	}
	return f.inner.Record(ctx, events...)
}

type outboxCounts struct{ pending, sent, stored, distinctStored int }

func countOutbox(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userID ids.UserId) outboxCounts {
	t.Helper()
	var c outboxCounts
	if err := pool.QueryRow(ctx, `
SELECT count(*) FILTER (WHERE sent_at IS NULL), count(*) FILTER (WHERE sent_at IS NOT NULL)
FROM download_event_outbox WHERE user_id = $1`, userID.UUID()).Scan(&c.pending, &c.sent); err != nil {
		t.Fatalf("count outbox rows: %v", err)
	}
	if err := pool.QueryRow(ctx, `
SELECT count(*), count(DISTINCT event_id) FROM client_events WHERE user_id = $1 AND platform = 'server'`, userID.UUID()).Scan(&c.stored, &c.distinctStored); err != nil {
		t.Fatalf("count stored events: %v", err)
	}
	return c
}

func expectOutbox(t *testing.T, pool *pgxpool.Pool, userID ids.UserId, want outboxCounts) {
	t.Helper()
	if got := countOutbox(t.Context(), t, pool, userID); got != want {
		t.Errorf("outbox = %+v, want %+v", got, want)
	}
}

func execOn(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func runRelay(t *testing.T, relay func(context.Context) error) {
	t.Helper()
	if err := relay(t.Context()); err != nil {
		t.Fatalf("relay: %v", err)
	}
}

func acquireOnce(t *testing.T, pool *pgxpool.Pool, repo *library.PostgresTrackRepository) ids.UserId {
	t.Helper()
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	userID, track := insertPendingTrack(t, pool, repo, "Outbox Song", 212)
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM client_events WHERE user_id = $1`, userID.UUID())
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM download_event_outbox WHERE user_id = $1`, userID.UUID())
	})
	scheduler := downloadRelayingTo(t, outboxConfig(t), pool, repo, fixtureTiers(), recorderOver(t, pool))
	mustSchedule(t)(scheduler.Schedule(t.Context(), userID, track.ID()))
	awaitReady(t, repo, track, userID)
	scheduler.Shutdown(timingtest.CleanupContext(t))
	return userID
}

func relayTo(t *testing.T, pool *pgxpool.Pool, repo *library.PostgresTrackRepository, recorder download.PipelineEventRecorder) func(context.Context) error {
	t.Helper()
	module := downloadRelayingTo(t, outboxConfig(t), pool, repo, fixtureTiers(), recorder)
	t.Cleanup(func() { module.Shutdown(timingtest.CleanupContext(t)) })
	run, _ := module.RelayPipelineEvents()
	return run
}

func outboxConfig(t *testing.T) *config.Config {
	t.Helper()
	return &config.Config{Env: "test", AcquisitionConcurrency: 1, AcquisitionUpgradeRetryAfter: time.Hour, AcquisitionDownloadConcurrency: 1, AcquisitionUpgradeConcurrency: 1, MusicDir: t.TempDir(), DiscoveryFactsTimeout: 50 * time.Millisecond, DiscoveryFactsWriteTimeout: 250 * time.Millisecond, DiscoveryFactsQueueSize: 8}
}

func TestPipelineOutbox_ACrashAfterCommitAndBeforeTheRelayLosesNothing(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	userID := acquireOnce(t, pool, repo)
	total := countOutbox(t.Context(), t, pool, userID).pending

	t.Run("the outcome and its events are committed together, and nothing reached monitoring", func(t *testing.T) {
		if total < 3 {
			t.Fatalf("outbox holds %d rows after the acquisition, want 3 or more", total)
		}
		expectOutbox(t, pool, userID, outboxCounts{pending: total})
	})
	t.Run("a restarted relay stores every row and marks it sent", func(t *testing.T) {
		runRelay(t, relayTo(t, pool, repo, recorderOver(t, pool)))
		expectOutbox(t, pool, userID, outboxCounts{sent: total, stored: total, distinctStored: total})
	})
}

func TestPipelineOutbox_ARelayFailureRetriesWithoutDuplicates(t *testing.T) {
	pool := dbtest.Pool(t)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	userID := acquireOnce(t, pool, repo)
	total := countOutbox(t.Context(), t, pool, userID).pending
	flaky := &flakyRecorder{inner: recorderOver(t, pool), victim: userID}
	flaky.failures.Store(2)
	relay := relayTo(t, pool, repo, flaky)

	t.Run("a batch and then one event failing fails the run, backs that row off and stores the rest", func(t *testing.T) {
		if err := relay(t.Context()); err == nil {
			t.Fatal("relay succeeded over a failing recorder")
		}
		expectOutbox(t, pool, userID, outboxCounts{pending: 1, sent: total - 1, stored: total - 1, distinctStored: total - 1})
	})
	t.Run("the backed-off row is not hammered", func(t *testing.T) {
		runRelay(t, relay)
		expectOutbox(t, pool, userID, outboxCounts{pending: 1, sent: total - 1, stored: total - 1, distinctStored: total - 1})
	})
	t.Run("once due again the row is stored and no event is duplicated", func(t *testing.T) {
		execOn(t, pool, `UPDATE download_event_outbox SET retry_at = now() WHERE user_id = $1`, userID.UUID())
		runRelay(t, relay)
		expectOutbox(t, pool, userID, outboxCounts{sent: total, stored: total, distinctStored: total})
	})
	t.Run("a replay after a lost sent mark stores nothing twice", func(t *testing.T) {
		execOn(t, pool, `UPDATE download_event_outbox SET sent_at = NULL, retry_at = now() WHERE user_id = $1`, userID.UUID())
		runRelay(t, relay)
		expectOutbox(t, pool, userID, outboxCounts{sent: total, stored: total, distinctStored: total})
	})
}
