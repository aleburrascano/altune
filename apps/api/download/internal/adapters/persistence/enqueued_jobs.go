package persistence

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type jobEnqueuer struct {
	pool     *pgxpool.Pool
	requeuer ports.RequeueRules
}

const ensureJobRowsSQL = `INSERT INTO download_jobs (track_id) SELECT id FROM library_track_acquisition WHERE id = ANY($1) ORDER BY id FOR UPDATE ON CONFLICT (track_id) DO NOTHING`

const enqueueJobsSQL = `
UPDATE download_jobs j
SET job_kind = $2,
	available_at = now() + make_interval(secs => $3),
	lease_until = CASE
		WHEN j.job_kind = 'upgrade' AND $2 <> 'upgrade' THEN NULL
		WHEN (t.acquisition_status = ANY($5) OR j.available_at IS NOT NULL)
			AND j.lease_until >= now() THEN j.lease_until
	END,
	attempts = j.attempts
		+ CASE
			WHEN j.job_kind = 'upgrade' AND $2 <> 'upgrade' THEN 1
			WHEN j.lease_until < now() THEN 1
			ELSE 0
		END,
	run_attempts = 0,
	correlation_id = NULLIF($4, ''),
	needs_pending = (t.acquisition_status = ANY($6))
FROM (SELECT id, acquisition_status FROM library_track_acquisition WHERE id = ANY($1) ORDER BY id FOR UPDATE) t
WHERE j.track_id = t.id
	AND NOT ($2 = 'acquire' AND t.acquisition_status = ANY($7))
	AND (
		$2 <> 'upgrade'
		OR (t.acquisition_status = ANY($7) AND (j.available_at IS NULL OR j.job_kind = 'upgrade'))
	)
	AND (
		(j.job_kind = 'upgrade' AND $2 <> 'upgrade')
		OR (NOT t.acquisition_status = ANY($5) AND j.available_at IS NULL)
		OR j.lease_until IS NULL
		OR j.lease_until < now()
		OR j.job_kind = $2
	)
RETURNING j.track_id`

const jobStatesForRefusedEnqueueSQL = `
SELECT t.id, j.job_kind, t.acquisition_status, COALESCE(j.lease_until >= now(), false)
FROM library_track_acquisition t JOIN download_jobs j ON j.track_id = t.id
WHERE t.id = ANY($1)`

type jobRequest struct {
	kind  core.JobKind
	delay time.Duration
}

func (q *jobEnqueuer) Enqueue(ctx context.Context, trackID ids.TrackId, kind core.JobKind, delay time.Duration) error {
	refused, err := q.enqueue(ctx, []ids.TrackId{trackID}, jobRequest{kind: kind, delay: delay})
	if err != nil {
		return err
	}
	return refused[trackID]
}

func (q *jobEnqueuer) EnqueueAll(ctx context.Context, trackIDs []ids.TrackId, kind core.JobKind) (map[ids.TrackId]error, error) {
	return q.enqueue(ctx, trackIDs, jobRequest{kind: kind})
}

func (q *jobEnqueuer) enqueue(ctx context.Context, trackIDs []ids.TrackId, request jobRequest) (map[ids.TrackId]error, error) {
	if len(trackIDs) == 0 {
		return refusals{}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()
	ctx = logging.ContextWithCorrelationID(ctx, logging.CorrelationIDOrNew(ctx))

	applied, err := q.applyEnqueue(ctx, trackIDs, request)
	if err != nil {
		return nil, err
	}
	refused, retried := q.resolveUnapplied(ctx, without(trackIDs, applied), request)
	if len(applied)+len(retried) > 0 {
		q.notifyEnqueued(ctx)
	}
	return refused, nil
}

func (q *jobEnqueuer) notifyEnqueued(ctx context.Context) {
	if _, err := q.pool.Exec(ctx, "NOTIFY "+acquisitionJobChannel); err != nil {
		slog.WarnContext(ctx, "acquisition.enqueue_notify_failed", logging.KeyError, err)
	}
}

func without(trackIDs, applied []ids.TrackId) []ids.TrackId {
	var rest []ids.TrackId
	for _, id := range trackIDs {
		if !slices.Contains(applied, id) {
			rest = append(rest, id)
		}
	}
	return rest
}

func (q *jobEnqueuer) applyEnqueue(ctx context.Context, trackIDs []ids.TrackId, request jobRequest) ([]ids.TrackId, error) {
	var applied []ids.TrackId
	err := database.InTx(ctx, q.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, ensureJobRowsSQL, trackUUIDs(trackIDs)); err != nil {
			return storeError("ensure the job rows", err)
		}
		rows, err := tx.Query(ctx, enqueueJobsSQL, trackUUIDs(trackIDs), string(request.kind), request.delay.Seconds(), logging.CorrelationIDFromContext(ctx).String(),
			core.StatusWires(q.requeuer.Claimable()), core.StatusWires(q.requeuer.Retryable()), core.StatusWires(q.requeuer.Upgradable()))
		if err != nil {
			return storeError("claim the job rows", err)
		}
		queued, err := pgx.CollectRows(rows, scanTrackID)
		if err != nil {
			return storeError("claim the job rows", err)
		}
		applied = queued
		if len(applied) == 0 {
			return nil
		}
		return requeueTracks(ctx, tx, q.requeuer, applied)
	})
	if err != nil {
		return nil, storeError("enqueue acquisition jobs", err)
	}
	return applied, nil
}

func scanTrackID(row pgx.CollectableRow) (ids.TrackId, error) {
	var id uuid.UUID
	if err := row.Scan(&id); err != nil {
		return ids.TrackId{}, fmt.Errorf("scan track id: %w", err)
	}
	return ids.TrackIdFromUUID(id), nil
}

type heldJob struct {
	trackID     ids.TrackId
	kind        core.JobKind
	status      string
	leaseIsLive bool
}

func (q *jobEnqueuer) heldJobs(ctx context.Context, trackIDs []ids.TrackId) (map[ids.TrackId]heldJob, error) {
	rows, err := q.pool.Query(ctx, jobStatesForRefusedEnqueueSQL, trackUUIDs(trackIDs))
	if err != nil {
		return nil, storeError("read the jobs of refused tracks", err)
	}
	jobs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (heldJob, error) {
		var id uuid.UUID
		var job heldJob
		if err := row.Scan(&id, &job.kind, &job.status, &job.leaseIsLive); err != nil {
			return heldJob{}, fmt.Errorf("scan held job: %w", err)
		}
		job.trackID = ids.TrackIdFromUUID(id)
		return job, nil
	})
	if err != nil {
		return nil, storeError("read the jobs of refused tracks", err)
	}
	held := make(map[ids.TrackId]heldJob, len(jobs))
	for _, job := range jobs {
		held[job.trackID] = job
	}
	return held, nil
}

type refusals map[ids.TrackId]error

func (r refusals) add(trackID ids.TrackId, err error) {
	if err != nil {
		r[trackID] = err
	}
}

func (q *jobEnqueuer) resolveUnapplied(ctx context.Context, trackIDs []ids.TrackId, request jobRequest) (refused refusals, retried []ids.TrackId) {
	refused = refusals{}
	if len(trackIDs) == 0 {
		return refused, nil
	}
	held, err := q.heldJobs(ctx, trackIDs)
	if err != nil {
		for _, id := range trackIDs {
			refused.add(id, err)
		}
		return refused, nil
	}
	upgradable := core.StatusWires(q.requeuer.Upgradable())
	var lapsed []heldJob
	for _, id := range trackIDs {
		job, found := held[id]
		switch {
		case !found:
			refused.add(id, missingTrack(id))
		case request.kind == core.JobKindAcquire && slices.Contains(upgradable, job.status):
		case job.leaseIsLive:
			refused.add(id, conflictUnlessSameKind(job.kind, request.kind))
		default:
			lapsed = append(lapsed, job)
		}
	}
	return refused, q.retryLapsed(ctx, lapsed, request, refused)
}

func (q *jobEnqueuer) retryLapsed(ctx context.Context, lapsed []heldJob, request jobRequest, refused refusals) []ids.TrackId {
	if len(lapsed) == 0 {
		return nil
	}
	trackIDs := make([]ids.TrackId, len(lapsed))
	for i, job := range lapsed {
		trackIDs[i] = job.trackID
	}
	applied, err := q.applyEnqueue(ctx, trackIDs, request)
	rest := without(trackIDs, applied)
	if len(rest) == 0 {
		return applied
	}
	held := map[ids.TrackId]heldJob{}
	if err == nil {
		held, err = q.heldJobs(ctx, rest)
	}
	for _, id := range rest {
		job, found := held[id]
		switch {
		case err != nil:
			refused.add(id, err)
		case !found:
			refused.add(id, missingTrack(id))
		default:
			refused.add(id, conflictUnlessSameKind(job.kind, request.kind))
		}
	}
	return applied
}

func missingTrack(id ids.TrackId) error {
	return fmt.Errorf("enqueue acquisition job: track %s: %w", id, core.ErrTrackMissing)
}

func conflictUnlessSameKind(held, requested core.JobKind) error {
	if held != requested {
		return core.ErrJobKindConflict
	}
	return nil
}
