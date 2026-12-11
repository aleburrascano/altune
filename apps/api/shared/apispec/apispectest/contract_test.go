package apispectest_test

import (
	"altune/api/shared/apispec/apispectest"
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"
)

const contractSpec = `{
  "paths": {
    "/v1/open": {"get": {"security": [], "x-rate-limit": "none", "responses": {"200": {}}}},
    "/v1/mine": {"get": {"security": [{"bearerAuth": []}], "x-rate-limit": "none", "responses": {"200": {}, "401": {}}}},
    "/v1/ops": {"get": {"security": [{"bearerAuth": ["operator"]}], "x-rate-limit": "none", "responses": {"200": {}, "401": {}}}},
    "/v1/notes": {"put": {"security": [{"bearerAuth": []}], "x-rate-limit": "none", "x-idempotency": "natural", "responses": {"204": {}, "401": {}}}},
    "/v1/orders": {"post": {"security": [{"bearerAuth": []}], "x-rate-limit": "none", "x-idempotency": "key", "responses": {"200": {}, "201": {}, "401": {}}}},
    "/v1/tokens": {"post": {"security": [], "x-rate-limit": "sign-in", "x-idempotency": "once", "responses": {"200": {}}}},
    "/v1/peek": {"post": {"security": [{"bearerAuth": []}], "x-rate-limit": "none", "x-idempotency": "no-effect", "responses": {"200": {}, "401": {}}}}
  }
}`

type scoped struct {
	*recorder
	t *testing.T
}

func (s scoped) Context() context.Context { return s.t.Context() }

type shop struct {
	mu     sync.Mutex
	notes  map[string]bool
	orders map[string]string
	bad    bool

	repeatStatus int
	peekWrites   bool
}

func newShop() *shop { return &shop{notes: map[string]bool{}, orders: map[string]string{}} }

func (s *shop) state() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Repeat("n", len(s.notes)) + "/" + strings.Repeat("o", len(s.orders))
}

func (s *shop) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.URL.Path != "/v1/open" && r.URL.Path != "/v1/tokens" && r.Header.Get("Authorization") == "" {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	switch r.URL.Path {
	case "/v1/notes":
		s.notes["a"] = true
		w.WriteHeader(http.StatusNoContent)
	case "/v1/peek":
		if s.peekWrites {
			s.notes["peek"] = true
		}
		w.WriteHeader(http.StatusOK)
	case "/v1/orders":
		key := r.Header.Get("Idempotency-Key")
		if s.bad {
			key += string(rune('a' + len(s.orders)))
		}
		status := s.placeOrder(key)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(s.orders[key]))
	default:
		w.WriteHeader(http.StatusOK)
	}
}

func (s *shop) placeOrder(key string) int {
	_, seen := s.orders[key]
	if !seen {
		s.orders[key] = "order-" + key
	}
	if seen && s.repeatStatus != 0 {
		return s.repeatStatus
	}
	return http.StatusCreated
}

func authed() http.Header { return http.Header{"Authorization": {"Bearer x"}} }

func TestOperations_ReadsAuthRateAndWriteOfEachOperation(t *testing.T) {
	ops := apispectest.Operations(&recorder{}, []byte(contractSpec))

	got := map[string]string{}
	for _, op := range ops {
		got[op.Method+" "+op.Path] = op.Auth + "/" + op.Rate + "/" + op.Write
	}
	want := map[string]string{
		"GET /v1/open":    "public/none/",
		"GET /v1/mine":    "user/none/",
		"GET /v1/ops":     "operator/none/",
		"PUT /v1/notes":   "user/none/natural",
		"POST /v1/orders": "user/none/key",
		"POST /v1/tokens": "public/sign-in/once",
		"POST /v1/peek":   "user/none/no-effect",
	}
	for id, w := range want {
		if got[id] != w {
			t.Errorf("%s = %q, want %q", id, got[id], w)
		}
	}
}

func TestRefusesWithoutAToken_PassesWhenEveryTokenRouteAnswers401(t *testing.T) {
	rec := &recorder{}

	apispectest.RefusesWithoutAToken(scoped{rec, t}, newShop(), []byte(contractSpec))

	if len(rec.errs) != 0 {
		t.Errorf("errors = %v, want none", rec.errs)
	}
}

func TestRefusesWithoutAToken_FailsOnARouteThatAnswersWithoutAToken(t *testing.T) {
	rec := &recorder{}
	open := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	apispectest.RefusesWithoutAToken(scoped{rec, t}, open, []byte(contractSpec))

	got := strings.Join(rec.errs, "\n")
	for _, want := range []string{"GET /v1/mine", "GET /v1/ops", "PUT /v1/notes", "POST /v1/orders"} {
		if !strings.Contains(got, want) {
			t.Errorf("errors = %q, want one naming %s", got, want)
		}
	}
	if strings.Contains(got, "GET /v1/open") {
		t.Errorf("errors = %q, want none for the public route", got)
	}
}

func TestRefusesWithoutAToken_SkipsAPrefix(t *testing.T) {
	rec := &recorder{}
	open := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	apispectest.RefusesWithoutAToken(scoped{rec, t}, open, []byte(contractSpec), "/v1/mine", "/v1/ops", "/v1/notes", "/v1/orders", "/v1/peek")

	if len(rec.errs) != 0 {
		t.Errorf("errors = %v, want none once the token routes are skipped", rec.errs)
	}
}

func replays(s *shop) map[string]apispectest.Replay {
	return map[string]apispectest.Replay{
		"PUT /v1/notes":   {Header: authed(), State: s.state},
		"POST /v1/orders": {Header: authed(), State: s.state},
		"POST /v1/peek":   {Header: authed(), State: s.state},
	}
}

func TestReplaysWrites_FailsWhenANoEffectWriteChangesState(t *testing.T) {
	rec := &recorder{}
	s := newShop()
	s.peekWrites = true

	apispectest.ReplaysWrites(scoped{rec, t}, s, []byte(contractSpec), replays(s))

	if got := strings.Join(rec.errs, "\n"); !strings.Contains(got, "POST /v1/peek: declared no-effect, but the first call changed the state") {
		t.Errorf("errors = %q, want the state change named", got)
	}
}

func TestReplaysWrites_ANoEffectWriteNeedsAReplayAndAState(t *testing.T) {
	rec := &recorder{}
	s := newShop()
	given := replays(s)
	given["POST /v1/peek"] = apispectest.Replay{Header: authed()}

	apispectest.ReplaysWrites(scoped{rec, t}, s, []byte(contractSpec), given)

	if got := strings.Join(rec.errs, "\n"); !strings.Contains(got, "a no-effect write needs a State") {
		t.Errorf("errors = %q, want the missing State named", got)
	}
	rec = &recorder{}
	delete(given, "POST /v1/peek")

	apispectest.ReplaysWrites(scoped{rec, t}, s, []byte(contractSpec), given)

	if got := strings.Join(rec.errs, "\n"); !strings.Contains(got, "POST /v1/peek: a no-effect write has no replay") {
		t.Errorf("errors = %q, want the missing replay named", got)
	}
}

func TestReplaysWrites_PassesWhenARepeatChangesNothing(t *testing.T) {
	rec := &recorder{}
	s := newShop()

	apispectest.ReplaysWrites(scoped{rec, t}, s, []byte(contractSpec), replays(s))

	if len(rec.errs) != 0 {
		t.Errorf("errors = %v, want none", rec.errs)
	}
}

func TestReplaysWrites_FailsWhenARepeatedKeyMakesAnotherRow(t *testing.T) {
	rec := &recorder{}
	s := newShop()
	s.bad = true

	apispectest.ReplaysWrites(scoped{rec, t}, s, []byte(contractSpec), replays(s))

	got := strings.Join(rec.errs, "\n")
	if !strings.Contains(got, "POST /v1/orders: the same key answered") || !strings.Contains(got, "POST /v1/orders: the end state after a repeat") {
		t.Errorf("errors = %q, want the order replay to fail on response and state", got)
	}
}

func TestReplaysWrites_AKeyedRepeatMayAnswerAnotherDeclaredSuccessStatus(t *testing.T) {
	rec := &recorder{}
	s := newShop()
	s.repeatStatus = http.StatusOK

	apispectest.ReplaysWrites(scoped{rec, t}, s, []byte(contractSpec), replays(s))

	if len(rec.errs) != 0 {
		t.Errorf("errors = %v, want none for a 201 then a declared 200 with the same body", rec.errs)
	}
}

func TestReplaysWrites_AKeyedRepeatMayNotAnswerAStatusTheSpecDoesNotDeclareAsSuccess(t *testing.T) {
	rec := &recorder{}
	s := newShop()
	s.repeatStatus = http.StatusConflict

	apispectest.ReplaysWrites(scoped{rec, t}, s, []byte(contractSpec), replays(s))

	if got := strings.Join(rec.errs, "\n"); !strings.Contains(got, "POST /v1/orders: the same key answered") {
		t.Errorf("errors = %q, want the 409 repeat refused", got)
	}
}

func TestReplaysWrites_FailsWhenAWriteHasNoReplayOrAReplayHasNoWrite(t *testing.T) {
	rec := &recorder{}
	s := newShop()
	given := replays(s)
	delete(given, "PUT /v1/notes")
	given["POST /v1/tokens"] = apispectest.Replay{}
	given["DELETE /v1/ghost"] = apispectest.Replay{}

	apispectest.ReplaysWrites(scoped{rec, t}, s, []byte(contractSpec), given)

	got := strings.Join(rec.errs, "\n")
	for _, want := range []string{"PUT /v1/notes: a natural write has no replay", "POST /v1/tokens: a replay is given for an operation that is once", "DELETE /v1/ghost: a replay is given for an operation the spec does not hold"} {
		if !strings.Contains(got, want) {
			t.Errorf("errors = %q, want %q", got, want)
		}
	}
}

func TestReplaysWrites_NaturalWriteNeedsAStateToCompare(t *testing.T) {
	rec := &recorder{}
	s := newShop()
	given := replays(s)
	given["PUT /v1/notes"] = apispectest.Replay{Header: authed()}

	apispectest.ReplaysWrites(scoped{rec, t}, s, []byte(contractSpec), given)

	if got := strings.Join(rec.errs, "\n"); !strings.Contains(got, "a natural write needs a State") {
		t.Errorf("errors = %q, want the missing State named", got)
	}
}
