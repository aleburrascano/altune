package handler_test

import (
	"altune/api/download/internal/adapters/handler"
	"altune/api/download/internal/core"
	"altune/api/shared/httpserver"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func everyRefusal() map[core.AdmissionOutcome]core.Admission {
	refusals := map[core.AdmissionOutcome]core.Admission{}
	for _, outcome := range []core.AdmissionOutcome{
		core.AdmissionTrackNotFailed, core.AdmissionTrackHasNoAudio, core.AdmissionCoolingDown,
		core.AdmissionJobInFlight, core.AdmissionShuttingDown, core.AdmissionPaused, core.AdmissionTrackMissing,
	} {
		refusals[outcome] = core.Admission{Outcome: outcome}
	}
	return refusals
}

func TestRefusalOf_AGrantedAdmissionIsNoRefusal(t *testing.T) {
	if err := handler.RefusalOf(core.Admission{Outcome: core.AdmissionGranted}); err != nil {
		t.Errorf("RefusalOf(granted) = %v, want nil", err)
	}
}

func TestRefusalOf_AnOutcomeNobodyListedIsAServerError(t *testing.T) {
	if rec := answer(t, handler.RefusalOf(core.Admission{})); rec.Code != http.StatusInternalServerError {
		t.Errorf("answer = %d, want 500 for an outcome with no answer", rec.Code)
	}
}

func TestMapError_AnUnmappedUnavailableErrorAnswersServiceUnavailable(t *testing.T) {
	rec := answer(t, fmt.Errorf("reserve cooldown: %w", core.ErrStoreUnavailable))

	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "service.unavailable") {
		t.Errorf("answer = %d %s, want 503 service.unavailable", rec.Code, rec.Body.String())
	}
}

func answer(t *testing.T, err error) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	httpserver.HandleServiceError(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/acquisition/retry", nil), handler.MapError(err))
	return rec
}

func TestRefusalOf_EachRefusalHasItsStatusCodeTextAndRetryAfter(t *testing.T) {
	cases := map[core.AdmissionOutcome]struct {
		status     int
		code       string
		msg        string
		retryAfter string
	}{
		core.AdmissionTrackNotFailed:  {409, "acquisition.retry_not_failed", "track is not in failed state", ""},
		core.AdmissionTrackHasNoAudio: {409, "acquisition.reacquire_not_ready", "track has no audio to replace", ""},
		core.AdmissionCoolingDown:     {429, "acquisition.cooldown_active", "cooldown active, try again later", "15"},
		core.AdmissionJobInFlight:     {409, "acquisition.job_in_flight", "another acquisition for this track is already running, try again later", ""},
		core.AdmissionShuttingDown:    {503, "acquisition.shutting_down", "acquisition is shutting down, try again later", ""},
		core.AdmissionPaused:          {503, "acquisition.paused", "acquisition is paused, try again later", ""},
		core.AdmissionTrackMissing:    {404, "catalog.track_not_found", "track not found", ""},
	}
	for outcome, refusal := range everyRefusal() {
		want := cases[outcome]
		t.Run(want.code, func(t *testing.T) {
			if outcome == core.AdmissionCoolingDown {
				refusal.RetryAfter = 15 * time.Second
			}
			rec := answer(t, handler.RefusalOf(refusal))
			var body struct {
				Detail string `json:"detail"`
				Code   string `json:"code"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode %s: %v", rec.Body.String(), err)
			}
			if rec.Code != want.status || body.Code != want.code || body.Detail != want.msg || rec.Header().Get("Retry-After") != want.retryAfter {
				t.Errorf("answer = %d %q %q after %q, want %+v", rec.Code, body.Code, body.Detail, rec.Header().Get("Retry-After"), want)
			}
		})
	}
}
