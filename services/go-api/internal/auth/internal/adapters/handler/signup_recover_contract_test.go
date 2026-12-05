package handler_test

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"
)

var mailLink = regexp.MustCompile(`https://\S+/auth/v1/verify\?\S+`)

func (h *harness) lastLink() *url.URL {
	h.t.Helper()
	sent := h.outbox.Sent()
	if len(sent) == 0 {
		h.t.Fatal("no mail was sent")
	}
	raw := mailLink.FindString(sent[len(sent)-1].Text)
	if raw == "" {
		h.t.Fatalf("mail has no verify link: %q", sent[len(sent)-1].Text)
	}
	u, err := url.Parse(raw)
	if err != nil {
		h.t.Fatalf("parse link: %v", err)
	}
	return u
}

func (h *harness) followLink(u *url.URL) reply {
	h.t.Helper()
	return h.call(http.MethodGet, strings.TrimPrefix(u.RequestURI(), "/auth/v1"), nil)
}

func TestSignUp_IsRefusedWhenTheInstanceDisallowsIt(t *testing.T) {
	h := newHarness(t, options{})

	r := h.call(http.MethodPost, "/signup", map[string]string{"email": "new@altune.test", "password": "Passw0rd!x"})

	assertError(t, r, http.StatusUnprocessableEntity, "signup_disabled")
}

func TestSignUp_WithAutoconfirmReturnsTheTokenResponse(t *testing.T) {
	h := newHarness(t, options{signup: true, autoconfirm: true})

	r := h.call(http.MethodPost, "/signup", map[string]any{
		"email": "new@altune.test", "password": "Passw0rd!x", "data": map[string]string{"name": "New"},
	})

	if r.status != http.StatusOK {
		t.Fatalf("status = %d: %s", r.status, r.raw)
	}
	user := r.body["user"].(map[string]any)
	if user["email"] != "new@altune.test" || user["user_metadata"].(map[string]any)["name"] != "New" {
		t.Errorf("user = %v", user)
	}
	app := user["app_metadata"].(map[string]any)
	if app["provider"] != "email" {
		t.Errorf("app_metadata = %v", app)
	}
	if h.signInAs("new@altune.test", "Passw0rd!x").status != http.StatusOK {
		t.Error("the new user cannot sign in")
	}
}

func (h *harness) signInAs(email, password string) reply {
	h.t.Helper()
	return h.call(http.MethodPost, "/token?grant_type=password", map[string]string{"email": email, "password": password})
}

func TestSignUp_RefusesADuplicateAndAWeakPassword(t *testing.T) {
	h := newHarness(t, options{signup: true, autoconfirm: true})
	h.seedUser(testEmail, oldHash)

	dup := h.call(http.MethodPost, "/signup", map[string]string{"email": testEmail, "password": "Passw0rd!x"})
	weak := h.call(http.MethodPost, "/signup", map[string]string{"email": "w@altune.test", "password": "short"})

	assertError(t, dup, http.StatusUnprocessableEntity, "user_already_exists")
	assertError(t, weak, http.StatusUnprocessableEntity, "weak_password")
	reasons := weak.body["weak_password"].(map[string]any)["reasons"].([]any)
	if len(reasons) == 0 {
		t.Errorf("weak_password has no reasons: %s", weak.raw)
	}
}

func TestSignUp_WithoutAutoconfirmSendsAConfirmationAndReturnsTheUser(t *testing.T) {
	h := newHarness(t, options{signup: true})

	r := h.call(http.MethodPost, "/signup?redirect_to="+url.QueryEscape("altune://auth"), map[string]string{"email": "new@altune.test", "password": "Passw0rd!x"})

	if r.status != http.StatusOK || r.body["email"] != "new@altune.test" || r.body["confirmation_sent_at"] == nil {
		t.Fatalf("response = %d %s", r.status, r.raw)
	}
	if _, ok := r.body["access_token"]; ok {
		t.Error("an unconfirmed sign-up returned a session")
	}
	if h.signInAs("new@altune.test", "Passw0rd!x").status == http.StatusOK {
		t.Error("an unconfirmed user signed in")
	}
	link := h.followLink(h.lastLink())
	if link.status != http.StatusSeeOther || !strings.HasPrefix(link.header.Get("Location"), "altune://auth#access_token=") {
		t.Fatalf("confirmation link = %d %q", link.status, link.header.Get("Location"))
	}
}

func TestSignUp_LimitsAttemptsPerClient(t *testing.T) {
	h := newHarness(t, options{signup: true, autoconfirm: true, signUpBurst: 2})
	for _, email := range []string{"a1@altune.test", "a2@altune.test"} {
		h.call(http.MethodPost, "/signup", map[string]string{"email": email, "password": "Passw0rd!x"})
	}

	r := h.call(http.MethodPost, "/signup", map[string]string{"email": "a3@altune.test", "password": "Passw0rd!x"})

	assertError(t, r, http.StatusTooManyRequests, "over_request_rate_limit")
}

func TestRecover_AnswersTheSameForAKnownAndAnUnknownEmail(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)

	known := h.call(http.MethodPost, "/recover", map[string]string{"email": testEmail})
	unknown := h.call(http.MethodPost, "/recover", map[string]string{"email": "nobody@altune.test"})

	if known.status != http.StatusOK || unknown.status != http.StatusOK || known.raw != unknown.raw {
		t.Fatalf("known = %d %q, unknown = %d %q", known.status, known.raw, unknown.status, unknown.raw)
	}
	if len(h.outbox.Sent()) != 1 {
		t.Errorf("mails sent = %d, want 1", len(h.outbox.Sent()))
	}
	if h.outbox.Sent()[0].Subject != "Reset your password" {
		t.Errorf("subject = %q", h.outbox.Sent()[0].Subject)
	}
}

func TestRecover_ThrottlesRepeatMailsToOneAccount(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	h.call(http.MethodPost, "/recover", map[string]string{"email": testEmail})

	again := h.call(http.MethodPost, "/recover", map[string]string{"email": testEmail})

	assertError(t, again, http.StatusTooManyRequests, "over_email_send_rate_limit")
	h.clock.Advance(2 * time.Minute)
	if later := h.call(http.MethodPost, "/recover", map[string]string{"email": testEmail}); later.status != http.StatusOK {
		t.Errorf("after the interval: %d %s", later.status, later.raw)
	}
}

func TestRecover_LimitsRequestsPerClient(t *testing.T) {
	h := newHarness(t, options{resetBurst: 2})
	for _, email := range []string{"x1@altune.test", "x2@altune.test"} {
		h.call(http.MethodPost, "/recover", map[string]string{"email": email})
	}

	r := h.call(http.MethodPost, "/recover", map[string]string{"email": "x3@altune.test"})

	if r.status != http.StatusTooManyRequests {
		t.Fatalf("status = %d: %s", r.status, r.raw)
	}
}

func TestVerify_CodeGuessesAreRateLimitedPerClientAndPerAccount(t *testing.T) {
	h := newHarness(t, options{verifyBurst: 3})
	h.seedUser(testEmail, oldHash)
	guess := map[string]string{"type": "recovery", "email": testEmail, "token": "00000000"}
	for range 3 {
		if r := h.call(http.MethodPost, "/verify", guess); r.status == http.StatusTooManyRequests {
			t.Fatalf("limited before the burst: %s", r.raw)
		}
	}

	post := h.call(http.MethodPost, "/verify", guess)
	link := h.call(http.MethodGet, "/verify?type=recovery&token=deadbeef", nil)

	if post.status != http.StatusTooManyRequests || post.header.Get("Retry-After") == "" {
		t.Errorf("POST /verify after the burst = %d %s", post.status, post.raw)
	}
	if link.status != http.StatusTooManyRequests {
		t.Errorf("GET /verify after the burst = %d", link.status)
	}
}

func TestVerify_GuessesAtOneAccountAreLimitedWhateverTheClientAddress(t *testing.T) {
	h := newHarness(t, options{verifyBurst: 3})
	h.seedUser(testEmail, oldHash)
	guess := map[string]string{"type": "recovery", "email": testEmail, "token": "00000000"}
	var statuses []int
	for i := range 6 {
		r := h.call(http.MethodPost, "/verify", guess, "X-Forwarded-For", fmt.Sprintf("203.0.113.%d", i+1))
		statuses = append(statuses, r.status)
	}

	for i, status := range statuses {
		if limited := status == http.StatusTooManyRequests; limited != (i >= 3) {
			t.Fatalf("statuses = %v: want the first 3 answered and the rest limited", statuses)
		}
	}
}

func TestVerify_LinkConfirmationsFromDifferentClientsDoNotShareALimit(t *testing.T) {
	h := newHarness(t, options{verifyBurst: 2})
	for i := range 6 {
		r := h.call(http.MethodPost, "/verify", map[string]string{"type": "recovery", "token_hash": "not-a-real-hash"},
			"X-Forwarded-For", fmt.Sprintf("203.0.113.%d", i+1))
		if r.status == http.StatusTooManyRequests {
			t.Fatalf("client %d was limited by other clients' requests: %s", i+1, r.raw)
		}
	}
}

func TestVerify_RecoveryLinkSignsTheUserInThroughTheFragmentAndTheLinkIsSingleUse(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	h.call(http.MethodPost, "/recover?redirect_to="+url.QueryEscape("altune://auth/reset"), map[string]string{"email": testEmail})
	link := h.lastLink()

	first := h.followLink(link)

	location := first.header.Get("Location")
	if first.status != http.StatusSeeOther || !strings.HasPrefix(location, "altune://auth/reset#") {
		t.Fatalf("verify = %d %q", first.status, location)
	}
	fragment, err := url.ParseQuery(strings.SplitN(location, "#", 2)[1])
	if err != nil {
		t.Fatalf("fragment: %v", err)
	}
	for _, key := range []string{"access_token", "expires_at", "expires_in", "refresh_token", "token_type", "type"} {
		if fragment.Get(key) == "" {
			t.Errorf("fragment lacks %q: %v", key, fragment)
		}
	}
	if fragment.Get("type") != "recovery" || fragment.Get("token_type") != "bearer" {
		t.Errorf("fragment = %v", fragment)
	}
	second := h.followLink(link)
	if !strings.Contains(second.header.Get("Location"), "error_code=otp_expired") {
		t.Errorf("second use = %d %q", second.status, second.header.Get("Location"))
	}
}

func TestVerify_ARecoveredUserCanChangeThePasswordAndSignInWithIt(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	h.call(http.MethodPost, "/recover", map[string]string{"email": testEmail})
	location := h.followLink(h.lastLink()).header.Get("Location")
	fragment, _ := url.ParseQuery(strings.SplitN(location, "#", 2)[1])

	put := h.call(http.MethodPut, "/user", map[string]string{"password": "N3wPassw0rd!"}, "Authorization", "Bearer "+fragment.Get("access_token"))

	if put.status != http.StatusOK {
		t.Fatalf("PUT /user = %d %s", put.status, put.raw)
	}
	if h.signInAs(testEmail, "N3wPassw0rd!").status != http.StatusOK {
		t.Error("the new password does not sign in")
	}
	if h.signIn().status == http.StatusOK {
		t.Error("the old password still signs in")
	}
}

func TestVerify_PostTakesATokenHashAndRefusesAnExpiredOne(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	h.call(http.MethodPost, "/recover", map[string]string{"email": testEmail})
	hash := h.lastLink().Query().Get("token")

	h.clock.Advance(2 * time.Hour)
	expired := h.call(http.MethodPost, "/verify", map[string]string{"type": "recovery", "token_hash": hash})

	assertError(t, expired, http.StatusForbidden, "otp_expired")

	h.clock.Advance(-2 * time.Hour)
	ok := h.call(http.MethodPost, "/verify", map[string]string{"type": "recovery", "token_hash": hash})
	if ok.status != http.StatusOK || ok.body["access_token"] == nil {
		t.Fatalf("verify = %d %s", ok.status, ok.raw)
	}
}
