package persistence

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/correlation"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const failedFlipRetryDelay = 5 * time.Second

type jobLeases struct {
	pool     *pgxpool.Pool
	requeuer ports.RequeueRules
}

const (
	claimableParam = 2
	retryableParam = 3
)

func claimableJobSQL(claimable, retryable int) string {
	return fmt.Sprintf(`(t.acquisition_status = ANY($%d) OR j.job_kind = 'replace' OR (t.acquisition_status = ANY($%d) AND j.needs_pending))`, claimable, retryable)
}

func (q *jobLeases) claimableArgs() []any {
	return []any{core.StatusWires(q.requeuer.Claimable()), core.StatusWires(q.requeuer.Retryable())}
}

var pendingDepthSQL = `
SELECT count(*),
	COALESCE(EXTRACT(EPOCH FROM now() - min(j.available_at) FILTER (WHERE j.available_at <= now())), 0)::float8
FROM download_jobs j JOIN library_track_acquisition t ON t.id = j.track_id
WHERE j.available_at IS NOT NULL
	AND ` + claimableJobSQL(1, 2) + `
	AND (j.lease_until IS NULL OR j.lease_until < now())`

func (q *jobLeases) PendingDepth(ctx context.Context) (int, time.Duration, error) {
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

func (q *jobLeases) Claim(ctx context.Context, lease time.Duration) (core.Job, error) {
	return q.claim(ctx, claimJobSQL, lease)
}

func (q *jobLeases) ClaimUpgrade(ctx context.Context, lease time.Duration) (core.Job, error) {
	return q.claim(ctx, claimUpgradeJobSQL, lease)
}

func (q *jobLeases) claim(ctx context.Context, sql string, lease time.Duration) (core.Job, error) {
	txCtx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	var job core.Job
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
		flipErr = requeueTracks(txCtx, tx, q.requeuer, []ids.TrackId{claimed.TrackID})
		return flipErr
	})
	if flipErr != nil {
		return core.Job{}, errors.Join(storeError("claim acquisition job", err), q.postponeUnclaimed(ctx, job))
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return core.Job{}, core.ErrNoJobAvailable
	}
	if err != nil {
		return core.Job{}, storeError("claim acquisition job", err)
	}
	return job, nil
}

const postponeUnclaimedJobSQL = `
UPDATE download_jobs j
SET available_at = now() + make_interval(secs => $3)
FROM (SELECT id FROM library_track_acquisition WHERE id = $1 FOR UPDATE) t
WHERE j.track_id = t.id AND j.attempts = $2 AND (j.lease_until IS NULL OR j.lease_until < now())`

func (q *jobLeases) postponeUnclaimed(ctx context.Context, rolledBack core.Job) error {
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

func scanClaimedJob(row pgx.Row) (core.Job, bool, error) {
	var c claimRow
	if err := row.Scan(&c.trackID, &c.userID, &c.kind, &c.attempts, &c.run, &c.waited, &c.corrID, &c.needsPending); err != nil {
		return core.Job{}, false, fmt.Errorf("scan track claim: %w", err)
	}
	return core.Job{
		TrackID: ids.TrackIdFromUUID(c.trackID), UserID: ids.NewUserId(c.userID), Kind: core.JobKind(c.kind), Run: c.run,
		ClaimNumber: core.ClaimNumber(c.attempts), Waited: time.Duration(c.waited * float64(time.Second)),
		CorrelationID: storedCorrelationID(c.corrID),
	}, c.needsPending, nil
}

func storedCorrelationID(stored *string) correlation.ID {
	if stored == nil {
		return ""
	}
	return correlation.Lenient(*stored)
}

type claimedUpdate struct{ op, sql string }

func (q *jobLeases) execUnderClaim(ctx context.Context, trackID ids.TrackId, update claimedUpdate, args ...any) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	tag, err := q.pool.Exec(ctx, update.sql, args...)
	if err != nil {
		return storeError(update.op+" acquisition job", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%s acquisition job for track %s: %w", update.op, trackID, core.ErrLeaseLost)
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

func (q *jobLeases) VerifyLease(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber) error {
	ctx, cancel := context.WithTimeout(ctx, dbCallTimeout)
	defer cancel()

	var held bool
	if err := q.pool.QueryRow(ctx, verifyLeaseSQL, trackID.UUID(), int(claimNumber)).Scan(&held); err != nil {
		return storeError("verify acquisition lease", err)
	}
	if !held {
		return fmt.Errorf("verify acquisition lease for track %s: %w", trackID, core.ErrLeaseLost)
	}
	return nil
}

func (q *jobLeases) Heartbeat(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, lease time.Duration) error {
	return q.execUnderClaim(ctx, trackID, claimedUpdate{op: "heartbeat", sql: heartbeatJobSQL}, trackID.UUID(), int(claimNumber), lease.Seconds())
}

const releaseJobSQL = `
UPDATE download_jobs j
SET lease_until = NULL, available_at = now() + make_interval(secs => $3)
FROM (SELECT id FROM library_track_acquisition WHERE id = $1 FOR UPDATE) t
WHERE j.track_id = t.id AND j.attempts = $2`

func (q *jobLeases) Release(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber, delay time.Duration) error {
	return q.execUnderClaim(ctx, trackID, claimedUpdate{op: "release", sql: releaseJobSQL}, trackID.UUID(), int(claimNumber), delay.Seconds())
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

func (q *jobLeases) Settle(ctx context.Context, trackID ids.TrackId, claimNumber core.ClaimNumber) error {
	return q.execUnderClaim(ctx, trackID, claimedUpdate{op: "settle", sql: settleJobSQL}, trackID.UUID(), int(claimNumber), core.StatusWires(q.requeuer.Claimable()))
}
