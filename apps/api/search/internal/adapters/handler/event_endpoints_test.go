package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core/event"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/log/embedded"
)

const eventsPath = "/search/events"

func postEvent(t *testing.T, p searchPaths, body any) *httptest.ResponseRecorder {
	t.Helper()
	return discServe(t, p.router, http.MethodPost, eventsPath, discJsonBody(t, body))
}

func storedOne(t *testing.T, p searchPaths) event.InteractionEvent {
	t.Helper()
	events := p.events.Snapshot()
	if len(events) != 1 {
		t.Fatalf("stored %d events, want 1", len(events))
	}
	return events[0]
}

func TestEvents_AValidEventIsStoredAndAMalformedBodyIsRefused(t *testing.T) {
	p := newSearchPaths(t)

	discAssertStatus(t, postEvent(t, p, map[string]any{"type": "play", "event_id": mobileOutboxEventID, "payload": map[string]any{"video_id": "abc"}}), http.StatusNoContent)
	assertErrorCode(t, discServe(t, p.router, http.MethodPost, eventsPath, strings.NewReader("{not json")), http.StatusBadRequest, "discovery.invalid_body")
}

func TestEvents_TheRecorderRefusesAServerTypeAndAMistypedPayload(t *testing.T) {
	for name, body := range map[string]map[string]any{
		"a server-reserved type": {"type": "search_performed"},
		"a mistyped payload":     {"type": "skip", "event_id": mobileOutboxEventID, "payload": map[string]any{"dwell_ms": "abc"}},
	} {
		t.Run(name, func(t *testing.T) {
			p := newSearchPaths(t)

			discAssertStatus(t, postEvent(t, p, body), http.StatusBadRequest)
			if got := len(p.events.Snapshot()); got != 0 {
				t.Errorf("stored %d events, want 0", got)
			}
		})
	}
}

func TestEvents_StoreTheCorrelationIdAClientSentAndDropOneThatCouldForgeALogLine(t *testing.T) {
	for name, tc := range map[string]struct{ sent, want string }{
		"the old 8-hex server id": {"3fa85f64", "3fa85f64"},
		"a 16-hex id":             {"0123456789abcdef", "0123456789abcdef"},
		"a UUID":                  {"3fa85f64-5717-4562-b3fc-2c963f66afa6", "3fa85f64-5717-4562-b3fc-2c963f66afa6"},
		"a newline":               {"abc\nlevel=ERROR", ""},
		"an oversized id":         {strings.Repeat("c", 65), ""},
	} {
		t.Run(name, func(t *testing.T) {
			p := newSearchPaths(t)

			rec := postEvent(t, p, map[string]any{"type": "skip", "event_id": mobileOutboxEventID, "correlation_id": tc.sent, "payload": map[string]any{"dwell_ms": 1}})

			discAssertStatus(t, rec, http.StatusNoContent)
			if got := storedOne(t, p).CorrelationId.String(); got != tc.want {
				t.Fatalf("correlation id = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestEvents_StoreThePlatformAndAppVersionTheClientSent(t *testing.T) {
	p := newSearchPaths(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, eventsPath,
		discJsonBody(t, map[string]any{"type": "skip", "event_id": mobileOutboxEventID, "payload": map[string]any{"dwell_ms": 1500}}))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer fake-token")
	req.Header.Set(telemetry.PlatformHeader, " iOS ")
	req.Header.Set(telemetry.AppVersionHeader, "1.4.2")
	rec := httptest.NewRecorder()

	p.router.ServeHTTP(rec, req)

	discAssertStatus(t, rec, http.StatusNoContent)
	if got := storedOne(t, p); got.Platform != "ios" || got.AppVersion != "1.4.2" {
		t.Fatalf("stored %+v, want platform ios at version 1.4.2", got)
	}
}

func TestEvents_ALabelCriticalEventNeedsAValidEventID(t *testing.T) {
	cases := map[string]any{
		"missing":        nil,
		"empty":          "",
		"not a uuid":     "retry-1",
		"truncated uuid": "3f2b8c1e-9a4d-4e6f-b1c2",
		"nil uuid":       "00000000-0000-0000-0000-000000000000",
	}
	for _, eventType := range []string{"library_add", "wrong_album"} {
		for name, eventID := range cases {
			t.Run(eventType+"/"+name, func(t *testing.T) {
				p := newSearchPaths(t)
				body := map[string]any{"type": eventType, "payload": map[string]any{"result_signature": "sig"}}
				if eventID != nil {
					body["event_id"] = eventID
				}

				for range 2 {
					discAssertStatus(t, postEvent(t, p, body), http.StatusBadRequest)
				}
				if got := len(p.events.Snapshot()); got != 0 {
					t.Errorf("stored %d events, want 0: an event that cannot be deduplicated is not stored", got)
				}
			})
		}
	}
}

func TestEvents_AnEventWithoutAValidEventIDIsRefusedForEveryType(t *testing.T) {
	bodies := map[string]map[string]any{}
	for _, eventType := range []string{"play", "skip", "completed", "result_clicked", "results_shown", "playback_health"} {
		bodies["malformed "+eventType] = map[string]any{"type": eventType, "event_id": "not-a-uuid"}
	}
	bodies["fire-and-forget play"] = map[string]any{"type": "play", "payload": map[string]any{"session_id": "s"}}
	bodies["fire-and-forget skip"] = map[string]any{"type": "skip", "payload": map[string]any{"dwell_ms": 1200}}
	bodies["fire-and-forget completed"] = map[string]any{"type": "completed"}
	bodies["results_shown"] = map[string]any{"type": "results_shown"}
	bodies["search_failed"] = map[string]any{"type": "search_failed", "payload": map[string]any{"source": "search"}}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			p := newSearchPaths(t)

			discAssertStatus(t, postEvent(t, p, body), http.StatusBadRequest)
			if got := len(p.events.Snapshot()); got != 0 {
				t.Errorf("stored %d events, want 0", got)
			}
		})
	}
}

func TestEvents_EveryRealClientShapeIsStoredUnderItsType(t *testing.T) {
	cases := []struct {
		name string
		body map[string]any
		want event.InteractionType
	}{
		{"outbox library_add", map[string]any{
			"type": "library_add", "event_id": mobileOutboxEventID, "client_occurred_at": "2026-09-15T10:00:00.000Z",
			"payload": map[string]any{"result_signature": "sig", "session_id": "s"},
		}, event.InteractionTypeLibraryAdd},
		{"outbox wrong_album", map[string]any{
			"type": "wrong_album", "event_id": mobileOutboxEventID, "client_occurred_at": "2026-09-15T10:00:00.000Z",
			"payload": map[string]any{"result_signature": "sig", "session_id": "s"},
		}, event.InteractionTypeWrongAlbum},
		{"upper-case uuid", map[string]any{"type": "library_add", "event_id": "3F2B8C1E-9A4D-4E6F-B1C2-7D8E9F0A1B2C"}, event.InteractionTypeLibraryAdd},
		{"play", map[string]any{"type": "play", "event_id": mobileOutboxEventID}, event.InteractionTypePlay},
		{"skip with a dwell", map[string]any{"type": "skip", "event_id": mobileOutboxEventID, "payload": map[string]any{"dwell_ms": 1500, "result_signature": "sig"}}, event.InteractionTypeSkip},
		{"results_shown", map[string]any{
			"type": "results_shown", "event_id": mobileOutboxEventID, "search_id": "9f1c2a3e-0000-4000-8000-000000000001",
			"payload": map[string]any{"results": []any{}},
		}, event.InteractionTypeResultsShown},
		{"search_degraded", map[string]any{
			"type": "search_degraded", "event_id": mobileOutboxEventID, "query_norm": "radiohead",
			"payload": map[string]any{
				"result_count": 3, "degraded_providers": []any{map[string]any{"provider": "youtube", "status": "timeout"}}, "session_id": "s-1",
			},
		}, event.InteractionTypeSearchDegraded},
		{"playback_health", map[string]any{
			"type": "playback_health", "event_id": mobileOutboxEventID,
			"payload": map[string]any{"prefetch_ok": 20, "prefetch_failed_download": 3, "presign_ok": 2, "presign_failed": 0, "session_id": "s-1"},
		}, event.InteractionTypePlaybackHealth},
		{"detail_health", map[string]any{
			"type": "detail_health", "event_id": mobileOutboxEventID,
			"payload": map[string]any{"enrichment_musicbrainz_ok": 12, "content_album_tracks_ok": 5, "session_id": "s-1"},
		}, event.InteractionTypeDetailHealth},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := newSearchPaths(t)

			discAssertStatus(t, postEvent(t, p, tc.body), http.StatusNoContent)
			if got := storedOne(t, p).Type; got != tc.want {
				t.Errorf("stored type = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEvents_ASearchFailedKeepsItsPayload(t *testing.T) {
	p := newSearchPaths(t)

	rec := postEvent(t, p, map[string]any{
		"type": "search_failed", "event_id": mobileOutboxEventID,
		"payload": map[string]any{"source": "history", "status": 503, "session_id": "s-1"},
	})

	discAssertStatus(t, rec, http.StatusNoContent)
	if got := storedOne(t, p); got.Type != event.InteractionTypeSearchFailed || string(got.Payload["source"]) != `"history"` {
		t.Errorf("stored %v with source %s, want search_failed from history", got.Type, got.Payload["source"])
	}
}

func TestEvents_AStoreFailureIsA500(t *testing.T) {
	p := newSearchPaths(t)
	p.events.Err = errStoreFailed

	discAssertStatus(t, postEvent(t, p, map[string]any{"type": "play", "event_id": mobileOutboxEventID}), http.StatusInternalServerError)
}

func TestEvents_TheClientTimeIsCarriedWhenItParsesAndDroppedWhenItDoesNot(t *testing.T) {
	for sent, want := range map[string]time.Time{
		"2026-07-24T10:00:00Z": time.Date(2026, 7, 24, 10, 0, 0, 0, time.UTC),
		"yesterday":            {},
	} {
		t.Run(sent, func(t *testing.T) {
			p := newSearchPaths(t)

			discAssertStatus(t, postEvent(t, p, map[string]any{"type": "play", "event_id": mobileOutboxEventID, "client_occurred_at": sent}), http.StatusNoContent)
			if got := storedOne(t, p).ClientOccurredAt; !got.Equal(want) {
				t.Errorf("ClientOccurredAt = %v, want %v", got, want)
			}
		})
	}
}

func TestEvents_TheClientQueryNormIsIgnoredAndTheSearchIdKept(t *testing.T) {
	for _, typ := range []string{"result_clicked", "play", "skip", "completed", "library_add", "wrong_album"} {
		t.Run(typ, func(t *testing.T) {
			p := newSearchPaths(t)
			const searchID = "6f1c1c1e-0000-4000-8000-000000000001"

			rec := postEvent(t, p, map[string]any{
				"type": typ, "query_norm": "forged target", "search_id": searchID,
				"event_id": "6f1c1c1e-0000-4000-8000-000000000002",
			})

			discAssertStatus(t, rec, http.StatusNoContent)
			got := storedOne(t, p)
			if got.QueryNorm != "" || string(got.SearchId) != searchID {
				t.Errorf("stored query_norm %q and search_id %q, want none and %q", got.QueryNorm, got.SearchId, searchID)
			}
		})
	}
}

func TestEvents_UserTelemetryEnvelopesAreStoredWithTheirPayload(t *testing.T) {
	cases := []struct {
		name    string
		body    map[string]any
		want    event.InteractionType
		payload map[string]any
	}{
		{
			name: "user_action tapped",
			body: map[string]any{"type": "user_action", "event_id": mobileOutboxEventID, "payload": map[string]any{
				"action": "library.retry", "outcome": "tapped", "session_id": "s-1",
			}},
			want:    event.InteractionTypeUserAction,
			payload: map[string]any{"action": "library.retry", "outcome": "tapped"},
		},
		{
			name: "user_action failed with every optional field",
			body: map[string]any{"type": "user_action", "event_id": mobileOutboxEventID, "payload": map[string]any{
				"action": "detail.save", "outcome": "failed", "track_id": "t-1",
				"status": 503, "correlation_id": "corr-1", "error": strings.Repeat("x", 300), "session_id": "s-1",
			}},
			want: event.InteractionTypeUserAction,
			payload: map[string]any{
				"action": "search.detail.save", "outcome": "failed", "track_id": "t-1",
				"correlation_id": "corr-1", "error": strings.Repeat("x", 300),
			},
		},
		{
			name: "download_ui under its current name",
			body: map[string]any{"type": "download_ui", "event_id": mobileOutboxEventID, "payload": map[string]any{
				"action": "retry_tapped", "session_id": "s-1",
			}},
			want:    event.InteractionTypeAcquisitionUi,
			payload: map[string]any{"action": "retry_tapped"},
		},
		{
			name: "failure_shown via the outbox envelope",
			body: map[string]any{
				"type": "failure_shown", "event_id": mobileOutboxEventID, "client_occurred_at": "2026-09-15T10:00:00.000Z",
				"payload": map[string]any{"surface": "banner.track_status", "message": "ünicode 山 🎵", "track_id": "t-2", "session_id": "s-1"},
			},
			want:    event.InteractionTypeFailureShown,
			payload: map[string]any{"surface": "banner.track_status", "message": "ünicode 山 🎵", "track_id": "t-2"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := newSearchPaths(t)

			discAssertStatus(t, postEvent(t, p, tc.body), http.StatusNoContent)
			got := storedOne(t, p)
			if got.Type != tc.want {
				t.Errorf("stored type = %v, want %v", got.Type, tc.want)
			}
			decoded := memory.DecodedPayload(got.Payload)
			for k, v := range tc.payload {
				if decoded[k] != v {
					t.Errorf("payload[%q] = %#v, want %#v", k, decoded[k], v)
				}
			}
		})
	}
}

func TestEvents_NearMissUserTelemetryTypesAreRefused(t *testing.T) {
	for _, typ := range []string{
		"User_Action", "USER_ACTION", "user-action", "userAction", "useraction",
		" user_action", "user_action ", "user_action\n", "user_actions",
		"failure-shown", "Failure_Shown", "failureShown", "failure_show", "failure_shown_",
		"user_action\x00", "failure_shown,user_action",
	} {
		t.Run(typ, func(t *testing.T) {
			p := newSearchPaths(t)

			rec := postEvent(t, p, map[string]any{"type": typ, "event_id": mobileOutboxEventID, "payload": map[string]any{"session_id": "s-1"}})

			assertErrorCode(t, rec, http.StatusBadRequest, "discovery.invalid_event_type")
			if got := len(p.events.Snapshot()); got != 0 {
				t.Errorf("stored %d events, want 0", got)
			}
		})
	}
}

func eventBodyWithJunk(t *testing.T, junkBytes int) string {
	t.Helper()
	return discJsonBody(t, map[string]any{
		"type":    "play",
		"payload": map[string]any{"junk": strings.Repeat("x", junkBytes)},
	}).String()
}

func TestEvents_APayloadOverTheCapIsAnInvalidEvent(t *testing.T) {
	p := newSearchPaths(t)

	rec := discServe(t, p.router, http.MethodPost, eventsPath, strings.NewReader(eventBodyWithJunk(t, 16<<10)))

	assertErrorCode(t, rec, http.StatusBadRequest, "discovery.invalid_event")
}

func TestEvents_ABodyPastTheRouteCapIs413AndNeverStored(t *testing.T) {
	p := newSearchPaths(t)
	body := eventBodyWithJunk(t, 900<<10)

	assertErrorCode(t, discServe(t, p.router, http.MethodPost, eventsPath, strings.NewReader(body)), http.StatusRequestEntityTooLarge, "request.too_large")
	for i := range 100 {
		rec := discServe(t, p.router, http.MethodPost, eventsPath, strings.NewReader(body))
		if rec.Code != http.StatusRequestEntityTooLarge && rec.Code != http.StatusTooManyRequests {
			t.Fatalf("request %d: status = %d, want 413 or 429", i+1, rec.Code)
		}
	}
	if got := len(p.events.Snapshot()); got != 0 {
		t.Fatalf("stored %d oversized events, want none", got)
	}
}

func TestEvents_TheDefaultBudgetAdmitsItsMaxThenRefuses(t *testing.T) {
	frozen := time.Unix(1_700_000_000, 0)
	p := newSearchPathsWith(t, pathsSetup{limits: handler.DefaultDiscoveryRateLimits, now: func() time.Time { return frozen }})
	body := discJsonBody(t, map[string]any{"type": "play", "event_id": mobileOutboxEventID}).String()

	for i := range handler.DefaultDiscoveryRateLimits.Events.Max {
		if rec := discServe(t, p.router, http.MethodPost, eventsPath, strings.NewReader(body)); rec.Code == http.StatusTooManyRequests {
			t.Fatalf("request %d of %d throttled inside the budget", i+1, handler.DefaultDiscoveryRateLimits.Events.Max)
		}
	}

	assertRateLimited(t, discServe(t, p.router, http.MethodPost, eventsPath, strings.NewReader(body)))
}

type recordingLogger struct {
	embedded.Logger
	records []log.Record
}

func (l *recordingLogger) Emit(_ context.Context, r log.Record) { l.records = append(l.records, r) }

func (l *recordingLogger) Enabled(context.Context, log.EnabledParameters) bool { return true }

func clientEventPaths(t *testing.T, logger *recordingLogger) searchPaths {
	t.Helper()
	return newSearchPathsWith(t, pathsSetup{clientEvents: telemetry.NewClientEvents(clock.Now, "k", logger)})
}

func serveClientEvent(t *testing.T, router chi.Router, analytics string) *httptest.ResponseRecorder {
	t.Helper()
	body := discJsonBody(t, map[string]any{"type": "play", "event_id": mobileOutboxEventID, "payload": map[string]any{"surface": "search"}})
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, eventsPath, body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer fake-token")
	if analytics != "" {
		req.Header.Set("X-Altune-Analytics", analytics)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestEvents_AStoredEventIsEmittedOnceAsAClientEventEvenWithAnalyticsOff(t *testing.T) {
	for _, analytics := range []string{"", "off"} {
		t.Run("analytics="+analytics, func(t *testing.T) {
			logger := &recordingLogger{}

			rec := serveClientEvent(t, clientEventPaths(t, logger).router, analytics)

			discAssertStatus(t, rec, http.StatusNoContent)
			if len(logger.records) != 1 {
				t.Fatalf("records = %d, want 1: the server no longer honours an analytics opt-out", len(logger.records))
			}
		})
	}
}

func TestEvents_AnEventTheStoreRefusedIsNotEmitted(t *testing.T) {
	logger := &recordingLogger{}
	p := clientEventPaths(t, logger)
	p.events.Err = errStoreFailed

	rec := serveClientEvent(t, p.router, "")

	discAssertStatus(t, rec, http.StatusInternalServerError)
	if len(logger.records) != 0 {
		t.Fatalf("records = %d, want 0", len(logger.records))
	}
}
