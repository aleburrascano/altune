package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type trainedSearch struct {
	user      ids.UserId
	searchID  domain.SearchID
	signature string
}

func trainOnASearch(t *testing.T, pool *pgxpool.Pool, user ids.UserId, tag string) trainedSearch {
	t.Helper()
	ctx := t.Context()
	events := persistence.NewPostgresEventStore(pool, clock.Now)
	at := time.Date(2099, 5, 1, 0, 0, 0, 0, time.UTC)
	signature := "track|" + tag + "|x"
	search := startSearch(ctx, t, events, user, tag, at, signature)
	search.pick(signature, 0, "click", time.Second)
	training := persistence.NewPostgresTrainingStore(pool)
	record := domain.TrainingRecord{
		SearchID: search.id, Label: domain.TrainingLabelTap, Kind: "track", Signature: signature, At: at.Add(time.Second),
		Group: "group-" + tag, Providers: [][]domain.SearchResult{}, Relevance: domain.Relevance{},
	}
	if err := training.AddRecords(ctx, []domain.TrainingRecord{record}); err != nil {
		t.Fatalf("store a training record: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContextOf(ctx, t), `DELETE FROM search_training_records WHERE search_id = $1::uuid`, string(search.id))
	})
	return trainedSearch{user: user, searchID: search.id, signature: signature}
}

func trainingRecordsOf(t *testing.T, pool *pgxpool.Pool, searches ...trainedSearch) map[domain.SearchID]bool {
	t.Helper()
	have := map[domain.SearchID]bool{}
	for _, s := range searches {
		var n int
		if err := pool.QueryRow(t.Context(), `SELECT COUNT(*) FROM search_training_records WHERE search_id = $1::uuid`, string(s.searchID)).Scan(&n); err != nil {
			t.Fatalf("count training records: %v", err)
		}
		have[s.searchID] = n > 0
	}
	return have
}

func TestPostgresTrainingStore_ClearingAUsersHistoryDeletesTheirTrainingRecordsAndNoOnesElse(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	ctx := t.Context()
	cleared := newEventTestUser(ctx, t, pool)
	other := newEventTestUser(ctx, t, pool)
	tag := "erase-" + ids.Real().String()[:8] + " "
	mine := trainOnASearch(t, pool, cleared, tag+"mine")
	theirs := trainOnASearch(t, pool, other, tag+"theirs")

	if err := persistence.NewPostgresSearchHistoryRepository(pool).EraseSearchTextForUser(ctx, cleared); err != nil {
		t.Fatalf("EraseSearchTextForUser: %v", err)
	}

	got := trainingRecordsOf(t, pool, mine, theirs)
	if got[mine.searchID] || !got[theirs.searchID] {
		t.Errorf("training records after a history clear = %v, want the cleared user's search gone and the other user's kept", got)
	}
}

func TestPostgresTrainingStore_TheDeletedIdentitySweepDeletesTheirTrainingRecordsAndKeepsTheLiveOnes(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	standUpIdentityStore(t, pool)
	ctx := t.Context()
	deleted := newEventTestUser(ctx, t, pool)
	live := newEventTestUser(ctx, t, pool)
	tag := "sweep-" + ids.Real().String()[:8] + " "
	gone := trainOnASearch(t, pool, deleted, tag+"gone")
	kept := trainOnASearch(t, pool, live, tag+"kept")
	adoptStoredOwners(t, pool)
	forgetIdentity(t, pool, deleted)

	sweepDeletedIdentities(t, pool)

	got := trainingRecordsOf(t, pool, gone, kept)
	if got[gone.searchID] || !got[kept.searchID] {
		t.Errorf("training records after the sweep = %v, want the deleted account's search gone and the live account's kept", got)
	}
}

func TestPostgresTrainingStore_PruningOldEventsLeavesTheTrainingRecords(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	ctx := t.Context()
	user := newEventTestUser(ctx, t, pool)
	tag := "prune-" + ids.Real().String()[:8] + " "
	trained := trainOnASearch(t, pool, user, tag+"old")

	if _, err := pool.Exec(ctx, `DELETE FROM search_events WHERE user_id = $1`, user.UUID()); err != nil {
		t.Fatalf("prune the events: %v", err)
	}

	if !trainingRecordsOf(t, pool, trained)[trained.searchID] {
		t.Error("the training record went with its pruned events, want it kept: training rows are never pruned")
	}
}

func TestPostgresEventStore_Signals_CountsTapsWhoseSearchWasPrunedBeforeCapture(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	user := newEventTestUser(ctx, t, pool)
	before := lostTapsNow(ctx, t, store)
	base := time.Date(2099, 6, 1, 0, 0, 0, 0, time.UTC)
	tag := "lost-" + ids.Real().String()[:8] + " "
	readable := startSearch(ctx, t, store, user, tag+"readable", base, "track|r|x")
	readable.pick("track|r|x", 0, "click", time.Second)
	orphan := startSearch(ctx, t, store, user, tag+"orphan", base.Add(time.Hour), "track|o|x")
	orphan.pick("track|o|x", 0, "click", time.Second)
	if _, err := pool.Exec(ctx, `DELETE FROM search_events WHERE search_id = $1::uuid AND event_type = 'search_performed'`, string(orphan.id)); err != nil {
		t.Fatalf("prune the search_performed row: %v", err)
	}
	captured := startSearch(ctx, t, store, user, tag+"captured", base.Add(2*time.Hour), "track|c|x")
	captured.pick("track|c|x", 0, "library_add", time.Second)
	if _, err := pool.Exec(ctx, `DELETE FROM search_events WHERE search_id = $1::uuid AND event_type = 'search_performed'`, string(captured.id)); err != nil {
		t.Fatalf("prune the search_performed row: %v", err)
	}
	record := domain.TrainingRecord{
		SearchID: captured.id, Label: domain.TrainingLabelTap, Kind: "track", Signature: "track|c|x", At: base,
		Group: "g-" + tag, Providers: [][]domain.SearchResult{}, Relevance: domain.Relevance{},
	}
	if err := persistence.NewPostgresTrainingStore(pool).AddRecords(ctx, []domain.TrainingRecord{record}); err != nil {
		t.Fatalf("store a training record: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContextOf(ctx, t), `DELETE FROM search_training_records WHERE search_id = $1::uuid`, string(captured.id))
	})

	if got := lostTapsNow(ctx, t, store) - before; got != 1 {
		t.Errorf("lost taps grew by %d, want 1: the orphaned pick, not the readable one and not the one already captured", got)
	}
}

const trainingWaitSQL = `SELECT COUNT(*) FROM pg_stat_activity WHERE wait_event_type = 'Lock' AND query LIKE $1`

func waitUntilBlocked(t *testing.T, pool *pgxpool.Pool, statement string) {
	t.Helper()
	timingtest.Until(t, 10*time.Second, "a statement to wait on a row lock: "+statement, func() bool {
		var waiting int
		if err := pool.QueryRow(t.Context(), trainingWaitSQL, "%"+statement+"%").Scan(&waiting); err != nil {
			t.Fatalf("read the lock waits: %v", err)
		}
		return waiting > 0
	})
}

func plainTrainingRecord(search domain.SearchID, tag string) domain.TrainingRecord {
	return domain.TrainingRecord{
		SearchID: search, Label: domain.TrainingLabelTap, Kind: "track", Signature: "track|" + tag + "|x",
		At: time.Date(2099, 7, 1, 0, 0, 0, 0, time.UTC), Group: "g-" + tag,
		Providers: [][]domain.SearchResult{}, Relevance: domain.Relevance{},
	}
}

const insertRawTrainingRecordSQL = `INSERT INTO search_training_records (search_id, label, signature, tapped_at, query_group, providers, relevance)
	VALUES ($1::uuid, 'tap', 'track|raw|x', now(), 'g-raw', '{"groups":[]}', '{}')`

type heldTx struct {
	release chan struct{}
	done    chan error
}

func holdATx(t *testing.T, pool *pgxpool.Pool, work func(ctx context.Context, tx pgx.Tx) error) *heldTx {
	t.Helper()
	held := &heldTx{release: make(chan struct{}), done: make(chan error, 1)}
	ready := make(chan struct{})
	ctx := t.Context()
	go func() {
		held.done <- database.InTx(ctx, pool, func(tx pgx.Tx) error {
			if err := work(ctx, tx); err != nil {
				return err
			}
			close(ready)
			select {
			case <-held.release:
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		})
	}()
	select {
	case <-ready:
	case err := <-held.done:
		t.Fatalf("the held transaction ended before it was ready: %v", err)
	}
	return held
}

func (h *heldTx) commit(t *testing.T) {
	t.Helper()
	close(h.release)
	if err := <-h.done; err != nil {
		t.Fatalf("commit the held transaction: %v", err)
	}
}

func holdAnInFlightInsert(t *testing.T, pool *pgxpool.Pool, search domain.SearchID) *heldTx {
	t.Helper()
	return holdATx(t, pool, func(ctx context.Context, tx pgx.Tx) error {
		const lockTheSearch = `SELECT 1 FROM search_events WHERE search_id = $1::uuid AND query_norm IS NOT NULL LIMIT 1 FOR SHARE`
		var one int
		if err := tx.QueryRow(ctx, lockTheSearch, string(search)).Scan(&one); err != nil {
			return fmt.Errorf("lock the search the way the insert does: %w", err)
		}
		if _, err := tx.Exec(ctx, insertRawTrainingRecordSQL, string(search)); err != nil {
			return fmt.Errorf("insert a record in flight: %w", err)
		}
		return nil
	})
}

func TestPostgresTrainingStore_AnEraseThatCommitsBeforeTheInsertWins(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	ctx := t.Context()
	user := newEventTestUser(ctx, t, pool)
	events := persistence.NewPostgresEventStore(pool, clock.Now)
	search := startSearch(ctx, t, events, user, "race-"+ids.Real().String()[:8], time.Date(2099, 7, 1, 0, 0, 0, 0, time.UTC), "track|race|x")
	erase := holdATx(t, pool, func(ctx context.Context, tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE search_events SET query_norm = NULL WHERE search_id = $1::uuid`, string(search.id)); err != nil {
			return fmt.Errorf("erase the search text: %w", err)
		}
		return nil
	})
	stored := make(chan error, 1)
	go func() {
		stored <- persistence.NewPostgresTrainingStore(pool).AddRecords(ctx, []domain.TrainingRecord{plainTrainingRecord(search.id, "race")})
	}()
	waitUntilBlocked(t, pool, "INSERT INTO search_training_records")

	erase.commit(t)

	if err := <-stored; err != nil {
		t.Fatalf("AddRecords: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContextOf(ctx, t), `DELETE FROM search_training_records WHERE search_id = $1::uuid`, string(search.id))
	})
	if trainingRecordsOf(t, pool, trainedSearch{searchID: search.id})[search.id] {
		t.Error("a record survived an erase that committed while its insert was waiting, want none")
	}
}

func TestPostgresTrainingStore_AHistoryClearThatStartsDuringAnInsertDeletesTheRecordAfterIt(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	ctx := t.Context()
	user := newEventTestUser(ctx, t, pool)
	events := persistence.NewPostgresEventStore(pool, clock.Now)
	search := startSearch(ctx, t, events, user, "inflight-"+ids.Real().String()[:8], time.Date(2099, 7, 1, 0, 0, 0, 0, time.UTC), "track|inflight|x")
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContextOf(ctx, t), `DELETE FROM search_training_records WHERE search_id = $1::uuid`, string(search.id))
	})
	insert := holdAnInFlightInsert(t, pool, search.id)
	cleared := make(chan error, 1)
	go func() {
		cleared <- persistence.NewPostgresSearchHistoryRepository(pool).EraseSearchTextForUser(ctx, user)
	}()
	waitUntilBlocked(t, pool, "UPDATE search_events")

	insert.commit(t)

	if err := <-cleared; err != nil {
		t.Fatalf("EraseSearchTextForUser: %v", err)
	}
	if trainingRecordsOf(t, pool, trainedSearch{searchID: search.id})[search.id] {
		t.Error("a record inserted while the clear was starting survived it, want none")
	}
}

func TestPostgresTrainingStore_ADeletedIdentitySweepThatStartsDuringAnInsertDeletesTheRecordAfterIt(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	standUpIdentityStore(t, pool)
	ctx := t.Context()
	user := newEventTestUser(ctx, t, pool)
	events := persistence.NewPostgresEventStore(pool, clock.Now)
	search := startSearch(ctx, t, events, user, "sweeping-"+ids.Real().String()[:8], time.Date(2099, 7, 1, 0, 0, 0, 0, time.UTC), "track|sweeping|x")
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContextOf(ctx, t), `DELETE FROM search_training_records WHERE search_id = $1::uuid`, string(search.id))
	})
	adoptStoredOwners(t, pool)
	registerIdentity(t, pool, ids.NewUserId(ids.Real()))
	forgetIdentity(t, pool, user)
	insert := holdAnInFlightInsert(t, pool, search.id)
	swept := make(chan error, 1)
	go func() {
		_, err := events.EraseRowsOfDeletedIdentities(ctx)
		swept <- err
	}()
	waitUntilBlocked(t, pool, "DELETE FROM search_events")

	insert.commit(t)

	if err := <-swept; err != nil {
		t.Fatalf("EraseRowsOfDeletedIdentities: %v", err)
	}
	if trainingRecordsOf(t, pool, trainedSearch{searchID: search.id})[search.id] {
		t.Error("a record inserted while the sweep was starting survived it, want none")
	}
}

func lostTapsNow(ctx context.Context, t *testing.T, store *persistence.PostgresEventStore) int {
	t.Helper()
	signals, err := store.Signals(ctx)
	if err != nil {
		t.Fatalf("Signals: %v", err)
	}
	return signals.Lost
}
