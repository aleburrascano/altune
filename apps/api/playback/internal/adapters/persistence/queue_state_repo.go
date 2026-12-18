package persistence

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/ids"
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var _ ports.QueueStateRepository = (*PostgresQueueStateRepository)(nil)

const (
	defaultQueueStateOpTimeout = 3 * time.Second
	erasureSaveGrace           = defaultQueueStateOpTimeout
	tombstoneReapAge           = 15 * time.Minute
)

type corruptStoredStateError struct {
	cause error
}

func (e *corruptStoredStateError) Error() string {
	return fmt.Sprintf("corrupt stored queue state: %v", e.cause)
}

func (e *corruptStoredStateError) Is(target error) bool {
	return target == domain.ErrCorruptStoredState
}

type QueueStateDB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type PostgresQueueStateRepository struct {
	pool    QueueStateDB
	metrics ports.QueueStateMetrics
	now     clock.Func
}

func NewPostgresQueueStateRepository(pool QueueStateDB, metrics ports.QueueStateMetrics, now clock.Func) (*PostgresQueueStateRepository, error) {
	switch {
	case pool == nil:
		return nil, fmt.Errorf("NewPostgresQueueStateRepository: the database: %w", domain.ErrCollaboratorRequired)
	case metrics == nil:
		return nil, fmt.Errorf("NewPostgresQueueStateRepository: the metrics: %w", domain.ErrCollaboratorRequired)
	case now == nil:
		return nil, fmt.Errorf("NewPostgresQueueStateRepository: the clock: %w", domain.ErrCollaboratorRequired)
	}
	return &PostgresQueueStateRepository{pool: pool, metrics: metrics, now: now}, nil
}

func (r *PostgresQueueStateRepository) recordTimeout(parent context.Context, err error) {
	if errors.Is(err, context.DeadlineExceeded) && parent.Err() == nil {
		r.metrics.QueueStateOpTimedOut()
	}
}

func (r *PostgresQueueStateRepository) runOp(ctx context.Context, run func(opCtx context.Context) error) error {
	opCtx, cancel := context.WithTimeout(ctx, defaultQueueStateOpTimeout)
	defer cancel()

	err := run(opCtx)
	r.recordTimeout(ctx, err)
	switch {
	case err == nil, errors.Is(err, context.Canceled):
		return err
	case database.IsTransient(err):
		if !errors.Is(err, context.DeadlineExceeded) {
			r.metrics.QueueStateOpFailedTransient()
		}
		return fmt.Errorf("%w: %w", domain.ErrQueueStateUnavailable, err)
	}
	return fmt.Errorf("%w: %w", domain.ErrQueueStateStorage, err)
}

func (r *PostgresQueueStateRepository) Upsert(ctx context.Context, state *domain.QueueState) error {
	if err := state.Validate(); err != nil {
		return fmt.Errorf("refuse invalid queue state: %w", err)
	}

	var tag pgconn.CommandTag
	err := r.runOp(ctx, func(opCtx context.Context) error {
		var err error
		tag, err = r.pool.Exec(opCtx,
			`INSERT INTO playback_queue_state (user_id, track_ids, current_idx, position_ms, shuffled, repeat_mode, source_id, natural_order, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, clock_timestamp() - $9::bigint * interval '1 microsecond')
		 ON CONFLICT (user_id) DO UPDATE SET
		   track_ids = CASE WHEN playback_queue_state.track_ids = EXCLUDED.track_ids
		     THEN playback_queue_state.track_ids ELSE EXCLUDED.track_ids END,
		   current_idx = EXCLUDED.current_idx,
		   position_ms = EXCLUDED.position_ms,
		   shuffled = EXCLUDED.shuffled,
		   repeat_mode = EXCLUDED.repeat_mode,
		   source_id = EXCLUDED.source_id,
		   natural_order = CASE WHEN playback_queue_state.natural_order = EXCLUDED.natural_order
		     THEN playback_queue_state.natural_order ELSE EXCLUDED.natural_order END,
		   updated_at = EXCLUDED.updated_at,
		   erased_at = NULL
		 WHERE playback_queue_state.updated_at <= EXCLUDED.updated_at
		   AND (playback_queue_state.erased_at IS NULL
		     OR playback_queue_state.erased_at + $10::bigint * interval '1 microsecond' < EXCLUDED.updated_at)`,
			state.UserId.UUID(),
			trackIDStrings(state.TrackIds),
			state.CurrentIdx,
			state.PositionMs,
			state.Shuffled,
			state.RepeatMode.String(),
			storedSourceId(state.SourceId),
			trackIDStrings(state.NaturalOrder),
			handlingAge{stampedAt: state.UpdatedAt, now: r.now},
			erasureSaveGrace.Microseconds(),
		)
		if err != nil {
			return fmt.Errorf("upsert queue state: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		r.metrics.QueueStateStaleWrite()
		return domain.ErrStaleQueueWrite
	}
	return nil
}

const storedTrackIdMatches = `regexp_replace(lower(q.track_ids[$2::int + 1]), '^urn:uuid:|[{}-]', '', 'g') = replace($5::text, '-', '')`

func (r *PostgresQueueStateRepository) UpdatePosition(ctx context.Context, position *domain.QueuePosition) error {
	if err := position.Validate(); err != nil {
		return fmt.Errorf("refuse invalid queue position: %w", err)
	}

	var applied, matched bool
	err := r.runOp(ctx, func(opCtx context.Context) error {
		err := r.pool.QueryRow(opCtx,
			`WITH handled AS (
		   SELECT statement_timestamp() - $4::bigint * interval '1 microsecond' AS at
		 ), q AS (
		   SELECT user_id, track_ids, updated_at
		   FROM playback_queue_state
		   WHERE user_id = $1
		   FOR UPDATE
		 ), updated AS (
		   UPDATE playback_queue_state
		   SET current_idx = $2, position_ms = $3, updated_at = handled.at
		   FROM handled, q
		   WHERE playback_queue_state.user_id = q.user_id
		     AND `+storedTrackIdMatches+`
		     AND q.updated_at <= handled.at
		   RETURNING 1
		 )
		 SELECT EXISTS (SELECT 1 FROM updated),
		        EXISTS (SELECT 1 FROM q WHERE `+storedTrackIdMatches+`)`,
			position.UserId.UUID(),
			position.CurrentIdx,
			position.PositionMs,
			handlingAge{stampedAt: position.UpdatedAt, now: r.now},
			string(position.CurrentTrackId),
		).Scan(&applied, &matched)
		if err != nil {
			return fmt.Errorf("update queue position: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	switch {
	case applied:
		return nil
	case matched:
		r.metrics.QueueStateStaleWrite()
		return domain.ErrStaleQueueWrite
	default:
		r.metrics.QueueStateStaleWrite()
		return domain.ErrQueuePositionMismatch
	}
}

type handlingAge struct {
	stampedAt time.Time
	now       clock.Func
}

func (a handlingAge) Value() (driver.Value, error) {
	age := a.now().Sub(a.stampedAt)
	if age < 0 {
		age = 0
	}
	return age.Microseconds(), nil
}

func (r *PostgresQueueStateRepository) GetForUser(
	ctx context.Context,
	userId ids.UserId,
) (*domain.QueueState, error) {
	var row scannedRow
	err := r.runOp(ctx, func(opCtx context.Context) error {
		err := r.pool.QueryRow(opCtx,
			`SELECT track_ids, current_idx, position_ms, shuffled, repeat_mode, source_id, natural_order, updated_at
		 FROM playback_queue_state
		 WHERE user_id = $1 AND erased_at IS NULL`,
			userId.UUID(),
		).Scan(&row.trackIds, &row.currentIdx, &row.positionMs, &row.shuffled, &row.repeatMode, &row.sourceId, &row.naturalOrder, &row.updatedAt)
		if err != nil {
			return fmt.Errorf("read queue state: %w", err)
		}
		return nil
	})

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrQueueStateNotFound
	}
	if err != nil {
		return nil, err
	}

	state, err := hydrate(userId, row)
	if errors.Is(err, domain.ErrCorruptStoredState) {
		r.metrics.CorruptStoredState()
	}
	return state, err
}

func (r *PostgresQueueStateRepository) EraseForUser(ctx context.Context, userId ids.UserId) error {
	return r.EraseForUsers(ctx, []ids.UserId{userId})
}

func (r *PostgresQueueStateRepository) EraseForUsers(ctx context.Context, userIds []ids.UserId) error {
	if len(userIds) == 0 {
		return nil
	}
	owners := make([]uuid.UUID, len(userIds))
	for i, id := range userIds {
		owners[i] = id.UUID()
	}
	return r.runOp(ctx, func(opCtx context.Context) error {
		_, err := r.pool.Exec(opCtx,
			`WITH reaped AS (
		   DELETE FROM playback_queue_state
		   WHERE user_id <> ALL($1::uuid[])
		     AND erased_at < clock_timestamp() - $2::bigint * interval '1 second'
		 )
		 INSERT INTO playback_queue_state (user_id, updated_at, erased_at)
		 SELECT owner, clock_timestamp(), clock_timestamp()
		 FROM (SELECT DISTINCT unnest($1::uuid[]) AS owner) owners
		 ON CONFLICT (user_id) DO UPDATE SET
		   track_ids = '{}',
		   natural_order = '{}',
		   source_id = NULL,
		   current_idx = 0,
		   position_ms = 0,
		   shuffled = FALSE,
		   repeat_mode = $3,
		   updated_at = EXCLUDED.updated_at,
		   erased_at = EXCLUDED.erased_at`,
			owners,
			int64(tombstoneReapAge.Seconds()),
			domain.RepeatOff.String(),
		)
		if err != nil {
			return fmt.Errorf("erase queue state: %w", err)
		}
		return nil
	})
}

func (r *PostgresQueueStateRepository) ReapErasedStates(ctx context.Context) (int64, error) {
	var reaped int64
	err := r.runOp(ctx, func(opCtx context.Context) error {
		tag, err := r.pool.Exec(opCtx,
			`DELETE FROM playback_queue_state
		 WHERE erased_at < clock_timestamp() - $1::bigint * interval '1 second'`,
			int64(tombstoneReapAge.Seconds()))
		reaped = tag.RowsAffected()
		if err != nil {
			return fmt.Errorf("reap erased queue states: %w", err)
		}
		return nil
	})
	return reaped, err
}

var _ ports.DeletedUserDataLister = (*PostgresDeletedIdentityRepository)(nil)

const DefaultOwnerScanPageTimeout = 5 * time.Second

type DeletedUserDataDB interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type PostgresDeletedIdentityRepository struct {
	pool DeletedUserDataDB
}

func NewPostgresDeletedIdentityRepository(pool DeletedUserDataDB) (*PostgresDeletedIdentityRepository, error) {
	if pool == nil {
		return nil, fmt.Errorf("NewPostgresDeletedIdentityRepository: the database: %w", domain.ErrCollaboratorRequired)
	}
	return &PostgresDeletedIdentityRepository{pool: pool}, nil
}

const listOwnersWithoutIdentityOp = "list owners without identity"

const ownersWithoutIdentitySQL = `
	WITH page AS (
	  SELECT q.user_id
	  FROM playback_queue_state q
	  WHERE q.user_id > $1
	    AND q.erased_at IS NULL
	  ORDER BY q.user_id
	  LIMIT $2
	)
	SELECT p.user_id, u.id IS NULL AS orphaned
	FROM page p
	LEFT JOIN LATERAL (SELECT a.id FROM auth_user_ids a WHERE a.id = p.user_id) u ON true
	WHERE EXISTS (SELECT 1 FROM auth_user_ids)
	ORDER BY p.user_id`

func (r *PostgresDeletedIdentityRepository) ListOwnersWithoutIdentity(ctx context.Context, after ids.UserId, window int) (ports.OwnerScanPage, error) {
	ctx, cancel := context.WithTimeout(ctx, DefaultOwnerScanPageTimeout)
	defer cancel()

	rows, err := r.pool.Query(ctx, ownersWithoutIdentitySQL, after.UUID(), window)
	if err != nil {
		return ports.OwnerScanPage{}, database.WrapUnreadable(listOwnersWithoutIdentityOp, domain.ErrIdentityStoreUnavailable, err)
	}
	owners, err := pgx.CollectRows(rows, pgx.RowToStructByName[queueStateOwner])
	if err != nil {
		return ports.OwnerScanPage{}, database.WrapUnreadable(listOwnersWithoutIdentityOp, domain.ErrIdentityStoreUnavailable, err)
	}
	return ownerPage(owners, after, window), nil
}

type queueStateOwner struct {
	UserID   uuid.UUID
	Orphaned bool
}

func ownerPage(owners []queueStateOwner, after ids.UserId, window int) ports.OwnerScanPage {
	page := ports.OwnerScanPage{Next: after, Done: len(owners) < window}
	for _, owner := range owners {
		page.Next = ids.NewUserId(owner.UserID)
		if owner.Orphaned {
			page.Orphaned = append(page.Orphaned, page.Next)
		}
	}
	return page
}

func storedSourceId(id domain.SourceID) *string {
	if id == "" {
		return nil
	}
	s := string(id)
	return &s
}

func sourceIdFromStored(stored *string) string {
	if stored == nil {
		return ""
	}
	return *stored
}

type scannedRow struct {
	trackIds     []string
	currentIdx   int
	positionMs   int64
	shuffled     bool
	repeatMode   string
	sourceId     *string
	naturalOrder []string
	updatedAt    time.Time
}

func hydrate(userId ids.UserId, row scannedRow) (*domain.QueueState, error) {
	rm, err := domain.ParseRepeatMode(row.repeatMode)
	if err != nil {
		return nil, &corruptStoredStateError{cause: err}
	}

	state, err := domain.RehydrateQueueState(domain.QueueStateInput{
		UserId:       userId,
		TrackIds:     trackIDsOf(row.trackIds),
		CurrentIdx:   row.currentIdx,
		PositionMs:   row.positionMs,
		Shuffled:     row.shuffled,
		RepeatMode:   rm,
		SourceId:     domain.SourceID(sourceIdFromStored(row.sourceId)),
		NaturalOrder: trackIDsOf(row.naturalOrder),
	}, row.updatedAt)
	if err != nil {
		return nil, &corruptStoredStateError{cause: err}
	}
	return state, nil
}

func trackIDStrings(in []domain.TrackID) []string {
	out := make([]string, len(in))
	for i, id := range in {
		out[i] = string(id)
	}
	return out
}

func trackIDsOf(in []string) []domain.TrackID {
	if in == nil {
		return nil
	}
	out := make([]domain.TrackID, len(in))
	for i, id := range in {
		out[i] = domain.TrackID(id)
	}
	return out
}
