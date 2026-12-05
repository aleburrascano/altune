package handler_test

import (
	"net/http"
	"strings"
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

func (h *harness) cookieRefreshFrom(origin, cookieValue string) reply {
	h.t.Helper()
	headers := []string{webMode, webModeValue, cookieHeader, cookieName + "=" + cookieValue}
	if origin != "" {
		headers = append(headers, "Origin", origin)
	}
	return h.call(http.MethodPost, "/token?grant_type=refresh_token", map[string]string{}, headers...)
}

func TestCookieRefresh_RefusesAnotherOriginAndSpendsNothing(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	c := refreshCookieOf(t, h.webSignIn())

	for _, origin := range []string{"https://evil.test", "null", "http://" + strings.TrimPrefix(h.srv.URL, "http://") + ".evil.test"} {
		r := h.cookieRefreshFrom(origin, c.Value)
		assertError(t, r, http.StatusBadRequest, "validation_failed")
		if got := r.header.Values("Set-Cookie"); len(got) != 0 {
			t.Errorf("origin %q: a refused refresh set a cookie: %v", origin, got)
		}
	}
	if ok := h.cookieRefreshFrom("", c.Value); ok.status != http.StatusOK {
		t.Errorf("the refused requests spent the token: %d %s", ok.status, ok.raw)
	}
}

func TestCookieRefresh_AllowsTheRequestsOwnOrigin(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	c := refreshCookieOf(t, h.webSignIn())

	r := h.cookieRefreshFrom(h.srv.URL, c.Value)

	if r.status != http.StatusOK {
		t.Fatalf("status = %d: %s", r.status, r.raw)
	}
}

func TestWebLogout_RefusesAnotherOriginAndKeepsTheCookie(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	in := h.webSignIn()
	bearer := "Bearer " + str(t, in.body, "access_token")

	refused := h.call(http.MethodPost, "/logout?scope=global", nil, webMode, webModeValue, "Origin", "https://evil.test", "Authorization", bearer)
	allowed := h.call(http.MethodPost, "/logout?scope=global", nil, webMode, webModeValue, "Origin", h.srv.URL, "Authorization", bearer)

	assertError(t, refused, http.StatusBadRequest, "validation_failed")
	if c := refreshCookieOf(t, refused); c != nil {
		t.Errorf("a refused logout touched the cookie: %+v", c)
	}
	if allowed.status != http.StatusNoContent {
		t.Errorf("own-origin logout = %d: %s", allowed.status, allowed.raw)
	}
}

type sessionIssuer struct {
	name string
	opts options
	call func(h *harness, headers ...string) reply
}

func sessionIssuers() []sessionIssuer {
	return []sessionIssuer{
		{"pkce exchange", options{}, func(h *harness, headers ...string) reply {
			code := h.pkceRecovery("altune://auth/reset")
			return h.call(http.MethodPost, "/token?grant_type=pkce", map[string]string{"auth_code": code, "code_verifier": verifier}, headers...)
		}},
		{"signup with autoconfirm", options{signup: true, autoconfirm: true}, func(h *harness, headers ...string) reply {
			return h.call(http.MethodPost, "/signup", map[string]string{"email": "new@altune.test", "password": "Passw0rd!x"}, headers...)
		}},
		{"email link verify", options{}, func(h *harness, headers ...string) reply {
			h.seedUser(testEmail, oldHash)
			h.call(http.MethodPost, "/recover", map[string]string{"email": testEmail})
			hash := h.lastLink().Query().Get("token")
			return h.call(http.MethodPost, "/verify", map[string]string{"type": "recovery", "token_hash": hash}, headers...)
		}},
	}
}

func TestEverySessionIssuer_SetsTheCookieForTheWeb(t *testing.T) {
	for _, issuer := range sessionIssuers() {
		t.Run(issuer.name, func(t *testing.T) {
			r := issuer.call(newHarness(t, issuer.opts), webMode, webModeValue)

			if r.status != http.StatusOK {
				t.Fatalf("status = %d: %s", r.status, r.raw)
			}
			if _, present := r.body["refresh_token"]; present {
				t.Errorf("body carries refresh_token: %s", r.raw)
			}
			if c := refreshCookieOf(t, r); c == nil || !refreshShape.MatchString(c.Value) || !c.HttpOnly || !c.Secure {
				t.Errorf("cookie = %+v", c)
			}
		})
	}
}

func TestEverySessionIssuer_KeepsTheBodyForNative(t *testing.T) {
	for _, issuer := range sessionIssuers() {
		t.Run(issuer.name, func(t *testing.T) {
			r := issuer.call(newHarness(t, issuer.opts))

			if r.status != http.StatusOK || !refreshShape.MatchString(str(t, r.body, "refresh_token")) {
				t.Fatalf("native = %d: %s", r.status, r.raw)
			}
			if got := r.header.Values("Set-Cookie"); len(got) != 0 {
				t.Errorf("native got Set-Cookie: %v", got)
			}
		})
	}
}

func TestNativeLogout_IgnoresTheOrigin(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	in := h.signIn()

	r := h.call(http.MethodPost, "/logout?scope=global", nil, "Origin", "https://elsewhere.test", "Authorization", "Bearer "+str(t, in.body, "access_token"))

	if r.status != http.StatusNoContent {
		t.Errorf("native logout = %d: %s", r.status, r.raw)
	}
}
