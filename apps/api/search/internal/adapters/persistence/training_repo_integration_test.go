package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"testing"
	"time"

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

func lostTapsNow(ctx context.Context, t *testing.T, store *persistence.PostgresEventStore) int {
	t.Helper()
	signals, err := store.Signals(ctx)
	if err != nil {
		t.Fatalf("Signals: %v", err)
	}
	return signals.Lost
}
