package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/jobs"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func insertFailedTrack(t *testing.T, pool *pgxpool.Pool) *core.TrackSnapshot {
	t.Helper()
	track := failedTrack(t)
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
	return track
}

func queued() (core.ScheduleOutcome, error) { return core.ScheduleAccepted, nil }

type contractPgxCooldowns struct {
	*persistence.PostgresCooldownStore
	pool *pgxpool.Pool
}

func (c contractPgxCooldowns) AddTrack(t *testing.T) ids.TrackId {
	return insertFailedTrack(t, c.pool).ID
}

func (c contractPgxCooldowns) DeleteTrack(t *testing.T, id ids.TrackId) {
	t.Helper()
	deleteTrack(t, c.pool, id)
}

func deleteTrack(t *testing.T, pool *pgxpool.Pool, id ids.TrackId) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `DELETE FROM tracks WHERE id = $1`, id.UUID()); err != nil {
		t.Fatalf("delete track %s: %v", id, err)
	}
}

func (c contractPgxCooldowns) PassCooldown(t *testing.T, d time.Duration) {
	t.Helper()
	passCooldown(t, c.pool, d)
}

func passCooldown(t *testing.T, pool *pgxpool.Pool, d time.Duration) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), `UPDATE download_cooldowns SET admitted_at = admitted_at - make_interval(secs => $1)`, d.Seconds()); err != nil {
		t.Fatalf("age the admissions by %v: %v", d, err)
	}
}

func TestPostgresCooldownStore_KeepsTheCooldownContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	contracttest.CooldownContract(t, func(*testing.T) contracttest.CooldownUnderTest {
		return contractPgxCooldowns{PostgresCooldownStore: persistence.NewPostgresCooldownStore(pool), pool: pool}
	})
}

func TestPostgresCooldownStore_SurvivesRestart(t *testing.T) {
	dbtest.RequireIntegration(t)
	first := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, first)
	second := dbtest.Pool(t)
	track := insertFailedTrack(t, first)
	ctx := t.Context()

	if got, err := jobs.NewRetryAdmission(persistence.NewPostgresCooldownStore(first), clock.NewTimeout).Admit(ctx, track, queued); err != nil || got.Outcome != core.AdmissionGranted {
		t.Fatalf("first Admit = %+v, %v, want it granted", got, err)
	}
	got, err := jobs.NewRetryAdmission(persistence.NewPostgresCooldownStore(second), clock.NewTimeout).Admit(ctx, track, queued)
	if err != nil || got.Outcome != core.AdmissionCoolingDown {
		t.Errorf("Admit from restarted process = %+v, %v, want AdmissionCoolingDown", got, err)
	}
}

func TestPostgresCooldownStore_AdmitsAfterWindowAndReleasesOnlyItsOwn(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	store := persistence.NewPostgresCooldownStore(pool)
	track := insertFailedTrack(t, pool)
	ctx := t.Context()

	old, ok, _, err := store.Reserve(ctx, track.ID, core.CooldownRetry, time.Minute)
	if err != nil || !ok {
		t.Fatalf("first Reserve = %v, %v; want ok", ok, err)
	}
	if _, ok, _, _ := store.Reserve(ctx, track.ID, core.CooldownReacquire, time.Minute); !ok {
		t.Error("reacquire Reserve blocked by a retry admission; kinds must be independent")
	}
	passCooldown(t, pool, 20*time.Millisecond)
	newer, ok, _, err := store.Reserve(ctx, track.ID, core.CooldownRetry, 10*time.Millisecond)
	if err != nil || !ok {
		t.Fatalf("Reserve after window = %v, %v; want ok", ok, err)
	}
	if err := store.Release(ctx, track.ID, core.CooldownRetry, old); err != nil {
		t.Fatalf("Release stale: %v", err)
	}
	_, admitted, wait, _ := store.Reserve(ctx, track.ID, core.CooldownRetry, time.Minute)
	switch {
	case admitted:
		t.Error("releasing an older reservation removed the newer one")
	case wait <= 0 || wait > time.Minute:
		t.Errorf("refused Reserve wait = %v, want 0 < wait <= %v", wait, time.Minute)
	}
	if err := store.Release(ctx, track.ID, core.CooldownRetry, newer); err != nil {
		t.Fatalf("Release newer: %v", err)
	}
	if _, ok, _, _ := store.Reserve(ctx, track.ID, core.CooldownRetry, time.Minute); !ok {
		t.Error("Reserve after releasing the current reservation was refused")
	}
}

func TestPostgresCooldownStore_ConcurrentReservesAdmitOne(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	track := insertFailedTrack(t, pool)
	const racers = 16
	var wins atomic.Int32
	wg := timingtest.NewGroup(t)
	start := make(chan struct{})
	for range racers {
		wg.Go(t.Context(), func() {
			<-start
			store := persistence.NewPostgresCooldownStore(pool)
			_, ok, _, err := store.Reserve(t.Context(), track.ID, core.CooldownRetry, time.Minute)
			if err != nil {
				t.Errorf("Reserve: %v", err)
			}
			if ok {
				wins.Add(1)
			}
		})
	}
	close(start)
	wg.Wait()
	if got := wins.Load(); got != 1 {
		t.Errorf("concurrent wins = %d, want exactly 1", got)
	}
}
