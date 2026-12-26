package persistence_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/core"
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

	event := core.InteractionEvent{
		UserId:    userId,
		Type:      core.InteractionTypeSearchPerformed,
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

	for _, event := range []core.InteractionEvent{
		{UserId: userId, Type: core.InteractionTypeSkip, CorrelationId: "corr-1", Payload: memory.Payload(map[string]any{"dwell_ms": 1})},
		{UserId: userId, Type: core.InteractionTypePlay, Payload: memory.Payload(map[string]any{"video_id": "a"})},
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

	event := core.InteractionEvent{
		UserId: userId,
		Type:   core.InteractionTypeWrongAlbum,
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

	if err := store.Append(t.Context(), core.InteractionEvent{UserId: userId, Type: core.InteractionTypePlay}); err != nil {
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

const writeOnlyEventRetention = 30 * 24 * time.Hour

var retentionPolicy = []struct {
	eventType core.InteractionType
	window    time.Duration
}{
	{core.InteractionTypeSearchPerformed, persistence.AggregateEventRetention},
	{core.InteractionTypeResultClicked, persistence.AggregateEventRetention},
	{core.InteractionTypePlay, persistence.AggregateEventRetention},
	{core.InteractionTypeSkip, persistence.AggregateEventRetention},
	{core.InteractionTypeCompleted, persistence.AggregateEventRetention},
	{core.InteractionTypeLibraryAdd, persistence.AggregateEventRetention},
	{core.InteractionTypeWrongAlbum, persistence.AggregateEventRetention},
	{core.InteractionTypeDiscographyObserved, writeOnlyEventRetention},
	{core.InteractionTypeResultsShown, writeOnlyEventRetention},
	{core.InteractionTypeSearchFailed, writeOnlyEventRetention},
	{core.InteractionTypeSearchDegraded, writeOnlyEventRetention},
	{core.InteractionTypePlaybackHealth, writeOnlyEventRetention},
	{core.InteractionTypeDetailHealth, writeOnlyEventRetention},
	{core.InteractionTypeAcquisitionUi, writeOnlyEventRetention},
	{core.InteractionTypeClientError, writeOnlyEventRetention},
	{core.InteractionTypeUserAction, writeOnlyEventRetention},
	{core.InteractionTypeFailureShown, writeOnlyEventRetention},
	{core.InteractionTypeSseReconnect, writeOnlyEventRetention},
	{core.InteractionTypeOutboxFlushFailed, writeOnlyEventRetention},
	{core.InteractionTypeDownloadFailed, writeOnlyEventRetention},
	{core.InteractionTypeAuthFailed, writeOnlyEventRetention},
	{core.InteractionTypeScreenView, writeOnlyEventRetention},
	{core.InteractionTypePlayStart, writeOnlyEventRetention},
	{core.InteractionTypeActionPerformed, writeOnlyEventRetention},
	{core.InteractionTypeSearchSubmitted, writeOnlyEventRetention},
	{core.InteractionTypeSuggestRequested, writeOnlyEventRetention},
	{core.InteractionTypeSuggestionsShown, writeOnlyEventRetention},
	{core.InteractionTypeSuggestionPicked, writeOnlyEventRetention},
	{core.InteractionTypeResultPicked, writeOnlyEventRetention},
	{core.InteractionTypeSearchEnded, writeOnlyEventRetention},
	{core.InteractionTypeScrolledToEndOfPage, writeOnlyEventRetention},
	{core.InteractionTypeResultTapped, writeOnlyEventRetention},
	{core.InteractionTypeDetailShown, writeOnlyEventRetention},
	{core.InteractionTypeDetailSettled, writeOnlyEventRetention},
	{core.InteractionTypeDetailLeft, writeOnlyEventRetention},
	{core.InteractionTypeAddTapped, writeOnlyEventRetention},
	{core.InteractionTypeRowShowsAdded, writeOnlyEventRetention},
	{core.InteractionTypeTrackCreatedResponse, writeOnlyEventRetention},
	{core.InteractionTypeLibraryOpened, writeOnlyEventRetention},
	{core.InteractionTypeLibraryFirstPageShown, writeOnlyEventRetention},
	{core.InteractionTypeListEndNear, writeOnlyEventRetention},
	{core.InteractionTypeNextPageShown, writeOnlyEventRetention},
	{core.InteractionTypeTrackRowShown, writeOnlyEventRetention},
	{core.InteractionTypePlaylistChangeRequested, writeOnlyEventRetention},
	{core.InteractionTypePlaylistChangeFinished, writeOnlyEventRetention},
	{core.InteractionTypeSelectionActionConfirmed, writeOnlyEventRetention},
	{core.InteractionTypeSelectionActionFinished, writeOnlyEventRetention},
	{core.InteractionTypeTrackSaveRequested, writeOnlyEventRetention},
	{core.InteractionTypeTrackPlayable, writeOnlyEventRetention},
	{core.InteractionTypeAcquireFinished, writeOnlyEventRetention},
	{core.InteractionTypeRetryTapped, writeOnlyEventRetention},
	{core.InteractionTypeDownloadBarShowsTrackName, writeOnlyEventRetention},
	{core.InteractionTypeServerStateChanged, writeOnlyEventRetention},
	{core.InteractionTypeStatusShown, writeOnlyEventRetention},
	{core.InteractionTypeClearHistoryConfirmed, writeOnlyEventRetention},
	{core.InteractionTypeHistoryClearFinished, writeOnlyEventRetention},
	{core.InteractionTypeSearchHistoryRead, writeOnlyEventRetention},
	{core.InteractionTypeBackfillTapped, writeOnlyEventRetention},
	{core.InteractionTypeBackfillFinished, writeOnlyEventRetention},
	{core.InteractionTypeRemoveDownloadsConfirmed, writeOnlyEventRetention},
	{core.InteractionTypeRemoveResultShown, writeOnlyEventRetention},
	{core.InteractionTypeSaveRequested, writeOnlyEventRetention},
	{core.InteractionTypeRemoveRequested, writeOnlyEventRetention},
	{core.InteractionTypeRemoveFinished, writeOnlyEventRetention},
	{core.InteractionTypeSigninSubmitted, writeOnlyEventRetention},
	{core.InteractionTypeSessionEstablished, writeOnlyEventRetention},
	{core.InteractionTypeOauthStarted, writeOnlyEventRetention},
	{core.InteractionTypeOauthReturned, writeOnlyEventRetention},
	{core.InteractionTypeOauthFinished, writeOnlyEventRetention},
	{core.InteractionTypeSignupSubmitted, writeOnlyEventRetention},
	{core.InteractionTypeSignupResult, writeOnlyEventRetention},
	{core.InteractionTypeMailRequestSent, writeOnlyEventRetention},
	{core.InteractionTypeMailHandoffReported, writeOnlyEventRetention},
	{core.InteractionTypeRecoverSubmitted, writeOnlyEventRetention},
	{core.InteractionTypeCheckEmailNoticeShown, writeOnlyEventRetention},
	{core.InteractionTypeAuthLinkOpened, writeOnlyEventRetention},
	{core.InteractionTypeLinkOutcomeShown, writeOnlyEventRetention},
	{core.InteractionTypePasswordSubmitted, writeOnlyEventRetention},
	{core.InteractionTypePasswordUpdated, writeOnlyEventRetention},
	{core.InteractionTypeOthersRevokeFinished, writeOnlyEventRetention},
	{core.InteractionTypeAppOpened, writeOnlyEventRetention},
	{core.InteractionTypeSessionResolved, writeOnlyEventRetention},
	{core.InteractionTypeRefreshStarted, writeOnlyEventRetention},
	{core.InteractionTypeRefreshDone, writeOnlyEventRetention},
	{core.InteractionTypeRefreshFailed, writeOnlyEventRetention},
	{core.InteractionTypeSessionState, writeOnlyEventRetention},
	{core.InteractionTypeSignoutConfirmed, writeOnlyEventRetention},
	{core.InteractionTypeSignedOutScreenShown, writeOnlyEventRetention},
	{core.InteractionTypeSignoutFinished, writeOnlyEventRetention},
	{core.InteractionTypeProcessStarted, writeOnlyEventRetention},
	{core.InteractionTypeAppUsable, writeOnlyEventRetention},
	{core.InteractionTypeFirstFrame, writeOnlyEventRetention},
	{core.InteractionTypeAppForegrounded, writeOnlyEventRetention},
	{core.InteractionTypeAppBackgrounded, writeOnlyEventRetention},
	{core.InteractionTypeNavTapped, writeOnlyEventRetention},
	{core.InteractionTypeScreenContentVisible, writeOnlyEventRetention},
	{core.InteractionTypePageHidden, writeOnlyEventRetention},
	{core.InteractionTypeForegroundHourCounted, writeOnlyEventRetention},
	{core.InteractionTypeAnimationSampled, writeOnlyEventRetention},
	{core.InteractionTypeSessionStarted, writeOnlyEventRetention},
	{core.InteractionTypeSessionEnded, writeOnlyEventRetention},
	{core.InteractionTypeUserDayEnded, writeOnlyEventRetention},
	{core.InteractionTypePlayRequested, writeOnlyEventRetention},
	{core.InteractionTypeAudioAudible, writeOnlyEventRetention},
	{core.InteractionTypeTrackEnded, writeOnlyEventRetention},
	{core.InteractionTypeTrackLeft, writeOnlyEventRetention},
	{core.InteractionTypeQueueRestored, writeOnlyEventRetention},
	{core.InteractionTypeSaveReady, writeOnlyEventRetention},
	{core.InteractionTypeSaveFinished, writeOnlyEventRetention},
	{core.InteractionTypeSaveStateShown, writeOnlyEventRetention},
	{core.InteractionTypeStorageShown, writeOnlyEventRetention},
	{core.InteractionTypeSavedListShown, writeOnlyEventRetention},
	{core.InteractionTypeSavedVerified, writeOnlyEventRetention},
}

func newEventOwner(t *testing.T, pool *pgxpool.Pool) ids.UserId {
	t.Helper()
	owner := ids.NewUserId(ids.Real())
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM search_events WHERE user_id = $1`, owner.UUID())
	})
	return owner
}

func seedEvent(t *testing.T, store *persistence.PostgresEventStore, owner ids.UserId, at time.Time, eventType core.InteractionType) {
	t.Helper()
	if err := store.Append(t.Context(), core.InteractionEvent{
		OccurredAt: at,
		UserId:     owner,
		Type:       eventType,
		Payload:    memory.Payload(map[string]any{}),
	}); err != nil {
		t.Fatalf("append %s: %v", eventType, err)
	}
}

func countEventsOfType(t *testing.T, pool *pgxpool.Pool, owner ids.UserId, eventType core.InteractionType) int {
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

func TestRetentionPolicy_NamesEveryEventType(t *testing.T) {
	listed := map[core.InteractionType]bool{}
	for _, ret := range retentionPolicy {
		listed[ret.eventType] = true
	}
	for et := core.InteractionTypeUnknown + 1; et.String() != "unknown"; et++ {
		if !listed[et] {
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

var userTelemetryTypes = []core.InteractionType{
	core.InteractionTypePlaybackHealth, core.InteractionTypeUserAction, core.InteractionTypeFailureShown,
	core.InteractionTypeSseReconnect, core.InteractionTypeOutboxFlushFailed, core.InteractionTypeDownloadFailed,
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
			health := countEventsOfType(t, pool, owner, core.InteractionTypePlaybackHealth)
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
