package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	sharedids "altune/api/shared/ids"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresJobQueue_ADeletedTrackTakesItsJobRowWithIt(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertFailedTrack(t, pool)
	if err := queue.Enqueue(ctx, track.ID, domain.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue = %v", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM tracks WHERE id = $1`, track.ID.UUID()); err != nil {
		t.Fatalf("delete the track: %v", err)
	}

	var rows int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM download_jobs WHERE track_id = $1`, track.ID.UUID()).Scan(&rows); err != nil {
		t.Fatalf("count job rows: %v", err)
	}
	if rows != 0 {
		t.Errorf("job rows for a deleted track = %d, want 0", rows)
	}
}

func TestPostgresJobQueue_AJobRowRefusesANegativeAttemptCount(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	track := insertFailedTrack(t, pool)

	for _, column := range []string{"attempts", "run_attempts"} {
		_, err := pool.Exec(t.Context(), `UPDATE download_jobs SET `+column+` = -1 WHERE track_id = $1`, track.ID.UUID())
		if err == nil || !strings.Contains(err.Error(), "download_jobs_"+column+"_check") {
			t.Errorf("%s = -1: %v, want the download_jobs_%s_check refusal", column, err, column)
		}
	}
}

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

func upgradeStateOf(t *testing.T, pool *pgxpool.Pool, id sharedids.TrackId) (map[string]any, []string) {
	t.Helper()
	var raw []byte
	var keys []string
	if err := pool.QueryRow(t.Context(),
		`SELECT evidence, rejected_source_keys FROM download_upgrade_state WHERE track_id = $1`, id.UUID()).Scan(&raw, &keys); err != nil {
		t.Fatalf("read the upgrade state: %v", err)
	}
	var evidence map[string]any
	if err := json.Unmarshal(raw, &evidence); err != nil {
		t.Fatalf("decode the upgrade state: %v", err)
	}
	return evidence, keys
}

func TestPostgresUpgradeStore_TheStateOwnsTheBookkeepingKeysAndLeavesTheLedgerAlone(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresUpgradeStore(pool)
	ctx := t.Context()

	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: `{"grade":"C","source_kbps":96}`, sourceURL: sourceURL("state")})

	if _, err := store.NoteAttempt(ctx, id, domain.UpgradeAttempt{RejectedSourceKey: "yt:bad", CountsAsTry: true}); err != nil {
		t.Fatalf("NoteAttempt = %v", err)
	}
	if err := store.GiveUp(ctx, id, 4, "nothing better"); err != nil {
		t.Fatalf("GiveUp = %v", err)
	}
	if _, err := store.NoteInPlaceFailure(ctx, id); err != nil {
		t.Fatalf("NoteInPlaceFailure = %v", err)
	}

	evidence, keys := upgradeStateOf(t, pool, id)
	if !slices.Equal(keys, []string{"yt:bad"}) {
		t.Errorf("rejected_source_keys = %v, want [yt:bad]", keys)
	}
	for _, key := range []string{"upgrade_tried_at", "best_available_generation", "best_available_reason", "best_available_at", "in_place_failures"} {
		if _, ok := evidence[key]; !ok {
			t.Errorf("upgrade state lacks %q, has %v", key, evidence)
		}
	}
	for _, key := range []string{"grade", "source_kbps"} {
		if _, ok := evidence[key]; ok {
			t.Errorf("upgrade state holds the library-owned key %q", key)
		}
	}

	var ledger string
	if err := pool.QueryRow(ctx, `SELECT acquisition_evidence::text FROM tracks WHERE id = $1`, id.UUID()).Scan(&ledger); err != nil {
		t.Fatalf("read the ledger: %v", err)
	}
	var ledgerKeys map[string]any
	if err := json.Unmarshal([]byte(ledger), &ledgerKeys); err != nil {
		t.Fatalf("decode the ledger: %v", err)
	}
	if _, ok := ledgerKeys["best_available_reason"]; ok {
		t.Errorf("ledger = %v, want no upgrade bookkeeping key: the state is its only home", ledgerKeys)
	}
}
