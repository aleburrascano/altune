package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/jobs"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type jobLessTrack struct {
	userID ids.UserId
	status string
	age    time.Duration
}

func insertTrackWithNoJobRow(t *testing.T, pool *pgxpool.Pool, spec jobLessTrack) ids.TrackId {
	t.Helper()
	track := blindingLights(spec.userID)
	ctx := t.Context()
	if _, err := pool.Exec(ctx,
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status, acquisition_started_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, now() - make_interval(secs => $8))`,
		track.ID.UUID(), track.UserId.UUID(), track.Title, track.Artist, track.Album, ids.Real().String(), spec.status, spec.age.Seconds()); err != nil {
		t.Fatalf("insert track: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM tracks WHERE id = $1`, track.ID.UUID())
	})
	if _, err := pool.Exec(ctx, `DELETE FROM download_jobs WHERE track_id = $1`, track.ID.UUID()); err != nil {
		t.Fatalf("remove the job row: %v", err)
	}
	return track.ID
}

type contractPgxUnqueued struct {
	*persistence.PostgresUnqueuedTracks
	*persistence.PostgresJobQueue
	pool *pgxpool.Pool
}

func (u contractPgxUnqueued) Now() time.Time { return clock.Now() }

func (u contractPgxUnqueued) AddPendingWithoutJob(t *testing.T, userID ids.UserId, age time.Duration) ids.TrackId {
	return insertTrackWithNoJobRow(t, u.pool, jobLessTrack{userID, "pending", age})
}

func (u contractPgxUnqueued) AddFailedWithoutJob(t *testing.T, userID ids.UserId, age time.Duration) ids.TrackId {
	return insertTrackWithNoJobRow(t, u.pool, jobLessTrack{userID, "failed", age})
}

type enqueueingScheduler struct{ queue *persistence.PostgresJobQueue }

func (s enqueueingScheduler) ScheduleAll(ctx context.Context, tracks []core.UnqueuedTrack) (core.BatchSchedule, error) {
	trackIDs := make([]ids.TrackId, len(tracks))
	for i, track := range tracks {
		trackIDs[i] = track.TrackID
	}
	failed, err := s.queue.EnqueueAll(ctx, trackIDs, core.JobKindAcquire)
	return core.BatchSchedule{Outcome: core.ScheduleAccepted, Failed: failed}, errtest.Surface(err)
}

func TestRequeueUnqueuedTracks_ATrackWhoseAddWasKilledBeforeScheduleIsClaimableOnceTheGraceHasPassed(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	requeue := jobs.RequeueUnqueuedTracks(persistence.NewPostgresUnqueuedTracks(pool), enqueueingScheduler{queue: queue}, clock.Now)
	ctx := t.Context()
	userID := ids.NewUserId(ids.Real())
	killed := insertTrackWithNoJobRow(t, pool, jobLessTrack{userID, "pending", time.Hour})
	justAdded := insertTrackWithNoJobRow(t, pool, jobLessTrack{userID, "pending", 0})

	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Fatalf("Claim before the sweep = %v, want ErrNoJobAvailable: nothing queued the track", err)
	}
	if err := requeue(ctx); err != nil {
		t.Fatalf("requeue = %v", err)
	}

	job, err := queue.Claim(ctx, time.Minute)
	if err != nil || job.TrackID != killed {
		t.Fatalf("Claim after the sweep = %+v, %v, want the killed track %s", job, err, killed)
	}
	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, core.ErrNoJobAvailable) {
		t.Errorf("second Claim = %v, want ErrNoJobAvailable: the track %s added just now is left to its own Schedule", err, justAdded)
	}
}

func TestPostgresUnqueuedTracks_KeepsTheUnqueuedTracksContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	contracttest.UnqueuedTracksContract(t, func(*testing.T) contracttest.UnqueuedTracksUnderTest {
		return contractPgxUnqueued{
			PostgresUnqueuedTracks: persistence.NewPostgresUnqueuedTracks(pool),
			PostgresJobQueue:       persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool}),
			pool:                   pool,
		}
	})
}
