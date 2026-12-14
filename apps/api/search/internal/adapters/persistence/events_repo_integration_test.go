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
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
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

type signalSearch struct {
	t     *testing.T
	store *persistence.PostgresEventStore
	user  ids.UserId
	id    domain.SearchID
	query string
	at    time.Time
}

func startSearch(ctx context.Context, t *testing.T, store *persistence.PostgresEventStore, user ids.UserId, query string, at time.Time, shown ...string) *signalSearch {
	t.Helper()
	s := &signalSearch{t: t, store: store, user: user, id: domain.SearchID(ids.Real().String()), query: query, at: at}
	payload, err := domain.NewEventPayload(domain.Field(domain.PayloadKeyShownSignatures, shown))
	if err != nil {
		t.Fatal(err)
	}
	appendOrFatal(ctx, t, store, domain.InteractionEvent{UserId: user, Type: domain.InteractionTypeSearchPerformed, SearchId: s.id, QueryNorm: query, OccurredAt: at, Payload: payload})
	return s
}

func (s *signalSearch) then(kind domain.InteractionType, after time.Duration, fields ...domain.PayloadField) {
	s.t.Helper()
	payload, err := domain.NewEventPayload(fields...)
	if err != nil {
		s.t.Fatal(err)
	}
	appendOrFatal(s.t.Context(), s.t, s.store, domain.InteractionEvent{UserId: s.user, Type: kind, SearchId: s.id, QueryNorm: s.query, Payload: payload, OccurredAt: s.at.Add(after)})
}

func (s *signalSearch) click(signature string, position int, after time.Duration) {
	s.t.Helper()
	s.then(domain.InteractionTypeResultClicked, after,
		domain.Field(domain.PayloadKeyResultSignature, signature), domain.Field("kind", "track"), domain.Field("position", position))
}

func (s *signalSearch) pick(signature string, position int, via string, after time.Duration) {
	s.t.Helper()
	s.then(domain.InteractionTypeResultPicked, after,
		domain.Field(domain.PayloadKeyResultSignature, signature), domain.Field("position", position), domain.Field("kind", "track"), domain.Field("via", via))
}

func (s *signalSearch) pickWithoutSignature(position int, after time.Duration) {
	s.t.Helper()
	s.then(domain.InteractionTypeResultPicked, after, domain.Field("position", position), domain.Field("kind", "track"), domain.Field("via", "click"))
}

func (s *signalSearch) end(refinedMs int, noPick bool, after time.Duration) {
	s.t.Helper()
	s.then(domain.InteractionTypeSearchEnded, after, domain.Field("refined_ms", refinedMs), domain.Field("no_pick", noPick))
}

func signalsOf(ctx context.Context, t *testing.T, store *persistence.PostgresEventStore, tag string) domain.Signals {
	t.Helper()
	all, err := store.Signals(ctx)
	if err != nil {
		t.Fatalf("Signals: %v", err)
	}
	var mine domain.Signals
	for _, tap := range all.Taps {
		if strings.HasPrefix(tap.QueryNorm, tag) {
			mine.Taps = append(mine.Taps, tap)
		}
	}
	for _, refusal := range all.Refusals {
		if strings.HasPrefix(refusal.QueryNorm, tag) {
			mine.Refusals = append(mine.Refusals, refusal)
		}
	}
	return mine
}

func TestPostgresEventStore_Signals_ClickAndPickOfOneResultInOneSearchAreOneTapAndTwoSearchesAreTwo(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	user := newEventTestUser(ctx, t, pool)
	tag := "tap-" + ids.Real().String() + " "
	base := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	first := startSearch(ctx, t, store, user, tag+"a", base, "track|a|x", "track|a|y")
	first.click("track|a|y", 1, time.Second)
	first.pick("track|a|y", 1, "click", 2*time.Second)
	second := startSearch(ctx, t, store, user, tag+"a", base.Add(time.Hour), "track|a|x", "track|a|y")
	second.click("track|a|y", 1, time.Second)

	got := signalsOf(ctx, t, store, tag)

	if len(got.Taps) != 2 {
		t.Fatalf("taps = %+v, want one per search and result", got.Taps)
	}
	if !got.Taps[0].At.Equal(base.Add(time.Second)) && !got.Taps[1].At.Equal(base.Add(time.Second)) {
		t.Errorf("taps = %+v, want the earliest event of the click and pick kept", got.Taps)
	}
}

func TestPostgresEventStore_Signals_APickIsNamedByItsSignatureNeverByItsPosition(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	user := newEventTestUser(ctx, t, pool)
	tag := "pick-" + ids.Real().String() + " "
	base := time.Date(2099, 2, 1, 0, 0, 0, 0, time.UTC)
	sectionRelative := startSearch(ctx, t, store, user, tag+"section", base, "track|p|x", "track|p|y", "track|p|z")
	sectionRelative.pick("track|p|z", 0, "click", time.Second)
	added := startSearch(ctx, t, store, user, tag+"added", base.Add(time.Hour), "track|q|x", "track|q|y")
	added.pick("track|q|y", 0, "library_add", time.Second)
	noSignature := startSearch(ctx, t, store, user, tag+"nosig", base.Add(2*time.Hour), "track|r|x", "track|r|y")
	noSignature.pickWithoutSignature(0, time.Second)
	unknown := startSearch(ctx, t, store, user, tag+"unknown via", base.Add(3*time.Hour), "track|s|x")
	unknown.pick("track|s|x", 0, "swipe", time.Second)

	got := signalsOf(ctx, t, store, tag)

	signatures := map[string]string{}
	for _, tap := range got.Taps {
		signatures[tap.QueryNorm] = tap.Signature
	}
	want := map[string]string{tag + "section": "track|p|z", tag + "added": "track|q|y"}
	if !maps.Equal(signatures, want) {
		t.Errorf("taps by query = %v, want %v: a section-relative position, a missing signature and an unknown via name nothing but the signature a pick carries", signatures, want)
	}
}

func TestPostgresEventStore_Signals_ARefineWithoutAPickRefusesTheTopShownResult(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	user := newEventTestUser(ctx, t, pool)
	tag := "refine-" + ids.Real().String() + " "
	base := time.Date(2099, 3, 1, 0, 0, 0, 0, time.UTC)
	refined := startSearch(ctx, t, store, user, tag+"refined", base, "track|top|x", "track|next|x")
	refined.end(4200, true, 5*time.Second)
	left := startSearch(ctx, t, store, user, tag+"left", base.Add(time.Hour), "track|left|x")
	left.then(domain.InteractionTypeSearchEnded, time.Second, domain.Field("no_pick", true))
	picked := startSearch(ctx, t, store, user, tag+"picked", base.Add(2*time.Hour), "track|picked|x")
	picked.pick("track|picked|x", 0, "click", time.Second)
	picked.end(900, false, 2*time.Second)
	clickedThenRefined := startSearch(ctx, t, store, user, tag+"clicked", base.Add(3*time.Hour), "track|c|x")
	clickedThenRefined.click("track|c|x", 0, time.Second)
	clickedThenRefined.end(900, true, 2*time.Second)

	got := signalsOf(ctx, t, store, tag)

	if len(got.Refusals) != 1 {
		t.Fatalf("refusals = %+v, want only the search that was refined with no pick", got.Refusals)
	}
	refusal := got.Refusals[0]
	if refusal.QueryNorm != tag+"refined" || refusal.Signature != "track|top|x" || !refusal.At.Equal(base.Add(5*time.Second)) || refusal.SearchID != refined.id {
		t.Errorf("refusal = %+v, want the top shown result of the refined search at the time it ended", refusal)
	}
}

func TestPostgresEventStore_Signals_SkipsAClickWhoseQueryTextIsGone(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	user := newEventTestUser(ctx, t, pool)
	tag := "erased-" + ids.Real().String() + " "
	base := time.Date(2099, 6, 1, 0, 0, 0, 0, time.UTC)
	kept := startSearch(ctx, t, store, user, tag+"kept", base, "track|k|x")
	kept.click("track|k|x", 0, time.Second)
	erased := startSearch(ctx, t, store, user, tag+"erased", base.Add(time.Hour), "track|e|x")
	erased.click("track|e|x", 0, time.Second)
	if _, err := pool.Exec(ctx, `UPDATE search_events SET query_norm = NULL WHERE user_id = $1 AND query_norm = $2`, user.UUID(), tag+"erased"); err != nil {
		t.Fatal(err)
	}

	taps := signalsOf(ctx, t, store, tag).Taps

	if len(taps) != 1 || taps[0].QueryNorm != tag+"kept" {
		t.Errorf("taps = %+v, want the erased query skipped", taps)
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
