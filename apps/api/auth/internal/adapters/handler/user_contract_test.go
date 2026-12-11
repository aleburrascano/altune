package handler_test

import (
	"altune/api/auth/authtest"
	"altune/api/shared/apispec"
	"altune/api/shared/apispec/apispectest"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func bearerOf(r reply, t *testing.T) []string {
	t.Helper()
	return []string{"Authorization", "Bearer " + str(t, r.body, "access_token")}
}

func TestUser_GetReturnsTheUserForABearerAndRefusesTheRest(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	session := h.signIn()

	got := h.call(http.MethodGet, "/user", nil, bearerOf(session, t)...)

	if got.status != http.StatusOK || got.body["email"] != testEmail || got.body["id"] == nil {
		t.Fatalf("GET /user = %d %s", got.status, got.raw)
	}
	assertError(t, h.call(http.MethodGet, "/user", nil), http.StatusUnauthorized, "no_authorization")
	assertError(t, h.call(http.MethodGet, "/user", nil, "Authorization", "Bearer not.a.jwt"), http.StatusForbidden, "bad_jwt")
}

func TestUser_PutMergesMetadataAndRefusesTheSamePassword(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	headers := bearerOf(h.signIn(), t)

	meta := h.call(http.MethodPut, "/user", map[string]any{"data": map[string]string{"nickname": "ally"}}, headers...)
	same := h.call(http.MethodPut, "/user", map[string]string{"password": testPass}, headers...)
	weak := h.call(http.MethodPut, "/user", map[string]string{"password": "short"}, headers...)

	if meta.status != http.StatusOK || meta.body["user_metadata"].(map[string]any)["nickname"] != "ally" {
		t.Errorf("metadata = %d %s", meta.status, meta.raw)
	}
	assertError(t, same, http.StatusUnprocessableEntity, "same_password")
	assertError(t, weak, http.StatusUnprocessableEntity, "weak_password")
}

func TestUser_PutRefusesAJSONNullBody(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)

	got := h.call(http.MethodPut, "/user", json.RawMessage("null"), bearerOf(h.signIn(), t)...)

	assertError(t, got, http.StatusBadRequest, "bad_json")
}

func TestUser_ChangingThePasswordEndsTheOtherSessions(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	keep := h.signIn()
	other := h.signIn()

	put := h.call(http.MethodPut, "/user", map[string]string{"password": "N3wPassw0rd!"}, bearerOf(keep, t)...)

	if put.status != http.StatusOK {
		t.Fatalf("PUT /user = %d %s", put.status, put.raw)
	}
	assertError(t, h.refresh(str(t, other.body, "refresh_token")), http.StatusBadRequest, "refresh_token_not_found")
	if h.refresh(str(t, keep.body, "refresh_token")).status != http.StatusOK {
		t.Error("the session that changed the password was ended")
	}
}

type statusLog struct {
	next http.Handler
	seen map[string][]int
}

func (s statusLog) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	rec := httptest.NewRecorder()
	s.next.ServeHTTP(rec, r)
	key := r.Method + " " + r.URL.RequestURI()
	s.seen[key] = append(s.seen[key], rec.Code)
	maps.Copy(w.Header(), rec.Header())
	w.WriteHeader(rec.Code)
	_, _ = w.Write(rec.Body.Bytes())
}

func TestWrites_LogoutAndPutUserGiveTheSameResultWhenRepeated(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	keep := h.signIn()
	h.signIn()
	surface := chi.NewRouter()
	surface.Mount("/auth/v1", authtest.SpecRoutes())
	spec, err := apispec.Build(surface)
	if err != nil {
		t.Fatalf("Build the auth spec: %v", err)
	}
	state := func() string {
		var out string
		h.store.Inspect(func(s authtest.Snapshot) {
			out = fmt.Sprintf("sessions=%d tokens=%d users=%v", s.Sessions(), len(s.Tokens()), s.Users())
		})
		return out
	}
	header := http.Header{"Authorization": {"Bearer " + str(t, keep.body, "access_token")}, "Content-Type": {"application/json"}}
	replays := map[string]apispectest.Replay{
		"POST /auth/v1/logout": {Target: "/auth/v1/logout?scope=others", Header: header, State: state},
		"PUT /auth/v1/user":    {Target: "/auth/v1/user", Header: header, Body: []byte(`{"data":{"nickname":"ally"}}`), State: state},
	}
	seen := map[string][]int{}

	apispectest.ReplaysWrites(t, statusLog{next: h.srv.Config.Handler, seen: seen}, spec, replays)

	for id, replay := range replays {
		method, _, _ := strings.Cut(id, " ")
		got := seen[method+" "+replay.Target]
		if len(got) != 2 || got[0] >= http.StatusMultipleChoices || got[1] >= http.StatusMultipleChoices {
			t.Errorf("%s answered %v, want two successes so the repeat proved something", id, got)
		}
	}
}

func TestLogout_ScopesAndStatus(t *testing.T) {
	h := newHarness(t, options{})
	h.seedUser(testEmail, oldHash)
	a, b := h.signIn(), h.signIn()

	others := h.call(http.MethodPost, "/logout?scope=others", nil, bearerOf(a, t)...)
	bad := h.call(http.MethodPost, "/logout?scope=nonsense", nil, bearerOf(a, t)...)

	if others.status != http.StatusNoContent || others.raw != "" {
		t.Errorf("logout others = %d %q", others.status, others.raw)
	}
	assertError(t, bad, http.StatusBadRequest, "validation_failed")
	assertError(t, h.refresh(str(t, b.body, "refresh_token")), http.StatusBadRequest, "refresh_token_not_found")

	global := h.call(http.MethodPost, "/logout", nil, bearerOf(a, t)...)
	if global.status != http.StatusNoContent {
		t.Errorf("logout = %d", global.status)
	}
	assertError(t, h.call(http.MethodGet, "/user", nil, bearerOf(a, t)...), http.StatusBadRequest, "session_not_found")
}

func TestJWKS_PublishesTheVerificationKeyWithoutPrivateMaterial(t *testing.T) {
	h := newHarness(t, options{})

	r := h.call(http.MethodGet, "/.well-known/jwks.json", nil)

	if r.status != http.StatusOK || r.header.Get("Cache-Control") != "public, max-age=600" {
		t.Fatalf("jwks = %d cache=%q", r.status, r.header.Get("Cache-Control"))
	}
	keys := r.body["keys"].([]any)
	if len(keys) != 1 {
		t.Fatalf("keys = %v", keys)
	}
	key := keys[0].(map[string]any)
	if key["kty"] != "EC" || key["crv"] != "P-256" || key["alg"] != "ES256" || key["kid"] != "test-key" || key["use"] != "sig" {
		t.Errorf("key = %v", key)
	}
	if _, leaked := key["d"]; leaked {
		t.Error("the JWKS leaks the private key")
	}
}

func TestPreflight_AnswersCrossOriginClientHeaders(t *testing.T) {
	h := newHarness(t, options{})

	r := h.call(http.MethodOptions, "/token", nil, "Origin", "https://app.example", "Access-Control-Request-Method", "POST",
		"Access-Control-Request-Headers", "apikey,x-client-info,authorization,content-type")

	if r.status != http.StatusNoContent || r.header.Get("Access-Control-Allow-Origin") == "" {
		t.Fatalf("preflight = %d %v", r.status, r.header)
	}
	if got := r.header.Get("Access-Control-Allow-Headers"); got != "apikey,x-client-info,authorization,content-type" {
		t.Errorf("allowed headers = %q", got)
	}
}
