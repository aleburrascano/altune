package persistence_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSearchEvents_TheTelemetryRenameMigrationMovesStoredHistoryToTheNewNames(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := dbtest.Tx(t)
	script, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "migrations", "067_rename_telemetry_event_names.sql"))
	if err != nil {
		t.Fatalf("read the migration: %v", err)
	}
	owner := ids.NewUserId(ids.Real())
	seeded := []struct{ eventType, payload, wantType, wantPayload string }{
		{"detail_health", `{"ok": 5}`, "search_detail_health", `{"ok": 5}`},
		{"acquisition_ui", `{"action": "retry_tapped"}`, "download_ui", `{"action": "retry_tapped"}`},
		{"user_action", `{"action": "detail.save"}`, "user_action", `{"action": "search.detail.save"}`},
		{"user_action", `{"action": "discover.history.clear"}`, "user_action", `{"action": "search.history.clear"}`},
		{"user_action", `{"action": "acquisition.paused"}`, "user_action", `{"action": "download.paused"}`},
		{"user_action", `{"action": "playlists.create.confirm"}`, "user_action", `{"action": "library.playlists.create.confirm"}`},
		{"user_action", `{"action": "library.retry"}`, "user_action", `{"action": "library.retry"}`},
		{"user_action", `{"action": 42}`, "user_action", `{"action": 42}`},
		{"playback_health", `{"action": "detail.save"}`, "playback_health", `{"action": "search.detail.save"}`},
		{"failure_shown", `{"surface": "detail.lateral_nav", "message": "detail.x"}`, "failure_shown", `{"message": "detail.x", "surface": "search.detail.lateral_nav"}`},
		{"failure_shown", `{"surface": "alert.delete_track"}`, "failure_shown", `{"surface": "alert.delete_track"}`},
	}
	for i, s := range seeded {
		if _, err := tx.Exec(t.Context(),
			`INSERT INTO search_events (user_id, event_type, payload, occurred_at)
			 VALUES ($1, $2, $3::jsonb || jsonb_build_object('n', $4::int), now())`,
			owner.UUID(), s.eventType, s.payload, i); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	for run := 1; run <= 2; run++ {
		if _, err := tx.Exec(t.Context(), string(script)); err != nil {
			t.Fatalf("run %d of the migration: %v", run, err)
		}
	}

	var got []string
	if err := tx.QueryRow(t.Context(),
		`SELECT array_agg(event_type || ' ' || (payload - 'n')::text ORDER BY (payload->>'n')::int)
		 FROM search_events WHERE user_id = $1`, owner.UUID()).Scan(&got); err != nil {
		t.Fatalf("read back: %v", err)
	}
	var want []string
	for _, s := range seeded {
		want = append(want, s.wantType+" "+s.wantPayload)
	}
	if !slices.Equal(got, want) {
		t.Errorf("stored rows = %q, want %q", got, want)
	}
}

func performSearch(t *testing.T, store *persistence.PostgresEventStore, userId ids.UserId, queryNorm, searchID string) {
	t.Helper()
	appendOrFatal(t.Context(), t, store, domain.InteractionEvent{
		UserId: userId, Type: domain.InteractionTypeSearchPerformed,
		QueryNorm: queryNorm, SearchId: domain.SearchID(searchID),
		Payload: memory.Payload(map[string]any{"zero_result": false}),
	})
}

func storedQueryNorm(t *testing.T, pool *pgxpool.Pool, userId ids.UserId, eventID string) *string {
	t.Helper()
	var queryNorm *string
	if err := pool.QueryRow(t.Context(),
		`SELECT query_norm FROM search_events WHERE user_id = $1 AND event_id = $2`,
		userId.UUID(), uuid.MustParse(eventID),
	).Scan(&queryNorm); err != nil {
		t.Fatalf("read stored query_norm: %v", err)
	}
	return queryNorm
}

func TestPostgresEventStore_Append_ResolvesClientQueryNormFromSearch(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	owner := newEventTestUser(t.Context(), t, pool)
	other := newEventTestUser(t.Context(), t, pool)

	suffix := ids.Real().String()[:8]
	canonical := "qn canonical " + suffix
	searchID := ids.Real().String()
	performSearch(t, store, owner, canonical, searchID)

	cases := []struct {
		name     string
		userId   ids.UserId
		searchID string
		want     *string
	}{
		{"own search overrides client value", owner, searchID, &canonical},
		{"another user's search resolves nothing", other, searchID, nil},
		{"unknown search resolves nothing", owner, ids.Real().String(), nil},
		{"no search resolves nothing", owner, "", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			eventID := ids.Real().String()
			appendOrFatal(t.Context(), t, store, domain.InteractionEvent{
				UserId: tc.userId, Type: domain.InteractionTypePlay,
				SearchId: domain.SearchID(tc.searchID), EventId: domain.EventID(eventID), QueryNorm: "forged " + suffix,
			})
			got := storedQueryNorm(t, pool, tc.userId, eventID)
			if (got == nil) != (tc.want == nil) || (got != nil && *got != *tc.want) {
				t.Errorf("stored query_norm = %v, want %v", deref(got), deref(tc.want))
			}
		})
	}
}

func deref(s *string) string {
	if s == nil {
		return "<NULL>"
	}
	return *s
}

func appendOrFatal(ctx context.Context, t *testing.T, store *persistence.PostgresEventStore, ev domain.InteractionEvent) {
	t.Helper()
	if err := store.Append(ctx, ev); err != nil {
		t.Fatalf("Append(%s): %v", ev.Type.String(), err)
	}
}

func TestPostgresEventStore_Append_KeepsTheClientAndLeavesTheOriginFlagOff(t *testing.T) {
	dbtest.RequireIntegration(t)
	ctx := t.Context()
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	userId := newEventTestUser(ctx, t, pool)
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	for i, client := range []struct{ platform, version string }{{"ios", "1.4.2"}, {"", ""}} {
		appendOrFatal(ctx, t, store, domain.InteractionEvent{
			UserId: userId, Type: domain.InteractionTypeSkip, OccurredAt: at,
			EventId:  domain.EventID(fmt.Sprintf("00000000-0000-4000-8000-%012d", i+1)),
			Platform: client.platform, AppVersion: client.version,
			Payload: domain.EventPayload{"n": json.RawMessage(strconv.Itoa(i))},
		})
	}

	type stored struct {
		platform, version *string
		synced            bool
	}
	var got [2]stored
	for i := range got {
		err := pool.QueryRow(ctx,
			`SELECT platform, app_version, synced_from_prod FROM search_events WHERE user_id = $1 AND (payload->>'n')::int = $2`,
			userId.UUID(), i).Scan(&got[i].platform, &got[i].version, &got[i].synced)
		if err != nil {
			t.Fatalf("read back row %d: %v", i, err)
		}
	}
	if got[0].platform == nil || *got[0].platform != "ios" || got[0].version == nil || *got[0].version != "1.4.2" {
		t.Errorf("first row = %+v, want platform ios and version 1.4.2", got[0])
	}
	if got[1].platform != nil || got[1].version != nil {
		t.Errorf("second row = %+v, want NULL platform and version when the client sent none", got[1])
	}
	if got[0].synced || got[1].synced {
		t.Errorf("rows the API stores are flagged as copied from prod: %+v", got)
	}
}

func newEventTestUser(ctx context.Context, t *testing.T, pool *pgxpool.Pool) ids.UserId {
	t.Helper()
	userId := ids.NewUserId(ids.Real())
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContextOf(ctx, t),
			`DELETE FROM search_events WHERE user_id = $1`, userId.UUID())
	})
	return userId
}

func recordTap(ctx context.Context, t *testing.T, store *persistence.PostgresEventStore, user ids.UserId, query, signature string, at time.Time) {
	t.Helper()
	searchID := domain.SearchID(ids.Real().String())
	appendOrFatal(ctx, t, store, domain.InteractionEvent{UserId: user, Type: domain.InteractionTypeSearchPerformed, SearchId: searchID, QueryNorm: query, OccurredAt: at})
	payload, err := domain.NewEventPayload(domain.Field(domain.PayloadKeyResultSignature, signature), domain.Field("kind", "track"), domain.Field("position", 2))
	if err != nil {
		t.Fatal(err)
	}
	appendOrFatal(ctx, t, store, domain.InteractionEvent{UserId: user, Type: domain.InteractionTypeResultClicked, SearchId: searchID, Payload: payload, OccurredAt: at.Add(time.Second)})
}

func TestPostgresEventStore_NewestTaps_OneTapPerQueryAndResultKeepingTheEarliestNewestFirst(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	user := newEventTestUser(ctx, t, pool)
	base := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	recordTap(ctx, t, store, user, "tap query a", "track|a|x", base)
	recordTap(ctx, t, store, user, "tap query b", "track|b|x", base.Add(time.Hour))
	recordTap(ctx, t, store, user, "tap query a", "track|a|x", base.Add(2*time.Hour))
	recordTap(ctx, t, store, user, "tap query a", "track|a|other", base.Add(3*time.Hour))

	taps, err := store.NewestTaps(ctx, 3)
	if err != nil {
		t.Fatalf("NewestTaps: %v", err)
	}

	if len(taps) != 3 {
		t.Fatalf("taps = %d, want the 3 distinct (query, result) pairs", len(taps))
	}
	got := []string{taps[0].QueryNorm + "|" + taps[0].Signature, taps[1].QueryNorm + "|" + taps[1].Signature, taps[2].QueryNorm + "|" + taps[2].Signature}
	want := []string{"tap query a|track|a|other", "tap query b|track|b|x", "tap query a|track|a|x"}
	if !slices.Equal(got, want) {
		t.Errorf("taps = %v, want newest first %v", got, want)
	}
	if !taps[2].At.Equal(base.Add(time.Second)) || taps[2].Kind != "track" || taps[2].Position != 2 || taps[2].SearchID == "" {
		t.Errorf("the repeated tap = %+v, want the earliest click at %v with its kind, position and search id", taps[2], base.Add(time.Second))
	}
}

func TestPostgresEventStore_NewestTaps_IsBoundedAndSkipsAClickWhoseQueryTextIsGone(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	user := newEventTestUser(ctx, t, pool)
	base := time.Date(2099, 6, 1, 0, 0, 0, 0, time.UTC)
	recordTap(ctx, t, store, user, "kept query", "track|k|x", base)
	recordTap(ctx, t, store, user, "erased query", "track|e|x", base.Add(time.Hour))
	if _, err := pool.Exec(ctx, `UPDATE search_events SET query_norm = NULL WHERE user_id = $1 AND query_norm = 'erased query'`, user.UUID()); err != nil {
		t.Fatal(err)
	}

	taps, err := store.NewestTaps(ctx, 1)
	if err != nil {
		t.Fatalf("NewestTaps: %v", err)
	}

	if len(taps) != 1 || taps[0].QueryNorm != "kept query" {
		t.Errorf("taps = %+v, want the one limit honoured and the erased query skipped", taps)
	}
}

func TestPostgresEventStore_ZeroResultQueries(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	userId := newEventTestUser(t.Context(), t, pool)

	suffix := ids.Real().String()[:8]
	qHit := "qa zero hit " + suffix
	qPoison := "qa zero poison " + suffix
	qAbsent := "qa zero absent " + suffix
	qFalse := "qa zero false " + suffix

	search := func(queryNorm string, payload map[string]any) {
		appendOrFatal(t.Context(), t, store, domain.InteractionEvent{
			UserId: userId, Type: domain.InteractionTypeSearchPerformed,
			QueryNorm: queryNorm, Payload: memory.Payload(payload),
		})
	}
	search(qHit, map[string]any{"zero_result": true})
	search(qHit, map[string]any{"zero_result": true})
	search(qPoison, map[string]any{"zero_result": "yes"})
	search(qAbsent, map[string]any{})
	search(qFalse, map[string]any{"zero_result": false})

	counts, err := store.NoResultSearches(ctx, clock.Now().UTC().Add(-time.Minute), 1000)
	if err != nil {
		t.Fatalf("ZeroResultQueries: %v (poisoned zero_result must not error)", err)
	}
	got := map[string]int{}
	for _, qc := range counts {
		got[qc.QueryNorm] = qc.Count
	}
	if got[qHit] != 2 {
		t.Errorf("count(%q) = %d, want 2", qHit, got[qHit])
	}
	for _, q := range []string{qPoison, qAbsent, qFalse} {
		if _, present := got[q]; present {
			t.Errorf("%q counted as zero-result, want excluded", q)
		}
	}
}

func TestPostgresEventStore_ZeroResultTotal(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	userId := newEventTestUser(t.Context(), t, pool)

	suffix := ids.Real().String()[:8]
	since := clock.Now().UTC().Add(-time.Minute)

	search := func(queryNorm string, payload map[string]any) {
		appendOrFatal(t.Context(), t, store, domain.InteractionEvent{
			UserId: userId, Type: domain.InteractionTypeSearchPerformed,
			QueryNorm: queryNorm, Payload: memory.Payload(payload),
		})
	}

	const distinct = 1100
	for i := range distinct {
		search(fmt.Sprintf("qa total %s %d", suffix, i), map[string]any{"zero_result": true})
	}
	search("qa total poison "+suffix, map[string]any{"zero_result": "yes"})
	search("qa total absent "+suffix, map[string]any{})
	search("qa total false "+suffix, map[string]any{"zero_result": false})

	total, err := store.ZeroResultTotal(ctx, since)
	if err != nil {
		t.Fatalf("ZeroResultTotal: %v", err)
	}
	if total != distinct {
		t.Errorf("ZeroResultTotal = %d, want %d (unbounded count, no top-N cap, noise excluded)", total, distinct)
	}

	capped, err := store.NoResultSearches(ctx, since, 1000)
	if err != nil {
		t.Fatalf("ZeroResultQueries: %v", err)
	}
	cappedSum := 0
	for _, qc := range capped {
		cappedSum += qc.Count
	}
	if cappedSum >= total {
		t.Errorf("capped sum %d >= true total %d; cap should have dropped rows", cappedSum, total)
	}
}

func countEventRows(ctx context.Context, t *testing.T, pool *pgxpool.Pool, userId ids.UserId) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM search_events WHERE user_id = $1`, userId.UUID(),
	).Scan(&n); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	return n
}

func TestPostgresEventStore_Append_EventIDDedup(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)

	t.Run("valid event_id dedups the retry", func(t *testing.T) {
		userId := newEventTestUser(t.Context(), t, pool)
		eventID := ids.Real().String()
		ev := domain.InteractionEvent{
			UserId: userId, Type: domain.InteractionTypeLibraryAdd, EventId: domain.EventID(eventID),
			Payload: memory.Payload(map[string]any{"result_signature": "sig-dedup"}),
		}
		appendOrFatal(t.Context(), t, store, ev)
		appendOrFatal(t.Context(), t, store, ev)
		if n := countEventRows(t.Context(), t, pool, userId); n != 1 {
			t.Errorf("rows after retried critical event = %d, want 1 (ON CONFLICT no-op)", n)
		}
	})

	t.Run("another user's identical event_id still inserts", func(t *testing.T) {
		replayer := newEventTestUser(t.Context(), t, pool)
		victim := newEventTestUser(t.Context(), t, pool)
		eventID := ids.Real().String()

		appendOrFatal(t.Context(), t, store, domain.InteractionEvent{
			UserId: replayer, Type: domain.InteractionTypeLibraryAdd, EventId: domain.EventID(eventID),
			Payload: memory.Payload(map[string]any{"result_signature": "sig-replayed"}),
		})
		appendOrFatal(t.Context(), t, store, domain.InteractionEvent{
			UserId: victim, Type: domain.InteractionTypeLibraryAdd, EventId: domain.EventID(eventID),
			Payload: memory.Payload(map[string]any{"result_signature": "sig-own"}),
		})

		if n := countEventRows(t.Context(), t, pool, victim); n != 1 {
			t.Errorf("victim rows = %d, want 1 (another user's event_id must not swallow it)", n)
		}
	})
}

func TestPostgresEventStore_Append_MalformedIDs(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()

	t.Run("malformed event_id inserts without dedup", func(t *testing.T) {
		userId := newEventTestUser(ctx, t, pool)
		ev := domain.InteractionEvent{
			UserId: userId, Type: domain.InteractionTypeLibraryAdd, EventId: "not-a-uuid",
		}
		appendOrFatal(ctx, t, store, ev)
		appendOrFatal(ctx, t, store, ev)
		if n := countEventRows(ctx, t, pool, userId); n != 2 {
			t.Errorf("rows = %d, want 2 (unparseable event_id → NULL, no dedup)", n)
		}
		var nullIDs int
		if err := pool.QueryRow(ctx,
			`SELECT COUNT(*) FROM search_events WHERE user_id = $1 AND event_id IS NULL`,
			userId.UUID(),
		).Scan(&nullIDs); err != nil {
			t.Fatalf("count null event_ids: %v", err)
		}
		if nullIDs != 2 {
			t.Errorf("NULL event_id rows = %d, want 2", nullIDs)
		}
	})

	t.Run("malformed search_id persists as NULL", func(t *testing.T) {
		userId := newEventTestUser(ctx, t, pool)
		appendOrFatal(ctx, t, store, domain.InteractionEvent{
			UserId: userId, Type: domain.InteractionTypePlay, SearchId: "bogus-not-a-uuid",
		})
		var searchID *uuid.UUID
		if err := pool.QueryRow(ctx,
			`SELECT search_id FROM search_events WHERE user_id = $1`, userId.UUID(),
		).Scan(&searchID); err != nil {
			t.Fatalf("read back: %v", err)
		}
		if searchID != nil {
			t.Errorf("search_id = %v, want NULL (malformed id dropped, event kept)", searchID)
		}
	})
}
