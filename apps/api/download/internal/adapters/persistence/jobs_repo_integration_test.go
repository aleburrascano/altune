package persistence_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/jobs"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/random/randomtest"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func blindingLights(userID ids.UserId) *core.TrackSnapshot {
	return &core.TrackSnapshot{ID: ids.NewTrackId(), UserId: userID, Title: "Blinding Lights", Artist: "The Weeknd", Album: "After Hours"}
}

type pendingTrackSpec struct {
	userID      ids.UserId
	availableAt time.Time
}

func insertPendingTrackOf(t *testing.T, pool *pgxpool.Pool, spec pendingTrackSpec) *core.TrackSnapshot {
	t.Helper()
	track := blindingLights(spec.userID)
	_, err := pool.Exec(t.Context(),
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status)
		 VALUES ($1, $2, $3, $4, $5, $6, 'pending')`,
		track.ID.UUID(), track.UserId.UUID(), track.Title, track.Artist, track.Album, ids.Real().String())
	if err != nil {
		t.Fatalf("insert track: %v", err)
	}
	if _, err := pool.Exec(t.Context(),
		`INSERT INTO download_jobs (track_id, available_at) VALUES ($1, $2)
		 ON CONFLICT (track_id) DO UPDATE SET available_at = EXCLUDED.available_at`, track.ID.UUID(), spec.availableAt); err != nil {
		t.Fatalf("schedule job: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM tracks WHERE id = $1`, track.ID.UUID())
	})
	return track
}

func insertFailedTrackForUser(t *testing.T, pool *pgxpool.Pool, userID ids.UserId) ids.TrackId {
	t.Helper()
	track := blindingLights(userID)
	_, err := pool.Exec(t.Context(),
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status) VALUES ($1, $2, $3, $4, $5, $6, 'failed')`,
		track.ID.UUID(), track.UserId.UUID(), track.Title, track.Artist, track.Album, ids.Real().String())
	if err != nil {
		t.Fatalf("insert track: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM tracks WHERE id = $1`, track.ID.UUID())
	})
	if _, err := pool.Exec(t.Context(), `INSERT INTO download_jobs (track_id) VALUES ($1) ON CONFLICT (track_id) DO NOTHING`, track.ID.UUID()); err != nil {
		t.Fatalf("insert job row: %v", err)
	}
	return track.ID
}

func insertPendingTrack(t *testing.T, pool *pgxpool.Pool, availableAt time.Time) *core.TrackSnapshot {
	t.Helper()
	return insertPendingTrackOf(t, pool, pendingTrackSpec{ids.NewUserId(ids.Real()), availableAt})
}

func expireLease(t *testing.T, pool *pgxpool.Pool, trackID ids.TrackId) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`UPDATE download_jobs SET lease_until = now() - interval '1 second' WHERE track_id = $1`, trackID.UUID()); err != nil {
		t.Fatalf("expire lease: %v", err)
	}
}

func TestPostgresJobQueue_EnqueueMarksPendingAndClaimable(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertFailedTrack(t, pool)

	if err := queue.Enqueue(ctx, track.ID, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue = %v, want nil", err)
	}

	job, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim after Enqueue = %v, want a job", err)
	}
	if job.TrackID != track.ID {
		t.Fatalf("Claim returned %s, want the enqueued track %s", job.TrackID, track.ID)
	}
	if job.Kind != core.JobKindReplace {
		t.Errorf("Kind = %q, want %q", job.Kind, core.JobKindReplace)
	}
}

func TestPostgresJobQueue_AnAcquireRunsAgainOnlyOnceTheTrackIsMarkedFailedNotWhileItIsStillReady(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()
	track := insertFailedTrack(t, pool).ID
	if _, err := pool.Exec(ctx, `UPDATE tracks SET acquisition_status = 'ready', audio_ref = 'audio/gone.opus', failure_reason = NULL WHERE id = $1`, track.UUID()); err != nil {
		t.Fatalf("make the track ready on a file: %v", err)
	}

	if err := queue.Enqueue(ctx, track, core.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue acquire of a ready track = %v, want nil", err)
	}
	if job, err := queue.Claim(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("Claim after an acquire of a ready track = %+v, %v, want ErrNoJobAvailable: nothing runs while the track is ready", job, err)
	}
	if status := acquisitionStatus(t, pool, track); status != "ready" {
		t.Errorf("status after an acquire of a ready track = %q, want ready", status)
	}

	if _, err := pool.Exec(ctx, `UPDATE tracks SET acquisition_status = 'failed', audio_ref = NULL, failure_reason = 'audio file missing from storage' WHERE id = $1`, track.UUID()); err != nil {
		t.Fatalf("mark the track failed as the player does: %v", err)
	}
	if err := queue.Enqueue(ctx, track, core.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue acquire of the failed track = %v, want nil", err)
	}
	job, err := queue.Claim(ctx, time.Minute)
	if err != nil || job.TrackID != track || job.Kind != core.JobKindAcquire {
		t.Fatalf("Claim after the track was marked failed = %+v, %v, want its acquire", job, err)
	}
	if status := acquisitionStatus(t, pool, track); status != "pending" {
		t.Errorf("status once the acquire is queued = %q, want pending", status)
	}
}

func TestPostgresJobQueue_EnqueueKeepsALiveLeaseSoNoSecondWorkerClaims(t *testing.T) {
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
	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Fatalf("Claim while the owner's lease is live = %v, want ErrNoJobAvailable", err)
	}
	if err := queue.Heartbeat(ctx, track.ID, owner.ClaimNumber, time.Minute); err != nil {
		t.Errorf("owner Heartbeat after a re-enqueue = %v, want nil", err)
	}
}

func TestPostgresJobQueue_EnqueueOnLiveLeaseOfDifferentKindConflicts(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))
	if _, err := queue.Claim(ctx, time.Minute); err != nil {
		t.Fatalf("Claim = %v", err)
	}

	if err := queue.Enqueue(ctx, track.ID, core.JobKindReplace, 0); !errors.Is(err, core.ErrJobKindConflict) {
		t.Errorf("Enqueue replace over a running acquire = %v, want ErrJobKindConflict", err)
	}
}

func insertReadyTrack(t *testing.T, pool *pgxpool.Pool) *core.TrackSnapshot {
	t.Helper()
	track := blindingLights(ids.NewUserId(ids.Real()))
	_, err := pool.Exec(t.Context(),
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status, audio_ref) VALUES ($1, $2, $3, $4, $5, $6, 'ready', 'audio/old.mp3')`,
		track.ID.UUID(), track.UserId.UUID(), track.Title, track.Artist, track.Album, ids.Real().String())
	if err != nil {
		t.Fatalf("insert track: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM tracks WHERE id = $1`, track.ID.UUID())
	})
	return track
}

func markRowFailed(t *testing.T, pool *pgxpool.Pool, trackID ids.TrackId) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`UPDATE tracks SET acquisition_status = 'failed', failure_reason = 'audio missing', version = version + 1 WHERE id = $1`,
		trackID.UUID()); err != nil {
		t.Fatalf("mark row failed: %v", err)
	}
}

func acquisitionStatus(t *testing.T, pool *pgxpool.Pool, trackID ids.TrackId) string {
	t.Helper()
	var status string
	if err := pool.QueryRow(t.Context(),
		`SELECT acquisition_status FROM tracks WHERE id = $1`, trackID.UUID()).Scan(&status); err != nil {
		t.Fatalf("select status: %v", err)
	}
	return status
}

func TestPostgresJobQueue_ReplaceOfAReadyTrackKeepsItReadyThroughClaimAndSettle(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertReadyTrack(t, pool)

	if err := queue.Enqueue(ctx, track.ID, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue = %v, want nil", err)
	}
	if got := acquisitionStatus(t, pool, track.ID); got != "ready" {
		t.Fatalf("status after Enqueue = %q, want ready so the old audio keeps streaming", got)
	}

	job, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v, want the replace job", err)
	}
	if job.TrackID != track.ID || job.Kind != core.JobKindReplace {
		t.Fatalf("Claim = %+v, want a replace job for %s", job, track.ID)
	}
	if got := acquisitionStatus(t, pool, track.ID); got != "ready" {
		t.Errorf("status when claimed = %q, want ready", got)
	}
	if err := queue.Heartbeat(ctx, track.ID, job.ClaimNumber, time.Minute); err != nil {
		t.Errorf("Heartbeat on a ready track's replace job = %v, want nil", err)
	}

	if err := queue.Settle(ctx, track.ID, job.ClaimNumber); err != nil {
		t.Fatalf("Settle = %v", err)
	}
	if got := acquisitionStatus(t, pool, track.ID); got != "ready" {
		t.Errorf("status after a failed replace settles = %q, want ready", got)
	}
	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("Claim after Settle = %v, want ErrNoJobAvailable", err)
	}
}

func TestPostgresJobQueue_EnqueueOfAcquireOnAReadyTrackLeavesItReady(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})

	track := insertReadyTrack(t, pool)

	if err := queue.Enqueue(t.Context(), track.ID, core.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue = %v, want nil", err)
	}
	if got := acquisitionStatus(t, pool, track.ID); got != "ready" {
		t.Errorf("status = %q, want ready", got)
	}
	if _, err := queue.Claim(t.Context(), time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("Claim = %v, want ErrNoJobAvailable", err)
	}
}

type statementCounter struct{ started atomic.Int64 }

func (c *statementCounter) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	c.started.Add(1)
	return ctx
}

func (c *statementCounter) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func TestPostgresJobQueue_ABatchTakesTheSameNumberOfStatementsAsOneTrack(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	statementsFor := func(size int) int64 {
		userID := ids.NewUserId(ids.Real())
		batch := make([]ids.TrackId, size)
		for i := range batch {
			batch[i] = insertTrackWithNoJobRow(t, pool, jobLessTrack{userID, "pending", time.Hour})
		}
		counter := &statementCounter{}
		queue := persistence.MustNewPostgresJobQueue(dbtest.TracedPool(t, counter), tracksRequeuer{pool: pool})
		if refused, err := queue.EnqueueAll(t.Context(), batch, core.JobKindAcquire); err != nil || len(refused) != 0 {
			t.Fatalf("EnqueueAll of %d = %v, %v, want every track queued", size, refused, err)
		}
		return counter.started.Load()
	}

	one, many := statementsFor(1), statementsFor(40)

	if one == 0 || many != one {
		t.Errorf("a batch of 40 ran %d statements and a batch of 1 ran %d, want the same", many, one)
	}
}

func TestPostgresJobQueue_ABatchQueuesTheRestWhenATrackIsGone(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	waiting := insertTrackWithNoJobRow(t, pool, jobLessTrack{ids.NewUserId(ids.Real()), "pending", time.Hour})
	gone, ready := ids.NewTrackId(), insertReadyTrack(t, pool).ID

	refused, err := queue.EnqueueAll(t.Context(), []ids.TrackId{gone, ready, waiting}, core.JobKindAcquire)

	if err != nil || len(refused) != 1 || !errors.Is(refused[gone], core.ErrTrackMissing) {
		t.Fatalf("EnqueueAll = %v, %v, want only the deleted track %s refused with ErrTrackMissing", refused, err, gone)
	}
	if job, err := queue.Claim(t.Context(), time.Minute); err != nil || job.TrackID != waiting {
		t.Errorf("Claim = %+v, %v, want the waiting track %s", job, err, waiting)
	}
	if got := acquisitionStatus(t, pool, ready); got != "ready" {
		t.Errorf("status of the ready track = %q, want ready", got)
	}
}

func TestPostgresJobQueue_SecondReplaceEnqueueWhileLeasedIsANoop(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertReadyTrack(t, pool)
	markRowFailed(t, pool, track.ID)
	if err := queue.Enqueue(ctx, track.ID, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue = %v", err)
	}
	if _, err := queue.Claim(ctx, time.Minute); err != nil {
		t.Fatalf("Claim = %v", err)
	}

	if err := queue.Enqueue(ctx, track.ID, core.JobKindAcquire, 0); !errors.Is(err, core.ErrJobKindConflict) {
		t.Errorf("Enqueue of another kind while a replace is leased = %v, want ErrJobKindConflict", err)
	}
}

type panickingAcquirer struct{ runs atomic.Int32 }

func (a *panickingAcquirer) Execute(context.Context, core.AcquisitionJob) error {
	a.runs.Add(1)
	panic("boom")
}

func (a *panickingAcquirer) ExecuteReplace(ctx context.Context, job core.AcquisitionJob) error {
	return a.Execute(ctx, core.AcquisitionJob{UserID: job.UserID, TrackID: job.TrackID})
}

func (a *panickingAcquirer) RefuseQueued(context.Context, core.AcquisitionJob) error { return nil }

func TestPostgresJobQueue_PanickedJobRowIsNotClaimableAgainImmediately(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	track := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))
	acq := &panickingAcquirer{}
	scheduler := jobs.MustNewBackgroundAcquisitionScheduler(t.Context(), acq, integrationSchedulerPorts(queue),
		jobs.SchedulerSettings{Workers: 1, PollInterval: 5 * time.Millisecond})
	t.Cleanup(func() {
		scheduler.Shutdown(timingtest.CleanupContext(t))
	})

	acq.awaitRun(t)
	awaitBackoff(t, pool, track.ID)
	scheduler.Shutdown(timingtest.CleanupContext(t))

	if _, err := queue.Claim(t.Context(), time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("Claim after the panic = %v, want ErrNoJobAvailable: a panicked job must back off, not be re-claimed", err)
	}
	if got := acq.runs.Load(); got != 1 {
		t.Errorf("runs = %d, want 1 (a panicked job must back off, not be re-claimed)", got)
	}
	if got := acquisitionStatus(t, pool, track.ID); got != "pending" {
		t.Errorf("status = %q, want pending until the attempt cap", got)
	}
}

func (a *panickingAcquirer) awaitRun(t *testing.T) {
	t.Helper()
	timingtest.Until(t, 5*time.Second, "the panicking job to be run", func() bool { return a.runs.Load() > 0 })
}

func awaitBackoff(t *testing.T, pool *pgxpool.Pool, id ids.TrackId) {
	t.Helper()
	timingtest.Until(t, 5*time.Second, "the panicked job to be pushed out by its backoff", func() bool {
		at := scheduledAvailableAt(t, pool, id)
		return at != nil && at.Sub(clock.Now()) > 10*time.Second
	})
}

func TestPostgresJobQueue_ReEnqueueAfterPriorClaimsStartsANewRunAndAdvancesTheClaim(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()

	track := insertPendingTrack(t, pool, clock.Now().Add(-time.Second))
	var stale core.Job
	for i := 0; i < 3; i++ {
		job, err := queue.Claim(ctx, time.Minute)
		if err != nil {
			t.Fatalf("Claim #%d = %v", i+1, err)
		}
		stale = job
		expireLease(t, pool, track.ID)
	}

	if err := queue.Enqueue(ctx, track.ID, core.JobKindAcquire, 0); err != nil {
		t.Fatalf("re-Enqueue = %v", err)
	}
	job, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim after re-Enqueue = %v", err)
	}

	if job.Run != 1 || job.ClaimNumber != 5 {
		t.Errorf("Run/ClaimNumber = %d/%d, want 1/5", job.Run, job.ClaimNumber)
	}
	if err := queue.Settle(ctx, track.ID, stale.ClaimNumber); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("stale Settle = %v, want ErrLeaseLost", err)
	}
}

func availableAt(t *testing.T, pool *pgxpool.Pool, trackID ids.TrackId) time.Time {
	t.Helper()
	var at time.Time
	if err := pool.QueryRow(t.Context(),
		`SELECT available_at FROM download_jobs WHERE track_id = $1`, trackID.UUID()).Scan(&at); err != nil {
		t.Fatalf("select available_at: %v", err)
	}
	return at
}

func TestPostgresJobQueue_AnUpgradeKeepsTheTrackReadyWhileItIsQueued(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), sourceURL: sourceURL("keep")})

	if err := queue.Enqueue(t.Context(), id, core.JobKindUpgrade, 0); err != nil {
		t.Fatalf("Enqueue upgrade = %v, want nil", err)
	}

	var status string
	if err := pool.QueryRow(t.Context(), `SELECT acquisition_status FROM tracks WHERE id = $1`, id.UUID()).Scan(&status); err != nil {
		t.Fatalf("read status: %v", err)
	}
	if status != "ready" {
		t.Errorf("status while an upgrade is queued = %q, want ready (the old file keeps playing)", status)
	}
}

func TestPostgresJobQueue_AnUpgradeIsNeverQueuedForATrackWithoutAPlayableFile(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	track := insertPendingTrack(t, pool, clock.Now().Add(time.Hour))

	err := queue.Enqueue(t.Context(), track.ID, core.JobKindUpgrade, 0)

	if err == nil {
		t.Fatal("Enqueue upgrade on a pending track = nil, want it refused")
	}
	var kind string
	if err := pool.QueryRow(t.Context(), `SELECT job_kind FROM download_jobs WHERE track_id = $1`, track.ID.UUID()).Scan(&kind); err != nil {
		t.Fatalf("read kind: %v", err)
	}
	if kind == string(core.JobKindUpgrade) {
		t.Error("the refused enqueue still marked the track as an upgrade job")
	}
}

func TestPostgresJobQueue_AnUpgradeNeverOverwritesAQueuedUserReplace(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()
	id := insertUpgradableTrack(t.Context(), t, pool, readyTrackSpec{evidence: evidenceOf("D"), sourceURL: sourceURL("replaced")})
	if err := queue.Enqueue(ctx, id, core.JobKindReplace, time.Hour); err != nil {
		t.Fatalf("Enqueue replace = %v", err)
	}

	err := queue.Enqueue(ctx, id, core.JobKindUpgrade, 0)

	if !errors.Is(err, core.ErrJobKindConflict) {
		t.Fatalf("Enqueue upgrade over a queued replace = %v, want ErrJobKindConflict", err)
	}
	var kind string
	var queued bool
	if err := pool.QueryRow(ctx, `SELECT job_kind, available_at > now() + interval '30 minutes' FROM download_jobs WHERE track_id = $1`, id.UUID()).Scan(&kind, &queued); err != nil {
		t.Fatalf("read job: %v", err)
	}
	if kind != string(core.JobKindReplace) || !queued {
		t.Errorf("kind = %q, queued for later = %v, want the user's replace untouched", kind, queued)
	}
}

func TestPostgresJobQueue_AUserReplaceTakesOverARunningUpgrade(t *testing.T) {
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
	if err != nil || upgrade.TrackID != id {
		t.Fatalf("ClaimUpgrade = %+v, %v, want the upgrade of the track", upgrade, err)
	}

	if err := queue.Enqueue(ctx, id, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue replace over a running upgrade = %v, want the user's job to win", err)
	}

	if err := queue.Heartbeat(ctx, id, upgrade.ClaimNumber, time.Minute); !errors.Is(err, core.ErrLeaseLost) {
		t.Errorf("upgrade Heartbeat = %v, want ErrLeaseLost so the upgrade stops", err)
	}
	replace, err := queue.Claim(ctx, time.Minute)
	if err != nil || replace.TrackID != id || replace.Kind != core.JobKindReplace {
		t.Errorf("Claim = %+v, %v, want the user's replace right after", replace, err)
	}
}

func scheduledAvailableAt(t *testing.T, pool *pgxpool.Pool, trackID ids.TrackId) *time.Time {
	t.Helper()
	var at *time.Time
	if err := pool.QueryRow(t.Context(),
		`SELECT available_at FROM download_jobs WHERE track_id = $1`, trackID.UUID()).Scan(&at); err != nil {
		t.Fatalf("select available_at: %v", err)
	}
	return at
}

func TestPostgresJobQueue_APanickingReplaceOnItsThirdFaultInARowIsNotClaimedAgain(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()
	track := insertReadyTrack(t, pool)
	if err := queue.Enqueue(ctx, track.ID, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue = %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE download_jobs SET run_attempts = 2, fault_streak = 2 WHERE track_id = $1`, track.ID.UUID()); err != nil {
		t.Fatalf("set two earlier faults: %v", err)
	}
	acq := &panickingAcquirer{}
	scheduler := jobs.MustNewBackgroundAcquisitionScheduler(t.Context(), acq, integrationSchedulerPorts(queue),
		jobs.SchedulerSettings{Workers: 1, PollInterval: 5 * time.Millisecond})
	t.Cleanup(func() {
		scheduler.Shutdown(timingtest.CleanupContext(t))
	})

	timingtest.Until(t, 5*time.Second, "the third panic in a row to take the job out of the queue", func() bool {
		return scheduledAvailableAt(t, pool, track.ID) == nil
	})

	if at := scheduledAvailableAt(t, pool, track.ID); at != nil {
		t.Errorf("available_at = %v after the third panic in a row, want NULL: the job must leave the queue", at)
	}
	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("Claim after the third panic in a row = %v, want ErrNoJobAvailable", err)
	}
	if got := acq.runs.Load(); got != 1 {
		t.Errorf("runs = %d, want 1", got)
	}
}

func TestPostgresJobQueue_APanickingReplaceBelowTheRunCapIsRetriedAfterItsBackoff(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	ctx := t.Context()
	track := insertReadyTrack(t, pool)
	if err := queue.Enqueue(ctx, track.ID, core.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue = %v", err)
	}
	acq := &panickingAcquirer{}
	scheduler := jobs.MustNewBackgroundAcquisitionScheduler(t.Context(), acq, integrationSchedulerPorts(queue),
		jobs.SchedulerSettings{Workers: 1, PollInterval: 5 * time.Millisecond})
	t.Cleanup(func() {
		scheduler.Shutdown(timingtest.CleanupContext(t))
	})

	acq.awaitRun(t)
	awaitBackoff(t, pool, track.ID)
	scheduler.Shutdown(timingtest.CleanupContext(t))

	at := scheduledAvailableAt(t, pool, track.ID)
	if at == nil {
		t.Fatalf("available_at = NULL after the first panic, want the job kept for a retry")
	}
	if wait := at.Sub(clock.Now()); wait < 20*time.Second || wait > 31*time.Second {
		t.Errorf("retry scheduled %v from now, want about 30s for the first run", wait)
	}
	if got := acquisitionStatus(t, pool, track.ID); got != "ready" {
		t.Errorf("status = %q, want ready", got)
	}
	if got := acq.runs.Load(); got != 1 {
		t.Errorf("runs = %d, want 1", got)
	}
}

func integrationSchedulerPorts(queue ports.DownloadQueue) jobs.SchedulerPorts {
	return jobs.SchedulerPorts{
		Now:                 clock.Now,
		Queue:               jobs.QueueOf(queue),
		Upgrades:            jobs.NoUpgradeLane(),
		Notifier:            memory.NewDatabase(clock.Now).JobNotifier(clock.Sleep),
		Outcomes:            memory.NewDatabase(clock.Now).Outcomes(),
		Events:              events.NoopPublisher(),
		VerifySkips:         func() uint64 { return 0 },
		FingerprintVerified: func() bool { return false },
		Timer:               clock.NewTimer,
		Ticker:              clock.NewTicker,
		Timeout:             clock.NewTimeout,
		Unit:                randomtest.Fixed(0.5),
		Verification:        core.Verification{Ffprobe: true, Ffmpeg: true, Fpcalc: true, Downloader: true},
	}
}

type tracksRequeuer struct {
	contracttest.Rules
	pool *pgxpool.Pool
}

func (r tracksRequeuer) RequeueStep(trackIDs []ids.TrackId) database.Step {
	return database.StepOf(func(ctx context.Context, tx pgx.Tx) error { return requeueTrackRows(ctx, tx, trackIDs) })
}

func requeueTrackRows(ctx context.Context, tx pgx.Tx, trackIDs []ids.TrackId) error {
	rows := make([]uuid.UUID, len(trackIDs))
	for i, id := range trackIDs {
		rows[i] = id.UUID()
	}
	if _, err := tx.Exec(ctx,
		`UPDATE tracks SET
			acquisition_status = CASE WHEN acquisition_status = 'failed' THEN 'pending' ELSE acquisition_status END,
			acquisition_started_at = CASE WHEN acquisition_status = 'failed' THEN now() ELSE acquisition_started_at END,
			failure_reason = '',
			version = version + 1
		 WHERE id = ANY($1) AND (acquisition_status = 'failed' OR COALESCE(failure_reason, '') <> '')`, rows); err != nil {
		return fmt.Errorf("requeue tracks %v: %w", trackIDs, err)
	}
	return nil
}
