package handler_test

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func (h *harness) pkceRecovery(redirect string) string {
	h.t.Helper()
	h.seedUser(testEmail, oldHash)
	h.call(http.MethodPost, "/recover?redirect_to="+url.QueryEscape(redirect), map[string]string{
		"email": testEmail, "code_challenge": challengeFor(verifier), "code_challenge_method": "s256",
	})
	location := h.followLink(h.lastLink()).header.Get("Location")
	parsed, err := url.Parse(location)
	if err != nil || parsed.Query().Get("code") == "" {
		h.t.Fatalf("PKCE verify location = %q (%v)", location, err)
	}
	return parsed.Query().Get("code")
}

func (h *harness) exchange(code, verifier string) reply {
	h.t.Helper()
	return h.call(http.MethodPost, "/token?grant_type=pkce", map[string]string{"auth_code": code, "code_verifier": verifier})
}

func TestPKCE_RecoveryLinkYieldsACodeThatExchangesForASessionExactlyOnce(t *testing.T) {
	h := newHarness(t, options{})
	code := h.pkceRecovery("altune://auth/reset")

	got := h.exchange(code, verifier)

	if got.status != http.StatusOK || got.body["access_token"] == nil || got.body["refresh_token"] == nil {
		t.Fatalf("exchange = %d %s", got.status, got.raw)
	}
	assertError(t, h.exchange(code, verifier), http.StatusNotFound, "flow_state_not_found")
}

func TestPKCE_ARecoveryLinkWithoutAChallengeIsNotAPKCEFlow(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	h.call(http.MethodPost, "/recover", map[string]string{"email": testEmail})

	location := h.followLink(h.lastLink()).header.Get("Location")

	if strings.Contains(location, "code=") || !strings.Contains(location, "#access_token=") {
		t.Errorf("location = %q", location)
	}
}

func TestPKCE_ABadVerifierIsRefused(t *testing.T) {
	h := newHarness(t, options{})
	code := h.pkceRecovery("altune://auth/reset")

	bad := h.exchange(code, "another-verifier-another-verifier-another-verifier-00")

	assertError(t, bad, http.StatusBadRequest, "bad_code_verifier")
}

func TestPKCE_AnExpiredCodeIsRefused(t *testing.T) {
	h := newHarness(t, options{})
	code := h.pkceRecovery("altune://auth/reset")

	h.clock.Advance(10 * time.Minute)

	assertError(t, h.exchange(code, verifier), http.StatusUnprocessableEntity, "flow_state_expired")
}

func TestPKCE_OnlyS256IsAccepted(t *testing.T) {
	h := newHarness(t, options{google: true})
	h.seedUser(testEmail, oldHash)

	plain := h.call(http.MethodPost, "/recover", map[string]string{"email": testEmail, "code_challenge": verifier, "code_challenge_method": "plain"})
	missing := h.call(http.MethodPost, "/recover", map[string]string{"email": testEmail, "code_challenge": challengeFor(verifier)})
	short := h.call(http.MethodPost, "/recover", map[string]string{"email": testEmail, "code_challenge": "short", "code_challenge_method": "s256"})
	authorize := h.call(http.MethodGet, "/authorize?provider=google&code_challenge="+verifier+"&code_challenge_method=plain", nil)

	for name, r := range map[string]reply{"plain": plain, "missing method": missing, "short challenge": short, "authorize plain": authorize} {
		if r.status != http.StatusBadRequest || r.body["error_code"] != "validation_failed" {
			t.Errorf("%s: %d %s", name, r.status, r.raw)
		}
	}
	if len(h.outbox.Sent()) != 0 {
		t.Error("a refused PKCE request still sent mail")
	}
}

func TestAuthorize_RequiresAChallengeAndAnEnabledProvider(t *testing.T) {
	h := newHarness(t, options{google: true})
	off := newHarness(t, options{})

	noChallenge := h.call(http.MethodGet, "/authorize?provider=google", nil)
	disabled := off.call(http.MethodGet, "/authorize?provider=google&code_challenge="+challengeFor(verifier)+"&code_challenge_method=s256", nil)
	other := h.call(http.MethodGet, "/authorize?provider=github&code_challenge="+challengeFor(verifier)+"&code_challenge_method=s256", nil)

	assertError(t, noChallenge, http.StatusBadRequest, "validation_failed")
	assertError(t, disabled, http.StatusBadRequest, "validation_failed")
	assertError(t, other, http.StatusBadRequest, "validation_failed")
}

func authorizeRedirect(t *testing.T, h *harness, redirectTo string) (*url.URL, string) {
	t.Helper()
	q := url.Values{"provider": {"google"}, "code_challenge": {challengeFor(verifier)}, "code_challenge_method": {"s256"}}
	if redirectTo != "" {
		q.Set("redirect_to", redirectTo)
	}
	r := h.call(http.MethodGet, "/authorize?"+q.Encode(), nil)
	if r.status != http.StatusFound {
		t.Fatalf("authorize = %d %s", r.status, r.raw)
	}
	target, err := url.Parse(r.header.Get("Location"))
	if err != nil {
		t.Fatalf("location: %v", err)
	}
	return target, target.Query().Get("state")
}

func TestAuthorize_RedirectsToTheProviderWithTheRegisteredCallback(t *testing.T) {
	h := newHarness(t, options{google: true})

	target, state := authorizeRedirect(t, h, "altune://auth")

	if target.Host != "accounts.google.com" || target.Path != "/o/oauth2/v2/auth" {
		t.Errorf("target = %s", target)
	}
	q := target.Query()
	if q.Get("client_id") != "client-id" || q.Get("redirect_uri") != issuerURL+"/callback" || q.Get("response_type") != "code" || q.Get("scope") != "email profile" || state == "" {
		t.Errorf("query = %v", q)
	}
}

func TestCallback_CreatesTheUserAndHandsBackACodeForTheAllowedRedirect(t *testing.T) {
	h := newHarness(t, options{google: true, signup: true})
	_, state := authorizeRedirect(t, h, "altune://auth/done")

	cb := h.call(http.MethodGet, "/callback?state="+state+"&code=provider-code", nil)

	location, err := url.Parse(cb.header.Get("Location"))
	if cb.status != http.StatusFound || err != nil || location.Scheme != "altune" || location.Query().Get("code") == "" {
		t.Fatalf("callback = %d %q", cb.status, cb.header.Get("Location"))
	}
	got := h.exchange(location.Query().Get("code"), verifier)
	if got.status != http.StatusOK || got.body["provider_token"] != "provider-access" {
		t.Fatalf("exchange = %d %s", got.status, got.raw)
	}
	user := got.body["user"].(map[string]any)
	if user["email"] != "g@altune.test" || user["app_metadata"].(map[string]any)["provider"] != "google" {
		t.Errorf("user = %v", user)
	}
}

func TestCallback_LinksAnExistingUserByVerifiedEmail(t *testing.T) {
	h := newHarness(t, options{google: true})
	h.seedUser("g@altune.test", oldHash)
	_, state := authorizeRedirect(t, h, "")

	cb := h.call(http.MethodGet, "/callback?state="+state+"&code=provider-code", nil)

	location, _ := url.Parse(cb.header.Get("Location"))
	if location == nil || location.Query().Get("code") == "" {
		t.Fatalf("callback = %d %q", cb.status, cb.header.Get("Location"))
	}
	user := h.exchange(location.Query().Get("code"), verifier).body["user"].(map[string]any)
	if user["id"] != "11111111-1111-1111-1111-111111111111" || len(user["identities"].([]any)) != 2 {
		t.Errorf("user = %v", user)
	}
}

func TestCallback_RefusesSignUpWhenItIsDisabledAndReusedState(t *testing.T) {
	h := newHarness(t, options{google: true})
	_, state := authorizeRedirect(t, h, "altune://auth")

	first := h.call(http.MethodGet, "/callback?state="+state+"&code=provider-code", nil)

	if !strings.Contains(first.header.Get("Location"), "error_code=signup_disabled") {
		t.Errorf("location = %q", first.header.Get("Location"))
	}
	missing := h.call(http.MethodGet, "/callback?state=00000000-0000-0000-0000-00000000dead&code=x", nil)
	if missing.status != http.StatusFound || !strings.Contains(missing.header.Get("Location"), "error_code=bad_oauth_state") {
		t.Errorf("unknown state = %d %q", missing.status, missing.header.Get("Location"))
	}
}

func TestRedirectAllowList_ForeignTargetsFallBackToTheSite(t *testing.T) {
	cases := map[string]string{
		"https://evil.example/steal":                siteURL,
		"https://altune.test.evil.example/auth/x":   siteURL,
		"https://altune.test@evil.example/auth/x":   siteURL,
		"javascript:alert(1)":                       siteURL,
		"https://altune.test/auth/ok":               "https://altune.test/auth/ok",
		"altune://anything/at/all":                  "altune://anything/at/all",
		"https://altune.test/elsewhere":             "https://altune.test/elsewhere",
		"https://altune.test\\@evil.example/auth/x": siteURL,
	}
	for requested, want := range cases {
		t.Run(requested, func(t *testing.T) {
			h := newHarness(t, options{google: true, signup: true})
			_, state := authorizeRedirect(t, h, requested)

			cb := h.call(http.MethodGet, "/callback?state="+state+"&code=provider-code", nil)

			got, err := url.Parse(cb.header.Get("Location"))
			if err != nil {
				t.Fatalf("location: %v", err)
			}
			base := got.Scheme + "://" + got.Host + got.Path
			if want == siteURL && base != siteURL {
				t.Errorf("%q redirected to %q, want the site", requested, base)
			}
			if want != siteURL && base != want {
				t.Errorf("%q redirected to %q, want %q", requested, base, want)
			}
		})
	}
}

func deployAllowList(t *testing.T, envFile string) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "deploy", "auth", envFile))
	if err != nil {
		t.Fatalf("read %s: %v", envFile, err)
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if value, ok := strings.CutPrefix(line, "AUTH_REDIRECT_ALLOW_LIST="); ok {
			return strings.Split(value, ",")
		}
	}
	t.Fatalf("%s has no AUTH_REDIRECT_ALLOW_LIST line", envFile)
	return nil
}

func redirectedBase(t *testing.T, h *harness, requested string) string {
	t.Helper()
	_, state := authorizeRedirect(t, h, requested)
	cb := h.call(http.MethodGet, "/callback?state="+state+"&code=provider-code", nil)
	got, err := url.Parse(cb.header.Get("Location"))
	if err != nil {
		t.Fatalf("location: %v", err)
	}
	return got.Scheme + "://" + got.Host + got.Path
}

var nativeLinks = []string{"altune-native://auth/callback", "altune-native://auth/confirm", "altune-native://auth/recovery"}

func TestRedirectAllowList_NativeAppLinksNeedTheirOwnScheme(t *testing.T) {
	otherScheme := newHarness(t, options{google: true, allowList: []string{"altune://**"}})
	for _, link := range nativeLinks {
		if got := redirectedBase(t, otherScheme, link); got != siteURL {
			t.Errorf("a list with only the other scheme sent %q to %q", link, got)
		}
	}
}

func TestRedirectAllowList_DeployExamplesAdmitTheNativeAppLinks(t *testing.T) {
	for _, envFile := range []string{"prod.env.example", "staging.env.example"} {
		t.Run(envFile, func(t *testing.T) {
			h := newHarness(t, options{google: true, allowList: deployAllowList(t, envFile)})
			for _, link := range nativeLinks {
				if got := redirectedBase(t, h, link); got != link {
					t.Errorf("%s sent %q to %q", envFile, link, got)
				}
			}
		})
	}
}
