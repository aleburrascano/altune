package persistence_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/persistence"
	eventcore "altune/api/search/internal/core/event"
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

	event := eventcore.InteractionEvent{
		UserId:    userId,
		Type:      eventcore.InteractionTypeSearchPerformed,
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

	for _, event := range []eventcore.InteractionEvent{
		{UserId: userId, Type: eventcore.InteractionTypeSkip, CorrelationId: "corr-1", Payload: memory.Payload(map[string]any{"dwell_ms": 1})},
		{UserId: userId, Type: eventcore.InteractionTypePlay, Payload: memory.Payload(map[string]any{"video_id": "a"})},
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

	event := eventcore.InteractionEvent{
		UserId: userId,
		Type:   eventcore.InteractionTypeWrongAlbum,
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

	if err := store.Append(t.Context(), eventcore.InteractionEvent{UserId: userId, Type: eventcore.InteractionTypePlay}); err != nil {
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
	eventType eventcore.InteractionType
	window    time.Duration
}{
	{eventcore.InteractionTypeSearchPerformed, persistence.AggregateEventRetention},
	{eventcore.InteractionTypeResultClicked, persistence.AggregateEventRetention},
	{eventcore.InteractionTypePlay, persistence.AggregateEventRetention},
	{eventcore.InteractionTypeSkip, persistence.AggregateEventRetention},
	{eventcore.InteractionTypeCompleted, persistence.AggregateEventRetention},
	{eventcore.InteractionTypeLibraryAdd, persistence.AggregateEventRetention},
	{eventcore.InteractionTypeWrongAlbum, persistence.AggregateEventRetention},
	{eventcore.InteractionTypeDiscographyObserved, writeOnlyEventRetention},
	{eventcore.InteractionTypeResultsShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSearchFailed, writeOnlyEventRetention},
	{eventcore.InteractionTypeSearchDegraded, writeOnlyEventRetention},
	{eventcore.InteractionTypePlaybackHealth, writeOnlyEventRetention},
	{eventcore.InteractionTypeDetailHealth, writeOnlyEventRetention},
	{eventcore.InteractionTypeAcquisitionUi, writeOnlyEventRetention},
	{eventcore.InteractionTypeClientError, writeOnlyEventRetention},
	{eventcore.InteractionTypeUserAction, writeOnlyEventRetention},
	{eventcore.InteractionTypeFailureShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSseReconnect, writeOnlyEventRetention},
	{eventcore.InteractionTypeOutboxFlushFailed, writeOnlyEventRetention},
	{eventcore.InteractionTypeDownloadFailed, writeOnlyEventRetention},
	{eventcore.InteractionTypeAuthFailed, writeOnlyEventRetention},
	{eventcore.InteractionTypeScreenView, writeOnlyEventRetention},
	{eventcore.InteractionTypePlayStart, writeOnlyEventRetention},
	{eventcore.InteractionTypeActionPerformed, writeOnlyEventRetention},
	{eventcore.InteractionTypeSearchSubmitted, writeOnlyEventRetention},
	{eventcore.InteractionTypeSuggestRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypeSuggestionsShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSuggestionPicked, writeOnlyEventRetention},
	{eventcore.InteractionTypeResultPicked, writeOnlyEventRetention},
	{eventcore.InteractionTypeSearchEnded, writeOnlyEventRetention},
	{eventcore.InteractionTypeScrolledToEndOfPage, writeOnlyEventRetention},
	{eventcore.InteractionTypeResultTapped, writeOnlyEventRetention},
	{eventcore.InteractionTypeDetailShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeDetailSettled, writeOnlyEventRetention},
	{eventcore.InteractionTypeDetailLeft, writeOnlyEventRetention},
	{eventcore.InteractionTypeAddTapped, writeOnlyEventRetention},
	{eventcore.InteractionTypeRowShowsAdded, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackCreatedResponse, writeOnlyEventRetention},
	{eventcore.InteractionTypeLibraryOpened, writeOnlyEventRetention},
	{eventcore.InteractionTypeLibraryFirstPageShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeListEndNear, writeOnlyEventRetention},
	{eventcore.InteractionTypeNextPageShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackRowShown, writeOnlyEventRetention},
	{eventcore.InteractionTypePlaylistChangeRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypePlaylistChangeFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeSelectionActionConfirmed, writeOnlyEventRetention},
	{eventcore.InteractionTypeSelectionActionFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackSaveRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackPlayable, writeOnlyEventRetention},
	{eventcore.InteractionTypeAcquireFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeRetryTapped, writeOnlyEventRetention},
	{eventcore.InteractionTypeDownloadBarShowsTrackName, writeOnlyEventRetention},
	{eventcore.InteractionTypeServerStateChanged, writeOnlyEventRetention},
	{eventcore.InteractionTypeStatusShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeClearHistoryConfirmed, writeOnlyEventRetention},
	{eventcore.InteractionTypeHistoryClearFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeSearchHistoryRead, writeOnlyEventRetention},
	{eventcore.InteractionTypeBackfillTapped, writeOnlyEventRetention},
	{eventcore.InteractionTypeBackfillFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeRemoveDownloadsConfirmed, writeOnlyEventRetention},
	{eventcore.InteractionTypeRemoveResultShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSaveRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypeRemoveRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypeRemoveFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeSigninSubmitted, writeOnlyEventRetention},
	{eventcore.InteractionTypeSessionEstablished, writeOnlyEventRetention},
	{eventcore.InteractionTypeOauthStarted, writeOnlyEventRetention},
	{eventcore.InteractionTypeOauthReturned, writeOnlyEventRetention},
	{eventcore.InteractionTypeOauthFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeSignupSubmitted, writeOnlyEventRetention},
	{eventcore.InteractionTypeSignupResult, writeOnlyEventRetention},
	{eventcore.InteractionTypeMailRequestSent, writeOnlyEventRetention},
	{eventcore.InteractionTypeMailHandoffReported, writeOnlyEventRetention},
	{eventcore.InteractionTypeRecoverSubmitted, writeOnlyEventRetention},
	{eventcore.InteractionTypeCheckEmailNoticeShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeAuthLinkOpened, writeOnlyEventRetention},
	{eventcore.InteractionTypeLinkOutcomeShown, writeOnlyEventRetention},
	{eventcore.InteractionTypePasswordSubmitted, writeOnlyEventRetention},
	{eventcore.InteractionTypePasswordUpdated, writeOnlyEventRetention},
	{eventcore.InteractionTypeOthersRevokeFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeAppOpened, writeOnlyEventRetention},
	{eventcore.InteractionTypeSessionResolved, writeOnlyEventRetention},
	{eventcore.InteractionTypeRefreshStarted, writeOnlyEventRetention},
	{eventcore.InteractionTypeRefreshDone, writeOnlyEventRetention},
	{eventcore.InteractionTypeRefreshFailed, writeOnlyEventRetention},
	{eventcore.InteractionTypeSessionState, writeOnlyEventRetention},
	{eventcore.InteractionTypeSignoutConfirmed, writeOnlyEventRetention},
	{eventcore.InteractionTypeSignedOutScreenShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSignoutFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeProcessStarted, writeOnlyEventRetention},
	{eventcore.InteractionTypeAppUsable, writeOnlyEventRetention},
	{eventcore.InteractionTypeFirstFrame, writeOnlyEventRetention},
	{eventcore.InteractionTypeAppForegrounded, writeOnlyEventRetention},
	{eventcore.InteractionTypeAppBackgrounded, writeOnlyEventRetention},
	{eventcore.InteractionTypeNavTapped, writeOnlyEventRetention},
	{eventcore.InteractionTypeScreenContentVisible, writeOnlyEventRetention},
	{eventcore.InteractionTypePageHidden, writeOnlyEventRetention},
	{eventcore.InteractionTypeForegroundHourCounted, writeOnlyEventRetention},
	{eventcore.InteractionTypeAnimationSampled, writeOnlyEventRetention},
	{eventcore.InteractionTypeSessionStarted, writeOnlyEventRetention},
	{eventcore.InteractionTypeSessionEnded, writeOnlyEventRetention},
	{eventcore.InteractionTypeUserDayEnded, writeOnlyEventRetention},
	{eventcore.InteractionTypePlayRequested, writeOnlyEventRetention},
	{eventcore.InteractionTypeAudioAudible, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackEnded, writeOnlyEventRetention},
	{eventcore.InteractionTypeTrackLeft, writeOnlyEventRetention},
	{eventcore.InteractionTypeQueueRestored, writeOnlyEventRetention},
	{eventcore.InteractionTypeSaveReady, writeOnlyEventRetention},
	{eventcore.InteractionTypeSaveFinished, writeOnlyEventRetention},
	{eventcore.InteractionTypeSaveStateShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeStorageShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSavedListShown, writeOnlyEventRetention},
	{eventcore.InteractionTypeSavedVerified, writeOnlyEventRetention},
}

func newEventOwner(t *testing.T, pool *pgxpool.Pool) ids.UserId {
	t.Helper()
	owner := ids.NewUserId(ids.Real())
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM search_events WHERE user_id = $1`, owner.UUID())
	})
	return owner
}

func seedEvent(t *testing.T, store *persistence.PostgresEventStore, owner ids.UserId, at time.Time, eventType eventcore.InteractionType) {
	t.Helper()
	if err := store.Append(t.Context(), eventcore.InteractionEvent{
		OccurredAt: at,
		UserId:     owner,
		Type:       eventType,
		Payload:    memory.Payload(map[string]any{}),
	}); err != nil {
		t.Fatalf("append %s: %v", eventType, err)
	}
}

func countEventsOfType(t *testing.T, pool *pgxpool.Pool, owner ids.UserId, eventType eventcore.InteractionType) int {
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
	listed := map[eventcore.InteractionType]bool{}
	for _, ret := range retentionPolicy {
		listed[ret.eventType] = true
	}
	for et := eventcore.InteractionTypeUnknown + 1; et.String() != "unknown"; et++ {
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

var userTelemetryTypes = []eventcore.InteractionType{
	eventcore.InteractionTypePlaybackHealth, eventcore.InteractionTypeUserAction, eventcore.InteractionTypeFailureShown,
	eventcore.InteractionTypeSseReconnect, eventcore.InteractionTypeOutboxFlushFailed, eventcore.InteractionTypeDownloadFailed,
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
			health := countEventsOfType(t, pool, owner, eventcore.InteractionTypePlaybackHealth)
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
