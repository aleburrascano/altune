package handler_test

import (
	"net/http"
	"testing"
)

func TestCORS_NeverEchoesAnOriginAndNeverAllowsCredentials(t *testing.T) {
	h := newHarness(t, options{})
	origin := "https://other.example"
	cases := map[string]reply{
		"preflight": h.call(http.MethodOptions, "/token", nil, "Origin", origin, "Access-Control-Request-Method", "POST",
			"Access-Control-Request-Headers", "x-session-mode"),
		"a cross-origin read": h.call(http.MethodGet, "/.well-known/jwks.json", nil, "Origin", origin),
		"a cross-origin post": h.call(http.MethodPost, "/token?grant_type=refresh_token", map[string]any{}, "Origin", origin, "X-Session-Mode", "cookie"),
	}

	for name, r := range cases {
		if got := r.header.Get("Access-Control-Allow-Origin"); got != "*" {
			t.Errorf("%s: Access-Control-Allow-Origin = %q, want * and never the caller's origin", name, got)
		}
		if got := r.header.Get("Access-Control-Allow-Credentials"); got != "" {
			t.Errorf("%s: Access-Control-Allow-Credentials = %q, want none: the refresh cookie's CSRF defence relies on it", name, got)
		}
	}
}
