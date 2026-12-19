package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type secondEnqueueTracer struct {
	onHeldRead      func()
	onSecondEnqueue func()
	heldRead        bool
}

func (c *secondEnqueueTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, query pgx.TraceQueryStartData) context.Context {
	switch {
	case strings.Contains(query.SQL, "JOIN download_jobs j"):
		if !c.heldRead {
			c.heldRead = true
			c.onHeldRead()
		}
	case c.heldRead && strings.Contains(query.SQL, "INSERT INTO download_jobs"):
		c.onSecondEnqueue()
	}
	return ctx
}

func (c *secondEnqueueTracer) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

type heldJob struct {
	trackID ids.TrackId
	kind    core.JobKind
	lease   time.Duration
}

func holdJob(t *testing.T, pool *pgxpool.Pool, job heldJob) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`UPDATE download_jobs SET job_kind = $2, available_at = now(), attempts = 1, lease_until = now() + make_interval(secs => $3) WHERE track_id = $1`,
		job.trackID.UUID(), string(job.kind), job.lease.Seconds()); err != nil {
		t.Errorf("hold a %s job of track %s: %v", job.kind, job.trackID, err)
	}
}

func TestPostgresJobQueue_ATrackDeletedBetweenTheHeldReadAndTheSecondEnqueueIsRefusedAsMissing(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	cases := []struct {
		name            string
		held, requested core.JobKind
	}{
		{"the held job is of the same kind", core.JobKindUpgrade, core.JobKindUpgrade},
		{"the held job is of another kind", core.JobKindReplace, core.JobKindAcquire},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			track, deleted := insertFailedTrack(t, pool).ID, false
			holdJob(t, pool, heldJob{track, tc.held, time.Minute})
			tracer := &secondEnqueueTracer{
				onHeldRead:      func() { holdJob(t, pool, heldJob{track, tc.held, -time.Minute}) },
				onSecondEnqueue: func() { deleteTrack(t, pool, track); deleted = true },
			}
			queue := persistence.MustNewPostgresJobQueue(dbtest.TracedPool(t, tracer), tracksRequeuer{pool: pool})

			err := queue.Enqueue(t.Context(), track, tc.requested, 0)

			if !deleted {
				t.Fatal("the enqueue never tried a second time, so the track was never deleted in between")
			}
			if !errors.Is(err, core.ErrTrackMissing) {
				t.Errorf("Enqueue = %v, want ErrTrackMissing", err)
			}
		})
	}
}

func TestPostgresJobQueue_AnAcquireIsAcceptedWhenTheTrackTurnsReadyBeforeTheSecondEnqueue(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	track := insertFailedTrack(t, pool).ID
	holdJob(t, pool, heldJob{track, core.JobKindReplace, time.Minute})
	tracer := &secondEnqueueTracer{
		onHeldRead: func() { holdJob(t, pool, heldJob{track, core.JobKindReplace, -time.Minute}) },
		onSecondEnqueue: func() {
			if _, err := pool.Exec(t.Context(), `UPDATE tracks SET acquisition_status = 'ready', audio_ref = 'audio/ready.opus', failure_reason = NULL WHERE id = $1`, track.UUID()); err != nil {
				t.Errorf("turn the track ready: %v", err)
			}
			holdJob(t, pool, heldJob{track, core.JobKindReplace, time.Minute})
		},
	}
	queue := persistence.MustNewPostgresJobQueue(dbtest.TracedPool(t, tracer), tracksRequeuer{pool: pool})

	if err := queue.Enqueue(t.Context(), track, core.JobKindAcquire, 0); err != nil {
		t.Errorf("Enqueue = %v, want nil: an acquire of a ready track is accepted, as on the first look", err)
	}
}

func TestPostgresJobQueue_ALapsedJobThatStillCannotBeReplacedKeepsItsOwnRefusal(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	track := insertFailedTrack(t, pool).ID
	holdJob(t, pool, heldJob{track, core.JobKindReplace, time.Minute})
	tracer := &secondEnqueueTracer{
		onHeldRead:      func() { holdJob(t, pool, heldJob{track, core.JobKindReplace, -time.Minute}) },
		onSecondEnqueue: func() { holdJob(t, pool, heldJob{track, core.JobKindReplace, time.Minute}) },
	}
	queue := persistence.MustNewPostgresJobQueue(dbtest.TracedPool(t, tracer), tracksRequeuer{pool: pool})

	if err := queue.Enqueue(t.Context(), track, core.JobKindAcquire, 0); !errors.Is(err, core.ErrJobKindConflict) {
		t.Errorf("Enqueue = %v, want ErrJobKindConflict: another worker took the replace in between", err)
	}
}
