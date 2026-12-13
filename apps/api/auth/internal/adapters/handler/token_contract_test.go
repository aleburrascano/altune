package handler_test

import (
	"altune/api/auth/authtest"
	"net/http"
	"regexp"
	"testing"
	"time"
)

var refreshShape = regexp.MustCompile(`^[a-z2-7]{12}$`)

func assertError(t *testing.T, r reply, status int, code string) {
	t.Helper()
	if r.status != status {
		t.Fatalf("status = %d, want %d: %s", r.status, status, r.raw)
	}
	if got := str(t, r.body, "error_code"); got != code {
		t.Fatalf("error_code = %q, want %q: %s", got, code, r.raw)
	}
	if int(r.body["code"].(float64)) != status {
		t.Fatalf("code = %v, want %d", r.body["code"], status)
	}
	if _, ok := r.body["msg"].(string); !ok {
		t.Fatalf("error has no msg: %s", r.raw)
	}
}

func TestPasswordGrant_ReturnsTheTokenResponseTheClientsRead(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)

	r := h.signIn()

	if r.status != http.StatusOK {
		t.Fatalf("status = %d: %s", r.status, r.raw)
	}
	for _, key := range []string{"access_token", "token_type", "expires_in", "expires_at", "refresh_token", "user"} {
		if _, ok := r.body[key]; !ok {
			t.Errorf("response lacks %q: %s", key, r.raw)
		}
	}
	if str(t, r.body, "token_type") != "bearer" || r.body["expires_in"].(float64) != 3600 {
		t.Errorf("token_type/expires_in wrong: %s", r.raw)
	}
	if !refreshShape.MatchString(str(t, r.body, "refresh_token")) {
		t.Errorf("refresh token %q is not the 12-character legacy shape", r.body["refresh_token"])
	}
	user := r.body["user"].(map[string]any)
	for _, key := range []string{"id", "aud", "role", "email", "email_confirmed_at", "phone", "confirmed_at", "last_sign_in_at", "app_metadata", "user_metadata", "identities", "created_at", "updated_at", "is_anonymous"} {
		if _, ok := user[key]; !ok {
			t.Errorf("user lacks %q: %v", key, user)
		}
	}
	if user["aud"] != "authenticated" || user["email"] != testEmail {
		t.Errorf("user = %v", user)
	}
}

func TestPasswordGrant_IdentitiesLeaveOutTheFieldsNoClientReads(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)

	r := h.signIn()

	identities := r.body["user"].(map[string]any)["identities"].([]any)
	if len(identities) == 0 {
		t.Fatalf("user has no identities: %s", r.raw)
	}
	for _, raw := range identities {
		identity := raw.(map[string]any)
		for _, key := range []string{"identity_id", "user_id", "identity_data", "last_sign_in_at", "created_at", "updated_at"} {
			if _, present := identity[key]; present {
				t.Errorf("identity carries retired field %q: %v", key, identity)
			}
		}
		if identity["provider"] == nil || identity["id"] == nil {
			t.Errorf("identity lost provider or id: %v", identity)
		}
	}
}

func TestPasswordGrant_AccessTokenCarriesTheClaimsTheVerifierChecks(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)

	header, claims := jwtParts(t, str(t, h.signIn().body, "access_token"))

	if header["alg"] != "ES256" || header["kid"] != "test-key" || header["typ"] != "JWT" {
		t.Errorf("header = %v", header)
	}
	if claims["iss"] != issuerURL || claims["aud"] != "authenticated" || claims["role"] != "authenticated" {
		t.Errorf("iss/aud/role = %v %v %v", claims["iss"], claims["aud"], claims["role"])
	}
	if claims["sub"] != "11111111-1111-1111-1111-111111111111" || claims["email"] != testEmail || claims["aal"] != "aal1" {
		t.Errorf("sub/email/aal = %v %v %v", claims["sub"], claims["email"], claims["aal"])
	}
	if claims["exp"].(float64)-claims["iat"].(float64) != 3600 {
		t.Errorf("exp - iat = %v", claims["exp"].(float64)-claims["iat"].(float64))
	}
	amr := claims["amr"].([]any)[0].(map[string]any)
	if amr["method"] != "password" {
		t.Errorf("amr = %v", amr)
	}
	for _, key := range []string{"session_id", "app_metadata", "user_metadata", "is_anonymous", "phone"} {
		if _, ok := claims[key]; !ok {
			t.Errorf("claims lack %q: %v", key, claims)
		}
	}
}

func TestPasswordGrant_AHashMadeByTheOldServiceSignsIn(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)

	if r := h.signIn(); r.status != http.StatusOK {
		t.Fatalf("status = %d: %s", r.status, r.raw)
	}
}

func TestPasswordGrant_RefusesAWrongPasswordAndAnUnknownUserTheSameWay(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)

	wrong := h.call(http.MethodPost, "/token?grant_type=password", map[string]string{"email": testEmail, "password": "Wrong0pass!"})
	unknown := h.call(http.MethodPost, "/token?grant_type=password", map[string]string{"email": "nobody@altune.test", "password": testPass})

	assertError(t, wrong, http.StatusBadRequest, "invalid_credentials")
	assertError(t, unknown, http.StatusBadRequest, "invalid_credentials")
	if wrong.body["msg"] != unknown.body["msg"] {
		t.Errorf("messages differ: %q vs %q", wrong.body["msg"], unknown.body["msg"])
	}
}

func TestToken_RefusesAnUnknownGrantTypeAndBadJSON(t *testing.T) {
	h := newHarness(t, options{})

	assertError(t, h.call(http.MethodPost, "/token", map[string]string{}), http.StatusBadRequest, "invalid_credentials")
	bad := h.call(http.MethodPost, "/token?grant_type=password", nil)
	assertError(t, bad, http.StatusBadRequest, "bad_json")
}

func TestPasswordGrant_LimitsSignInsPerClientAndPerAccount(t *testing.T) {
	h := newHarness(t, options{signInBurst: 3})
	h.seedUser(testEmail, oldHash)
	wrong := map[string]string{"email": testEmail, "password": "Wrong0pass!"}
	for range 3 {
		h.call(http.MethodPost, "/token?grant_type=password", wrong)
	}

	limited := h.call(http.MethodPost, "/token?grant_type=password", wrong)

	assertError(t, limited, http.StatusTooManyRequests, "over_request_rate_limit")
	if limited.header.Get("Retry-After") == "" {
		t.Error("429 lacks Retry-After")
	}
	other := h.call(http.MethodPost, "/token?grant_type=password", map[string]string{"email": "other@altune.test", "password": "x"})
	if other.status != http.StatusTooManyRequests {
		t.Errorf("the client is limited across accounts, got %d", other.status)
	}
}

func TestRefreshGrant_IsLimitedPerTokenUnderTheSignInClass(t *testing.T) {
	h := newHarness(t, options{signInBurst: 2})
	for range 2 {
		h.refresh("abcdefghijkl")
	}

	limited := h.refresh("abcdefghijkl")

	assertError(t, limited, http.StatusTooManyRequests, "over_request_rate_limit")
	if limited.header.Get("Retry-After") == "" {
		t.Error("429 lacks Retry-After")
	}
	if other := h.refresh("mnopqrstuvwx"); other.status == http.StatusTooManyRequests {
		t.Error("a different token shares the budget of the first")
	}
}

func TestCodeGrant_IsLimitedPerCodeUnderTheSignInClass(t *testing.T) {
	h := newHarness(t, options{signInBurst: 2})
	for range 2 {
		h.exchange("guess", verifier)
	}

	assertError(t, h.exchange("guess", verifier), http.StatusTooManyRequests, "over_request_rate_limit")
	if other := h.exchange("another", verifier); other.status == http.StatusTooManyRequests {
		t.Error("a different code shares the budget of the first")
	}
}

func TestRefreshGrant_RotatesTheTokenAndIssuesANewAccessToken(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	first := h.signIn()

	h.clock.Advance(time.Minute)
	second := h.refresh(str(t, first.body, "refresh_token"))

	if second.status != http.StatusOK {
		t.Fatalf("status = %d: %s", second.status, second.raw)
	}
	if str(t, second.body, "refresh_token") == str(t, first.body, "refresh_token") {
		t.Error("the refresh token was not rotated")
	}
	if !refreshShape.MatchString(str(t, second.body, "refresh_token")) {
		t.Errorf("rotated token %q has the wrong shape", second.body["refresh_token"])
	}
	_, claims := jwtParts(t, str(t, second.body, "access_token"))
	if claims["session_id"] == nil {
		t.Error("refreshed access token lacks session_id")
	}
	if _, ok := second.body["weak_password"]; ok {
		t.Error("refresh response carries weak_password")
	}
}

func TestRefreshGrant_RefusesAMalformedAndAnUnknownToken(t *testing.T) {
	h := newHarness(t, options{})

	assertError(t, h.refresh("not-a-token"), http.StatusBadRequest, "validation_failed")
	assertError(t, h.refresh("abcdefghijkl"), http.StatusBadRequest, "refresh_token_not_found")
}

func TestRefreshGrant_ReplayOfTheParentReturnsTheActiveToken(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	first := str(t, h.signIn().body, "refresh_token")
	second := h.refresh(first)

	h.clock.Advance(5 * time.Second)
	replay := h.refresh(first)

	if replay.status != http.StatusOK || str(t, replay.body, "refresh_token") != str(t, second.body, "refresh_token") {
		t.Fatalf("replay = %d %s", replay.status, replay.raw)
	}
}

func TestRefreshGrant_ReuseOfAnOlderTokenRevokesTheWholeSessionAndStaysRevoked(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	first := str(t, h.signIn().body, "refresh_token")
	second := h.refresh(first)
	third := h.refresh(str(t, second.body, "refresh_token"))
	h.clock.Advance(time.Minute)

	reuse := h.refresh(first)

	assertError(t, reuse, http.StatusBadRequest, "refresh_token_already_used")
	live := h.refresh(str(t, third.body, "refresh_token"))
	assertError(t, live, http.StatusBadRequest, "refresh_token_already_used")
	h.store.Inspect(func(s authtest.Snapshot) {
		for _, token := range s.Tokens() {
			if !token.Revoked {
				t.Errorf("token %s is still live after reuse was detected", token.Token)
			}
		}
	})
}
