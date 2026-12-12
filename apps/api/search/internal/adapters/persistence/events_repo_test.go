package persistence_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/timingtest"
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPostgresEventStore_AppendAndRead(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t),
			`DELETE FROM search_events WHERE user_id = $1`, userId.UUID())
	})

	event := domain.InteractionEvent{
		UserId:    userId,
		Type:      domain.InteractionTypeSearchPerformed,
		QueryNorm: "kendrick lamar",
		Payload: memory.Payload(map[string]any{
			"result_count": 12,
			"zero_result":  false,
		}),
	}

	if err := store.Append(ctx, event); err != nil {
		t.Fatalf("Append: %v", err)
	}

	var (
		eventType string
		queryNorm *string
		payload   []byte
	)
	err := pool.QueryRow(ctx,
		`SELECT event_type, query_norm, payload FROM search_events WHERE user_id = $1`,
		userId.UUID(),
	).Scan(&eventType, &queryNorm, &payload)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}

	if eventType != "search_performed" {
		t.Errorf("event_type = %q, want search_performed", eventType)
	}
	if queryNorm == nil || *queryNorm != "kendrick lamar" {
		t.Errorf("query_norm = %v, want kendrick lamar", queryNorm)
	}

	var got map[string]any
	if err := json.Unmarshal(payload, &got); err != nil {
		t.Fatalf("payload unmarshal: %v", err)
	}
	if rc, ok := got["result_count"].(float64); !ok || rc != 12 {
		t.Errorf("payload result_count = %v, want 12", got["result_count"])
	}
}

func TestPostgresEventStore_Append_StoresTheCorrelationIdOnlyWhenGiven(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM search_events WHERE user_id = $1`, userId.UUID())
	})

	for _, event := range []domain.InteractionEvent{
		{UserId: userId, Type: domain.InteractionTypeSkip, CorrelationId: "corr-1", Payload: memory.Payload(map[string]any{"dwell_ms": 1})},
		{UserId: userId, Type: domain.InteractionTypePlay, Payload: memory.Payload(map[string]any{"video_id": "a"})},
	} {
		if err := store.Append(ctx, event); err != nil {
			t.Fatalf("Append: %v", err)
		}
	}

	var withID, withoutID *string
	if err := pool.QueryRow(ctx, `SELECT correlation_id FROM search_events WHERE user_id = $1 AND event_type = 'skip'`, userId.UUID()).Scan(&withID); err != nil {
		t.Fatalf("read skip: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT correlation_id FROM search_events WHERE user_id = $1 AND event_type = 'play'`, userId.UUID()).Scan(&withoutID); err != nil {
		t.Fatalf("read play: %v", err)
	}
	if withID == nil || *withID != "corr-1" {
		t.Errorf("correlation_id = %v, want corr-1", withID)
	}
	if withoutID != nil {
		t.Errorf("correlation_id = %q, want NULL when none was sent", *withoutID)
	}
}

func TestPostgresEventStore_NilPayloadAndQuery(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	ctx := t.Context()
	userId := ids.NewUserId(ids.Real())

	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t),
			`DELETE FROM search_events WHERE user_id = $1`, userId.UUID())
	})

	event := domain.InteractionEvent{
		UserId: userId,
		Type:   domain.InteractionTypeWrongAlbum,
	}

	if err := store.Append(ctx, event); err != nil {
		t.Fatalf("Append: %v", err)
	}

	var (
		eventType string
		queryNorm *string
		payload   []byte
	)
	err := pool.QueryRow(ctx,
		`SELECT event_type, query_norm, payload FROM search_events WHERE user_id = $1`,
		userId.UUID(),
	).Scan(&eventType, &queryNorm, &payload)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}

	if eventType != "wrong_album" {
		t.Errorf("event_type = %q, want wrong_album", eventType)
	}
	if queryNorm != nil {
		t.Errorf("query_norm = %v, want NULL", *queryNorm)
	}
	if string(payload) != "{}" {
		t.Errorf("payload = %q, want {}", string(payload))
	}
}

func TestPostgresEventStore_Append_StampsAnEventWithoutATimeFromTheInjectedClock(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	manual := clocktest.NewManual(time.Date(2026, time.March, 4, 10, 0, 0, 0, time.UTC))
	store := persistence.NewPostgresEventStore(pool, manual.Func())
	userId := ids.NewUserId(ids.Real())
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM search_events WHERE user_id = $1`, userId.UUID())
	})

	if err := store.Append(t.Context(), domain.InteractionEvent{UserId: userId, Type: domain.InteractionTypePlay}); err != nil {
		t.Fatalf("Append: %v", err)
	}

	var occurredAt time.Time
	if err := pool.QueryRow(t.Context(), `SELECT occurred_at FROM search_events WHERE user_id = $1`, userId.UUID()).Scan(&occurredAt); err != nil {
		t.Fatalf("read occurred_at: %v", err)
	}
	if want := manual.Now(); !occurredAt.Equal(want) {
		t.Errorf("occurred_at = %v, want %v from the injected clock", occurredAt, want)
	}
}

func TestNewPostgresEventStore_PanicsOnANilClock(t *testing.T) {
	timingtest.ExpectPanic(t, "NewPostgresEventStore without a clock did not panic", func() {
		persistence.NewPostgresEventStore(nil, nil)
	})
}

func seedObservation(t *testing.T, store *persistence.PostgresEventStore, at time.Time, artistRef string, releases, single int, counts map[string]int) {
	t.Helper()
	if err := store.Append(t.Context(), domain.InteractionEvent{
		OccurredAt: at,
		UserId:     ids.SystemUserId(),
		Type:       domain.InteractionTypeDiscographyObserved,
		Payload: memory.Payload(map[string]any{
			"artist_ref":      artistRef,
			"releases":        releases,
			"single_provider": single,
			"provider_counts": counts,
		}),
	}); err != nil {
		t.Fatalf("append %s: %v", artistRef, err)
	}
}

func seedObservationWithNoID(t *testing.T, store *persistence.PostgresEventStore, at time.Time, artistRef string, releases, single, noID int, counts map[string]int) {
	t.Helper()
	if err := store.Append(t.Context(), domain.InteractionEvent{
		OccurredAt: at,
		UserId:     ids.SystemUserId(),
		Type:       domain.InteractionTypeDiscographyObserved,
		Payload: memory.Payload(map[string]any{
			"artist_ref":            artistRef,
			"releases":              releases,
			"single_provider":       single,
			"single_provider_no_id": noID,
			"provider_counts":       counts,
		}),
	}); err != nil {
		t.Fatalf("append %s: %v", artistRef, err)
	}
}

func discographyRefs(cases []ports.DiscographyCase) []string {
	out := make([]string, len(cases))
	for i, c := range cases {
		out[i] = c.ArtistRef
	}
	return out
}

func TestPostgresEventStore_DiscographyQuality_WorstFirstAndRegroup(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	claimDiscographyObservations(t, pool)

	now := clock.Now().UTC()
	seedObservation(t, store, now.Add(-1*time.Hour), "spotify:clean", 10, 0, map[string]int{"spotify": 10, "musicbrainz": 10})
	seedObservation(t, store, now.Add(-2*time.Hour), "spotify:worst", 10, 9, map[string]int{"spotify": 10, "musicbrainz": 1})
	seedObservation(t, store, now.Add(-48*time.Hour), "spotify:worst", 4, 0, map[string]int{"spotify": 4})
	seedObservation(t, store, now.Add(-3*time.Hour), "deezer:mid", 10, 5, map[string]int{"deezer": 8, "musicbrainz": 4})

	since := now.AddDate(0, 0, -30)

	byArtist, err := store.DiscographyQuality(t.Context(), since, ports.GroupByArtist, 200)
	if err != nil {
		t.Fatalf("DiscographyQuality(artist): %v", err)
	}
	if len(byArtist) != 3 {
		t.Fatalf("cases = %d, want 3 (latest-per-artist)", len(byArtist))
	}
	if byArtist[0].ArtistRef != "spotify:worst" || byArtist[0].Releases != 10 {
		t.Fatalf("worst-first head = %+v, want spotify:worst releases=10 (latest, not stale)", byArtist[0])
	}
	if got, want := discographyRefs(byArtist), []string{"spotify:worst", "deezer:mid", "spotify:clean"}; !sameOrder(got, want) {
		t.Fatalf("by=artist order = %v, want %v", got, want)
	}

	byProvider, err := store.DiscographyQuality(t.Context(), since, ports.GroupByProvider, 200)
	if err != nil {
		t.Fatalf("DiscographyQuality(provider): %v", err)
	}
	if got, want := discographyRefs(byProvider), []string{"spotify:worst", "deezer:mid", "spotify:clean"}; !sameOrder(got, want) {
		t.Fatalf("by=provider order = %v, want %v", got, want)
	}
}

func TestPostgresEventStore_DiscographyQuality_IDAnchoredRanking(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	claimDiscographyObservations(t, pool)

	now := clock.Now().UTC()
	seedObservationWithNoID(t, store, now.Add(-1*time.Hour), "spotify:id-verified", 10, 10, 0, map[string]int{"spotify": 10})
	seedObservationWithNoID(t, store, now.Add(-2*time.Hour), "deezer:no-id", 10, 3, 3, map[string]int{"deezer": 7, "musicbrainz": 3})

	since := now.AddDate(0, 0, -30)
	cases, err := store.DiscographyQuality(t.Context(), since, ports.GroupByArtist, 200)
	if err != nil {
		t.Fatalf("DiscographyQuality: %v", err)
	}
	if got, want := discographyRefs(cases), []string{"deezer:no-id", "spotify:id-verified"}; !sameOrder(got, want) {
		t.Fatalf("id-anchored order = %v, want %v (no-id artist first; id-verified single-provider is not a top suspect)", got, want)
	}
	if cases[0].SingleProviderNoID != 3 {
		t.Fatalf("served single_provider_no_id = %d, want 3", cases[0].SingleProviderNoID)
	}
}

func claimDiscographyObservations(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	dbtest.ExclusiveDiscographyObservations(t, pool)
	clearDiscographyObserved := func() {
		_, _ = pool.Exec(t.Context(),
			`DELETE FROM search_events WHERE event_type = 'discography_observed'`)
	}
	clearDiscographyObserved()
	t.Cleanup(clearDiscographyObserved)
}

func TestPostgresEventStore_SuspectRate_WindowedRealOpens(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	claimDiscographyObservations(t, pool)

	now := clock.Now().UTC()
	newest := now.Add(-1 * time.Hour)
	seedObservationWithNoID(t, store, newest, "a", 10, 3, 3, map[string]int{"deezer": 7, "musicbrainz": 3})
	seedObservationWithNoID(t, store, now.Add(-2*time.Hour), "b", 8, 2, 1, map[string]int{"spotify": 6, "deezer": 2})
	seedObservationWithNoID(t, store, now.Add(-3*time.Hour), "c", 5, 5, 0, map[string]int{"spotify": 5})

	got, err := store.SuspectRate(t.Context(), now.AddDate(0, 0, -30))
	if err != nil {
		t.Fatalf("SuspectRate: %v", err)
	}
	if want := 2.0 / 3.0; got.Rate < want-1e-9 || got.Rate > want+1e-9 {
		t.Fatalf("rate = %v, want %v (2 of 3 opens fired the top suspect)", got.Rate, want)
	}
	if diff := got.LastSample.Sub(newest); diff < -time.Second || diff > time.Second {
		t.Fatalf("last sample = %v, want ~%v (the most recent open)", got.LastSample, newest)
	}
}

func clearSystemNonDiscographyEvents(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	_, _ = pool.Exec(timingtest.CleanupContext(t),
		`DELETE FROM search_events WHERE user_id = $1 AND event_type IN ('search_performed', 'play')`,
		ids.SystemUserId())
}

func TestPostgresEventStore_SuspectRate_EvalRunLeavesNoSystemEvents(t *testing.T) {
	pool := dbtest.Pool(t)
	t.Run("eval run", TestPostgresEventStore_SuspectRate_EvalRunDoesNotMoveIt)

	var left int
	if err := pool.QueryRow(t.Context(),
		`SELECT count(*) FROM search_events WHERE user_id = $1 AND event_type IN ('search_performed', 'play')`,
		ids.SystemUserId()).Scan(&left); err != nil {
		t.Fatalf("count leftovers: %v", err)
	}
	if left != 0 {
		t.Fatalf("system search_performed/play rows left behind = %d, want 0", left)
	}
}

func TestPostgresEventStore_SuspectRate_EvalRunDoesNotMoveIt(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	t.Cleanup(func() { clearSystemNonDiscographyEvents(t, pool) })
	claimDiscographyObservations(t, pool)

	now := clock.Now().UTC()
	since := now.AddDate(0, 0, -30)
	seedObservationWithNoID(t, store, now.Add(-1*time.Hour), "suspect", 4, 4, 4, map[string]int{"deezer": 4})
	seedObservationWithNoID(t, store, now.Add(-2*time.Hour), "clean", 4, 0, 0, map[string]int{"spotify": 2, "deezer": 2})

	before, err := store.SuspectRate(t.Context(), since)
	if err != nil {
		t.Fatalf("SuspectRate before: %v", err)
	}

	for i := 0; i < 20; i++ {
		at := now.Add(-time.Duration(i) * time.Minute)
		seedNonDiscographyEvent(t, store, at, domain.InteractionTypeSearchPerformed)
		seedNonDiscographyEvent(t, store, at, domain.InteractionTypePlay)
	}

	after, err := store.SuspectRate(t.Context(), since)
	if err != nil {
		t.Fatalf("SuspectRate after: %v", err)
	}
	if after.Rate != before.Rate {
		t.Fatalf("an eval run moved the suspect rate: before=%v after=%v (rate must count real opens only)",
			before.Rate, after.Rate)
	}
}

func TestPostgresEventStore_SuspectRate_EmptyWindowIsZero(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	claimDiscographyObservations(t, pool)

	got, err := store.SuspectRate(t.Context(), clock.Now().UTC().AddDate(0, 0, -30))
	if err != nil {
		t.Fatalf("SuspectRate: %v", err)
	}
	if got.Rate != 0 {
		t.Fatalf("rate = %v, want 0 for an empty window", got.Rate)
	}
	if !got.LastSample.IsZero() {
		t.Fatalf("last sample = %v, want zero for an empty window", got.LastSample)
	}
}

func seedNonDiscographyEvent(t *testing.T, store *persistence.PostgresEventStore, at time.Time, eventType domain.InteractionType) {
	t.Helper()
	if err := store.Append(t.Context(), domain.InteractionEvent{
		OccurredAt: at,
		UserId:     ids.SystemUserId(),
		Type:       eventType,
		Payload:    memory.Payload(map[string]any{"result_signature": "synthetic"}),
	}); err != nil {
		t.Fatalf("append %s: %v", eventType, err)
	}
}

func sameOrder(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func remainingDiscographyRefs(t *testing.T, pool *pgxpool.Pool) map[string]bool {
	t.Helper()
	rows, err := pool.Query(t.Context(),
		`SELECT payload->>'artist_ref' FROM search_events WHERE event_type = 'discography_observed'`)
	if err != nil {
		t.Fatalf("list remaining rows: %v", err)
	}
	defer rows.Close()
	refs := map[string]bool{}
	for rows.Next() {
		var ref string
		if err := rows.Scan(&ref); err != nil {
			t.Fatalf("scan remaining ref: %v", err)
		}
		refs[ref] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate remaining refs: %v", err)
	}
	return refs
}

func TestPostgresEventStore_PruneDiscographyObserved(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	claimDiscographyObservations(t, pool)

	now := clock.Now().UTC()
	counts := map[string]int{"spotify": 10, "musicbrainz": 2}

	seedObservation(t, store, now.Add(-1*time.Hour), "spotify:fresh", 10, 8, counts)
	seedObservation(t, store, now.AddDate(0, 0, -365), "spotify:midwindow", 10, 8, counts)
	const discographyRetentionWindow = 400 * 24 * time.Hour
	seedObservation(t, store, now.Add(-discographyRetentionWindow), "spotify:boundary", 10, 8, counts)
	seedObservation(t, store, now.Add(-discographyRetentionWindow-24*time.Hour), "spotify:ancient", 10, 8, counts)

	pruned, err := store.PruneDiscographyObserved(t.Context(), now)
	if err != nil {
		t.Fatalf("PruneDiscographyObserved: %v", err)
	}
	if pruned != 1 {
		t.Fatalf("pruned = %d, want 1 (only the row past the retention window)", pruned)
	}

	remaining := remainingDiscographyRefs(t, pool)
	if remaining["spotify:ancient"] {
		t.Fatalf("ancient row survived the prune: %v", remaining)
	}
	for _, ref := range []string{"spotify:fresh", "spotify:midwindow", "spotify:boundary"} {
		if !remaining[ref] {
			t.Fatalf("in-window row %s was evicted (prune deleted in-window data): %v", ref, remaining)
		}
	}

	since := now.AddDate(0, 0, -365)
	cases, err := store.DiscographyQuality(t.Context(), since, ports.GroupByArtist, 200)
	if err != nil {
		t.Fatalf("DiscographyQuality: %v", err)
	}
	for _, c := range cases {
		if c.ArtistRef == "spotify:ancient" {
			t.Fatalf("evicted row reached the aggregate read: %+v", c)
		}
	}
}

func TestPostgresEventStore_PruneDiscographyObserved_Idempotent(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	claimDiscographyObservations(t, pool)

	now := clock.Now().UTC()
	seedObservation(t, store, now.Add(-1*time.Hour), "spotify:fresh", 10, 8, map[string]int{"spotify": 10})

	first, err := store.PruneDiscographyObserved(t.Context(), now)
	if err != nil {
		t.Fatalf("first prune: %v", err)
	}
	second, err := store.PruneDiscographyObserved(t.Context(), now)
	if err != nil {
		t.Fatalf("second prune: %v", err)
	}
	if first != 0 || second != 0 {
		t.Fatalf("prune removed in-window rows: first=%d second=%d, want 0 and 0", first, second)
	}
	if refs := remainingDiscographyRefs(t, pool); !refs["spotify:fresh"] {
		t.Fatalf("in-window row lost across repeated prunes: %v", refs)
	}
}

const writeOnlyEventRetention = 30 * 24 * time.Hour

var retentionPolicy = []struct {
	eventType domain.InteractionType
	window    time.Duration
}{
	{domain.InteractionTypeSearchPerformed, persistence.AggregateEventRetention},
	{domain.InteractionTypeResultClicked, persistence.AggregateEventRetention},
	{domain.InteractionTypePlay, persistence.AggregateEventRetention},
	{domain.InteractionTypeSkip, persistence.AggregateEventRetention},
	{domain.InteractionTypeCompleted, persistence.AggregateEventRetention},
	{domain.InteractionTypeLibraryAdd, persistence.AggregateEventRetention},
	{domain.InteractionTypeWrongAlbum, persistence.AggregateEventRetention},
	{domain.InteractionTypeResultsShown, writeOnlyEventRetention},
	{domain.InteractionTypeSearchFailed, writeOnlyEventRetention},
	{domain.InteractionTypeSearchDegraded, writeOnlyEventRetention},
	{domain.InteractionTypePlaybackHealth, writeOnlyEventRetention},
	{domain.InteractionTypeDetailHealth, writeOnlyEventRetention},
	{domain.InteractionTypeAcquisitionUi, writeOnlyEventRetention},
	{domain.InteractionTypeClientError, writeOnlyEventRetention},
	{domain.InteractionTypeUserAction, writeOnlyEventRetention},
	{domain.InteractionTypeFailureShown, writeOnlyEventRetention},
	{domain.InteractionTypeSseReconnect, writeOnlyEventRetention},
	{domain.InteractionTypeOutboxFlushFailed, writeOnlyEventRetention},
	{domain.InteractionTypeDownloadFailed, writeOnlyEventRetention},
	{domain.InteractionTypeAuthFailed, writeOnlyEventRetention},
	{domain.InteractionTypeScreenView, writeOnlyEventRetention},
	{domain.InteractionTypePlayStart, writeOnlyEventRetention},
	{domain.InteractionTypeActionPerformed, writeOnlyEventRetention},
	{domain.InteractionTypeSearchSubmitted, writeOnlyEventRetention},
	{domain.InteractionTypeSuggestRequested, writeOnlyEventRetention},
	{domain.InteractionTypeSuggestionsShown, writeOnlyEventRetention},
	{domain.InteractionTypeSuggestionPicked, writeOnlyEventRetention},
	{domain.InteractionTypeResultPicked, writeOnlyEventRetention},
	{domain.InteractionTypeSearchEnded, writeOnlyEventRetention},
	{domain.InteractionTypeScrolledToEndOfPage, writeOnlyEventRetention},
	{domain.InteractionTypeResultTapped, writeOnlyEventRetention},
	{domain.InteractionTypeDetailShown, writeOnlyEventRetention},
	{domain.InteractionTypeDetailSettled, writeOnlyEventRetention},
	{domain.InteractionTypeDetailLeft, writeOnlyEventRetention},
	{domain.InteractionTypeAddTapped, writeOnlyEventRetention},
	{domain.InteractionTypeRowShowsAdded, writeOnlyEventRetention},
	{domain.InteractionTypeTrackCreatedResponse, writeOnlyEventRetention},
	{domain.InteractionTypeLibraryOpened, writeOnlyEventRetention},
	{domain.InteractionTypeLibraryFirstPageShown, writeOnlyEventRetention},
	{domain.InteractionTypeListEndNear, writeOnlyEventRetention},
	{domain.InteractionTypeNextPageShown, writeOnlyEventRetention},
	{domain.InteractionTypeTrackRowShown, writeOnlyEventRetention},
	{domain.InteractionTypePlaylistChangeRequested, writeOnlyEventRetention},
	{domain.InteractionTypePlaylistChangeFinished, writeOnlyEventRetention},
	{domain.InteractionTypeSelectionActionConfirmed, writeOnlyEventRetention},
	{domain.InteractionTypeSelectionActionFinished, writeOnlyEventRetention},
	{domain.InteractionTypeTrackSaveRequested, writeOnlyEventRetention},
	{domain.InteractionTypeTrackPlayable, writeOnlyEventRetention},
	{domain.InteractionTypeAcquireFinished, writeOnlyEventRetention},
	{domain.InteractionTypeRetryTapped, writeOnlyEventRetention},
	{domain.InteractionTypeDownloadBarShowsTrackName, writeOnlyEventRetention},
	{domain.InteractionTypeServerStateChanged, writeOnlyEventRetention},
	{domain.InteractionTypeStatusShown, writeOnlyEventRetention},
	{domain.InteractionTypeClearHistoryConfirmed, writeOnlyEventRetention},
	{domain.InteractionTypeHistoryClearFinished, writeOnlyEventRetention},
	{domain.InteractionTypeSearchHistoryRead, writeOnlyEventRetention},
	{domain.InteractionTypeBackfillTapped, writeOnlyEventRetention},
	{domain.InteractionTypeBackfillFinished, writeOnlyEventRetention},
	{domain.InteractionTypeRemoveDownloadsConfirmed, writeOnlyEventRetention},
	{domain.InteractionTypeRemoveResultShown, writeOnlyEventRetention},
	{domain.InteractionTypeSaveRequested, writeOnlyEventRetention},
	{domain.InteractionTypeRemoveRequested, writeOnlyEventRetention},
	{domain.InteractionTypeRemoveFinished, writeOnlyEventRetention},
	{domain.InteractionTypeSigninSubmitted, writeOnlyEventRetention},
	{domain.InteractionTypeSessionEstablished, writeOnlyEventRetention},
	{domain.InteractionTypeOauthStarted, writeOnlyEventRetention},
	{domain.InteractionTypeOauthReturned, writeOnlyEventRetention},
	{domain.InteractionTypeOauthFinished, writeOnlyEventRetention},
	{domain.InteractionTypeSignupSubmitted, writeOnlyEventRetention},
	{domain.InteractionTypeSignupResult, writeOnlyEventRetention},
	{domain.InteractionTypeMailRequestSent, writeOnlyEventRetention},
	{domain.InteractionTypeMailHandoffReported, writeOnlyEventRetention},
	{domain.InteractionTypeRecoverSubmitted, writeOnlyEventRetention},
	{domain.InteractionTypeCheckEmailNoticeShown, writeOnlyEventRetention},
	{domain.InteractionTypeAuthLinkOpened, writeOnlyEventRetention},
	{domain.InteractionTypeLinkOutcomeShown, writeOnlyEventRetention},
	{domain.InteractionTypePasswordSubmitted, writeOnlyEventRetention},
	{domain.InteractionTypePasswordUpdated, writeOnlyEventRetention},
	{domain.InteractionTypeOthersRevokeFinished, writeOnlyEventRetention},
	{domain.InteractionTypeAppOpened, writeOnlyEventRetention},
	{domain.InteractionTypeSessionResolved, writeOnlyEventRetention},
	{domain.InteractionTypeRefreshStarted, writeOnlyEventRetention},
	{domain.InteractionTypeRefreshDone, writeOnlyEventRetention},
	{domain.InteractionTypeRefreshFailed, writeOnlyEventRetention},
	{domain.InteractionTypeSessionState, writeOnlyEventRetention},
	{domain.InteractionTypeSignoutConfirmed, writeOnlyEventRetention},
	{domain.InteractionTypeSignedOutScreenShown, writeOnlyEventRetention},
	{domain.InteractionTypeSignoutFinished, writeOnlyEventRetention},
	{domain.InteractionTypeProcessStarted, writeOnlyEventRetention},
	{domain.InteractionTypeAppUsable, writeOnlyEventRetention},
	{domain.InteractionTypeFirstFrame, writeOnlyEventRetention},
	{domain.InteractionTypeAppForegrounded, writeOnlyEventRetention},
	{domain.InteractionTypeAppBackgrounded, writeOnlyEventRetention},
	{domain.InteractionTypeNavTapped, writeOnlyEventRetention},
	{domain.InteractionTypeScreenContentVisible, writeOnlyEventRetention},
	{domain.InteractionTypePageHidden, writeOnlyEventRetention},
	{domain.InteractionTypeForegroundHourCounted, writeOnlyEventRetention},
	{domain.InteractionTypeAnimationSampled, writeOnlyEventRetention},
	{domain.InteractionTypeSessionStarted, writeOnlyEventRetention},
	{domain.InteractionTypeSessionEnded, writeOnlyEventRetention},
	{domain.InteractionTypeUserDayEnded, writeOnlyEventRetention},
	{domain.InteractionTypePlayRequested, writeOnlyEventRetention},
	{domain.InteractionTypeAudioAudible, writeOnlyEventRetention},
	{domain.InteractionTypeTrackEnded, writeOnlyEventRetention},
	{domain.InteractionTypeTrackLeft, writeOnlyEventRetention},
	{domain.InteractionTypeQueueRestored, writeOnlyEventRetention},
	{domain.InteractionTypeSaveReady, writeOnlyEventRetention},
	{domain.InteractionTypeSaveFinished, writeOnlyEventRetention},
	{domain.InteractionTypeSaveStateShown, writeOnlyEventRetention},
	{domain.InteractionTypeStorageShown, writeOnlyEventRetention},
	{domain.InteractionTypeSavedListShown, writeOnlyEventRetention},
	{domain.InteractionTypeSavedVerified, writeOnlyEventRetention},
}

func newEventOwner(t *testing.T, pool *pgxpool.Pool) ids.UserId {
	t.Helper()
	owner := ids.NewUserId(ids.Real())
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM search_events WHERE user_id = $1`, owner.UUID())
	})
	return owner
}

func seedEvent(t *testing.T, store *persistence.PostgresEventStore, owner ids.UserId, at time.Time, eventType domain.InteractionType) {
	t.Helper()
	if err := store.Append(t.Context(), domain.InteractionEvent{
		OccurredAt: at,
		UserId:     owner,
		Type:       eventType,
		Payload:    memory.Payload(map[string]any{}),
	}); err != nil {
		t.Fatalf("append %s: %v", eventType, err)
	}
}

func countEventsOfType(t *testing.T, pool *pgxpool.Pool, owner ids.UserId, eventType domain.InteractionType) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(),
		`SELECT COUNT(*) FROM search_events WHERE user_id = $1 AND event_type = $2`,
		owner.UUID(), eventType.String()).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", eventType, err)
	}
	return n
}

func deleteOwnEvents(t *testing.T, pool *pgxpool.Pool, owner ids.UserId) {
	t.Helper()
	if _, err := pool.Exec(t.Context(),
		`DELETE FROM search_events WHERE user_id = $1`, owner.UUID()); err != nil {
		t.Fatalf("clean own events: %v", err)
	}
}

func TestRetentionPolicy_NamesEveryEventTypeButDiscographyObserved(t *testing.T) {
	listed := map[domain.InteractionType]bool{}
	for _, ret := range retentionPolicy {
		listed[ret.eventType] = true
	}
	for et := domain.InteractionTypeUnknown + 1; et.String() != "unknown"; et++ {
		if et != domain.InteractionTypeDiscographyObserved && !listed[et] {
			t.Errorf("event type %s has no retention window in this test's policy table", et)
		}
	}
}

func TestPostgresEventStore_PruneEvents_PerTypeWindow(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	now := clock.Now().UTC()

	for _, ret := range retentionPolicy {
		t.Run(ret.eventType.String(), func(t *testing.T) {
			owner := newEventOwner(t, pool)

			seedEvent(t, store, owner, now.Add(-1*time.Hour), ret.eventType)
			seedEvent(t, store, owner, now.Add(-ret.window), ret.eventType)
			seedEvent(t, store, owner, now.Add(-ret.window-24*time.Hour), ret.eventType)

			pruned, err := store.PruneEvents(t.Context(), now)
			if err != nil {
				t.Fatalf("PruneEvents: %v", err)
			}
			if pruned < 1 {
				t.Fatalf("pruned = %d, want >= 1 (the row past %s's window)", pruned, ret.eventType)
			}
			if got := countEventsOfType(t, pool, owner, ret.eventType); got != 2 {
				t.Fatalf("%s rows after prune = %d, want 2 (in-window + boundary survive, ancient evicted)",
					ret.eventType, got)
			}
		})
	}
}

func TestPostgresEventStore_PruneEvents_LeavesDiscographyObserved(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	dbtest.ExclusiveDiscographyObservations(t, pool)
	owner := newEventOwner(t, pool)

	now := clock.Now().UTC()
	seedEvent(t, store, owner, now.Add(-persistence.AggregateEventRetention-30*24*time.Hour), domain.InteractionTypeDiscographyObserved)
	seedEvent(t, store, newEventOwner(t, pool), now.Add(-time.Hour), domain.InteractionTypeDiscographyObserved)

	if _, err := store.PruneEvents(t.Context(), now); err != nil {
		t.Fatalf("PruneEvents: %v", err)
	}
	if got := countEventsOfType(t, pool, owner, domain.InteractionTypeDiscographyObserved); got != 1 {
		t.Fatalf("discography_observed rows after PruneEvents = %d, want 1 (untouched)", got)
	}
}

var userTelemetryTypes = []domain.InteractionType{
	domain.InteractionTypePlaybackHealth, domain.InteractionTypeUserAction, domain.InteractionTypeFailureShown,
	domain.InteractionTypeSseReconnect, domain.InteractionTypeOutboxFlushFailed, domain.InteractionTypeDownloadFailed,
}

func TestPostgresEventStore_PruneEvents_UserTelemetryFollowsHealthRetention(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	now := clock.Now().UTC()
	types := userTelemetryTypes
	owner := newEventOwner(t, pool)
	clean := func() { deleteOwnEvents(t, pool, owner) }

	day := 24 * time.Hour
	ages := []time.Duration{
		time.Hour, 3 * day, 6 * day, 8 * day, 13 * day, 15 * day, 29 * day, 31 * day,
		45 * day, 61 * day, 89 * day, 91 * day, 181 * day, 366 * day, 800 * day,
	}
	for _, age := range ages {
		t.Run(age.String(), func(t *testing.T) {
			clean()
			for _, et := range types {
				seedEvent(t, store, owner, now.Add(-age), et)
			}

			if _, err := store.PruneEvents(t.Context(), now); err != nil {
				t.Fatalf("PruneEvents: %v", err)
			}
			health := countEventsOfType(t, pool, owner, domain.InteractionTypePlaybackHealth)
			for _, et := range types[1:] {
				if got := countEventsOfType(t, pool, owner, et); got != health {
					t.Errorf("%s rows aged %s after prune = %d, want %d (same as playback_health)",
						et, age, got, health)
				}
			}
		})
	}
}

func TestPostgresEventStore_PruneEvents_VeryOldUserTelemetryIsEvicted(t *testing.T) {
	pool := dbtest.Pool(t)
	store := persistence.NewPostgresEventStore(pool, clock.Now)
	now := clock.Now().UTC()
	owner := newEventOwner(t, pool)
	for _, et := range userTelemetryTypes[1:] {
		seedEvent(t, store, owner, now.Add(-800*24*time.Hour), et)
	}
	if _, err := store.PruneEvents(t.Context(), now); err != nil {
		t.Fatalf("PruneEvents: %v", err)
	}
	for _, et := range userTelemetryTypes[1:] {
		if got := countEventsOfType(t, pool, owner, et); got != 0 {
			t.Errorf("%s rows aged 800d after prune = %d, want 0", et, got)
		}
	}
}
