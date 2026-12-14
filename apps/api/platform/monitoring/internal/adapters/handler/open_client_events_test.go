package handler_test

import (
	"altune/api/platform/monitoring/internal/adapters/handler"
	"altune/api/platform/monitoring/internal/adapters/memory"
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"altune/api/shared/telemetry"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

type openFixture struct {
	repo *memory.OpenClientEventRepo
	h    http.Handler
	now  time.Time
}

func newOpenFixture(t *testing.T, limits domain.OpenEventLimits) *openFixture {
	t.Helper()
	f := &openFixture{repo: memory.NewOpenClientEventRepo(), now: time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)}
	clk := func() time.Time { return f.now }
	recorder, err := service.NewOpenRecorder(f.repo, clk, limits.DailyRows)
	if err != nil {
		t.Fatal(err)
	}
	f.h = handler.NewOpenEventHandler(recorder, limits, clk).Routes()
	return f
}

func (f *openFixture) post(t *testing.T, body, remote string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/events", strings.NewReader(body))
	req.RemoteAddr = remote
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set(telemetry.AppVersionHeader, "1.2.3")
	req.Header.Set(telemetry.PlatformHeader, "web")
	rec := httptest.NewRecorder()
	f.h.ServeHTTP(rec, req)
	return rec
}

func newID() string { return ids.NewEntityId().UUID().String() }

func openBody(eventType, payload string) string {
	return fmt.Sprintf(`{"type":%q,"event_id":%q,"correlation_id":%q,"payload":%s}`, eventType, newID(), newID(), payload)
}

func generous() domain.OpenEventLimits {
	return domain.OpenEventLimits{ClientPerMinute: 6000, ClientBurst: 1000, GlobalPerMinute: 6000, GlobalBurst: 1000, DailyRows: 1000}
}

func TestOpenEvents_AnAllowedEventAnswers204AndIsStored(t *testing.T) {
	f := newOpenFixture(t, generous())

	rec := f.post(t, openBody("signin_submitted", `{}`), "203.0.113.1:1000")

	if rec.Code != http.StatusNoContent || f.repo.Count() != 1 {
		t.Fatalf("status = %d rows = %d (%s), want 204 and 1", rec.Code, f.repo.Count(), rec.Body)
	}
	row := f.repo.Rows()[0]
	if row.Platform != "web" || row.AppVersion != "1.2.3" || !row.OccurredAt.Equal(f.now) {
		t.Errorf("stored = %+v, want the header platform and version and the server time", row)
	}
}

func TestOpenEvents_EveryAcceptedEventNameIsStoredAndNothingElseIs(t *testing.T) {
	f := newOpenFixture(t, generous())
	accepted := map[string]string{
		"screen_view":              `{"screen":"sign_in","route":"/sign-in"}`,
		"failure_shown":            `{"area":"signin","cause":"network"}`,
		"signin_submitted":         `{}`,
		"oauth_started":            `{}`,
		"oauth_returned":           `{}`,
		"oauth_finished":           `{"signed_in":true}`,
		"signup_submitted":         `{}`,
		"signup_result":            `{"elapsed_ms":5}`,
		"mail_request_sent":        `{}`,
		"mail_handoff_reported":    `{"accepted":true}`,
		"recover_submitted":        `{}`,
		"check_email_notice_shown": `{}`,
		"auth_link_opened":         `{}`,
		"link_outcome_shown":       `{"outcome":"failed"}`,
		"password_submitted":       `{}`,
		"signed_out_screen_shown":  `{}`,
		"process_started":          `{"offline":false}`,
		"first_frame":              `{"elapsed_ms":300}`,
		"app_usable":               `{"usable":true}`,
		"session_resolved":         `{"signed_in":false}`,
	}
	for name, payload := range accepted {
		if rec := f.post(t, openBody(name, payload), "203.0.113.1:1000"); rec.Code != http.StatusNoContent {
			t.Errorf("%s = %d (%s), want 204", name, rec.Code, rec.Body)
		}
	}
	for _, name := range []string{"session_established", "play_start", "client_error", "library_opened", "tap_received", "results_shown", ""} {
		if rec := f.post(t, openBody(name, `{}`), "203.0.113.1:1000"); rec.Code != http.StatusBadRequest {
			t.Errorf("%q = %d, want 400", name, rec.Code)
		}
	}
	if f.repo.Count() != len(accepted) {
		t.Errorf("rows = %d, want %d", f.repo.Count(), len(accepted))
	}
}

func TestOpenEvents_AnUnknownEventTypeIs400WithTheEventTypeCode(t *testing.T) {
	f := newOpenFixture(t, generous())

	rec := f.post(t, openBody("session_established", `{}`), "203.0.113.1:1000")

	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "invalid_event_type") {
		t.Fatalf("status = %d body = %s, want 400 invalid_event_type", rec.Code, rec.Body)
	}
	if f.repo.Count() != 0 {
		t.Error("a refused event was stored")
	}
}

func TestOpenEvents_RefusesWhatTheStrictContractForbids(t *testing.T) {
	f := newOpenFixture(t, generous())
	id, corr := newID(), newID()
	cases := map[string]string{
		"an unknown payload field":         openBody("signin_submitted", `{"email":"a@b.c"}`),
		"a session id in the payload":      openBody("signin_submitted", `{"session_id":"abc"}`),
		"an unknown top-level field":       fmt.Sprintf(`{"type":"signin_submitted","event_id":%q,"correlation_id":%q,"payload":{},"user_id":"u1"}`, id, corr),
		"the legacy search id":             fmt.Sprintf(`{"type":"signin_submitted","event_id":%q,"correlation_id":%q,"payload":{},"search_id":"x"}`, id, corr),
		"no event id":                      fmt.Sprintf(`{"type":"signin_submitted","correlation_id":%q,"payload":{}}`, corr),
		"a nil event id":                   fmt.Sprintf(`{"type":"signin_submitted","event_id":%q,"correlation_id":%q,"payload":{}}`, "00000000-0000-0000-0000-000000000000", corr),
		"no correlation id on a journey":   fmt.Sprintf(`{"type":"signin_submitted","event_id":%q,"payload":{}}`, id),
		"a correlation id that is no UUID": fmt.Sprintf(`{"type":"signin_submitted","event_id":%q,"correlation_id":"abc\nforged","payload":{}}`, id),
		"a screen of a signed-in area":     openBody("screen_view", `{"screen":"library","route":"/library"}`),
		"a screen with another route":      openBody("screen_view", `{"screen":"sign_in","route":"/sign-up"}`),
		"a failure of a signed-in area":    openBody("failure_shown", `{"area":"download","cause":"network"}`),
		"a failure with no area":           openBody("failure_shown", `{"cause":"network"}`),
		"an out of range number":           openBody("signup_result", `{"elapsed_ms":-5}`),
		"rows in a field":                  openBody("signup_result", `{"elapsed_ms":[1]}`),
		"more keys than the cap":           openBody("signin_submitted", `{"a":1,"b":1,"c":1,"d":1,"e":1,"f":1,"g":1,"h":1,"i":1,"j":1,"k":1,"l":1,"m":1}`),
		"a body that is not an object":     `[]`,
		"a null body":                      `null`,
		"trailing data":                    openBody("signin_submitted", `{}`) + `{}`,
		"a client time that is not a time": fmt.Sprintf(`{"type":"signin_submitted","event_id":%q,"correlation_id":%q,"client_occurred_at":"yesterday","payload":{}}`, id, corr),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			rec := f.post(t, body, "203.0.113.1:1000")
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d (%s), want 400", rec.Code, rec.Body)
			}
		})
	}
	if f.repo.Count() != 0 {
		t.Errorf("rows = %d, want 0", f.repo.Count())
	}
}

func TestOpenEvents_AnUnknownFieldIsNamedWhenItIsPlainAndNeverEchoedWhenItIsNot(t *testing.T) {
	f := newOpenFixture(t, generous())

	plain := f.post(t, openBody("signin_submitted", `{"email":1}`), "203.0.113.1:1000")
	hostile := f.post(t, openBody("signin_submitted", `{"x<script>alert(1)":1}`), "203.0.113.1:1000")

	if !strings.Contains(plain.Body.String(), "email") {
		t.Errorf("body = %s, want the field named", plain.Body)
	}
	if hostile.Code != http.StatusBadRequest || strings.Contains(hostile.Body.String(), "script") {
		t.Errorf("status = %d body = %s, want 400 without the echoed key", hostile.Code, hostile.Body)
	}
}

func TestOpenEvents_ABodyOverTheCapIs413AndIsNotStored(t *testing.T) {
	f := newOpenFixture(t, generous())
	big := fmt.Sprintf(`{"type":"signin_submitted","event_id":%q,"correlation_id":%q,"payload":{},"pad":%q}`,
		newID(), newID(), strings.Repeat("a", 4<<10))

	rec := f.post(t, big, "203.0.113.1:1000")

	if rec.Code != http.StatusRequestEntityTooLarge || f.repo.Count() != 0 {
		t.Fatalf("status = %d rows = %d, want 413 and 0", rec.Code, f.repo.Count())
	}
}

func TestOpenEvents_ABodyJustUnderTheCapStillWorks(t *testing.T) {
	f := newOpenFixture(t, generous())
	body := openBody("signin_submitted", `{}`)
	padded := body + strings.Repeat(" ", 1<<10)

	if rec := f.post(t, padded, "203.0.113.1:1000"); rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
}

func TestOpenEvents_AClientOverItsLimitGets429WithRetryAfterAndAnotherClientDoesNot(t *testing.T) {
	limits := generous()
	limits.ClientPerMinute, limits.ClientBurst = 30, 3
	f := newOpenFixture(t, limits)

	for i := range 3 {
		if rec := f.post(t, openBody("signin_submitted", `{}`), "203.0.113.1:1000"); rec.Code != http.StatusNoContent {
			t.Fatalf("request %d = %d, want 204", i, rec.Code)
		}
	}
	over := f.post(t, openBody("signin_submitted", `{}`), "203.0.113.1:1000")
	other := f.post(t, openBody("signin_submitted", `{}`), "203.0.113.2:1000")

	if over.Code != http.StatusTooManyRequests || over.Header().Get("Retry-After") == "" {
		t.Errorf("over the limit = %d retry-after %q, want 429 with Retry-After", over.Code, over.Header().Get("Retry-After"))
	}
	if other.Code != http.StatusNoContent {
		t.Errorf("another client = %d, want 204", other.Code)
	}
}

func TestOpenEvents_AClientCannotChooseItsOwnKeyWithForwardedFor(t *testing.T) {
	limits := generous()
	limits.ClientPerMinute, limits.ClientBurst = 30, 2
	f := newOpenFixture(t, limits)

	var last int
	for i := range 4 {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/events", strings.NewReader(openBody("signin_submitted", `{}`)))
		req.RemoteAddr = "203.0.113.9:1000"
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("198.51.100.%d", i))
		req.Header.Set(telemetry.AppVersionHeader, "1.2.3")
		req.Header.Set(telemetry.PlatformHeader, "web")
		rec := httptest.NewRecorder()
		f.h.ServeHTTP(rec, req)
		last = rec.Code
	}

	if last != http.StatusTooManyRequests {
		t.Errorf("fourth request = %d, want 429: a public peer must not pick its key", last)
	}
}

func TestOpenEvents_TheGlobalLimitRefusesAcrossClients(t *testing.T) {
	limits := generous()
	limits.GlobalPerMinute, limits.GlobalBurst = 60, 2
	f := newOpenFixture(t, limits)

	codes := make([]int, 0, 3)
	for i := range 3 {
		codes = append(codes, f.post(t, openBody("signin_submitted", `{}`), fmt.Sprintf("203.0.113.%d:1000", i+1)).Code)
	}

	if codes[0] != 204 || codes[1] != 204 || codes[2] != http.StatusTooManyRequests {
		t.Errorf("codes = %v, want 204 204 429", codes)
	}
}

func TestOpenEvents_TheDailyRowCeilingRefusesWithRetryAfterUntilTheNextDay(t *testing.T) {
	limits := generous()
	limits.DailyRows = 2
	f := newOpenFixture(t, limits)

	for range 2 {
		f.post(t, openBody("signin_submitted", `{}`), "203.0.113.1:1000")
	}
	over := f.post(t, openBody("signin_submitted", `{}`), "203.0.113.1:1000")
	f.now = f.now.Add(13 * time.Hour)
	next := f.post(t, openBody("signin_submitted", `{}`), "203.0.113.1:1000")

	if over.Code != http.StatusTooManyRequests || over.Header().Get("Retry-After") == "" {
		t.Errorf("over the ceiling = %d retry-after %q, want 429 with Retry-After", over.Code, over.Header().Get("Retry-After"))
	}
	if next.Code != http.StatusNoContent || f.repo.Count() != 3 {
		t.Errorf("next day = %d rows = %d, want 204 and 3", next.Code, f.repo.Count())
	}
}

func TestOpenEvents_ARefusedEventDoesNotUseUpTheDailyCeiling(t *testing.T) {
	limits := generous()
	limits.DailyRows = 1
	f := newOpenFixture(t, limits)

	f.post(t, openBody("signin_submitted", `{"bad":1}`), "203.0.113.1:1000")
	ok := f.post(t, openBody("signin_submitted", `{}`), "203.0.113.1:1000")

	if ok.Code != http.StatusNoContent {
		t.Errorf("status = %d, want 204: a 400 must not cost a row", ok.Code)
	}
}

func TestOpenEvents_NoUserIsStoredEvenWhenTheRequestCarriesOne(t *testing.T) {
	f := newOpenFixture(t, generous())
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/events", strings.NewReader(openBody("signin_submitted", `{}`)))
	req = req.WithContext(requestuser.ContextWithUserID(req.Context(), ids.NewUserId(ids.Real())))
	req.RemoteAddr = "203.0.113.1:1000"
	req.Header.Set("Authorization", "Bearer secret-token")
	req.Header.Set(telemetry.AppVersionHeader, "1.2.3")
	req.Header.Set(telemetry.PlatformHeader, "ios")
	rec := httptest.NewRecorder()

	f.h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent || f.repo.Count() != 1 {
		t.Fatalf("status = %d rows = %d, want 204 and 1", rec.Code, f.repo.Count())
	}
	stored := fmt.Sprintf("%+v", f.repo.Rows()[0])
	for _, leak := range []string{"secret-token", "203.0.113.1", "user", "session"} {
		if strings.Contains(strings.ToLower(stored), leak) {
			t.Errorf("stored row %s holds %q", stored, leak)
		}
	}
	typ := reflect.TypeOf(domain.OpenClientEvent{})
	for i := range typ.NumField() {
		name := strings.ToLower(typ.Field(i).Name)
		if strings.Contains(name, "user") || strings.Contains(name, "session") || strings.Contains(name, "addr") || name == "ip" {
			t.Errorf("OpenClientEvent has a %s field, want none", typ.Field(i).Name)
		}
	}
}

func TestOpenEvents_ARequestWithoutAKnownPlatformOrVersionIs400(t *testing.T) {
	f := newOpenFixture(t, generous())
	for name, headers := range map[string][2]string{
		"another platform": {"android", "1.2.3"},
		"no version":       {"web", ""},
		"a bad version":    {"web", "1.2 3;drop"},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/events", strings.NewReader(openBody("signin_submitted", `{}`)))
			req.RemoteAddr = "203.0.113.1:1000"
			req.Header.Set(telemetry.PlatformHeader, headers[0])
			req.Header.Set(telemetry.AppVersionHeader, headers[1])
			rec := httptest.NewRecorder()
			f.h.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400", rec.Code)
			}
		})
	}
}
