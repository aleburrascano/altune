package handler_test

import (
	"altune/go-api/internal/platform/auth/internal/adapters/handler"
	"altune/go-api/internal/platform/auth/internal/domain"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/ids"
	"errors"
	"fmt"
	"slices"
	"testing"
)

var everyRejectReason = []domain.TokenRejectReason{
	domain.ReasonMissing, domain.ReasonMalformed, domain.ReasonSignatureInvalid, domain.ReasonExpired,
	domain.ReasonClaimMissingEXP, domain.ReasonClaimInvalidISS, domain.ReasonClaimInvalidAUD,
	domain.ReasonClaimInvalidSUB, domain.ReasonClaimInvalidIAT, domain.ReasonRevoked, "a reason added later",
}

func TestErrorCodes_NameEveryCodeTheMiddlewareCanAnswer(t *testing.T) {
	listed := make([]string, 0, len(handler.ErrorCodes()))
	for _, code := range handler.ErrorCodes() {
		listed = append(listed, code.String())
	}
	next, _ := noopHandler()
	for i, reason := range everyRejectReason {
		mw := handler.MustMiddleware(stubVerifier(ids.UserId{}, &domain.InvalidTokenError{Reason: reason}), clock.Now, silentAuthMetrics{}, handler.DefaultFailureLimits)(next)

		rec := serveBearer(t, mw, fmt.Sprintf("203.0.113.%d:1", i+10), "token")

		if code, _ := decodeRejectBody(t, rec)["code"].(string); !slices.Contains(listed, code) {
			t.Errorf("a token rejected as %q answers %q, which ErrorCodes does not list", reason, code)
		}
	}

	unavailable := handler.MustMiddleware(stubVerifier(ids.UserId{}, errors.New("jwks fetch failed")), clock.Now, silentAuthMetrics{}, handler.DefaultFailureLimits)(next)
	if code, _ := decodeRejectBody(t, serveBearer(t, unavailable, "203.0.113.8:1", "token"))["code"].(string); !slices.Contains(listed, code) {
		t.Errorf("an unreachable verifier answers %q, which ErrorCodes does not list", code)
	}
}

func TestErrorCodes_ListNoCodeTwice(t *testing.T) {
	seen := map[string]bool{}
	for _, code := range handler.ErrorCodes() {
		if seen[code.String()] {
			t.Errorf("ErrorCodes lists %q twice", code)
		}
		seen[code.String()] = true
	}
}
