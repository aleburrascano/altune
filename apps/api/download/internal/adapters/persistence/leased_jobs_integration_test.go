package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func leaseUntil(t *testing.T, pool *pgxpool.Pool, trackID ids.TrackId) time.Time {
	t.Helper()
	var until time.Time
	if err := pool.QueryRow(t.Context(),
		`SELECT lease_until FROM download_jobs WHERE track_id = $1`, trackID.UUID()).Scan(&until); err != nil {
		t.Fatalf("select lease: %v", err)
	}
	return until
}

func TestPostgresJobQueue_ClaimSkipsUnavailableAndLeasedRows(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	future := insertPendingTrack(t, pool, clock.Now().Add(time.Hour))
	track := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))

	job, err := queue.Claim(ctx, 2*time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v, want a job", err)
	}
	if job.TrackID != track.ID {
		t.Errorf("Claim returned track %s, want the available one %s (not the future-scheduled %s)", job.TrackID, track.ID, future.ID)
	}
	if job.ClaimNumber != 1 {
		t.Errorf("ClaimNumber = %d, want 1", job.ClaimNumber)
	}

	if _, err := queue.Claim(ctx, 2*time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("second Claim = %v, want ErrNoJobAvailable (track is leased, future one is not yet due)", err)
	}
}

func TestPostgresJobQueue_ClaimReportsHowLongTheJobWaited(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})

	insertPendingTrack(t, pool, clock.Now().Add(-90*time.Second))

	job, err := queue.Claim(t.Context(), 2*time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v, want a job", err)
	}
	if job.Waited < 89*time.Second || job.Waited > 2*time.Minute {
		t.Errorf("Waited = %v, want about 90s", job.Waited)
	}
}

func TestPostgresJobQueue_ConcurrentClaimersNeverDoubleClaim(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	ctx := t.Context()

	const queued = 12
	tracks := make(map[ids.TrackId]bool, queued)
	for range queued {
		track := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))
		tracks[track.ID] = false
	}

	var mu sync.Mutex
	var claimed atomic.Int32
	wg := timingtest.NewGroup(t)
	for range queued * 2 {
		wg.Go(t.Context(), func() {
			queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
			job, err := queue.Claim(ctx, 2*time.Minute)
			if errors.Is(err, core.ErrNoJobAvailable) {
				return
			}
			if err != nil {
				t.Errorf("Claim: %v", err)
				return
			}
			mu.Lock()
			seen, known := tracks[job.TrackID]
			switch {
			case !known:
				t.Errorf("Claim returned unexpected track %s", job.TrackID)
			case seen:
				t.Errorf("track %s claimed twice", job.TrackID)
			}
			tracks[job.TrackID] = true
			mu.Unlock()
			claimed.Add(1)
		})
	}
	wg.Wait()

	if got := claimed.Load(); got != queued {
		t.Errorf("claimed = %d, want %d (every job claimed exactly once)", got, queued)
	}
}

func TestPostgresJobQueue_LapsedLeaseIsReclaimed(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))

	first, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("first Claim = %v, want a job", err)
	}
	if first.TrackID != track.ID {
		t.Fatalf("first Claim returned %s, want %s", first.TrackID, track.ID)
	}

	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("Claim while leased = %v, want ErrNoJobAvailable", err)
	}

	expireLease(t, pool, track.ID)

	second, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim after lease lapsed = %v, want a job", err)
	}
	if second.TrackID != track.ID {
		t.Fatalf("second Claim returned %s, want reclaimed %s", second.TrackID, track.ID)
	}
	if second.ClaimNumber != 2 {
		t.Errorf("ClaimNumber after reclaim = %d, want 2", second.ClaimNumber)
	}
}

func TestPostgresJobQueue_HeartbeatExtendsLeaseAndFailsOnceLapsed(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))
	job, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v", err)
	}

	if err := queue.Heartbeat(ctx, track.ID, job.ClaimNumber, time.Hour); err != nil {
		t.Fatalf("Heartbeat = %v, want nil", err)
	}
	if until := leaseUntil(t, pool, track.ID); until.Sub(clock.Now()) < 30*time.Minute {
		t.Errorf("lease after an hour-long heartbeat ends in %s, want about an hour", until.Sub(clock.Now()))
	}
	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("Claim after heartbeat extended the lease = %v, want ErrNoJobAvailable", err)
	}

	if err := queue.Settle(ctx, track.ID, job.ClaimNumber); err != nil {
		t.Fatalf("Settle = %v, want nil", err)
	}
	if err := queue.Heartbeat(ctx, track.ID, job.ClaimNumber, time.Minute); err == nil {
		t.Error("Heartbeat after Settle cleared the lease = nil error, want an error")
	}
}

func TestPostgresJobQueue_ReleaseSchedulesRetryAtAvailableAt(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))
	job, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v", err)
	}

	if err := queue.Release(ctx, track.ID, job.ClaimNumber, time.Hour); err != nil {
		t.Fatalf("Release = %v, want nil", err)
	}

	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("Claim before the backoff elapses = %v, want ErrNoJobAvailable", err)
	}

	if err := queue.Release(ctx, track.ID, job.ClaimNumber, 0); err != nil {
		t.Fatalf("Release (immediate retry) = %v, want nil", err)
	}
	if _, err := queue.Claim(ctx, time.Minute); err != nil {
		t.Errorf("Claim after immediate retry = %v, want a job", err)
	}
}

func TestPostgresJobQueue_FairAcrossUsersFavoursTheUserWithNoInFlightJob(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	busyUser := ids.NewUserId(ids.Real())
	idleUser := ids.NewUserId(ids.Real())

	busyEarlier := insertPendingTrackOf(t, pool, pendingTrackSpec{busyUser, clock.Now().Add(-2 * time.Second)})
	busyLater := insertPendingTrackOf(t, pool, pendingTrackSpec{busyUser, clock.Now().Add(-time.Second)})
	idleLater := insertPendingTrackOf(t, pool, pendingTrackSpec{idleUser, clock.Now()})

	first, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("first Claim = %v", err)
	}
	if first.TrackID != busyEarlier.ID {
		t.Fatalf("first Claim returned %s, want the earliest-available %s", first.TrackID, busyEarlier.ID)
	}

	second, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("second Claim = %v", err)
	}
	if second.TrackID != idleLater.ID {
		t.Errorf("second Claim returned %s (queued at %s), want the idle user's job %s ahead of the busy user's second job %s",
			second.TrackID, busyLater.ID, idleLater.ID, busyLater.ID)
	}
}

func TestPostgresJobQueue_ZombieHeartbeatFailsAfterReclaimAndLeavesNewOwnerAlone(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))

	zombie, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("first Claim (A) = %v, want a job", err)
	}
	expireLease(t, pool, track.ID)

	newOwner, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("second Claim (B, after A's lease lapsed) = %v, want a job", err)
	}
	if newOwner.TrackID != track.ID {
		t.Fatalf("second Claim returned %s, want reclaimed %s", newOwner.TrackID, track.ID)
	}
	if newOwner.ClaimNumber == zombie.ClaimNumber {
		t.Fatalf("reclaim did not advance the claim number: the zombie holds %d, the new owner %d", zombie.ClaimNumber, newOwner.ClaimNumber)
	}

	if err := queue.Heartbeat(ctx, track.ID, zombie.ClaimNumber, time.Minute); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("zombie Heartbeat = %v, want ErrLeaseLost", err)
	}
	if err := queue.Release(ctx, track.ID, zombie.ClaimNumber, 0); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("zombie Release = %v, want ErrLeaseLost", err)
	}
	if err := queue.Settle(ctx, track.ID, zombie.ClaimNumber); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("zombie Settle = %v, want ErrLeaseLost", err)
	}

	if err := queue.Heartbeat(ctx, track.ID, newOwner.ClaimNumber, time.Minute); err != nil {
		t.Errorf("legitimate owner's Heartbeat after zombie calls = %v, want nil (row must be untouched)", err)
	}
	if err := queue.Settle(ctx, track.ID, newOwner.ClaimNumber); err != nil {
		t.Errorf("legitimate owner's Settle after zombie calls = %v, want nil (row must be untouched)", err)
	}
}

func TestPostgresJobQueue_SettleAfterAReEnqueueLeavesThePendingJobClaimable(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))
	owner, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v, want a job", err)
	}
	if err := queue.Enqueue(ctx, track.ID, core.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue while leased = %v, want nil", err)
	}
	if err := queue.Settle(ctx, track.ID, owner.ClaimNumber); err != nil {
		t.Fatalf("owner Settle = %v, want nil", err)
	}

	next, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim after settling a still-pending job = %v, want the job back", err)
	}
	if next.TrackID != track.ID {
		t.Errorf("Claim returned %s, want the re-enqueued %s", next.TrackID, track.ID)
	}
}

func TestPostgresJobQueue_SettleOfAFinishedJobClearsItsSchedule(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))
	owner, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v, want a job", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE tracks SET acquisition_status = 'ready' WHERE id = $1`, track.ID.UUID()); err != nil {
		t.Fatalf("mark ready: %v", err)
	}
	if err := queue.Settle(ctx, track.ID, owner.ClaimNumber); err != nil {
		t.Fatalf("Settle = %v, want nil", err)
	}

	var availableAt, leaseUntil *time.Time
	if err := pool.QueryRow(ctx, `SELECT available_at, lease_until FROM download_jobs WHERE track_id = $1`, track.ID.UUID()).
		Scan(&availableAt, &leaseUntil); err != nil {
		t.Fatalf("select track: %v", err)
	}
	if availableAt != nil || leaseUntil != nil {
		t.Errorf("settled ready row keeps available_at=%v lease_until=%v, want both nil", availableAt, leaseUntil)
	}
}

type recordedQueries struct {
	mu   sync.Mutex
	sql  []string
	args [][]any
}

func (r *recordedQueries) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sql = append(r.sql, data.SQL)
	r.args = append(r.args, data.Args)
	return ctx
}

func (r *recordedQueries) claimQueries() []int {
	var claims []int
	for i, sql := range r.sql {
		if strings.Contains(sql, "WITH candidate") {
			claims = append(claims, i)
		}
	}
	return claims
}

func (*recordedQueries) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestPostgresJobQueue_ClaimPlanUsesScheduledAvailableAtIndex(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	ctx := t.Context()
	insertPendingTrack(t, pool, clock.Now().Add(-time.Minute))
	recorded := &recordedQueries{}
	if _, err := persistence.MustNewPostgresJobQueue(dbtest.TracedPool(t, recorded), tracksRequeuer{pool: dbtest.Pool(t)}).Claim(ctx, 30*time.Second); err != nil && !errors.Is(err, core.ErrNoJobAvailable) {
		t.Fatalf("Claim = %v", err)
	}
	claims := recorded.claimQueries()
	if len(claims) != 1 {
		t.Fatalf("Claim ran %d claim queries in %q, want one", len(claims), recorded.sql)
	}

	tx := dbtest.TxOn(t.Context(), t, pool)
	if _, err := tx.Exec(ctx, `
INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status)
SELECT gen_random_uuid(), gen_random_uuid(), 'plan seed', 'plan seed', 'plan seed', 'plan-seed-' || n, 'ready'
FROM generate_series(1, 3000) AS n`); err != nil {
		t.Fatalf("seed tracks: %v", err)
	}
	scheduled, err := tx.Exec(ctx, `
INSERT INTO download_jobs (track_id, available_at)
SELECT id, now() + interval '1 hour' FROM tracks WHERE title = 'plan seed'`)
	if err != nil {
		t.Fatalf("schedule seeded jobs: %v", err)
	}
	if scheduled.RowsAffected() != 3000 {
		t.Fatalf("scheduled %d seeded jobs, want 3000", scheduled.RowsAffected())
	}
	if _, err := tx.Exec(ctx, `ANALYZE download_jobs`); err != nil {
		t.Fatalf("analyze download_jobs: %v", err)
	}
	if _, err := tx.Exec(ctx, `ANALYZE tracks`); err != nil {
		t.Fatalf("analyze tracks: %v", err)
	}
	if _, err := tx.Exec(ctx, `SET LOCAL enable_seqscan = off`); err != nil {
		t.Fatalf("disable seqscan: %v", err)
	}
	rows, err := tx.Query(ctx, "EXPLAIN "+recorded.sql[claims[0]], recorded.args[claims[0]]...)
	if err != nil {
		t.Fatalf("explain claim: %v", err)
	}
	defer rows.Close()
	var plan strings.Builder
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("scan plan: %v", err)
		}
		plan.WriteString(line + "\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read plan: %v", err)
	}
	if !strings.Contains(plan.String(), "idx_download_jobs_available_at") {
		t.Errorf("claim plan does not use the scheduled available_at index:\n%s", plan.String())
	}
}

func TestPostgresJobQueue_PendingDepthCountsUnleasedJobsAndReportsOldestAge(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	baselinePending, _, err := queue.PendingDepth(ctx)
	if err != nil {
		t.Fatalf("baseline PendingDepth = %v", err)
	}
	insertPendingTrack(t, pool, clock.Now().Add(-10*time.Minute))
	insertPendingTrack(t, pool, clock.Now().Add(-time.Minute))
	insertPendingTrack(t, pool, clock.Now().Add(time.Hour))
	leased := insertPendingTrack(t, pool, clock.Now().Add(-time.Minute))
	if _, err := pool.Exec(ctx,
		`UPDATE download_jobs SET lease_until = now() + interval '2 minutes' WHERE track_id = $1`, leased.ID.UUID()); err != nil {
		t.Fatalf("lease track: %v", err)
	}

	pending, oldest, err := queue.PendingDepth(ctx)
	if err != nil {
		t.Fatalf("PendingDepth = %v", err)
	}
	if pending-baselinePending != 3 {
		t.Errorf("pending grew by %d, want 3 (two due plus one scheduled, leased excluded)", pending-baselinePending)
	}
	if oldest < 10*time.Minute {
		t.Errorf("oldest age = %v, want at least 10m", oldest)
	}
}

func databaseClock(t *testing.T, pool *pgxpool.Pool) time.Time {
	t.Helper()
	var now time.Time
	if err := pool.QueryRow(t.Context(), `SELECT clock_timestamp()`).Scan(&now); err != nil {
		t.Fatalf("select database clock: %v", err)
	}
	return now
}

func TestPostgresJobQueue_ReleaseDelayIsMeasuredOnTheDatabaseClock(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertPendingTrack(t, pool, clock.Now())
	if _, err := pool.Exec(ctx,
		`UPDATE download_jobs SET available_at = now() - interval '1 minute' WHERE track_id = $1`, track.ID.UUID()); err != nil {
		t.Fatalf("backdate on the database clock: %v", err)
	}
	job, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v", err)
	}

	before := databaseClock(t, pool)
	if err := queue.Release(ctx, track.ID, job.ClaimNumber, time.Hour); err != nil {
		t.Fatalf("Release = %v, want nil", err)
	}
	after := databaseClock(t, pool)

	got := availableAt(t, pool, track.ID)
	if got.Before(before.Add(time.Hour)) || got.After(after.Add(time.Hour)) {
		t.Errorf("available_at = %v, want within [%v, %v] (database now() plus one hour)", got, before.Add(time.Hour), after.Add(time.Hour))
	}
	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("Claim inside the delay = %v, want ErrNoJobAvailable", err)
	}

	before = databaseClock(t, pool)
	if err := queue.Release(ctx, track.ID, job.ClaimNumber, 0); err != nil {
		t.Fatalf("Release (no delay) = %v, want nil", err)
	}
	after = databaseClock(t, pool)
	if got := availableAt(t, pool, track.ID); got.Before(before) || got.After(after) {
		t.Errorf("available_at after a zero delay = %v, want within [%v, %v]", got, before, after)
	}
	if _, err := queue.Claim(ctx, time.Minute); err != nil {
		t.Errorf("Claim after a zero delay = %v, want a job", err)
	}
}

func TestPostgresJobQueue_ClaimedUpdatesWrapErrorsWithTheirOperation(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})

	missing := ids.TrackIdFromUUID(ids.Real())

	cases := []struct {
		op  string
		run func(ctx context.Context) error
	}{
		{"heartbeat", func(ctx context.Context) error { return queue.Heartbeat(ctx, missing, 1, time.Minute) }},
		{"release", func(ctx context.Context) error { return queue.Release(ctx, missing, 1, time.Minute) }},
		{"settle", func(ctx context.Context) error { return queue.Settle(ctx, missing, 1) }},
	}
	for _, tc := range cases {
		t.Run(tc.op, func(t *testing.T) {
			requireZeroRowsWrapsLeaseLost(t, tc.op+" acquisition job for track "+missing.String(), tc.run(t.Context()))

			cancelled, cancel := context.WithCancel(t.Context())
			cancel()
			requireCancelledWrapsDatabaseError(t, tc.op, tc.run(cancelled))
		})
	}
}

func requireZeroRowsWrapsLeaseLost(t *testing.T, update string, err error) {
	t.Helper()
	if !errors.Is(err, core.ErrLeaseLost) {
		t.Fatalf("zero rows = %v, want ErrLeaseLost", err)
	}
	want := update + ": " + core.ErrLeaseLost.Error()
	if err.Error() != want {
		t.Errorf("zero-rows error = %q, want %q", err.Error(), want)
	}
}

func requireCancelledWrapsDatabaseError(t *testing.T, op string, err error) {
	t.Helper()
	if err == nil || errors.Is(err, core.ErrLeaseLost) {
		t.Fatalf("cancelled context = %v, want a database error", err)
	}
	if prefix := op + " acquisition job: "; !strings.HasPrefix(err.Error(), prefix) {
		t.Errorf("database error = %q, want prefix %q", err.Error(), prefix)
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("database error = %v, want it to wrap context.Canceled", err)
	}
}

func TestPostgresJobQueue_AClaimedUpdateBlockedOnTheRowGivesUpAfterFiveSeconds(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()
	track := insertPendingTrack(t, pool, clock.Now().Add(-time.Minute))
	job, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v", err)
	}
	if job.TrackID != track.ID {
		t.Fatalf("claimed track %s, want the inserted %s", job.TrackID, track.ID)
	}
	holder := dbtest.TxOn(t.Context(), t, pool)
	if _, err := holder.Exec(ctx, `SELECT 1 FROM tracks WHERE id = $1 FOR UPDATE`, job.TrackID.UUID()); err != nil {
		t.Fatalf("lock the track row: %v", err)
	}

	start := clock.Now()
	err = queue.Heartbeat(ctx, job.TrackID, job.ClaimNumber, time.Minute)
	elapsed := clock.Now().Sub(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Heartbeat on a locked row = %v, want it to give up with a deadline", err)
	}
	if elapsed < 4500*time.Millisecond || elapsed > 10*time.Second {
		t.Errorf("Heartbeat gave up after %s, want about 5s", elapsed)
	}
}

func TestPostgresJobQueue_UserAddsKeepPriorityOverUpgrades(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()
	upgrading := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("F"), sourceURL: sourceURL("up")})
	if err := queue.Enqueue(ctx, upgrading, core.JobKindUpgrade, 0); err != nil {
		t.Fatalf("Enqueue upgrade = %v", err)
	}
	added := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))

	if _, err := queue.ClaimUpgrade(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Fatalf("ClaimUpgrade while a user add waits = %v, want ErrNoJobAvailable", err)
	}
	userJob, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v, want the user's add (never the upgrade)", err)
	}
	if userJob.TrackID != added.ID || userJob.Kind != core.JobKindAcquire {
		t.Errorf("Claim returned %+v, want the user add %s", userJob, added.ID)
	}
	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Fatalf("second Claim = %v, want ErrNoJobAvailable: the upgrade is not a user job", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE tracks SET acquisition_status = 'ready' WHERE id = $1`, added.ID.UUID()); err != nil {
		t.Fatalf("mark the add ready: %v", err)
	}
	if err := queue.Settle(ctx, userJob.TrackID, userJob.ClaimNumber); err != nil {
		t.Fatalf("Settle = %v", err)
	}

	upgrade, err := queue.ClaimUpgrade(ctx, time.Minute)
	if err != nil {
		t.Fatalf("ClaimUpgrade once no user add waits = %v, want the upgrade", err)
	}
	if upgrade.TrackID != upgrading || upgrade.Kind != core.JobKindUpgrade {
		t.Errorf("ClaimUpgrade returned %+v, want the upgrade of %s", upgrade, upgrading)
	}
}

func TestPostgresJobQueue_AnUpgradeLosesItsLeaseTheMomentAReplaceTakesOver(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), sourceURL: sourceURL("running")})
	if err := queue.Enqueue(ctx, id, core.JobKindUpgrade, 0); err != nil {
		t.Fatalf("Enqueue upgrade = %v", err)
	}
	upgrade, err := queue.ClaimUpgrade(ctx, time.Minute)
	if err != nil {
		t.Fatalf("ClaimUpgrade = %v", err)
	}
	if err := queue.VerifyLease(ctx, id, upgrade.ClaimNumber); err != nil {
		t.Fatalf("VerifyLease while the upgrade holds the lease = %v, want nil", err)
	}

	if err := queue.Enqueue(ctx, id, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue replace = %v", err)
	}

	if err := queue.VerifyLease(ctx, id, upgrade.ClaimNumber); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("VerifyLease after the takeover = %v, want ErrLeaseLost", err)
	}
}

func TestPostgresJobQueue_AReplaceReEnqueuedOverALapsedLeaseSurvivesTheStaleSettle(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()
	track := insertReadyTrack(t, pool)
	if err := queue.Enqueue(ctx, track.ID, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue = %v", err)
	}
	stale, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v", err)
	}
	expireLease(t, pool, track.ID)
	if err := queue.Enqueue(ctx, track.ID, core.JobKindReplace, 0); err != nil {
		t.Fatalf("re-Enqueue over the lapsed lease = %v", err)
	}

	if err := queue.Settle(ctx, track.ID, stale.ClaimNumber); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("stale Settle = %v, want ErrLeaseLost", err)
	}

	if scheduledAvailableAt(t, pool, track.ID) == nil {
		t.Error("available_at = NULL after the stale Settle, want the re-enqueued replace kept")
	}
	if job, err := queue.Claim(ctx, time.Minute); err != nil || job.TrackID != track.ID {
		t.Errorf("Claim = %+v, %v, want the re-enqueued replace", job, err)
	}
}

func TestPostgresJobQueue_SettledReplaceLeavesNoJobKindBehind(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()
	track := insertReadyTrack(t, pool)
	if err := queue.Enqueue(ctx, track.ID, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue = %v", err)
	}
	job, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v", err)
	}

	if err := queue.Settle(ctx, track.ID, job.ClaimNumber); err != nil {
		t.Fatalf("Settle = %v", err)
	}

	var kind string
	if err := pool.QueryRow(ctx, `SELECT job_kind FROM download_jobs WHERE track_id = $1`, track.ID.UUID()).Scan(&kind); err != nil {
		t.Fatalf("read kind: %v", err)
	}
	if kind != string(core.JobKindAcquire) {
		t.Errorf("job kind after a settled replace = %q, want %q", kind, core.JobKindAcquire)
	}
}

type requeuerThatFailsFor struct {
	tracksRequeuer
	trackID ids.TrackId
}

func (r requeuerThatFailsFor) RequeueStep(trackIDs []ids.TrackId) database.Step {
	if slices.Contains(trackIDs, r.trackID) {
		return database.StepOf(func(context.Context, pgx.Tx) error { return errors.New("status flip refused") })
	}
	return r.tracksRequeuer.RequeueStep(trackIDs)
}

func TestPostgresJobQueue_AJobWhoseStatusFlipKeepsFailingDoesNotBlockTheOneBehindIt(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	ctx := t.Context()
	stuck := insertFailedTrackForUser(t, pool, ids.NewUserId(ids.Real()))
	if _, err := pool.Exec(ctx,
		`UPDATE download_jobs SET available_at = now() - interval '1 hour', needs_pending = true WHERE track_id = $1`, stuck.UUID()); err != nil {
		t.Fatalf("queue a job whose track still needs its flip: %v", err)
	}
	behind := insertPendingTrack(t, pool, clock.Now().Add(-time.Minute))
	queue := persistence.MustNewPostgresJobQueue(pool, requeuerThatFailsFor{tracksRequeuer{pool: pool}, stuck})

	before := databaseClock(t, pool)
	if _, err := queue.Claim(ctx, time.Minute); err == nil || errors.Is(err, core.ErrNoJobAvailable) {
		t.Fatalf("Claim with a failing status flip = %v, want the flip error", err)
	}
	after := databaseClock(t, pool)

	if job, err := queue.Claim(ctx, time.Minute); err != nil || job.TrackID != behind.ID {
		t.Errorf("the next Claim = %+v, %v, want the job behind the stuck one, %s", job, err, behind.ID)
	}
	if at := availableAt(t, pool, stuck); at.Before(before.Add(5*time.Second)) || at.After(after.Add(5*time.Second)) {
		t.Errorf("the stuck job is available at %v, want five seconds after its failed claim, within [%v, %v]", at, before.Add(5*time.Second), after.Add(5*time.Second))
	}
}
