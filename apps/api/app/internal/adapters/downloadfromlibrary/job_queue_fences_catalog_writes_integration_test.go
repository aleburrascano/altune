package downloadfromlibrary_test

import (
	"altune/api/app/internal/adapters/downloadfromlibrary"
	"altune/api/download"
	"altune/api/download/downloadtest"
	"altune/api/library"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type trackRow struct {
	ID     ids.TrackId
	UserId ids.UserId
}

func insertTrack(ctx context.Context, t *testing.T, pool *pgxpool.Pool, status, audioRef string, availableAt *time.Time) trackRow {
	t.Helper()
	track := trackRow{ID: ids.NewTrackId(), UserId: ids.NewUserId(ids.Real())}
	_, err := pool.Exec(ctx,
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status, audio_ref)
		 VALUES ($1, $2, 'Blinding Lights', 'The Weeknd', 'After Hours', $3, $4, NULLIF($5, ''))`,
		track.ID.UUID(), track.UserId.UUID(), ids.Real().String(), status, audioRef)
	if err != nil {
		t.Fatalf("insert %s track: %v", status, err)
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO download_jobs (track_id, available_at) VALUES ($1, $2)
		 ON CONFLICT (track_id) DO UPDATE SET available_at = EXCLUDED.available_at`, track.ID.UUID(), availableAt); err != nil {
		t.Fatalf("schedule job: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContextOf(ctx, t), `DELETE FROM tracks WHERE id = $1`, track.ID.UUID())
	})
	return track
}

func insertPendingTrack(ctx context.Context, t *testing.T, pool *pgxpool.Pool, availableAt time.Time) trackRow {
	t.Helper()
	return insertTrack(ctx, t, pool, "pending", "", &availableAt)
}

func insertFailedTrack(ctx context.Context, t *testing.T, pool *pgxpool.Pool) trackRow {
	t.Helper()
	return insertTrack(ctx, t, pool, "failed", "", nil)
}

func insertReadyTrack(ctx context.Context, t *testing.T, pool *pgxpool.Pool) trackRow {
	t.Helper()
	return insertTrack(ctx, t, pool, "ready", "audio/old.mp3", nil)
}

func expireLease(t *testing.T, pool *pgxpool.Pool, trackID ids.TrackId) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`UPDATE download_jobs SET lease_until = now() - interval '1 second' WHERE track_id = $1`, trackID.UUID()); err != nil {
		t.Fatalf("expire lease: %v", err)
	}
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

func TestPostgresJobQueue_EnqueueMakesAStaleCatalogWriteConflict(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	snap := insertFailedTrack(ctx, t, pool)
	loaded, err := repo.GetByID(ctx, snap.ID, snap.UserId)
	if err != nil {
		t.Fatalf("GetByID = %v", err)
	}

	if err := queue.Enqueue(ctx, snap.ID, downloadtest.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue = %v, want nil", err)
	}

	err = repo.Update(ctx, loaded, loaded.Version())
	if !errors.Is(err, library.ErrTrackVersionConflict) {
		t.Fatalf("stale Update = %v, want ErrTrackVersionConflict", err)
	}
	if got := acquisitionStatus(t, pool, snap.ID); got != "pending" {
		t.Errorf("status = %q, want pending (the stale write must not restore failed)", got)
	}
}

func TestPostgresJobQueue_ClaimDoesNotMakeACatalogWriteStale(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	pending := insertPendingTrack(ctx, t, pool, clock.Now().Add(-time.Minute))
	loaded, err := repo.GetByID(ctx, pending.ID, pending.UserId)
	if err != nil {
		t.Fatalf("GetByID = %v", err)
	}

	if _, err := queue.Claim(ctx, time.Minute); err != nil {
		t.Fatalf("Claim = %v, want a job", err)
	}

	if err := repo.Update(ctx, loaded, loaded.Version()); err != nil {
		t.Fatalf("Update loaded before a claim = %v, want nil (a claim writes only the job row)", err)
	}
}

func TestPostgresJobQueue_RetryBetweenAudioMissingLoadAndWriteLeavesTheTrackPendingAndClaimable(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	track := insertReadyTrack(ctx, t, pool)
	loaded, err := repo.GetByID(ctx, track.ID, track.UserId)
	if err != nil {
		t.Fatalf("GetByID = %v", err)
	}
	if err := loaded.MarkFailed("audio missing"); err != nil {
		t.Fatalf("MarkFailed = %v", err)
	}

	markRowFailed(t, pool, track.ID)
	if err := queue.Enqueue(ctx, track.ID, downloadtest.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue = %v, want nil", err)
	}

	if err := repo.Update(ctx, loaded, loaded.Version()); !errors.Is(err, library.ErrTrackVersionConflict) {
		t.Fatalf("stale audio-missing Update = %v, want ErrTrackVersionConflict", err)
	}
	if got := acquisitionStatus(t, pool, track.ID); got != "pending" {
		t.Errorf("status = %q, want pending (the retry must not be written back to failed)", got)
	}
	job, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim = %v, want the retried job", err)
	}
	if job.TrackID != track.ID {
		t.Errorf("Claim = %s, want %s", job.TrackID, track.ID)
	}
}

func TestPostgresJobQueue_ReplaceEnqueueDoesNotMakeACatalogWriteStale(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	track := insertReadyTrack(ctx, t, pool)
	loaded, err := repo.GetByID(ctx, track.ID, track.UserId)
	if err != nil {
		t.Fatalf("GetByID = %v", err)
	}
	if err := loaded.MarkFailed("audio missing"); err != nil {
		t.Fatalf("MarkFailed = %v", err)
	}

	if err := queue.Enqueue(ctx, track.ID, downloadtest.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue replace = %v, want nil", err)
	}

	if err := repo.Update(ctx, loaded, loaded.Version()); err != nil {
		t.Fatalf("Update after a replace enqueue = %v, want nil (a replace enqueue writes only the job row)", err)
	}
	if got := acquisitionStatus(t, pool, track.ID); got != "failed" {
		t.Errorf("status = %q, want failed (the catalog write owns status)", got)
	}
}

func TestPostgresJobQueue_SecondEnqueueDoesNotMakeAWriterLoadedBetweenTheTwoStale(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	snap := insertFailedTrack(ctx, t, pool)
	if err := queue.Enqueue(ctx, snap.ID, downloadtest.JobKindAcquire, time.Hour); err != nil {
		t.Fatalf("first Enqueue = %v", err)
	}
	loaded, err := repo.GetByID(ctx, snap.ID, snap.UserId)
	if err != nil {
		t.Fatalf("GetByID = %v", err)
	}
	if err := queue.Enqueue(ctx, snap.ID, downloadtest.JobKindAcquire, 0); err != nil {
		t.Fatalf("second Enqueue = %v", err)
	}

	if err := repo.Update(ctx, loaded, loaded.Version()); err != nil {
		t.Fatalf("Update loaded between two enqueues = %v, want nil", err)
	}
}

func TestPostgresJobQueue_ReclaimOfALapsedLeaseDoesNotMakeACatalogWriteStale(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	track := insertPendingTrack(ctx, t, pool, clock.Now().Add(-time.Minute))
	if _, err := queue.Claim(ctx, time.Minute); err != nil {
		t.Fatalf("first Claim = %v", err)
	}
	expireLease(t, pool, track.ID)
	loaded, err := repo.GetByID(ctx, track.ID, track.UserId)
	if err != nil {
		t.Fatalf("GetByID = %v", err)
	}

	if _, err := queue.Claim(ctx, time.Minute); err != nil {
		t.Fatalf("reclaim = %v, want the lapsed job", err)
	}

	if err := repo.Update(ctx, loaded, loaded.Version()); err != nil {
		t.Fatalf("Update loaded before the reclaim = %v, want nil", err)
	}
}

func TestPostgresJobQueue_ClaimOfAReplaceJobDoesNotMakeACatalogWriteStale(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	track := insertReadyTrack(ctx, t, pool)
	if err := queue.Enqueue(ctx, track.ID, downloadtest.JobKindReplace, 0); err != nil {
		t.Fatalf("Enqueue replace = %v", err)
	}
	loaded, err := repo.GetByID(ctx, track.ID, track.UserId)
	if err != nil {
		t.Fatalf("GetByID = %v", err)
	}

	if _, err := queue.Claim(ctx, time.Minute); err != nil {
		t.Fatalf("Claim = %v, want the replace job", err)
	}

	if err := repo.Update(ctx, loaded, loaded.Version()); err != nil {
		t.Fatalf("Update loaded before the replace claim = %v, want nil", err)
	}
}

func TestPostgresJobQueue_CatalogWriteThatRereadsAfterEnqueueAndClaimLands(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	snap := insertFailedTrack(ctx, t, pool)
	stale, err := repo.GetByID(ctx, snap.ID, snap.UserId)
	if err != nil {
		t.Fatalf("GetByID = %v", err)
	}
	if err := queue.Enqueue(ctx, snap.ID, downloadtest.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue = %v", err)
	}
	if _, err := queue.Claim(ctx, time.Minute); err != nil {
		t.Fatalf("Claim = %v", err)
	}
	if err := repo.Update(ctx, stale, stale.Version()); !errors.Is(err, library.ErrTrackVersionConflict) {
		t.Fatalf("stale Update = %v, want ErrTrackVersionConflict", err)
	}

	fresh, err := repo.GetByID(ctx, snap.ID, snap.UserId)
	if err != nil {
		t.Fatalf("re-read GetByID = %v", err)
	}
	if fresh.AcquisitionStartedAt() == nil {
		t.Errorf("re-read AcquisitionStartedAt = nil, want the claim's start time")
	}
	if err := repo.Update(ctx, fresh, fresh.Version()); err != nil {
		t.Fatalf("Update after a re-read = %v, want nil", err)
	}
	if got := acquisitionStatus(t, pool, snap.ID); got != "pending" {
		t.Errorf("status = %q, want pending", got)
	}
}

func TestPostgresJobQueue_EnqueueRacingAStaleCatalogWriteAlwaysEndsPending(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	for i := 0; i < 40; i++ {
		track := insertReadyTrack(ctx, t, pool)
		loaded, err := repo.GetByID(ctx, track.ID, track.UserId)
		if err != nil {
			t.Fatalf("GetByID = %v", err)
		}
		if err := loaded.MarkFailed("audio missing"); err != nil {
			t.Fatalf("MarkFailed = %v", err)
		}
		markRowFailed(t, pool, track.ID)

		wg := timingtest.NewGroup(t)
		var enqueueErr, updateErr error
		start := make(chan struct{})
		wg.Go(t.Context(), func() {
			<-start
			enqueueErr = queue.Enqueue(ctx, track.ID, downloadtest.JobKindAcquire, 0)
		})

		wg.Go(t.Context(), func() { <-start; updateErr = repo.Update(ctx, loaded, loaded.Version()) })
		close(start)
		wg.Wait()

		if enqueueErr != nil {
			t.Fatalf("round %d: Enqueue = %v, want nil", i, enqueueErr)
		}
		if updateErr != nil && !errors.Is(updateErr, library.ErrTrackVersionConflict) {
			t.Fatalf("round %d: Update = %v, want nil or ErrTrackVersionConflict", i, updateErr)
		}
		if got := acquisitionStatus(t, pool, track.ID); got != "pending" {
			t.Fatalf("round %d: status = %q (update err %v), want pending whichever write ran first", i, got, updateErr)
		}
	}
}

func TestPostgresJobQueue_ClaimRacingACatalogWriteCannotTouchTheStartTime(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	for i := 0; i < 40; i++ {
		track := insertPendingTrack(ctx, t, pool, clock.Now().Add(-time.Minute))
		if _, err := pool.Exec(ctx, `UPDATE tracks SET acquisition_started_at = now() - interval '2 minutes' WHERE id = $1`, track.ID.UUID()); err != nil {
			t.Fatalf("set start time: %v", err)
		}
		loaded, err := repo.GetByID(ctx, track.ID, track.UserId)
		if err != nil {
			t.Fatalf("GetByID = %v", err)
		}
		if loaded.AcquisitionStartedAt() == nil {
			t.Fatalf("round %d: a pending track has no start time", i)
		}
		want := *loaded.AcquisitionStartedAt()

		wg := timingtest.NewGroup(t)
		var claimErr, updateErr error
		start := make(chan struct{})
		wg.Go(t.Context(), func() { <-start; _, claimErr = queue.Claim(ctx, time.Minute) })
		wg.Go(t.Context(), func() { <-start; updateErr = repo.Update(ctx, loaded, loaded.Version()) })
		close(start)
		wg.Wait()

		if claimErr != nil && !errors.Is(claimErr, downloadtest.ErrNoJobAvailable) {
			t.Fatalf("round %d: Claim = %v, want a job or ErrNoJobAvailable", i, claimErr)
		}
		if updateErr != nil {
			t.Fatalf("round %d: Update = %v, want nil (a claim writes only the job row)", i, updateErr)
		}
		requireStartTimeUntouched(ctx, t, repo, track, want, i)
		_, _ = pool.Exec(ctx, `DELETE FROM tracks WHERE id = $1`, track.ID.UUID())
	}
}

func requireStartTimeUntouched(ctx context.Context, t *testing.T, repo *library.PostgresTrackRepository, track trackRow, want time.Time, round int) {
	t.Helper()
	reread, err := repo.GetByID(ctx, track.ID, track.UserId)
	if err != nil {
		t.Fatalf("round %d: re-read = %v", round, err)
	}
	if reread.AcquisitionStartedAt() == nil || !reread.AcquisitionStartedAt().Equal(want) {
		t.Fatalf("round %d: AcquisitionStartedAt = %v, want %v untouched by the claim", round, reread.AcquisitionStartedAt(), want)
	}
}

type flakyRequeuer struct {
	downloadfromlibrary.Rules
	inner download.TrackLibrary
	fail  atomic.Bool
}

func (f *flakyRequeuer) RequeueStep(trackIDs []ids.TrackId) database.Step {
	step := f.inner.RequeueStep(trackIDs)
	return database.StepOf(func(ctx context.Context, tx pgx.Tx) error {
		if f.fail.Load() {
			return errors.New("ledger unavailable")
		}
		return step.Run(ctx, tx)
	})
}

func TestPostgresJobQueue_ARefusedTrackMarkedFailedByTheCatalogIsNotClaimed(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	track := insertPendingTrack(ctx, t, pool, clock.Now().Add(-time.Minute))
	loaded, err := repo.GetByID(ctx, track.ID, track.UserId)
	if err != nil {
		t.Fatalf("GetByID = %v", err)
	}
	if err := loaded.MarkFailed("acquisition_refused"); err != nil {
		t.Fatalf("MarkFailed = %v", err)
	}
	if err := repo.Update(ctx, loaded, loaded.Version()); err != nil {
		t.Fatalf("Update = %v", err)
	}

	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, downloadtest.ErrNoJobAvailable) {
		t.Fatalf("Claim of a track the catalog failed = %v, want ErrNoJobAvailable", err)
	}
	if got := acquisitionStatus(t, pool, track.ID); got != "failed" {
		t.Errorf("status = %q, want failed", got)
	}
}

func TestPostgresJobQueue_EnqueueWhoseStatusFlipFailsQueuesNothingAndSaysSo(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	ledger := download.TrackLibrary(downloadfromlibrary.NewLibraryTracks(library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()), clock.Now, ids.Real, discardEvents()))
	requeuer := &flakyRequeuer{inner: ledger}
	queue := downloadtest.NewPostgresJobQueue(download.NewDatabase(pool), requeuer)
	ctx := t.Context()

	snap := insertFailedTrack(ctx, t, pool)
	requeuer.fail.Store(true)
	if err := queue.Enqueue(ctx, snap.ID, downloadtest.JobKindAcquire, 0); err == nil {
		t.Fatal("Enqueue with a failing status flip = nil, want the flip error")
	}
	if queued := jobIsQueued(t, pool, snap.ID); queued {
		t.Fatal("a job is queued after the failed Enqueue, want the job and the flip rolled back together")
	}
	if got := acquisitionStatus(t, pool, snap.ID); got != "failed" {
		t.Fatalf("status = %q, want failed after the rolled-back Enqueue", got)
	}

	requeuer.fail.Store(false)
	if err := queue.Enqueue(ctx, snap.ID, downloadtest.JobKindAcquire, 0); err != nil {
		t.Fatalf("Enqueue after the outage = %v, want nil", err)
	}
	if got := acquisitionStatus(t, pool, snap.ID); got != "pending" {
		t.Errorf("status after the Enqueue = %q, want pending", got)
	}
}

func TestPostgresJobQueue_ABatchWhoseStatusFlipFailsQueuesNoneOfIt(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	ledger := download.TrackLibrary(downloadfromlibrary.NewLibraryTracks(library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()), clock.Now, ids.Real, discardEvents()))
	requeuer := &flakyRequeuer{inner: ledger}
	queue := downloadtest.NewPostgresJobQueue(download.NewDatabase(pool), requeuer)
	batch := []ids.TrackId{insertFailedTrack(t.Context(), t, pool).ID, insertFailedTrack(t.Context(), t, pool).ID}

	requeuer.fail.Store(true)
	if _, err := queue.EnqueueAll(t.Context(), batch, downloadtest.JobKindAcquire); err == nil {
		t.Fatal("EnqueueAll with a failing status flip = nil, want the flip error")
	}
	for _, id := range batch {
		if queued, status := jobIsQueued(t, pool, id), acquisitionStatus(t, pool, id); queued || status != "failed" {
			t.Errorf("after the failed batch track %s is queued %v with status %q, want the job and the flip rolled back together", id, queued, status)
		}
	}

	requeuer.fail.Store(false)
	if refused, err := queue.EnqueueAll(t.Context(), batch, downloadtest.JobKindAcquire); err != nil || len(refused) != 0 {
		t.Fatalf("EnqueueAll after the outage = %v, %v, want every track queued", refused, err)
	}
	for _, id := range batch {
		if queued, status := jobIsQueued(t, pool, id), acquisitionStatus(t, pool, id); !queued || status != "pending" {
			t.Errorf("after the batch track %s is queued %v with status %q, want it queued and pending", id, queued, status)
		}
	}
}

func jobIsQueued(t *testing.T, pool *pgxpool.Pool, id ids.TrackId) bool {
	t.Helper()
	var queued bool
	if err := pool.QueryRow(t.Context(), `SELECT EXISTS (SELECT 1 FROM download_jobs WHERE track_id = $1 AND available_at IS NOT NULL)`, id.UUID()).Scan(&queued); err != nil {
		t.Fatalf("read the job row: %v", err)
	}
	return queued
}

func TestPostgresJobQueue_ClaimWhoseStatusFlipFailsTakesNoLease(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	ledger := download.TrackLibrary(downloadfromlibrary.NewLibraryTracks(library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()), clock.Now, ids.Real, discardEvents()))
	requeuer := &flakyRequeuer{inner: ledger}
	queue := downloadtest.NewPostgresJobQueue(download.NewDatabase(pool), requeuer)
	ctx := t.Context()

	snap := insertFailedTrack(ctx, t, pool)
	if _, err := pool.Exec(ctx,
		`UPDATE download_jobs SET available_at = now() - interval '1 second', needs_pending = true WHERE track_id = $1`, snap.ID.UUID()); err != nil {
		t.Fatalf("queue a job whose track still needs its flip: %v", err)
	}
	requeuer.fail.Store(true)
	if _, err := queue.Claim(ctx, time.Minute); err == nil || errors.Is(err, downloadtest.ErrNoJobAvailable) {
		t.Fatalf("Claim with a failing status flip = %v, want the flip error", err)
	}
	var leased bool
	if err := pool.QueryRow(ctx, `SELECT lease_until IS NOT NULL FROM download_jobs WHERE track_id = $1`, snap.ID.UUID()).Scan(&leased); err != nil {
		t.Fatalf("read lease: %v", err)
	}
	if leased {
		t.Error("the job is leased after the failed claim, want the claim rolled back with the flip")
	}

	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, downloadtest.ErrNoJobAvailable) {
		t.Errorf("Claim right after the failed one = %v, want ErrNoJobAvailable: the job waits before it is tried again", err)
	}

	requeuer.fail.Store(false)
	if _, err := pool.Exec(ctx, `UPDATE download_jobs SET available_at = now() WHERE track_id = $1`, snap.ID.UUID()); err != nil {
		t.Fatalf("let the delay pass: %v", err)
	}
	job, err := queue.Claim(ctx, time.Minute)
	if err != nil {
		t.Fatalf("Claim after the outage = %v, want the job", err)
	}
	if job.Run != 1 {
		t.Errorf("Run = %d after a claim that rolled back, want 1 (the retry cap counts only real runs)", job.Run)
	}
	if got := acquisitionStatus(t, pool, snap.ID); got != "pending" {
		t.Errorf("status after the claim = %q, want pending", got)
	}
}

func TestPostgresJobQueue_EnqueueClearsALeftoverFailureReasonThroughTheLedger(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	ctx := t.Context()

	cases := []struct {
		name  string
		track func() ids.TrackId
		run   func(ids.TrackId) error
	}{
		{"replace on a ready track", func() ids.TrackId { return insertReadyTrack(ctx, t, pool).ID }, func(id ids.TrackId) error { return queue.Enqueue(ctx, id, downloadtest.JobKindReplace, 0) }},
		{"acquire on a failed track", func() ids.TrackId { return insertFailedTrack(ctx, t, pool).ID }, func(id ids.TrackId) error { return queue.Enqueue(ctx, id, downloadtest.JobKindAcquire, 0) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id := tc.track()
			if _, err := pool.Exec(ctx, `UPDATE tracks SET failure_reason = 'old failure' WHERE id = $1`, id.UUID()); err != nil {
				t.Fatalf("seed a leftover reason: %v", err)
			}
			if err := tc.run(id); err != nil {
				t.Fatalf("Enqueue = %v", err)
			}
			var reason *string
			if err := pool.QueryRow(ctx, `SELECT failure_reason FROM tracks WHERE id = $1`, id.UUID()).Scan(&reason); err != nil {
				t.Fatalf("read reason: %v", err)
			}
			if reason != nil && *reason != "" {
				t.Errorf("failure_reason = %q after the enqueue, want it cleared", *reason)
			}
		})
	}
}

func TestPostgresJobQueue_HeartbeatReleaseAndSettleLeaveACatalogWriteLoadedDuringTheRunValid(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := newQueue(pool)
	repo := library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	ctx := t.Context()

	cases := []struct {
		op  string
		run func(trackID ids.TrackId, claimNumber download.ClaimNumber) error
	}{
		{"heartbeat", func(id ids.TrackId, f download.ClaimNumber) error { return queue.Heartbeat(ctx, id, f, time.Minute) }},
		{"release", func(id ids.TrackId, f download.ClaimNumber) error { return queue.Release(ctx, id, f, time.Hour) }},
		{"settle", func(id ids.TrackId, f download.ClaimNumber) error { return queue.Settle(ctx, id, f) }},
	}
	for _, tc := range cases {
		t.Run(tc.op, func(t *testing.T) {
			track := insertPendingTrack(ctx, t, pool, clock.Now().Add(-time.Minute))
			job, err := queue.Claim(ctx, time.Minute)
			if err != nil {
				t.Fatalf("Claim = %v", err)
			}
			loaded, err := repo.GetByID(ctx, track.ID, track.UserId)
			if err != nil {
				t.Fatalf("GetByID = %v", err)
			}
			if err := tc.run(track.ID, job.ClaimNumber); err != nil {
				t.Fatalf("%s = %v", tc.op, err)
			}
			if err := repo.Update(ctx, loaded, loaded.Version()); err != nil {
				t.Errorf("Update loaded before %s = %v, want nil (%s writes only queue columns)", tc.op, err, tc.op)
			}
		})
	}
}

func newQueue(pool *pgxpool.Pool) downloadtest.DownloadQueue {
	return downloadtest.NewPostgresJobQueue(download.NewDatabase(pool), downloadfromlibrary.NewLibraryTracks(library.NewPostgresTrackRepository(pool, librarytest.DiscardDBCallMetrics()), clock.Now, ids.Real, discardEvents()))
}
