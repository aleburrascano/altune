package persistence_test

import (
	"altune/go-api/internal/download/internal/adapters/persistence"
	"altune/go-api/internal/download/internal/contracttest"
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/service"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/dbtest"
	"altune/go-api/internal/shared/errtest"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func insertTrackWithNoJobRow(t *testing.T, pool *pgxpool.Pool, userID ids.UserId, status string, age time.Duration) ids.TrackId {
	t.Helper()
	track := blindingLights(userID)
	ctx := t.Context()
	if _, err := pool.Exec(ctx,
		`INSERT INTO tracks (id, user_id, title, artist, album, dedup_key, acquisition_status, acquisition_started_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, now() - make_interval(secs => $8))`,
		track.ID.UUID(), track.UserId.UUID(), track.Title, track.Artist, track.Album, ids.Real().String(), status, age.Seconds()); err != nil {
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
	return insertTrackWithNoJobRow(t, u.pool, userID, "pending", age)
}

func (u contractPgxUnqueued) AddFailedWithoutJob(t *testing.T, userID ids.UserId, age time.Duration) ids.TrackId {
	return insertTrackWithNoJobRow(t, u.pool, userID, "failed", age)
}

type enqueueingScheduler struct{ queue *persistence.PostgresJobQueue }

func (s enqueueingScheduler) Schedule(ctx context.Context, _ ids.UserId, trackID ids.TrackId, _ string) error {
	return errtest.Surface(s.queue.Enqueue(ctx, trackID, domain.JobKindAcquire, 0))
}

func TestRequeueUnqueuedTracks_ATrackWhoseAddWasKilledBeforeScheduleIsClaimableOnceTheGraceHasPassed(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	requeue := service.RequeueUnqueuedTracks(persistence.NewPostgresUnqueuedTracks(pool), enqueueingScheduler{queue: queue}, clock.Now)
	ctx := t.Context()
	userID := ids.NewUserId(ids.Real())
	killed := insertTrackWithNoJobRow(t, pool, userID, "pending", time.Hour)
	justAdded := insertTrackWithNoJobRow(t, pool, userID, "pending", 0)

	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, domain.ErrNoJobAvailable) {
		t.Fatalf("Claim before the sweep = %v, want ErrNoJobAvailable: nothing queued the track", err)
	}
	if err := requeue(ctx); err != nil {
		t.Fatalf("requeue = %v", err)
	}

	job, err := queue.Claim(ctx, time.Minute)
	if err != nil || job.TrackID != killed {
		t.Fatalf("Claim after the sweep = %+v, %v, want the killed track %s", job, err, killed)
	}
	if _, err := queue.Claim(ctx, time.Minute); !errors.Is(err, domain.ErrNoJobAvailable) {
		t.Errorf("second Claim = %v, want ErrNoJobAvailable: the track %s added just now is left to its own Schedule", err, justAdded)
	}
}

func TestPostgresUnqueuedTracks_Contract(t *testing.T) {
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
