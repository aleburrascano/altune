package persistence_test

import (
	"altune/api/playback/internal/adapters/persistence"
	"altune/api/playback/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	sharedids "altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type startSignalDB struct {
	persistence.QueueStateDB
	started chan struct{}
	once    sync.Once
}

func newStartSignalDB(db persistence.QueueStateDB) *startSignalDB {
	return &startSignalDB{QueueStateDB: db, started: make(chan struct{})}
}

func (d *startSignalDB) signal() { d.once.Do(func() { close(d.started) }) }

func (d *startSignalDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	d.signal()
	tag, err := d.QueueStateDB.Exec(ctx, sql, args...)
	return tag, errtest.Surface(err)
}

func (d *startSignalDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	d.signal()
	return d.QueueStateDB.QueryRow(ctx, sql, args...)
}

func awaitWriteStarted(t *testing.T, d *startSignalDB) {
	t.Helper()
	timingtest.Until(t, 10*time.Second, "the delayed write to reach its connection pool", func() bool {
		select {
		case <-d.started:
			return true
		default:
			return false
		}
	})
}

func awaitErasureOlderThan(t *testing.T, ctx context.Context, q persistence.QueueStateDB, userId sharedids.UserId, age time.Duration) {
	t.Helper()
	timingtest.Until(t, age+10*time.Second, "the erasure to age past the grace", func() bool {
		var older bool
		err := q.QueryRow(ctx,
			`SELECT COALESCE(clock_timestamp() > erased_at + $2::bigint * interval '1 microsecond', false)
			   FROM playback_queue_state WHERE user_id = $1`, userId.UUID(), age.Microseconds()).Scan(&older)
		return err == nil && older
	})
}

func singleConnPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(dbtest.DatabaseURL(t))
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func dropQueueStateOnCleanup(t *testing.T, pool *pgxpool.Pool, userId sharedids.UserId) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t),
			`DELETE FROM playback_queue_state WHERE user_id = $1`, userId.UUID())
	})
}

func stateAt(userId sharedids.UserId, positionMs int64, at time.Time) *domain.QueueState {
	return &domain.QueueState{
		UserId:       userId,
		TrackIds:     []domain.TrackID{},
		NaturalOrder: []domain.TrackID{},
		PositionMs:   positionMs,
		RepeatMode:   domain.RepeatOff,
		UpdatedAt:    at,
	}
}

func TestDeleteForUser_ErasesPersistedRow(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	dropQueueStateOnCleanup(t, pool, userId)

	if err := repo.Upsert(ctx, stateAt(userId, 42000, clock.Now().UTC())); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	if got, err := repo.GetForUser(ctx, userId); err != nil || got == nil {
		t.Fatalf("precondition: state must exist before deletion (got=%v err=%v)", got, err)
	}

	if err := repo.DeleteForUser(ctx, userId); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}

	got, err := repo.GetForUser(ctx, userId)
	if !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser after delete: err = %v, want ErrQueueStateNotFound", err)
	}
	if got != nil {
		t.Fatalf("row survived DeleteForUser: %+v", got)
	}
}

func TestDeleteForUser_MissingRowIsNotAnError(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)

	if err := repo.DeleteForUser(t.Context(), sharedids.NewUserId(sharedids.Real())); err != nil {
		t.Fatalf("deleting a user with no stored state must be a no-op, got: %v", err)
	}
}

func TestUpsert_OlderSnapshotDoesNotClobberNewer(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	dropQueueStateOnCleanup(t, pool, userId)

	now := clock.Now().UTC()
	newer := stateAt(userId, 65000, now)
	older := stateAt(userId, 60000, now.Add(-5*time.Second))

	if err := repo.Upsert(ctx, newer); err != nil {
		t.Fatalf("Upsert(newer): %v", err)
	}
	if err := repo.Upsert(ctx, older); !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert(older) = %v, want ErrStaleQueueWrite; a rejected write must not report success", err)
	}

	got, err := repo.GetForUser(ctx, userId)
	if err != nil {
		t.Fatalf("GetForUser: %v", err)
	}
	if got == nil {
		t.Fatal("GetForUser returned nil after upsert")
	}
	if got.PositionMs != 65000 {
		t.Fatalf("position_ms = %d, want 65000; a delayed older save reverted the newer snapshot", got.PositionMs)
	}
}

func TestUpsert_NewerSnapshotStillApplies(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	dropQueueStateOnCleanup(t, pool, userId)

	now := clock.Now().UTC()
	if err := repo.Upsert(ctx, stateAt(userId, 60000, now.Add(-5*time.Second))); err != nil {
		t.Fatalf("Upsert(older): %v", err)
	}
	if err := repo.Upsert(ctx, stateAt(userId, 65000, now)); err != nil {
		t.Fatalf("Upsert(newer): %v", err)
	}

	got, err := repo.GetForUser(ctx, userId)
	if err != nil {
		t.Fatalf("GetForUser: %v", err)
	}
	if got == nil {
		t.Fatal("GetForUser returned nil after upsert")
	}
	if got.PositionMs != 65000 {
		t.Fatalf("position_ms = %d, want 65000; the newer snapshot did not apply", got.PositionMs)
	}
}

func TestUpsert_FastInstanceClockDoesNotRejectLaterSave(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	dropQueueStateOnCleanup(t, pool, userId)

	fastInstance := stateAt(userId, 60000, clock.Now().UTC().Add(10*time.Second))
	if err := repo.Upsert(ctx, fastInstance); err != nil {
		t.Fatalf("Upsert(A, fast clock): %v", err)
	}
	accurateInstance := stateAt(userId, 65000, clock.Now())
	if err := repo.Upsert(ctx, accurateInstance); err != nil {
		t.Fatalf("Upsert(B, handled after A) = %v, want nil; a skewed instance clock rejected the newer save", err)
	}

	got, err := repo.GetForUser(ctx, userId)
	if err != nil {
		t.Fatalf("GetForUser: %v", err)
	}
	if got == nil || got.PositionMs != 65000 {
		t.Fatalf("stored state = %+v, want position_ms 65000; the older save won", got)
	}
}

const delayedInPool = time.Hour

func TestUpsert_SaveDelayedInPoolIsStillStale(t *testing.T) {
	dbtest.RequireIntegration(t)
	wide := dbtest.Pool(t)
	narrow := singleConnPool(t)

	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	dropQueueStateOnCleanup(t, wide, userId)

	held, err := narrow.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}

	olderAt := time.Date(2026, time.November, 26, 12, 0, 0, 0, time.UTC)
	olderClock := clocktest.NewManual(olderAt)
	older := stateAt(userId, 60000, olderAt)
	done := make(chan error, 1)
	delayed := newStartSignalDB(narrow)
	go func() {
		done <- persistence.NewPostgresQueueStateRepository(delayed, silentQueueStateMetrics{}, olderClock.Func()).Upsert(ctx, older)
	}()

	awaitWriteStarted(t, delayed)
	olderClock.Advance(delayedInPool)
	newerAt := olderAt.Add(time.Millisecond)
	newerClock := clocktest.NewManual(newerAt)
	newerErr := persistence.NewPostgresQueueStateRepository(wide, silentQueueStateMetrics{}, newerClock.Func()).Upsert(ctx, stateAt(userId, 65000, newerAt))
	held.Release()
	if newerErr != nil {
		t.Fatalf("Upsert(newer): %v", newerErr)
	}

	if err := <-done; !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert(older, delayed in pool) = %v, want ErrStaleQueueWrite", err)
	}
	got, err := persistence.NewPostgresQueueStateRepository(wide, silentQueueStateMetrics{}, clock.Now).GetForUser(ctx, userId)
	if err != nil {
		t.Fatalf("GetForUser: %v", err)
	}
	if got == nil || got.PositionMs != 65000 {
		t.Fatalf("stored state = %+v, want position_ms 65000; the delayed older save clobbered the newer one", got)
	}
}

func TestUpsert_SaveDelayedPastAnErasureDoesNotResurrectIt(t *testing.T) {
	dbtest.RequireIntegration(t)
	wide := dbtest.Pool(t)
	narrow := singleConnPool(t)

	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	dropQueueStateOnCleanup(t, wide, userId)

	if err := persistence.NewPostgresQueueStateRepository(wide, silentQueueStateMetrics{}, clock.Now).Upsert(ctx, stateAt(userId, 60000, clock.Now())); err != nil {
		t.Fatalf("Upsert(the queue the user then erases): %v", err)
	}
	held, err := narrow.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}

	inFlight := stateAt(userId, 65000, clock.Now())
	done := make(chan error, 1)
	delayed := newStartSignalDB(narrow)
	go func() {
		done <- persistence.NewPostgresQueueStateRepository(delayed, silentQueueStateMetrics{}, clock.Now).Upsert(ctx, inFlight)
	}()

	awaitWriteStarted(t, delayed)
	forgetErr := persistence.NewPostgresQueueStateRepository(wide, silentQueueStateMetrics{}, clock.Now).DeleteForUser(ctx, userId)
	held.Release()
	if forgetErr != nil {
		t.Fatalf("DeleteForUser: %v", forgetErr)
	}

	if err := <-done; !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert(handled before the erasure, executed after it) = %v, want ErrStaleQueueWrite", err)
	}
	got, err := persistence.NewPostgresQueueStateRepository(wide, silentQueueStateMetrics{}, clock.Now).GetForUser(ctx, userId)
	if !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser: err = %v, want ErrQueueStateNotFound", err)
	}
	if got != nil {
		t.Fatalf("erased queue state came back: %+v; a save handled before the erasure recreated the row", got)
	}
}

func TestUpsert_SaveBlockedOnTheErasureLockDoesNotResurrectIt(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	dropQueueStateOnCleanup(t, pool, userId)

	if err := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now).Upsert(ctx, stateAt(userId, 60000, clock.Now())); err != nil {
		t.Fatalf("Upsert(the queue the user then erases): %v", err)
	}
	inFlight := stateAt(userId, 65000, clock.Now())

	erasure := dbtest.TxOn(t.Context(), t, pool)
	erasingRepo := persistence.NewPostgresQueueStateRepository(erasure, silentQueueStateMetrics{}, clock.Now)
	if err := erasingRepo.DeleteForUser(ctx, userId); err != nil {
		t.Fatalf("DeleteForUser(holding the row): %v", err)
	}

	done := make(chan error, 1)
	go func() {
		done <- persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now).Upsert(ctx, inFlight)
	}()
	awaitBlockedQueueWriter(t, ctx, pool, 0)

	if err := erasure.Commit(ctx); err != nil {
		t.Fatalf("commit the erasure: %v", err)
	}

	if err := <-done; !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert(blocked on the erasure's lock) = %v, want ErrStaleQueueWrite", err)
	}
	got, err := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now).GetForUser(ctx, userId)
	if !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser: err = %v, want ErrQueueStateNotFound", err)
	}
	if got != nil {
		t.Fatalf("erased queue state came back: %+v; the save that waited out the erasure recreated it", got)
	}
}

func TestDeleteForUser_ReapsRowsErasedPastTheFenceWindow(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	ctx := t.Context()
	longErased, erasingNow := sharedids.NewUserId(sharedids.Real()), sharedids.NewUserId(sharedids.Real())
	dropQueueStateOnCleanup(t, pool, longErased)
	dropQueueStateOnCleanup(t, pool, erasingNow)

	_, err := pool.Exec(ctx,
		`INSERT INTO playback_queue_state (user_id, updated_at, erased_at)
		 VALUES ($1, clock_timestamp(), clock_timestamp() - $2::bigint * interval '1 second')`,
		longErased.UUID(), int64(erasureFenceWindow.Seconds())+60)
	if err != nil {
		t.Fatalf("seed a long-erased row: %v", err)
	}

	if err := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now).DeleteForUser(ctx, erasingNow); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}

	var remaining int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM playback_queue_state WHERE user_id = $1`,
		longErased.UUID()).Scan(&remaining); err != nil {
		t.Fatalf("count erased rows: %v", err)
	}
	if remaining != 0 {
		t.Fatalf("long-erased row survived (%d rows); erased rows grow without bound", remaining)
	}
}

func TestUpsert_SaveHandledAfterAnErasureStillApplies(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())

	dropQueueStateOnCleanup(t, pool, userId)

	if err := repo.Upsert(ctx, stateAt(userId, 60000, clock.Now())); err != nil {
		t.Fatalf("Upsert(before the erasure): %v", err)
	}
	if err := repo.DeleteForUser(ctx, userId); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}
	awaitErasureOlderThan(t, ctx, pool, userId, defaultQueueStateOpTimeout)

	if err := repo.Upsert(ctx, stateAt(userId, 1000, clock.Now())); err != nil {
		t.Fatalf("Upsert(handled after the erasure) = %v, want nil; erasure is not a lockout", err)
	}

	got, err := repo.GetForUser(ctx, userId)
	if err != nil {
		t.Fatalf("GetForUser: %v", err)
	}
	if got == nil || got.PositionMs != 1000 {
		t.Fatalf("stored state = %+v, want position_ms 1000; the post-erasure save did not apply", got)
	}
}

func TestUpdatePosition_DelayedPastAnErasureDoesNotRecreateTheRow(t *testing.T) {
	dbtest.RequireIntegration(t)
	wide := dbtest.Pool(t)
	narrow := singleConnPool(t)

	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	dropQueueStateOnCleanup(t, wide, userId)

	seeded := stateAt(userId, 60000, clock.Now())
	seeded.TrackIds = []domain.TrackID{trk("track-a")}
	seeded.NaturalOrder = []domain.TrackID{trk("track-a")}
	if err := persistence.NewPostgresQueueStateRepository(wide, silentQueueStateMetrics{}, clock.Now).Upsert(ctx, seeded); err != nil {
		t.Fatalf("Upsert(the queue the user then erases): %v", err)
	}
	position, err := newQueuePosition(domain.QueuePosition{
		UserId: userId, CurrentIdx: 0, CurrentTrackId: trk("track-a"), PositionMs: 65000,
	})
	if err != nil {
		t.Fatalf("NewQueuePosition: %v", err)
	}
	held, err := narrow.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}

	done := make(chan error, 1)
	delayed := newStartSignalDB(narrow)
	go func() {
		done <- persistence.NewPostgresQueueStateRepository(delayed, silentQueueStateMetrics{}, clock.Now).UpdatePosition(ctx, position)
	}()

	awaitWriteStarted(t, delayed)
	forgetErr := persistence.NewPostgresQueueStateRepository(wide, silentQueueStateMetrics{}, clock.Now).DeleteForUser(ctx, userId)
	held.Release()
	if forgetErr != nil {
		t.Fatalf("DeleteForUser: %v", forgetErr)
	}

	if err := <-done; !errors.Is(err, domain.ErrQueuePositionMismatch) {
		t.Fatalf("UpdatePosition(executed after the erasure) = %v, want ErrQueuePositionMismatch", err)
	}
	got, err := persistence.NewPostgresQueueStateRepository(wide, silentQueueStateMetrics{}, clock.Now).GetForUser(ctx, userId)
	if !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser: err = %v, want ErrQueueStateNotFound", err)
	}
	if got != nil {
		t.Fatalf("erased queue state came back: %+v", got)
	}
}

func TestUpsert_NoSourceStoresNullAndReadsBackEmpty(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	dropQueueStateOnCleanup(t, pool, userId)

	if err := repo.Upsert(ctx, stateAt(userId, 1000, clock.Now().UTC())); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	var stored *string
	if err := pool.QueryRow(ctx, `SELECT source_id FROM playback_queue_state WHERE user_id = $1`, userId.UUID()).Scan(&stored); err != nil {
		t.Fatalf("read source_id: %v", err)
	}
	if stored != nil {
		t.Errorf("source_id = %q, want NULL for no source", *stored)
	}
	got, err := repo.GetForUser(ctx, userId)
	if err != nil {
		t.Fatalf("GetForUser: %v", err)
	}
	if got.SourceId != "" {
		t.Errorf("SourceId = %q, want empty", got.SourceId)
	}
}

func TestQueueStateTable_RefusesEmptySourceId(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	userId := sharedids.NewUserId(sharedids.Real())
	dropQueueStateOnCleanup(t, pool, userId)

	_, err := pool.Exec(t.Context(),
		`INSERT INTO playback_queue_state (user_id, source_id) VALUES ($1, '')`, userId.UUID())

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
		t.Fatalf("inserting an empty source_id: err = %v, want a check violation (23514)", err)
	}
}

func TestDeleteForUser_ErasedRowEqualsEmptyQueueState(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	dropQueueStateOnCleanup(t, pool, userId)

	populated := &domain.QueueState{
		UserId:       userId,
		TrackIds:     []domain.TrackID{"a", "b", "c"},
		CurrentIdx:   1,
		PositionMs:   42000,
		Shuffled:     true,
		RepeatMode:   domain.RepeatAll,
		SourceId:     "playlist-1",
		NaturalOrder: []domain.TrackID{"c", "a", "b"},
		UpdatedAt:    clock.Now().UTC(),
	}
	if err := repo.Upsert(ctx, populated); err != nil {
		t.Fatalf("Upsert: %v", err)
	}
	if err := repo.DeleteForUser(ctx, userId); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}

	var got domain.QueueState
	var repeatMode string
	var source *string
	err := pool.QueryRow(ctx,
		`SELECT track_ids, current_idx, position_ms, shuffled, repeat_mode, source_id, natural_order
		 FROM playback_queue_state WHERE user_id = $1`, userId.UUID(),
	).Scan(&got.TrackIds, &got.CurrentIdx, &got.PositionMs, &got.Shuffled,
		&repeatMode, &source, &got.NaturalOrder)
	if err != nil {
		t.Fatalf("read erased row: %v", err)
	}
	if source != nil {
		t.Errorf("an erased row has source_id %q, want NULL", *source)
	}

	want := *emptyQueueState(userId)
	if repeatMode != want.RepeatMode.String() {
		t.Errorf("repeat_mode = %q, want %q", repeatMode, want.RepeatMode.String())
	}
	got.UserId, got.RepeatMode, got.UpdatedAt = want.UserId, want.RepeatMode, want.UpdatedAt
	if !reflect.DeepEqual(got, want) {
		t.Errorf("erased row = %+v, want %+v", got, want)
	}
}

func trackListChunkWrites(t *testing.T, ctx context.Context, tx pgx.Tx) int64 {
	t.Helper()
	var n int64
	if err := tx.QueryRow(ctx,
		`SELECT s.n_tup_ins + s.n_tup_upd + s.n_tup_del
		 FROM pg_class c JOIN pg_stat_xact_all_tables s ON s.relid = c.reltoastrelid
		 WHERE c.oid = 'playback_queue_state'::regclass`,
	).Scan(&n); err != nil {
		t.Fatalf("read this transaction's track-list TOAST writes: %v", err)
	}
	return n
}

func storedQueueChunks(t *testing.T, ctx context.Context, tx pgx.Tx, repo *persistence.PostgresQueueStateRepository, state *domain.QueueState) int64 {
	t.Helper()
	before := trackListChunkWrites(t, ctx, tx)
	if err := repo.Upsert(ctx, state); err != nil {
		t.Fatalf("Upsert(initial): %v", err)
	}
	stored := trackListChunkWrites(t, ctx, tx) - before
	if stored == 0 {
		t.Fatalf("storing a %d-track queue wrote no TOAST chunks; the lists are not stored out of line, so a rewrite could not be seen", len(state.TrackIds))
	}
	return stored
}

func maxLengthQueue(t *testing.T, userId sharedids.UserId, trackIds []domain.TrackID, positionMs int64) *domain.QueueState {
	t.Helper()
	state, err := domain.NewQueueState(domain.QueueStateInput{
		UserId:       userId,
		TrackIds:     trackIds,
		NaturalOrder: trackIds,
		CurrentIdx:   5,
		PositionMs:   positionMs,
		RepeatMode:   domain.RepeatOff,
		SourceId:     "library",
	}, clock.Now())
	if err != nil {
		t.Fatalf("NewQueueState: %v", err)
	}
	return state
}

func trk(name string) domain.TrackID {
	return domain.TrackID(idstest.Named(name).String())
}

func uuidTrackIds(n int) []domain.TrackID {
	trackIds := make([]domain.TrackID, n)
	for i := range trackIds {
		trackIds[i] = domain.TrackID(sharedids.Real().String())
	}
	return trackIds
}

func cleanupUser(t *testing.T, q persistence.QueueStateDB, userId sharedids.UserId) {
	t.Cleanup(func() {
		_, _ = q.Exec(timingtest.CleanupContext(t),
			`DELETE FROM playback_queue_state WHERE user_id = $1`, userId.UUID())
	})
}

func TestUpsert_UnchangedTrackListsAreNotRewritten(t *testing.T) {
	dbtest.RequireIntegration(t)
	ctx := t.Context()
	tx := dbtest.Tx(t)
	repo := persistence.NewPostgresQueueStateRepository(tx, silentQueueStateMetrics{}, clock.Now)
	userId := sharedids.NewUserId(sharedids.Real())
	trackIds := uuidTrackIds(maxQueueLength)
	stored := storedQueueChunks(t, ctx, tx, repo, maxLengthQueue(t, userId, trackIds, 1000))

	before := trackListChunkWrites(t, ctx, tx)
	if err := repo.Upsert(ctx, maxLengthQueue(t, userId, trackIds, 16000)); err != nil {
		t.Fatalf("Upsert(position moved): %v", err)
	}
	rewritten := trackListChunkWrites(t, ctx, tx) - before
	t.Logf("full-state save, unchanged %d-track lists stored in %d TOAST chunks: %d chunks written", maxQueueLength, stored, rewritten)
	if rewritten != 0 {
		t.Fatalf("a save whose track lists did not change wrote %d of their TOAST chunks, want 0; the unchanged arrays were rewritten", rewritten)
	}

	got, err := repo.GetForUser(ctx, userId)
	if err != nil || got == nil {
		t.Fatalf("GetForUser: state=%v err=%v", got, err)
	}
	if got.PositionMs != 16000 || len(got.TrackIds) != maxQueueLength || got.TrackIds[5] != trackIds[5] ||
		len(got.NaturalOrder) != maxQueueLength || got.NaturalOrder[9999] != trackIds[9999] {
		t.Fatalf("stored state after position save is wrong: position=%d tracks=%d natural=%d", got.PositionMs, len(got.TrackIds), len(got.NaturalOrder))
	}
}

func TestUpsert_ChangedTrackListIsStillWritten(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	cleanupUser(t, pool, userId)

	if err := repo.Upsert(ctx, maxLengthQueue(t, userId, uuidTrackIds(maxQueueLength), 1000)); err != nil {
		t.Fatalf("Upsert(initial): %v", err)
	}
	replacement := uuidTrackIds(6)
	if err := repo.Upsert(ctx, maxLengthQueue(t, userId, replacement, 0)); err != nil {
		t.Fatalf("Upsert(replacement): %v", err)
	}

	got, err := repo.GetForUser(ctx, userId)
	if err != nil || got == nil {
		t.Fatalf("GetForUser: state=%v err=%v", got, err)
	}
	if len(got.TrackIds) != len(replacement) || got.TrackIds[5] != replacement[5] || len(got.NaturalOrder) != len(replacement) {
		t.Fatalf("replacement list not stored: tracks=%v natural=%v", got.TrackIds, got.NaturalOrder)
	}
}

func positionAt(t *testing.T, userId sharedids.UserId, idx int, trackId string, positionMs int64, handledAgo time.Duration) *domain.QueuePosition {
	t.Helper()
	p, err := newQueuePosition(domain.QueuePosition{
		UserId: userId, CurrentIdx: idx, CurrentTrackId: domain.TrackID(trackId), PositionMs: positionMs,
	})
	if err != nil {
		t.Fatalf("NewQueuePosition: %v", err)
	}
	p.UpdatedAt = p.UpdatedAt.Add(-handledAgo)
	return p
}

func TestUpdatePosition_WritesOnlyThePosition(t *testing.T) {
	dbtest.RequireIntegration(t)
	ctx := t.Context()
	tx := dbtest.Tx(t)
	repo := persistence.NewPostgresQueueStateRepository(tx, silentQueueStateMetrics{}, clock.Now)
	userId := sharedids.NewUserId(sharedids.Real())
	trackIds := uuidTrackIds(maxQueueLength)
	stored := storedQueueChunks(t, ctx, tx, repo, maxLengthQueue(t, userId, trackIds, 1000))

	before := trackListChunkWrites(t, ctx, tx)
	if err := repo.UpdatePosition(ctx, positionAt(t, userId, 9999, string(trackIds[9999]), 16000, 0)); err != nil {
		t.Fatalf("UpdatePosition: %v", err)
	}
	rewritten := trackListChunkWrites(t, ctx, tx) - before
	t.Logf("position-only save, %d-track queue stored in %d TOAST chunks: %d chunks written", maxQueueLength, stored, rewritten)
	if rewritten != 0 {
		t.Fatalf("a position-only save wrote %d track-list TOAST chunks, want 0; the list was rewritten", rewritten)
	}

	got, err := repo.GetForUser(ctx, userId)
	if err != nil || got == nil {
		t.Fatalf("GetForUser: state=%v err=%v", got, err)
	}
	if got.CurrentIdx != 9999 || got.PositionMs != 16000 {
		t.Fatalf("position not stored: idx=%d position=%d", got.CurrentIdx, got.PositionMs)
	}
	if len(got.TrackIds) != maxQueueLength || got.TrackIds[0] != trackIds[0] ||
		len(got.NaturalOrder) != maxQueueLength || got.SourceId != "library" {
		t.Fatalf("a position-only save disturbed the queue: tracks=%d natural=%d source=%q", len(got.TrackIds), len(got.NaturalOrder), got.SourceId)
	}
}

func TestUpdatePosition_NeverOverwritesANewerFullQueue(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	cleanupUser(t, pool, userId)
	ids := []domain.TrackID{trk("a"), trk("b"), trk("c"), trk("d"), trk("e"), trk("f")}

	if err := repo.Upsert(ctx, maxLengthQueue(t, userId, ids, 65000)); err != nil {
		t.Fatalf("Upsert(newer full save): %v", err)
	}
	err := repo.UpdatePosition(ctx, positionAt(t, userId, 1, string(trk("b")), 1, 5*time.Second))
	if !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("UpdatePosition(handled before the stored save) = %v, want ErrStaleQueueWrite", err)
	}

	got, err := repo.GetForUser(ctx, userId)
	if err != nil || got == nil {
		t.Fatalf("GetForUser: state=%v err=%v", got, err)
	}
	if got.PositionMs != 65000 || got.CurrentIdx != 5 {
		t.Fatalf("a stale position save changed the newer queue: idx=%d position=%d", got.CurrentIdx, got.PositionMs)
	}
}

func TestUpdatePosition_OrdersAgainstFullSavesBothWays(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	cleanupUser(t, pool, userId)
	ids := []domain.TrackID{trk("a"), trk("b"), trk("c"), trk("d"), trk("e"), trk("f")}

	if err := repo.Upsert(ctx, stateAt(userId, 0, clock.Now().Add(-10*time.Second))); err != nil {
		t.Fatalf("Upsert(seed): %v", err)
	}
	delayedFull := maxLengthQueue(t, userId, ids, 1000)
	delayedFull.UpdatedAt = delayedFull.UpdatedAt.Add(-5 * time.Second)
	if err := repo.Upsert(ctx, maxLengthQueue(t, userId, ids, 2000)); err != nil {
		t.Fatalf("Upsert(full): %v", err)
	}
	if err := repo.UpdatePosition(ctx, positionAt(t, userId, 5, string(trk("f")), 30000, 0)); err != nil {
		t.Fatalf("UpdatePosition: %v", err)
	}
	if err := repo.Upsert(ctx, delayedFull); !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert(handled before the position save) = %v, want ErrStaleQueueWrite", err)
	}

	got, err := repo.GetForUser(ctx, userId)
	if err != nil || got == nil || got.PositionMs != 30000 {
		t.Fatalf("stored state = %+v (err %v), want position 30000 from the later position save", got, err)
	}
}

func TestUpdatePosition_DoesNotLandOnADifferentQueue(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	cleanupUser(t, pool, userId)

	if err := repo.UpdatePosition(ctx, positionAt(t, userId, 0, string(trk("a")), 1, 0)); !errors.Is(err, domain.ErrQueuePositionMismatch) {
		t.Fatalf("UpdatePosition with nothing stored = %v, want ErrQueuePositionMismatch", err)
	}
	if got, err := repo.GetForUser(ctx, userId); !errors.Is(err, domain.ErrQueueStateNotFound) || got != nil {
		t.Fatalf("a position-only save created a row: state=%+v err=%v", got, err)
	}

	if err := repo.Upsert(ctx, maxLengthQueue(t, userId, []domain.TrackID{trk("x"), trk("y"), trk("z"), trk("w"), trk("v"), trk("u")}, 4000)); err != nil {
		t.Fatalf("Upsert(replacement queue): %v", err)
	}
	for name, p := range map[string]*domain.QueuePosition{
		"different track at the index": positionAt(t, userId, 1, string(trk("b")), 99000, 0),
		"index past the stored queue":  positionAt(t, userId, 6, string(trk("u")), 99000, 0),
	} {
		if err := repo.UpdatePosition(ctx, p); !errors.Is(err, domain.ErrQueuePositionMismatch) {
			t.Fatalf("%s: UpdatePosition = %v, want ErrQueuePositionMismatch", name, err)
		}
	}

	got, err := repo.GetForUser(ctx, userId)
	if err != nil || got == nil || got.PositionMs != 4000 || got.CurrentIdx != 5 {
		t.Fatalf("stored state = %+v (err %v), want the replacement queue untouched", got, err)
	}
}

func uncommittedFullSave(t *testing.T, ctx context.Context, pool *pgxpool.Pool, state *domain.QueueState) (commit func()) {
	t.Helper()
	tx := dbtest.TxOn(ctx, t, pool)
	if err := persistence.NewPostgresQueueStateRepository(tx, silentQueueStateMetrics{}, clock.Now).Upsert(ctx, state); err != nil {
		t.Fatalf("Upsert(concurrent full save): %v", err)
	}
	return func() {
		if err := tx.Commit(ctx); err != nil {
			t.Errorf("commit the concurrent full save: %v", err)
		}
	}
}

func awaitBlockedQueueWriter(t *testing.T, ctx context.Context, q persistence.QueueStateDB, blockedFor time.Duration) {
	t.Helper()
	timingtest.Until(t, blockedFor+2*time.Second, "a writer to wait on the queue row; the contended write was not reproduced", func() bool {
		var blocked bool
		if err := q.QueryRow(ctx,
			`SELECT EXISTS (
			   SELECT 1 FROM pg_stat_activity
			   WHERE pid <> pg_backend_pid()
			     AND wait_event_type = 'Lock'
			     AND query LIKE '%playback_queue_state%'
			     AND clock_timestamp() - query_start >= $1::bigint * interval '1 microsecond'
			 )`, blockedFor.Microseconds()).Scan(&blocked); err != nil {
			t.Fatalf("read pg_stat_activity: %v", err)
		}
		return blocked
	})
}

func TestUpdatePosition_QueueReplacedDuringItsLockWaitTellsTheClientToResync(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	cleanupUser(t, pool, userId)

	if err := repo.Upsert(ctx, maxLengthQueue(t, userId, []domain.TrackID{trk("a"), trk("b"), trk("c"), trk("d"), trk("e"), trk("f")}, 1000)); err != nil {
		t.Fatalf("Upsert(the queue the position is measured against): %v", err)
	}
	commitReplacement := uncommittedFullSave(t, ctx, pool, maxLengthQueue(t, userId, []domain.TrackID{trk("x"), trk("y"), trk("z"), trk("w"), trk("v"), trk("u")}, 4000))
	measuredOnTheOldQueue := positionAt(t, userId, 1, string(trk("b")), 99000, 0)

	raced := make(chan error, 1)
	go func() { raced <- repo.UpdatePosition(ctx, measuredOnTheOldQueue) }()
	awaitBlockedQueueWriter(t, ctx, pool, 0)
	commitReplacement()

	if err := <-raced; !errors.Is(err, domain.ErrQueuePositionMismatch) {
		t.Fatalf("UpdatePosition that lost its track while waiting on the lock = %v, want ErrQueuePositionMismatch", err)
	}
	got, err := repo.GetForUser(ctx, userId)
	if err != nil || got == nil || got.PositionMs != 4000 || got.CurrentIdx != 5 || got.TrackIds[1] != trk("y") {
		t.Fatalf("stored state = %+v (err %v), want the replacement queue untouched", got, err)
	}
}

func TestUpdatePosition_AppliesOverAFullSaveItWaitedOut(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	cleanupUser(t, pool, userId)
	ids := []domain.TrackID{trk("a"), trk("b"), trk("c"), trk("d"), trk("e"), trk("f")}

	if err := repo.Upsert(ctx, maxLengthQueue(t, userId, ids, 1000)); err != nil {
		t.Fatalf("Upsert(seed): %v", err)
	}
	commitSameQueue := uncommittedFullSave(t, ctx, pool, maxLengthQueue(t, userId, ids, 4000))
	position := positionAt(t, userId, 1, string(trk("b")), 99000, 0)

	raced := make(chan error, 1)
	go func() { raced <- repo.UpdatePosition(ctx, position) }()
	awaitBlockedQueueWriter(t, ctx, pool, 0)
	commitSameQueue()

	if err := <-raced; err != nil {
		t.Fatalf("UpdatePosition over a full save it waited out = %v, want nil", err)
	}
	got, err := repo.GetForUser(ctx, userId)
	if err != nil || got == nil || got.PositionMs != 99000 || got.CurrentIdx != 1 {
		t.Fatalf("stored state = %+v (err %v), want the position that waited out the full save", got, err)
	}
}

func TestUpdatePosition_HandledBeforeTheFullSaveItWaitedOutStaysStale(t *testing.T) {
	dbtest.RequireIntegration(t)
	const (
		handledBeforeTheFullSave = 250 * time.Millisecond
		lockHeldWhileItWaits     = time.Second
	)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	cleanupUser(t, pool, userId)
	ids := []domain.TrackID{trk("a"), trk("b"), trk("c"), trk("d"), trk("e"), trk("f")}

	if err := repo.Upsert(ctx, maxLengthQueue(t, userId, ids, 1000)); err != nil {
		t.Fatalf("Upsert(seed): %v", err)
	}
	commitNewerFull := uncommittedFullSave(t, ctx, pool, maxLengthQueue(t, userId, ids, 4000))
	olderPosition := positionAt(t, userId, 1, string(trk("b")), 99000, handledBeforeTheFullSave)

	raced := make(chan error, 1)
	go func() { raced <- repo.UpdatePosition(ctx, olderPosition) }()
	awaitBlockedQueueWriter(t, ctx, pool, lockHeldWhileItWaits)
	commitNewerFull()

	if err := <-raced; !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("UpdatePosition(handled before the full save it waited out) = %v, want ErrStaleQueueWrite", err)
	}
	got, err := repo.GetForUser(ctx, userId)
	if err != nil || got == nil || got.PositionMs != 4000 || got.CurrentIdx != 5 {
		t.Fatalf("stored state = %+v (err %v), want the newer full save's position 4000 at index 5; the lock wait aged the older position save past it", got, err)
	}
}

func TestUpsert_SaveStampedWithinTheGraceAfterAnErasureIsRefused(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	dropQueueStateOnCleanup(t, pool, userId)

	if err := repo.Upsert(ctx, stateAt(userId, 60000, clock.Now())); err != nil {
		t.Fatalf("Upsert(the queue the user then erases): %v", err)
	}
	handledBeforeErasure := stateAt(userId, 65000, clock.Now())
	if err := repo.DeleteForUser(ctx, userId); err != nil {
		t.Fatalf("DeleteForUser: %v", err)
	}

	if err := repo.Upsert(ctx, handledBeforeErasure); !errors.Is(err, domain.ErrStaleQueueWrite) {
		t.Fatalf("Upsert(stamped within the grace of the erasure) = %v, want ErrStaleQueueWrite", err)
	}
	got, err := repo.GetForUser(ctx, userId)
	if !errors.Is(err, domain.ErrQueueStateNotFound) {
		t.Fatalf("GetForUser: err = %v, want ErrQueueStateNotFound", err)
	}
	if got != nil {
		t.Fatalf("erased queue state came back: %+v; a save inside the grace recreated it", got)
	}
}

func TestReapErasedStates_DropsOnlyTombstonesPastTheFenceWindow(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	ctx := t.Context()
	old, recent := sharedids.NewUserId(sharedids.Real()), sharedids.NewUserId(sharedids.Real())
	dropQueueStateOnCleanup(t, pool, old)
	dropQueueStateOnCleanup(t, pool, recent)
	for id, age := range map[sharedids.UserId]int64{old: int64(erasureFenceWindow.Seconds()) + 60, recent: 60} {
		_, err := pool.Exec(ctx,
			`INSERT INTO playback_queue_state (user_id, updated_at, erased_at)
			 VALUES ($1, clock_timestamp(), clock_timestamp() - $2::bigint * interval '1 second')`,
			id.UUID(), age)
		if err != nil {
			t.Fatalf("seed tombstone: %v", err)
		}
	}

	if _, err := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now).ReapErasedStates(ctx); err != nil {
		t.Fatalf("ReapErasedStates: %v", err)
	}

	count := func(id sharedids.UserId) int {
		var n int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM playback_queue_state WHERE user_id = $1`, id.UUID()).Scan(&n); err != nil {
			t.Fatalf("count: %v", err)
		}
		return n
	}
	if n := count(old); n != 0 {
		t.Errorf("tombstone past the window survived (%d rows)", n)
	}
	if n := count(recent); n != 1 {
		t.Errorf("tombstone inside the window has %d rows, want 1", n)
	}
}

func TestUpdatePosition_MatchesALegacyNonCanonicalStoredId(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresQueueStateRepository(pool, silentQueueStateMetrics{}, clock.Now)
	ctx := t.Context()
	userId := sharedids.NewUserId(sharedids.Real())
	cleanupUser(t, pool, userId)
	const canonical = "3f2504e0-4f89-11d3-9a0c-0305e82c3301"
	legacy := []string{
		"3F2504E0-4F89-11D3-9A0C-0305E82C3301",
		"{3f2504e0-4f89-11d3-9a0c-0305e82c3301}",
		"urn:uuid:3F2504E0-4F89-11D3-9A0C-0305E82C3301",
		"3f2504e04f8911d39a0c0305e82c3301",
		"not-a-uuid",
	}
	if _, err := pool.Exec(ctx,
		`INSERT INTO playback_queue_state (user_id, track_ids, updated_at) VALUES ($1, $2, clock_timestamp() - interval '1 minute')`,
		userId.UUID(), legacy); err != nil {
		t.Fatalf("store legacy row: %v", err)
	}

	for idx := range legacy[:4] {
		if err := repo.UpdatePosition(ctx, positionAt(t, userId, idx, canonical, int64(idx+1)*1000, 0)); err != nil {
			t.Fatalf("UpdatePosition(idx %d, stored %q): %v, want the canonical id to match the legacy form", idx, legacy[idx], err)
		}
	}
	other := "6ba7b810-9dad-11d1-80b4-00c04fd430c8"
	if err := repo.UpdatePosition(ctx, positionAt(t, userId, 4, other, 1, 0)); !errors.Is(err, domain.ErrQueuePositionMismatch) {
		t.Fatalf("UpdatePosition over a garbage stored id = %v, want ErrQueuePositionMismatch", err)
	}

	got, err := repo.GetForUser(ctx, userId)
	if err != nil || got == nil {
		t.Fatalf("GetForUser: state=%v err=%v", got, err)
	}
	legacyTracks := make([]domain.TrackID, len(legacy))
	for i, id := range legacy {
		legacyTracks[i] = domain.TrackID(id)
	}
	if !reflect.DeepEqual(got.TrackIds, legacyTracks) || got.CurrentIdx != 3 {
		t.Fatalf("legacy row read back as tracks=%q idx=%d, want it untouched at idx 3", got.TrackIds, got.CurrentIdx)
	}
}
