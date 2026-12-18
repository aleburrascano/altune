package domain_test

import (
	"altune/api/platform/outbound/internal/domain"
	"testing"
)

func TestRepeatableMethod_OnlyMethodsSafeToSendTwice(t *testing.T) {
	for method, want := range map[string]bool{
		"GET": true, "HEAD": true, "OPTIONS": true, "TRACE": true, "PUT": true, "DELETE": true,
		"POST": false, "PATCH": false, "CONNECT": false, "get": false,
	} {
		if got := domain.RepeatableMethod(method); got != want {
			t.Errorf("RepeatableMethod(%q) = %v, want %v", method, got, want)
		}
	}
}

func TestRetryableStatus_IsARateLimitOrAServerFailure(t *testing.T) {
	for status, want := range map[int]bool{
		429: true, 500: true, 502: true, 503: true, 599: true,
		200: false, 304: false, 400: false, 401: false, 403: false, 404: false, 428: false, 499: false,
	} {
		if got := domain.RetryableStatus(status); got != want {
			t.Errorf("RetryableStatus(%d) = %v, want %v", status, got, want)
		}
	}
}
