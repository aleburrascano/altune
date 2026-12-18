package handler_test

import (
	"altune/api/download/internal/adapters/handler"
	"altune/api/download/internal/domain"
	"altune/api/shared/apierror"
	"altune/api/shared/httpserver"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMapError_EachSentinelsWireCodeHasTheSentinelsKind(t *testing.T) {
	wireKind := map[domain.ErrorKind]apierror.Kind{
		domain.KindNotFound:    apierror.KindNotFound,
		domain.KindConflict:    apierror.KindConflict,
		domain.KindUnavailable: apierror.KindUnavailable,
		domain.KindRateLimited: apierror.KindRateLimited,
	}
	for _, sentinel := range []error{
		domain.ErrRetryNotFailed, domain.ErrCooldownActive, domain.ErrReacquireNotReady, domain.ErrTrackJobInFlight,
		domain.ErrSchedulerShutdown, domain.ErrAcquisitionPaused, domain.ErrTrackNotFound, domain.ErrStoreUnavailable,
	} {
		kind, _ := domain.KindOf(sentinel)
		var coded *apierror.CodedError
		if !errors.As(handler.MapError(sentinel), &coded) {
			t.Errorf("MapError(%q) has no wire code", sentinel)
			continue
		}
		if coded.Code().Kind() != wireKind[kind] {
			t.Errorf("MapError(%q) = %s of kind %s, want a code of kind %s", sentinel, coded.Code(), coded.Code().Kind(), wireKind[kind])
		}
	}
}

func TestMapError_AnUnmappedUnavailableErrorAnswersServiceUnavailable(t *testing.T) {
	rec := answer(t, fmt.Errorf("reserve cooldown: %w", domain.ErrStoreUnavailable))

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

func TestAdmissionSentinels(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		code   string
		msg    string
	}{
		{"ErrRetryNotFailed", domain.ErrRetryNotFailed, 409, "acquisition.retry_not_failed", "track is not in failed state"},
		{"ErrCooldownActive", domain.ErrCooldownActive, 429, "acquisition.cooldown_active", "cooldown active, try again later"},
		{"ErrReacquireNotReady", domain.ErrReacquireNotReady, 409, "acquisition.reacquire_not_ready", "track has no audio to replace"},
		{"ErrTrackJobInFlight", domain.ErrTrackJobInFlight, 409, "acquisition.job_in_flight", "another acquisition for this track is already running, try again later"},
		{"ErrSchedulerShutdown", domain.ErrSchedulerShutdown, 503, "acquisition.shutting_down", "acquisition is shutting down, try again later"},
		{"ErrAcquisitionPaused", domain.ErrAcquisitionPaused, 503, "acquisition.paused", "acquisition is paused, try again later"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := answer(t, tc.err)
			var body struct {
				Detail string `json:"detail"`
				Code   string `json:"code"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode %s: %v", rec.Body.String(), err)
			}
			if rec.Code != tc.status || body.Code != tc.code || body.Detail != tc.msg {
				t.Errorf("answer = %d %q %q, want %d %q %q", rec.Code, body.Code, body.Detail, tc.status, tc.code, tc.msg)
			}
		})
	}
}

func TestAdmissionSentinelIdentity(t *testing.T) {
	if errors.Is(errors.New("track is not in failed state"), domain.ErrRetryNotFailed) {
		t.Error("look-alike error with the same text must not match ErrRetryNotFailed")
	}
	if !errors.Is(fmt.Errorf("x: %w", domain.ErrCooldownActive), domain.ErrCooldownActive) {
		t.Error("wrapped ErrCooldownActive must match ErrCooldownActive")
	}
}
