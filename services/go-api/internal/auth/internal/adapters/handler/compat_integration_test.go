package handler_test

import (
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/database"
	"altune/go-api/internal/shared/dbtest"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	url, email, password, refresh string
}

func requireFixture(t *testing.T) fixture {
	t.Helper()
	dbtest.RequireIntegration(t)
	f := fixture{
		url: dbtest.Getenv("AUTH_TEST_DATABASE_URL"), email: dbtest.Getenv("AUTH_COMPAT_EMAIL"),
		password: dbtest.Getenv("AUTH_COMPAT_PASSWORD"), refresh: dbtest.Getenv("AUTH_COMPAT_REFRESH_TOKEN"),
	}
	if f.url == "" || f.email == "" || f.password == "" || f.refresh == "" {
		t.Skip("set AUTH_TEST_DATABASE_URL, AUTH_COMPAT_EMAIL, AUTH_COMPAT_PASSWORD and AUTH_COMPAT_REFRESH_TOKEN from a restored copy (scripts/auth-compat.sh)")
	}
	return f
}

func compatHarness(t *testing.T, f fixture) *harness {
	t.Helper()
	pool, err := database.NewPool(t.Context(), f.url, 2)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return newHarness(t, options{pool: pool, start: clock.Now().UTC()})
}

func TestCompat_ARestoredUserSignsInRefreshesAndResetsThroughThePostgresStore(t *testing.T) {
	f := requireFixture(t)
	h := compatHarness(t, f)

	signIn := h.call(http.MethodPost, "/token?grant_type=password", map[string]string{"email": f.email, "password": f.password})
	if signIn.status != http.StatusOK {
		t.Fatalf("sign in = %d %s", signIn.status, signIn.raw)
	}
	user := signIn.body["user"].(map[string]any)
	if user["email"] != f.email || len(user["identities"].([]any)) == 0 {
		t.Errorf("user = %v", user)
	}

	issuedByTheOldService := h.refresh(f.refresh)
	if issuedByTheOldService.status != http.StatusOK {
		t.Fatalf("refresh of a token the old service issued = %d %s", issuedByTheOldService.status, issuedByTheOldService.raw)
	}
	rotated := h.refresh(str(t, issuedByTheOldService.body, "refresh_token"))
	if rotated.status != http.StatusOK {
		t.Fatalf("refresh of a rotated token = %d %s", rotated.status, rotated.raw)
	}

	h.clock.Advance(time.Minute)
	reused := h.refresh(f.refresh)
	assertError(t, reused, http.StatusBadRequest, "refresh_token_already_used")
	assertError(t, h.refresh(str(t, rotated.body, "refresh_token")), http.StatusBadRequest, "refresh_token_already_used")

	h.clock.Advance(time.Minute)
	h.call(http.MethodPost, "/recover?redirect_to="+url.QueryEscape("altune://auth/reset"), map[string]string{"email": f.email})
	link := h.followLink(h.lastLink())
	location := link.header.Get("Location")
	if link.status != http.StatusSeeOther || !strings.Contains(location, "#access_token=") {
		t.Fatalf("recovery link = %d %q", link.status, location)
	}
	fragment, err := url.ParseQuery(strings.SplitN(location, "#", 2)[1])
	if err != nil {
		t.Fatalf("fragment: %v", err)
	}
	reset := h.call(http.MethodPut, "/user", map[string]string{"password": f.password + "Z9"}, "Authorization", "Bearer "+fragment.Get("access_token"))
	if reset.status != http.StatusOK {
		t.Fatalf("reset = %d %s", reset.status, reset.raw)
	}
	again := h.call(http.MethodPost, "/token?grant_type=password", map[string]string{"email": f.email, "password": f.password + "Z9"})
	if again.status != http.StatusOK {
		t.Fatalf("sign in with the new password = %d %s", again.status, again.raw)
	}
}
