package persistence_test

import (
	"altune/go-api/internal/search/internal/adapters/memory"
	"altune/go-api/internal/search/internal/adapters/persistence"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/search/internal/service"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/dbtest"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/timingtest"
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func seedHistoryEntry(t *testing.T, repo *persistence.PostgresSearchHistoryRepository, userId ids.UserId, query string, at time.Time) {
	t.Helper()
	entry := &domain.SearchHistoryEntry{
		ID:         ids.NewEntityId(),
		UserId:     userId,
		Query:      query,
		QueryNorm:  query,
		ExecutedAt: at,
	}
	if err := repo.Insert(context.Background(), entry); err != nil {
		t.Fatalf("Insert(%q): %v", query, err)
	}
}

func TestPostgresSearchHistoryRepo_EraseSearchTextForUser(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresSearchHistoryRepository(pool)
	ctx := context.Background()
	userA := ids.NewUserId(uuid.New())
	userB := ids.NewUserId(uuid.New())

	t.Cleanup(func() {
		for _, u := range []ids.UserId{userA, userB} {
			_, _ = pool.Exec(timingtest.CleanupContext(t),
				`DELETE FROM search_history WHERE user_id = $1`, u.UUID())
		}
	})

	suffix := uuid.New().String()[:8]
	now := clock.Now().UTC()
	seedHistoryEntry(t, repo, userA, "hist a1 "+suffix, now.Add(-3*time.Minute))
	seedHistoryEntry(t, repo, userA, "hist a2 "+suffix, now.Add(-2*time.Minute))
	seedHistoryEntry(t, repo, userA, "hist a3 "+suffix, now.Add(-1*time.Minute))
	seedHistoryEntry(t, repo, userB, "hist b1 "+suffix, now.Add(-1*time.Minute))

	if err := repo.EraseSearchTextForUser(ctx, userA); err != nil {
		t.Fatalf("EraseSearchTextForUser: %v", err)
	}

	gotA, err := repo.ListDistinctRecent(ctx, userA, 10)
	if err != nil {
		t.Fatalf("ListDistinctRecent(userA): %v", err)
	}
	if len(gotA) != 0 {
		t.Errorf("userA entries after delete = %d, want 0", len(gotA))
	}

	gotB, err := repo.ListDistinctRecent(ctx, userB, 10)
	if err != nil {
		t.Fatalf("ListDistinctRecent(userB): %v", err)
	}
	if len(gotB) != 1 {
		t.Errorf("userB entries after userA delete = %d, want 1 (scoped delete)", len(gotB))
	}

	if err := repo.EraseSearchTextForUser(ctx, userA); err != nil {
		t.Errorf("EraseSearchTextForUser on empty history: %v, want nil", err)
	}
}

func TestPostgresSearchHistoryRepo_ListDistinctRecent_LimitBoundary(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresSearchHistoryRepository(pool)
	ctx := context.Background()
	userId := ids.NewUserId(uuid.New())

	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t),
			`DELETE FROM search_history WHERE user_id = $1`, userId.UUID())
	})

	suffix := uuid.New().String()[:8]
	now := clock.Now().UTC()
	for i := 0; i < 3; i++ {
		seedHistoryEntry(t, repo, userId, "limit q"+string(rune('a'+i))+" "+suffix,
			now.Add(time.Duration(i)*time.Second))
	}

	got, err := repo.ListDistinctRecent(ctx, userId, 2)
	if err != nil {
		t.Fatalf("ListDistinctRecent: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2 (limit)", len(got))
	}
	if got[0].QueryNorm != "limit qc "+suffix || got[1].QueryNorm != "limit qb "+suffix {
		t.Errorf("got [%q, %q], want the two most recent [%q, %q]",
			got[0].QueryNorm, got[1].QueryNorm, "limit qc "+suffix, "limit qb "+suffix)
	}
}

func newClearHistoryTestUser(t *testing.T, pool *pgxpool.Pool) ids.UserId {
	t.Helper()
	owner := newEventTestUser(t.Context(), t, pool)
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t),
			`DELETE FROM search_history WHERE user_id = $1`, owner.UUID())
	})
	return owner
}

func seedSearchTextOf(t *testing.T, pool *pgxpool.Pool, owner ids.UserId, queryNorm string) string {
	t.Helper()
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	searchID := uuid.New().String()
	performSearch(t, store, owner, queryNorm, searchID)
	appendOrFatal(t.Context(), t, store, domain.InteractionEvent{
		UserId: owner, Type: domain.InteractionTypeResultClicked, SearchId: domain.SearchID(searchID),
		Payload: memory.Payload(map[string]any{domain.PayloadKeyResultSignature: "sig " + queryNorm}),
	})
	seedHistoryEntry(t, persistence.NewPostgresSearchHistoryRepository(pool), owner, queryNorm, clock.Now().UTC())
	return searchID
}

func storedSearchTextsOf(t *testing.T, pool *pgxpool.Pool, owner ids.UserId) []string {
	t.Helper()
	rows, err := pool.Query(context.Background(),
		`SELECT query_norm FROM search_events WHERE user_id = $1 AND query_norm IS NOT NULL`,
		owner.UUID())
	if err != nil {
		t.Fatalf("read stored search text: %v", err)
	}
	defer rows.Close()
	texts, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("scan stored search text: %v", err)
	}
	return texts
}

func clearSearchHistoryOf(t *testing.T, pool *pgxpool.Pool, owner ids.UserId) {
	t.Helper()
	svc := memory.NewClearHistory(t, persistence.NewPostgresSearchHistoryRepository(pool))
	if err := svc.Execute(context.Background(), owner); err != nil {
		t.Fatalf("ClearSearchHistoryService.Execute: %v", err)
	}
}

func TestClearSearchHistory_ErasesTheSearchTextTelemetryKept(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	clearing := newClearHistoryTestUser(t, pool)
	keeping := newClearHistoryTestUser(t, pool)
	suffix := uuid.New().String()[:8]
	seedSearchTextOf(t, pool, clearing, "cleared query "+suffix)
	seedSearchTextOf(t, pool, keeping, "kept query "+suffix)

	clearSearchHistoryOf(t, pool, clearing)

	if got := storedSearchTextsOf(t, pool, clearing); len(got) != 0 {
		t.Errorf("telemetry still names %v for the account that cleared its history, want none", got)
	}
	if got := countOwnedRows(t, pool,
		`SELECT COUNT(*) FROM search_history WHERE user_id = $1`, clearing); got != 0 {
		t.Errorf("history rows after the clear = %d, want 0", got)
	}
	if got := storedSearchTextsOf(t, pool, keeping); len(got) != 2 {
		t.Errorf("another account's stored search text = %v, want its 2 rows untouched", got)
	}
	if got := countOwnedRows(t, pool,
		`SELECT COUNT(*) FROM search_events WHERE user_id = $1`, clearing); got != 2 {
		t.Errorf("events after the clear = %d, want 2 (blanked, not deleted)", got)
	}
}

func TestClearSearchHistory_ALateEventCannotRestoreTheErasedText(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	owner := newClearHistoryTestUser(t, pool)
	suffix := uuid.New().String()[:8]
	queryNorm := "late flush " + suffix
	searchID := seedSearchTextOf(t, pool, owner, queryNorm)
	clearSearchHistoryOf(t, pool, owner)

	appendOrFatal(t.Context(), t, persistence.NewPostgresEventStore(pool, clock.Now), domain.InteractionEvent{
		UserId: owner, Type: domain.InteractionTypePlay, SearchId: domain.SearchID(searchID),
		QueryNorm: queryNorm,
		Payload:   memory.Payload(map[string]any{domain.PayloadKeyResultSignature: "sig " + suffix}),
	})

	if got := storedSearchTextsOf(t, pool, owner); len(got) != 0 {
		t.Errorf("an event flushed after the clear restored %v, want no stored search text", got)
	}
}

func TestClearSearchHistory_ALateInsertOfASearchBegunBeforeTheClearLeavesNoRow(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	owner := newClearHistoryTestUser(t, pool)
	began := clock.Now().UTC().Add(-time.Second)

	clearSearchHistoryOf(t, pool, owner)
	seedHistoryEntry(t, persistence.NewPostgresSearchHistoryRepository(pool), owner, "late insert "+uuid.New().String()[:8], began)

	if got := countOwnedRows(t, pool,
		`SELECT COUNT(*) FROM search_history WHERE user_id = $1`, owner); got != 0 {
		t.Errorf("history rows after a late insert = %d, want 0", got)
	}
}

func TestClearSearchHistory_ALateSearchPerformedEventKeepsNoSearchText(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	owner := newClearHistoryTestUser(t, pool)
	began := clock.Now().UTC().Add(-time.Second)

	clearSearchHistoryOf(t, pool, owner)
	appendOrFatal(t.Context(), t, persistence.NewPostgresEventStore(pool, clock.Now), domain.InteractionEvent{
		UserId: owner, Type: domain.InteractionTypeSearchPerformed, OccurredAt: began,
		QueryNorm: "late event " + uuid.New().String()[:8], SearchId: domain.SearchID(uuid.New().String()),
		Payload: memory.Payload(map[string]any{"zero_result": false}),
	})

	if got := storedSearchTextsOf(t, pool, owner); len(got) != 0 {
		t.Errorf("a search_performed event begun before the clear stored %v, want none", got)
	}
}

func TestClearSearchHistory_ASearchBeginningAfterTheEraseStillRecords(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	owner := newClearHistoryTestUser(t, pool)
	clearSearchHistoryOf(t, pool, owner)
	query, err := domain.NewSearchQuery("after erase", domain.AllKinds(), 10)
	if err != nil {
		t.Fatalf("NewSearchQuery: %v", err)
	}

	recorder, err := service.NewRecordSearchHistoryService(persistence.NewPostgresSearchHistoryRepository(pool), clock.Now, ids.Real)
	if err != nil {
		t.Fatalf("NewRecordSearchHistoryService: %v", err)
	}
	recorder.Record(context.Background(), owner, query, "after erase", clock.Now().UTC())
	appendOrFatal(t.Context(), t, persistence.NewPostgresEventStore(pool, clock.Now), domain.InteractionEvent{
		UserId: owner, Type: domain.InteractionTypeSearchPerformed, OccurredAt: clock.Now().UTC(),
		QueryNorm: "after erase", SearchId: domain.SearchID(uuid.New().String()),
		Payload: memory.Payload(map[string]any{"zero_result": false}),
	})

	if got := countOwnedRows(t, pool,
		`SELECT COUNT(*) FROM search_history WHERE user_id = $1`, owner); got != 1 {
		t.Errorf("history rows for a search begun after the clear = %d, want 1", got)
	}
	if got := storedSearchTextsOf(t, pool, owner); len(got) != 1 {
		t.Errorf("stored search text for a search begun after the clear = %v, want 1", got)
	}
}

type commitGate struct {
	armed   atomic.Bool
	backend atomic.Int32
	reached chan struct{}
	release chan struct{}
	opened  sync.Once
}

func newCommitGate() *commitGate {
	g := &commitGate{reached: make(chan struct{}), release: make(chan struct{})}
	g.armed.Store(true)
	return g
}

func (g *commitGate) TraceQueryStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	if strings.EqualFold(strings.TrimSpace(data.SQL), "commit") && g.armed.CompareAndSwap(true, false) {
		g.backend.Store(int32(conn.PgConn().PID()))
		close(g.reached)
		<-g.release
	}
	return ctx
}

func (g *commitGate) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (g *commitGate) open() { g.opened.Do(func() { close(g.release) }) }

func TestClearSearchHistory_AnInsertRacingAnOpenEraseLeavesNoSearchText(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	owner := newClearHistoryTestUser(t, pool)
	ctx := context.Background()
	began := clock.Now().UTC().Add(-time.Second)
	suffix := uuid.New().String()[:8]

	gate := newCommitGate()
	eraser := persistence.NewPostgresSearchHistoryRepository(dbtest.TracedPool(t, gate))
	t.Cleanup(gate.open)
	erased := make(chan error, 1)
	go func() { erased <- eraser.EraseSearchTextForUser(ctx, owner) }()
	select {
	case <-gate.reached:
	case err := <-erased:
		t.Fatalf("erase finished (err %v) without reaching its commit", err)
	case <-time.After(10 * time.Second):
		t.Fatal("erase never reached its commit")
	}

	written := make(chan error, 2)
	go func() {
		written <- persistence.NewPostgresSearchHistoryRepository(pool).Insert(ctx, &domain.SearchHistoryEntry{
			ID: ids.NewEntityId(), UserId: owner, Query: "racing " + suffix, QueryNorm: "racing " + suffix, ExecutedAt: began,
		})
	}()
	go func() {
		written <- persistence.NewPostgresEventStore(pool, clock.Now).Append(ctx, domain.InteractionEvent{
			UserId: owner, Type: domain.InteractionTypeSearchPerformed, OccurredAt: began,
			QueryNorm: "racing " + suffix, SearchId: domain.SearchID(uuid.New().String()),
			Payload: memory.Payload(map[string]any{"zero_result": false}),
		})
	}()

	eraserPID := int(gate.backend.Load())
	timingtest.Until(t, 10*time.Second, "both racing writes to queue behind the open erase", func() bool {
		return dbtest.BlockedBy(t, pool, eraserPID) >= 2
	})
	select {
	case err := <-written:
		t.Fatalf("a write finished while the erase was still open (err %v), want it held until the erase commits", err)
	default:
	}
	gate.open()
	if err := <-erased; err != nil {
		t.Fatalf("erase: %v", err)
	}
	for range 2 {
		if err := <-written; err != nil {
			t.Fatalf("racing write: %v", err)
		}
	}

	if got := countOwnedRows(t, pool,
		`SELECT COUNT(*) FROM search_history WHERE user_id = $1`, owner); got != 0 {
		t.Errorf("history rows after an insert raced the open erase = %d, want 0", got)
	}
	if got := storedSearchTextsOf(t, pool, owner); len(got) != 0 {
		t.Errorf("stored search text after an append raced the open erase = %v, want none", got)
	}
}

const (
	resendWithinWindow  = 10 * time.Second
	historyResendWindow = time.Minute
	pastTheWindow       = historyResendWindow + time.Second
	concurrentResends   = 8
)

func newResendTestUser(t *testing.T, pool *pgxpool.Pool) ids.UserId {
	t.Helper()
	owner := ids.NewUserId(uuid.New())
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t),
			`DELETE FROM search_history WHERE user_id = $1`, owner.UUID())
	})
	return owner
}

func historyRowCountOf(t *testing.T, pool *pgxpool.Pool, owner ids.UserId) int {
	t.Helper()
	var count int
	if err := pool.QueryRow(context.Background(),
		`SELECT count(*) FROM search_history WHERE user_id = $1`, owner.UUID(),
	).Scan(&count); err != nil {
		t.Fatalf("count history rows: %v", err)
	}
	return count
}

func TestPostgresSearchHistoryRepo_Insert_AResendWithinTheWindowInsertsOnce(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresSearchHistoryRepository(pool)
	owner := newResendTestUser(t, pool)
	first := clock.Now().UTC()

	seedHistoryEntry(t, repo, owner, "resend radiohead", first)
	seedHistoryEntry(t, repo, owner, "resend radiohead", first.Add(resendWithinWindow))

	if got := historyRowCountOf(t, pool, owner); got != 1 {
		t.Errorf("rows after a resend within the window = %d, want 1", got)
	}
}

func TestPostgresSearchHistoryRepo_Insert_TheSameQueryAfterTheWindowInsertsAgain(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresSearchHistoryRepository(pool)
	owner := newResendTestUser(t, pool)
	first := clock.Now().UTC().Add(-pastTheWindow)

	seedHistoryEntry(t, repo, owner, "again radiohead", first)
	seedHistoryEntry(t, repo, owner, "again radiohead", first.Add(pastTheWindow))

	if got := historyRowCountOf(t, pool, owner); got != 2 {
		t.Errorf("rows for the same query past the window = %d, want 2", got)
	}
}

func TestPostgresSearchHistoryRepo_Insert_ADifferentQueryWithinTheWindowInserts(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresSearchHistoryRepository(pool)
	owner := newResendTestUser(t, pool)
	first := clock.Now().UTC()

	seedHistoryEntry(t, repo, owner, "radiohead", first)
	seedHistoryEntry(t, repo, owner, "the national", first.Add(resendWithinWindow))

	if got := historyRowCountOf(t, pool, owner); got != 2 {
		t.Errorf("rows for two different queries = %d, want 2", got)
	}
}

func TestPostgresSearchHistoryRepo_Insert_ConcurrentResendsOfOneQueryLeaveOneRow(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	repo := persistence.NewPostgresSearchHistoryRepository(pool)
	owner := newResendTestUser(t, pool)
	at := clock.Now().UTC()

	errs := make(chan error, concurrentResends)
	var wg sync.WaitGroup
	for range concurrentResends {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs <- repo.Insert(context.Background(), &domain.SearchHistoryEntry{
				ID: ids.NewEntityId(), UserId: owner, Query: "race radiohead", QueryNorm: "race radiohead", ExecutedAt: at,
			})
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent Insert: %v", err)
		}
	}

	if got := historyRowCountOf(t, pool, owner); got != 1 {
		t.Errorf("rows after %d concurrent resends = %d, want 1", concurrentResends, got)
	}
}
