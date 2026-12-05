package wiring_test

import (
	"altune/go-api/internal/app/internal/wiring"
	"altune/go-api/internal/shared/config"
	"altune/go-api/internal/shared/dbtest"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func apiMarker() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Api", "reached")
		w.WriteHeader(http.StatusNoContent)
	})
}

func get(t *testing.T, h http.Handler, method, path string, headers ...string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestWithAuth_DisabledLeavesTheAPIUntouched(t *testing.T) {
	cfg := &config.Config{}
	surface := wiring.NewAuthSurface(cfg)

	handler, err := surface.Wrap(t.Context(), apiMarker(), refuseEgress{})
	if err != nil {
		t.Fatalf("Wrap: %v", err)
	}

	if got := get(t, handler, http.MethodGet, "/auth/v1/.well-known/jwks.json"); got.Header().Get("X-Api") != "reached" {
		t.Errorf("a disabled auth module answered /auth/v1: %d", got.Code)
	}
}

func TestWithAuth_EnabledServesTheAuthSurfaceBesideTheAPI(t *testing.T) {
	dbtest.RequireIntegration(t)
	url := dbtest.Getenv("AUTH_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set AUTH_TEST_DATABASE_URL to a local copy of the auth schema (scripts/auth-compat.sh)")
	}
	cfg := &config.Config{}
	cfg.Auth.Enabled = true
	cfg.Auth.DatabaseURL = url
	cfg.Auth.JWTSecret = "a-long-enough-secret-for-the-test"
	cfg.Auth.JWTIssuer = "https://altune.test/auth/v1"
	cfg.Auth.JWTAud = "authenticated"
	cfg.Auth.DefaultRole = "authenticated"
	cfg.Auth.JWTExp = time.Hour
	cfg.Auth.OTPExp = time.Hour
	cfg.Auth.FlowLifetime = 5 * time.Minute
	cfg.Auth.SiteURL = "https://altune.test"
	cfg.Auth.ExternalURL = "https://altune.test"
	cfg.Auth.PasswordMinLength = 8
	cfg.Auth.SMTPHost = "smtp.altune.test"
	cfg.Auth.SMTPPort = 465
	cfg.Auth.SMTPAdminEmail = "noreply@altune.test"
	cfg.Auth.ExternalTimeout = 10 * time.Second
	cfg.Auth.RateSignIn = config.Rate{Count: 10, Window: time.Minute}
	cfg.Auth.RateSignUp = config.Rate{Count: 5, Window: time.Hour}
	cfg.Auth.RateReset = config.Rate{Count: 5, Window: time.Hour}
	surface := wiring.NewAuthSurface(cfg)
	t.Cleanup(surface.Close)

	handler, err := surface.Wrap(t.Context(), apiMarker(), refuseEgress{})
	if err != nil {
		t.Fatalf("Wrap: %v", err)
	}

	if got := get(t, handler, http.MethodGet, "/anything"); got.Header().Get("X-Api") != "reached" {
		t.Errorf("the API no longer answers its own paths: %d", got.Code)
	}
	if got := get(t, handler, http.MethodPost, "/auth/v1/token?grant_type=nonsense"); got.Code != http.StatusBadRequest || !strings.Contains(got.Body.String(), `"error_code":"invalid_credentials"`) {
		t.Errorf("POST /auth/v1/token = %d %s", got.Code, got.Body)
	}
	preflight := get(t, handler, http.MethodOptions, "/auth/v1/token", "Origin", "https://not-in-the-api-list.example",
		"Access-Control-Request-Method", "POST", "Access-Control-Request-Headers", "apikey,authorization")
	if preflight.Header().Get("Access-Control-Allow-Origin") == "" || !strings.Contains(preflight.Header().Get("Access-Control-Allow-Headers"), "apikey") {
		t.Errorf("preflight = %d %v", preflight.Code, preflight.Header())
	}
}
