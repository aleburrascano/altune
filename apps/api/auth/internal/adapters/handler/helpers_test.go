package handler_test

import (
	"altune/api/auth"
	"altune/api/auth/authtest"
	"altune/api/auth/internal/adapters/persistence"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwk"
)

const (
	siteURL   = "https://altune.test"
	issuerURL = "https://altune.test/auth/v1"
	testEmail = "a@altune.test"
	testPass  = "Passw0rd!x"
	oldHash   = "$2a$10$ks0rRgPPeRkq4Yo7N9.DB.V5HPC8WaNudZtb1VOLmC7joJhMn6XuW"
	verifier  = "verifier-verifier-verifier-verifier-verifier-1234"
)

type options struct {
	signup      bool
	autoconfirm bool
	google      bool
	signInBurst int
	resetBurst  int
	verifyBurst int
	signUpBurst int
	pool        persistence.Database
	start       time.Time
	allowList   []string
}

func allowListOf(o options) []string {
	if o.allowList != nil {
		return o.allowList
	}
	return []string{"altune://**", siteURL + "/auth/**"}
}

type harness struct {
	t      *testing.T
	srv    *httptest.Server
	clock  *clocktest.Manual
	store  *authtest.MemoryStore
	outbox *authtest.Outbox
	keys   string
}

type reply struct {
	status int
	header http.Header
	body   map[string]any
	raw    string
}

func newKeys(t *testing.T) string {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	key, err := jwk.FromRaw(private)
	if err != nil {
		t.Fatalf("wrap key: %v", err)
	}
	if err := key.Set(jwk.KeyIDKey, "test-key"); err != nil {
		t.Fatalf("set kid: %v", err)
	}
	encoded, err := json.Marshal([]jwk.Key{key})
	if err != nil {
		t.Fatalf("encode keys: %v", err)
	}
	return string(encoded)
}

type stubGoogle struct{}

func (stubGoogle) RoundTrip(r *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	switch r.URL.Host {
	case "oauth2.googleapis.com":
		_, _ = rec.WriteString(`{"access_token":"provider-access","refresh_token":"provider-refresh"}`)
	default:
		_, _ = rec.WriteString(`{"id":"g-1","email":"g@altune.test","verified_email":true,"name":"G User","picture":"https://x.test/p.png"}`)
	}
	return rec.Result(), nil
}

func (h *harness) storage(deps auth.Deps, o options) auth.Deps {
	if o.pool == nil {
		deps.Store, deps.IDs = h.store, idstest.Sequence()
		return deps
	}
	deps.Pool, deps.IDs = o.pool, ids.Real
	return deps
}

func startOf(o options) time.Time {
	if o.start.IsZero() {
		return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	}
	return o.start
}

func newHarness(t *testing.T, o options) *harness {
	t.Helper()
	h := &harness{
		t: t, clock: clocktest.NewManual(startOf(o)),
		store: authtest.NewMemoryStore(), outbox: &authtest.Outbox{}, keys: newKeys(t),
	}
	limit := func(burst int) httpserver.RateLimit {
		if burst == 0 {
			burst = 1000
		}
		return httpserver.RateLimit{Every: time.Hour, Burst: burst}
	}
	settings := auth.Settings{
		Service: auth.ServiceConfig{
			Issuer: issuerURL, Audience: "authenticated", AccessTTL: time.Hour, DefaultRole: "authenticated",
			SiteURL: siteURL, ExternalURL: siteURL, RedirectAllowList: allowListOf(o),
			SignupEnabled: o.signup, Autoconfirm: o.autoconfirm, OTPTTL: time.Hour, EmailMinInterval: time.Minute,
			FlowLifetime: 5 * time.Minute, RefreshReuse: 10 * time.Second, SessionInactivity: 2160 * time.Hour, PasswordMinLength: 8,
			PasswordRequired: []string{"abcdefghijklmnopqrstuvwxyz", "ABCDEFGHIJKLMNOPQRSTUVWXYZ", "0123456789"},
		},
		JWTKeys:         h.keys,
		Limits:          auth.Limits{SignIn: limit(o.signInBurst), SignUp: limit(o.signUpBurst), Reset: limit(o.resetBurst), Verify: limit(o.verifyBurst)},
		ExternalTimeout: time.Second,
	}
	if o.google {
		settings.Google = auth.GoogleSettings{ClientID: "client-id", ClientSecret: "client-secret", RedirectURI: issuerURL + "/callback"}
	}
	deps := auth.Deps{Mailer: h.outbox, Transport: stubGoogle{}, Now: h.clock.Func(), Settings: settings}
	routes, err := auth.New(h.storage(deps, o))
	if err != nil {
		t.Fatalf("new auth module: %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle("/auth/v1/", http.StripPrefix("/auth/v1", routes))
	h.srv = httptest.NewServer(mux)
	t.Cleanup(h.srv.Close)
	return h
}

func (h *harness) bodyReader(body any) io.Reader {
	h.t.Helper()
	if body == nil {
		return nil
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		h.t.Fatalf("encode body: %v", err)
	}
	return bytes.NewReader(encoded)
}

func challengeFor(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (h *harness) call(method, path string, body any, headers ...string) reply {
	h.t.Helper()
	reader := h.bodyReader(body)
	req, err := http.NewRequestWithContext(h.t.Context(), method, h.srv.URL+"/auth/v1"+path, reader)
	if err != nil {
		h.t.Fatalf("new request: %v", err)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		h.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		h.t.Fatalf("read body: %v", err)
	}
	out := reply{status: resp.StatusCode, header: resp.Header, raw: string(raw)}
	_ = json.Unmarshal(raw, &out.body)
	return out
}

func (h *harness) seedUser(email, hash string) {
	h.t.Helper()
	now := h.clock.Now()
	user := authtest.User{
		ID: "11111111-1111-1111-1111-111111111111", Aud: "authenticated", Role: "authenticated", Email: authtestEmail(email),
		PasswordHash: hash, EmailConfirmedAt: &now, CreatedAt: now, UpdatedAt: now,
		AppMeta:  map[string]json.RawMessage{"provider": json.RawMessage(`"email"`), "providers": json.RawMessage(`["email"]`)},
		UserMeta: map[string]json.RawMessage{},
	}
	identity := authtest.Identity{
		ID: "22222222-2222-2222-2222-222222222222", UserID: user.ID, Provider: "email", ProviderID: "11111111-1111-1111-1111-111111111111",
		Email: user.Email, CreatedAt: now, UpdatedAt: now, Data: map[string]json.RawMessage{},
	}
	if err := authtest.SeedUser(h.t.Context(), h.store, user, identity); err != nil {
		h.t.Fatalf("seed: %v", err)
	}
}

func authtestEmail(s string) authtest.Email { return authtest.Email(s) }

func (h *harness) signIn() reply {
	h.t.Helper()
	return h.call(http.MethodPost, "/token?grant_type=password", map[string]string{"email": testEmail, "password": testPass})
}

func (h *harness) refresh(token string) reply {
	h.t.Helper()
	return h.call(http.MethodPost, "/token?grant_type=refresh_token", map[string]string{"refresh_token": token})
}

func str(t *testing.T, m map[string]any, key string) string {
	t.Helper()
	v, ok := m[key].(string)
	if !ok {
		t.Fatalf("body has no string %q: %v", key, m)
	}
	return v
}

func jwtParts(t *testing.T, token string) (map[string]any, map[string]any) {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d parts", len(parts))
	}
	decode := func(s string) map[string]any {
		raw, err := base64.RawURLEncoding.DecodeString(s)
		if err != nil {
			t.Fatalf("decode part: %v", err)
		}
		var out map[string]any
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("parse part: %v", err)
		}
		return out
	}
	return decode(parts[0]), decode(parts[1])
}
