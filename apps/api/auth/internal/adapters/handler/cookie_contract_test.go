package handler_test

import (
	"net/http"
	"testing"
	"time"
)

const (
	webMode      = "X-Session-Mode"
	webModeValue = "cookie"
	cookieName   = "__Secure-refresh"
	cookieHeader = "Cookie"
)

func refreshCookieOf(t *testing.T, r reply) *http.Cookie {
	t.Helper()
	for _, c := range (&http.Response{Header: r.header}).Cookies() {
		if c.Name == cookieName {
			return c
		}
	}
	return nil
}

func (h *harness) webSignIn() reply {
	h.t.Helper()
	return h.call(http.MethodPost, "/token?grant_type=password", map[string]string{"email": testEmail, "password": testPass}, webMode, webModeValue)
}

func TestWebSignIn_SetsAnHttpOnlyCookieAndLeavesTheTokenOutOfTheBody(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)

	r := h.webSignIn()

	if r.status != http.StatusOK {
		t.Fatalf("status = %d: %s", r.status, r.raw)
	}
	if _, present := r.body["refresh_token"]; present {
		t.Errorf("body still carries refresh_token: %s", r.raw)
	}
	if _, ok := r.body["access_token"].(string); !ok {
		t.Errorf("body lacks access_token: %s", r.raw)
	}
	c := refreshCookieOf(t, r)
	if c == nil {
		t.Fatalf("no %s cookie: %v", cookieName, r.header)
	}
	if !refreshShape.MatchString(c.Value) {
		t.Errorf("cookie value is not a refresh token")
	}
	if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/auth/v1" || c.Domain != "" {
		t.Errorf("cookie attributes = %+v", c)
	}
	if c.MaxAge != int((2160 * time.Hour).Seconds()) {
		t.Errorf("Max-Age = %d, want the inactivity timeout", c.MaxAge)
	}
}

func TestNativeSignIn_KeepsTheTokenInTheBodyAndSetsNoCookie(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)

	r := h.signIn()

	if !refreshShape.MatchString(str(t, r.body, "refresh_token")) {
		t.Errorf("body refresh_token missing: %s", r.raw)
	}
	if got := r.header.Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("native got Set-Cookie: %v", got)
	}
}

func TestWebRefresh_ReadsTheCookieAndRotatesIt(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	first := refreshCookieOf(t, h.webSignIn())

	r := h.call(http.MethodPost, "/token?grant_type=refresh_token", map[string]string{}, webMode, webModeValue, cookieHeader, cookieName+"="+first.Value)

	if r.status != http.StatusOK {
		t.Fatalf("status = %d: %s", r.status, r.raw)
	}
	if _, present := r.body["refresh_token"]; present {
		t.Errorf("body carries refresh_token: %s", r.raw)
	}
	next := refreshCookieOf(t, r)
	if next == nil || next.Value == first.Value {
		t.Fatalf("cookie was not rotated: %+v", next)
	}
}

func TestWebRefresh_ABodyTokenMovesAStoredSessionIntoTheCookie(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	stored := str(t, h.signIn().body, "refresh_token")

	r := h.call(http.MethodPost, "/token?grant_type=refresh_token", map[string]string{"refresh_token": stored}, webMode, webModeValue)

	if r.status != http.StatusOK {
		t.Fatalf("status = %d: %s", r.status, r.raw)
	}
	if refreshCookieOf(t, r) == nil {
		t.Errorf("no cookie set for the moved token: %v", r.header)
	}
	if _, present := r.body["refresh_token"]; present {
		t.Errorf("body carries refresh_token: %s", r.raw)
	}
}

func TestNativeRefresh_StillTakesAndReturnsTheTokenInTheBody(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)

	r := h.refresh(str(t, h.signIn().body, "refresh_token"))

	if r.status != http.StatusOK || !refreshShape.MatchString(str(t, r.body, "refresh_token")) {
		t.Fatalf("native refresh = %d: %s", r.status, r.raw)
	}
	if got := r.header.Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("native got Set-Cookie: %v", got)
	}
}

func TestRefresh_CookieWithoutTheSessionModeHeaderIsRefused(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	c := refreshCookieOf(t, h.webSignIn())

	r := h.call(http.MethodPost, "/token?grant_type=refresh_token", map[string]string{}, cookieHeader, cookieName+"="+c.Value)

	assertError(t, r, http.StatusBadRequest, "validation_failed")
	if got := r.header.Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("a refused refresh set a cookie: %v", got)
	}
	again := h.call(http.MethodPost, "/token?grant_type=refresh_token", map[string]string{}, webMode, webModeValue, cookieHeader, cookieName+"="+c.Value)
	if again.status != http.StatusOK {
		t.Errorf("the refused request spent the token: %d %s", again.status, again.raw)
	}
}

func TestRefresh_WithoutATokenOrCookieIsRefused(t *testing.T) {
	h := newHarness(t, options{})

	r := h.call(http.MethodPost, "/token?grant_type=refresh_token", map[string]string{}, webMode, webModeValue)

	if r.status != http.StatusBadRequest {
		t.Fatalf("status = %d: %s", r.status, r.raw)
	}
}

func TestWebLogout_ClearsTheCookie(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	in := h.webSignIn()

	r := h.call(http.MethodPost, "/logout?scope=global", nil, webMode, webModeValue, "Authorization", "Bearer "+str(t, in.body, "access_token"))

	if r.status != http.StatusNoContent {
		t.Fatalf("status = %d: %s", r.status, r.raw)
	}
	c := refreshCookieOf(t, r)
	if c == nil || c.Value != "" || c.MaxAge >= 0 || c.Path != "/auth/v1" {
		t.Errorf("logout cookie = %+v", c)
	}
}

func TestWebLogout_ClearsTheCookieEvenWhenTheAccessTokenIsDead(t *testing.T) {
	h := newHarness(t, options{})

	r := h.call(http.MethodPost, "/logout?scope=local", nil, webMode, webModeValue, "Authorization", "Bearer not-a-token")

	if r.status < 400 {
		t.Fatalf("status = %d", r.status)
	}
	if c := refreshCookieOf(t, r); c == nil || c.MaxAge >= 0 {
		t.Errorf("logout cookie = %+v", c)
	}
}

func TestWebLogout_OthersScopeKeepsTheCookie(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	in := h.webSignIn()

	r := h.call(http.MethodPost, "/logout?scope=others", nil, webMode, webModeValue, "Authorization", "Bearer "+str(t, in.body, "access_token"))

	if c := refreshCookieOf(t, r); c != nil {
		t.Errorf("scope=others touched the cookie: %+v", c)
	}
}
