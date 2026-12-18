package persistence

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/shared/correlation"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const acquisitionJobChannel = "acquisition_jobs"

const failedFlipRetryDelay = 5 * time.Second

type PostgresJobQueue struct {
	pool     *pgxpool.Pool
	requeuer ports.QueueTracks
}

var (
	_ ports.DownloadQueue    = (*PostgresJobQueue)(nil)
	_ ports.QueueDepthReader = (*PostgresJobQueue)(nil)
	_ ports.UpgradeJobQueue  = (*PostgresJobQueue)(nil)
)

var ErrJobQueueRequeuerRequired = errors.New("job queue needs a track requeuer")

func NewPostgresJobQueue(pool *pgxpool.Pool, requeuer ports.QueueTracks) (*PostgresJobQueue, error) {
	if requeuer == nil {
		return nil, fmt.Errorf("NewPostgresJobQueue: %w", ErrJobQueueRequeuerRequired)
	}
	return &PostgresJobQueue{pool: pool, requeuer: requeuer}, nil
}

func MustNewPostgresJobQueue(pool *pgxpool.Pool, requeuer ports.QueueTracks) *PostgresJobQueue {
	queue, err := NewPostgresJobQueue(pool, requeuer)
	if err != nil {
		panic(err)
	}
	return queue
}

const ensureJobRowsSQL = `INSERT INTO download_jobs (track_id) SELECT id FROM library_track_acquisition WHERE id = ANY($1) ORDER BY id FOR UPDATE ON CONFLICT (track_id) DO NOTHING`

const (
	claimableParam = 2
	retryableParam = 3
)

func claimableJobSQL(claimable, retryable int) string {
	return fmt.Sprintf(`(t.acquisition_status = ANY($%d) OR j.job_kind = 'replace' OR (t.acquisition_status = ANY($%d) AND j.needs_pending))`, claimable, retryable)
}

func (q *PostgresJobQueue) claimableArgs() []any {
	return []any{domain.StatusWires(q.requeuer.Claimable()), domain.StatusWires(q.requeuer.Retryable())}
}

const clearNeedsPendingSQL = `
UPDATE download_jobs j SET needs_pending = false
FROM (SELECT id FROM library_track_acquisition WHERE id = ANY($1) ORDER BY id FOR UPDATE) t
WHERE j.track_id = t.id AND j.needs_pending`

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

func (q *PostgresJobQueue) Enqueue(ctx context.Context, trackID ids.TrackId, kind domain.JobKind, delay time.Duration) error {
	refused, err := q.enqueue(ctx, []ids.TrackId{trackID}, kind, delay)
	if err != nil {
		return err
	}
	return refused[trackID]
}

func (q *PostgresJobQueue) EnqueueAll(ctx context.Context, trackIDs []ids.TrackId, kind domain.JobKind) (map[ids.TrackId]error, error) {
	return q.enqueue(ctx, trackIDs, kind, 0)
}

func (q *PostgresJobQueue) enqueue(ctx context.Context, trackIDs []ids.TrackId, kind domain.JobKind, delay time.Duration) (map[ids.TrackId]error, error) {
	if len(trackIDs) == 0 {
		return refusals{}, nil
	}
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()
	ctx = logging.ContextWithCorrelationID(ctx, logging.CorrelationIDOrNew(ctx))

	applied, err := q.applyEnqueue(ctx, trackIDs, kind, delay)
	if err != nil {
		return nil, err
	}
	refused, retried := q.resolveUnapplied(ctx, without(trackIDs, applied), kind, delay)
	if len(applied)+len(retried) > 0 {
		q.notifyEnqueued(ctx)
	}
	return refused, nil
}

func (q *PostgresJobQueue) notifyEnqueued(ctx context.Context) {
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

func trackUUIDs(trackIDs []ids.TrackId) []uuid.UUID {
	out := make([]uuid.UUID, len(trackIDs))
	for i, id := range trackIDs {
		out[i] = id.UUID()
	}
	return out
}

func (q *PostgresJobQueue) requeueTracks(ctx context.Context, tx pgx.Tx, trackIDs []ids.TrackId) error {
	if err := q.requeuer.RequeueStep(trackIDs).Run(ctx, tx); err != nil {
		return storeError("mark the tracks pending", err)
	}
	if _, err := tx.Exec(ctx, clearNeedsPendingSQL, trackUUIDs(trackIDs)); err != nil {
		return storeError("clear needs_pending", err)
	}
	return nil
}

func (q *PostgresJobQueue) applyEnqueue(ctx context.Context, trackIDs []ids.TrackId, kind domain.JobKind, delay time.Duration) ([]ids.TrackId, error) {
	var applied []ids.TrackId
	err := database.InTx(ctx, q.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, ensureJobRowsSQL, trackUUIDs(trackIDs)); err != nil {
			return storeError("ensure the job rows", err)
		}
		rows, err := tx.Query(ctx, enqueueJobsSQL, trackUUIDs(trackIDs), string(kind), delay.Seconds(), logging.CorrelationIDFromContext(ctx).String(),
			domain.StatusWires(q.requeuer.Claimable()), domain.StatusWires(q.requeuer.Retryable()), domain.StatusWires(q.requeuer.Upgradable()))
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
		return q.requeueTracks(ctx, tx, applied)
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
	kind        string
	status      string
	leaseIsLive bool
}

func (q *PostgresJobQueue) heldJobs(ctx context.Context, trackIDs []ids.TrackId) (map[ids.TrackId]heldJob, error) {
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

func (q *PostgresJobQueue) resolveUnapplied(ctx context.Context, trackIDs []ids.TrackId, kind domain.JobKind, delay time.Duration) (refused refusals, retried []ids.TrackId) {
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
	upgradable := domain.StatusWires(q.requeuer.Upgradable())
	var lapsed []ids.TrackId
	for _, id := range trackIDs {
		job, found := held[id]
		switch {
		case !found:
			refused.add(id, fmt.Errorf("enqueue acquisition job: track %s not found", id))
		case kind == domain.JobKindAcquire && slices.Contains(upgradable, job.status):
		case job.leaseIsLive:
			refused.add(id, conflictUnlessSameKind(domain.JobKind(job.kind), kind))
		default:
			lapsed = append(lapsed, id)
		}
	}
	return refused, q.retryLapsed(ctx, lapsed, held, kind, delay, refused)
}

func (q *PostgresJobQueue) retryLapsed(ctx context.Context, lapsed []ids.TrackId, held map[ids.TrackId]heldJob, kind domain.JobKind, delay time.Duration, refused refusals) []ids.TrackId {
	if len(lapsed) == 0 {
		return nil
	}
	applied, err := q.applyEnqueue(ctx, lapsed, kind, delay)
	for _, id := range without(lapsed, applied) {
		if err != nil {
			refused.add(id, err)
			continue
		}
		refused.add(id, conflictUnlessSameKind(domain.JobKind(held[id].kind), kind))
	}
	return applied
}

func conflictUnlessSameKind(held, requested domain.JobKind) error {
	if held != requested {
		return domain.ErrJobKindConflict
	}
	return nil
}

var pendingDepthSQL = `
SELECT count(*),
	COALESCE(EXTRACT(EPOCH FROM now() - min(j.available_at) FILTER (WHERE j.available_at <= now())), 0)::float8
FROM download_jobs j JOIN library_track_acquisition t ON t.id = j.track_id
WHERE j.available_at IS NOT NULL
	AND ` + claimableJobSQL(1, 2) + `
	AND (j.lease_until IS NULL OR j.lease_until < now())`

func (q *PostgresJobQueue) PendingDepth(ctx context.Context) (int, time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	var (
		pending    int
		oldestSecs float64
	)
	if err := q.pool.QueryRow(ctx, pendingDepthSQL, q.claimableArgs()...).Scan(&pending, &oldestSecs); err != nil {
		return 0, 0, storeError("read acquisition pending depth", err)
	}
	return pending, time.Duration(oldestSecs * float64(time.Second)), nil
}

var claimJobSQL = `
WITH candidate AS (
	SELECT j.track_id AS id
	FROM download_jobs j JOIN library_track_acquisition t ON t.id = j.track_id
	WHERE j.available_at <= now()
		AND j.job_kind <> 'upgrade'
		AND ` + claimableJobSQL(claimableParam, retryableParam) + `
		AND (j.lease_until IS NULL OR j.lease_until < now())
	ORDER BY (
			SELECT count(*) FROM download_jobs u JOIN library_track_acquisition ut ON ut.id = u.track_id
			WHERE ut.user_id = t.user_id
				AND u.available_at IS NOT NULL
				AND u.lease_until >= now()
		), j.available_at
	FOR UPDATE OF t SKIP LOCKED
	LIMIT 1
)
` + leaseClaimedJobSQL

var claimUpgradeJobSQL = `
WITH candidate AS (
	SELECT j.track_id AS id
	FROM download_jobs j JOIN library_track_acquisition t ON t.id = j.track_id
	WHERE j.available_at <= now()
		AND j.job_kind = 'upgrade'
		AND (j.lease_until IS NULL OR j.lease_until < now())
		AND NOT EXISTS (
			SELECT 1 FROM download_jobs u JOIN library_track_acquisition ut ON ut.id = u.track_id
			WHERE u.available_at <= now()
				AND u.job_kind <> 'upgrade'
				AND (ut.acquisition_status = ANY($2) OR u.job_kind = 'replace' OR (ut.acquisition_status = ANY($3) AND u.needs_pending))
				AND (u.lease_until IS NULL OR u.lease_until < now())
		)
	ORDER BY j.available_at
	FOR UPDATE OF t SKIP LOCKED
	LIMIT 1
)
` + leaseClaimedJobSQL

const leaseClaimedJobSQL = `UPDATE download_jobs j
SET lease_until = now() + make_interval(secs => $1),
	attempts = j.attempts + 1,
	run_attempts = j.run_attempts + 1
FROM candidate
WHERE j.track_id = candidate.id
	AND (j.lease_until IS NULL OR j.lease_until < now())
RETURNING j.track_id, (SELECT t.user_id FROM library_track_acquisition t WHERE t.id = j.track_id), j.job_kind, j.attempts, j.run_attempts,
	GREATEST(EXTRACT(EPOCH FROM now() - j.available_at), 0)::float8,
	j.correlation_id,
	j.needs_pending`

func (q *PostgresJobQueue) Claim(ctx context.Context, lease time.Duration) (domain.Job, error) {
	return q.claim(ctx, claimJobSQL, lease)
}

func (q *PostgresJobQueue) ClaimUpgrade(ctx context.Context, lease time.Duration) (domain.Job, error) {
	return q.claim(ctx, claimUpgradeJobSQL, lease)
}

func (q *PostgresJobQueue) claim(ctx context.Context, sql string, lease time.Duration) (domain.Job, error) {
	txCtx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	var job domain.Job
	var flipErr error
	err := database.InTx(txCtx, q.pool, func(tx pgx.Tx) error {
		claimed, needsPending, err := scanClaimedJob(tx.QueryRow(txCtx, sql, append([]any{lease.Seconds()}, q.claimableArgs()...)...))
		if err != nil {
			return err
		}
		job = claimed
		if !needsPending {
			return nil
		}
		flipErr = q.requeueTracks(txCtx, tx, []ids.TrackId{claimed.TrackID})
		return flipErr
	})
	if flipErr != nil {
		return domain.Job{}, errors.Join(storeError("claim acquisition job", err), q.postponeUnclaimed(ctx, job))
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Job{}, domain.ErrNoJobAvailable
	}
	if err != nil {
		return domain.Job{}, storeError("claim acquisition job", err)
	}
	return job, nil
}

const postponeUnclaimedJobSQL = `
UPDATE download_jobs j
SET available_at = now() + make_interval(secs => $3)
FROM (SELECT id FROM library_track_acquisition WHERE id = $1 FOR UPDATE) t
WHERE j.track_id = t.id AND j.attempts = $2 AND (j.lease_until IS NULL OR j.lease_until < now())`

func (q *PostgresJobQueue) postponeUnclaimed(ctx context.Context, rolledBack domain.Job) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	attemptsBeforeClaim := int(rolledBack.ClaimNumber) - 1
	if _, err := q.pool.Exec(ctx, postponeUnclaimedJobSQL, rolledBack.TrackID.UUID(), attemptsBeforeClaim, failedFlipRetryDelay.Seconds()); err != nil {
		return storeError("postpone a job whose claim rolled back", err)
	}
	return nil
}

type claimRow struct {
	trackID      uuid.UUID
	userID       uuid.UUID
	kind         string
	attempts     int
	run          int
	waited       float64
	corrID       *string
	needsPending bool
}

func scanClaimedJob(row pgx.Row) (domain.Job, bool, error) {
	var c claimRow
	if err := row.Scan(&c.trackID, &c.userID, &c.kind, &c.attempts, &c.run, &c.waited, &c.corrID, &c.needsPending); err != nil {
		return domain.Job{}, false, fmt.Errorf("scan track claim: %w", err)
	}
	return domain.Job{
		TrackID: ids.TrackIdFromUUID(c.trackID), UserID: ids.NewUserId(c.userID), Kind: domain.JobKind(c.kind), Run: c.run,
		ClaimNumber: domain.ClaimNumber(c.attempts), Waited: time.Duration(c.waited * float64(time.Second)),
		CorrelationID: storedCorrelationID(c.corrID),
	}, c.needsPending, nil
}

func storedCorrelationID(stored *string) correlation.ID {
	if stored == nil {
		return ""
	}
	return correlation.Lenient(*stored)
}

func (q *PostgresJobQueue) execFenced(ctx context.Context, trackID ids.TrackId, op, sql string, args ...any) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	tag, err := q.pool.Exec(ctx, sql, args...)
	if err != nil {
		return storeError(op+" acquisition job", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%s acquisition job for track %s: %w", op, trackID, domain.ErrLeaseLost)
	}
	return nil
}

const heartbeatJobSQL = `
UPDATE download_jobs j
SET lease_until = now() + make_interval(secs => $3)
FROM (SELECT id FROM library_track_acquisition WHERE id = $1 FOR UPDATE) t
WHERE j.track_id = t.id AND j.attempts = $2 AND j.available_at IS NOT NULL AND j.lease_until >= now()`

const verifyLeaseSQL = `
SELECT EXISTS (
	SELECT 1 FROM download_jobs
	WHERE track_id = $1 AND attempts = $2 AND available_at IS NOT NULL AND lease_until >= now()
)`

func (q *PostgresJobQueue) VerifyLease(ctx context.Context, trackID ids.TrackId, fence domain.ClaimNumber) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	var held bool
	if err := q.pool.QueryRow(ctx, verifyLeaseSQL, trackID.UUID(), int(fence)).Scan(&held); err != nil {
		return storeError("verify acquisition lease", err)
	}
	if !held {
		return fmt.Errorf("verify acquisition lease for track %s: %w", trackID, domain.ErrLeaseLost)
	}
	return nil
}

func (q *PostgresJobQueue) Heartbeat(ctx context.Context, trackID ids.TrackId, fence domain.ClaimNumber, lease time.Duration) error {
	return q.execFenced(ctx, trackID, "heartbeat", heartbeatJobSQL, trackID.UUID(), int(fence), lease.Seconds())
}

const releaseJobSQL = `
UPDATE download_jobs j
SET lease_until = NULL, available_at = now() + make_interval(secs => $3)
FROM (SELECT id FROM library_track_acquisition WHERE id = $1 FOR UPDATE) t
WHERE j.track_id = t.id AND j.attempts = $2`

func (q *PostgresJobQueue) Release(ctx context.Context, trackID ids.TrackId, fence domain.ClaimNumber, delay time.Duration) error {
	return q.execFenced(ctx, trackID, "release", releaseJobSQL, trackID.UUID(), int(fence), delay.Seconds())
}

const settleJobSQL = `
UPDATE download_jobs j
SET lease_until = NULL,
	needs_pending = false,
	available_at = CASE
		WHEN t.acquisition_status = ANY($3) THEN COALESCE(j.available_at, now())
	END,
	job_kind = CASE
		WHEN t.acquisition_status = ANY($3) THEN j.job_kind
		ELSE 'acquire'
	END
FROM (SELECT id, acquisition_status FROM library_track_acquisition WHERE id = $1 FOR UPDATE) t
WHERE j.track_id = t.id AND j.attempts = $2`

func (q *PostgresJobQueue) Settle(ctx context.Context, trackID ids.TrackId, fence domain.ClaimNumber) error {
	return q.execFenced(ctx, trackID, "settle", settleJobSQL, trackID.UUID(), int(fence), domain.StatusWires(q.requeuer.Claimable()))
}
