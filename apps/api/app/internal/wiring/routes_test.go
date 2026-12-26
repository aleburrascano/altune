package wiring_test

import (
	"altune/api/app/internal/wiring"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func productionRouter(t *testing.T) *chi.Mux {
	t.Helper()
	return productionRouterFor(t, jwksConfig(t))
}

func productionRouterFor(t *testing.T, cfg *config.Config) *chi.Mux {
	t.Helper()
	return assembledRouter(t, cfg, unreachablePool(t))
}

func assembledRouter(t *testing.T, cfg *config.Config, pool *pgxpool.Pool) *chi.Mux {
	t.Helper()
	return assembledRouterOver(t, cfg, pool, refuseEgress{})
}

func assembledRouterOver(t *testing.T, cfg *config.Config, pool *pgxpool.Pool, transport http.RoundTripper) *chi.Mux {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	assembly, err := wiring.Assemble(ctx, cfg, wiring.Handles{Pool: pool, Transport: transport, Tracker: testTracker(t)})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		assembly.Shutdown(timingtest.CleanupContext(t))
	})
	mux, ok := assembly.Handler().(*chi.Mux)
	if !ok {
		t.Fatalf("Handler() is a %T, want the production *chi.Mux route table", assembly.Handler())
	}
	return mux
}

func TestRouter_MountsNoAdminRoute(t *testing.T) {
	r := productionRouter(t)

	var observed int
	err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if strings.HasPrefix(route, "/admin") {
			t.Errorf("%s %s: the /admin tree is gone and no route may come back under it", method, route)
		}
		if strings.HasPrefix(route, "/observe/") {
			observed++
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk production router: %v", err)
	}
	if observed == 0 {
		t.Fatal("walked no /observe route, so the router under test is not the production one")
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/admin/health", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /admin/health = %d, want 404", rec.Code)
	}
}

func TestRouter_TheOldSearchRoutesAnswerNotFound(t *testing.T) {
	r := productionRouter(t)

	var searched int
	err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if strings.HasPrefix(route, "/v1/discovery") {
			t.Errorf("%s %s: the old search is gone and no route may come back under /v1/discovery", method, route)
		}
		if strings.HasPrefix(route, "/v1/search") {
			searched++
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk production router: %v", err)
	}
	if searched == 0 {
		t.Fatal("walked no /v1/search route, so the router under test is not the production one")
	}
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/v1/discovery/search?q=bohemian+rhapsody"},
		{http.MethodGet, "/v1/discovery/suggest?q=bo"},
		{http.MethodGet, "/v1/discovery/search-history"},
		{http.MethodPost, "/v1/discovery/search-history"},
		{http.MethodDelete, "/v1/discovery/search-history"},
		{http.MethodGet, "/v1/discovery/favorites"},
		{http.MethodPut, "/v1/discovery/favorites"},
		{http.MethodDelete, "/v1/discovery/favorites"},
		{http.MethodPost, "/v1/discovery/events"},
		{http.MethodGet, "/v1/discovery/lyrics?title=x"},
		{http.MethodGet, "/v1/discovery/enrichment?kind=track&title=x"},
		{http.MethodGet, "/v1/discovery/enrichment/deezer?kind=track&title=x"},
		{http.MethodGet, "/v1/discovery/artists/deezer/1/content"},
		{http.MethodGet, "/v1/discovery/albums/deezer/1/tracks"},
		{http.MethodGet, "/v1/discovery/tracks/deezer/1/related"},
		{http.MethodGet, "/v1/discovery/artists/deezer/1/unreleased"},
		{http.MethodGet, "/v1/discovery/unreleased/search?q=x"},
	} {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), c.method, c.path, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s %s = %d, want 404", c.method, c.path, rec.Code)
		}
	}
}

func TestRouter_MountsNoTestLoginInDevelopment(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.Env = "development"
	r := productionRouterFor(t, cfg)

	var observed int
	err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if strings.HasPrefix(route, "/test") {
			t.Errorf("%s %s: the test-login backdoor is gone and no route may come back under /test", method, route)
		}
		if strings.HasPrefix(route, "/observe/") {
			observed++
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk production router: %v", err)
	}
	if observed == 0 {
		t.Fatal("walked no /observe route, so the router under test is not the production one")
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/test/login", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("POST /test/login = %d, want 404", rec.Code)
	}
}

var (
	backtickSpan   = regexp.MustCompile("`([^`\\n]+)`")
	httpMethodLead = regexp.MustCompile(`^(GET|POST|PUT|PATCH|DELETE) `)
)

func namedGoAPIRoutes(note string) []string {
	var routes []string
	for _, span := range backtickSpan.FindAllStringSubmatch(note, -1) {
		path, _, _ := strings.Cut(httpMethodLead.ReplaceAllString(span[1], ""), "?")
		isGoAPI := strings.HasPrefix(path, "/v1/") || strings.HasPrefix(path, "/observe/") ||
			strings.HasPrefix(path, "/admin/") || path == "/health"
		if isGoAPI {
			routes = append(routes, path)
		}
	}
	return routes
}

func routeMatchesPattern(route, pattern string) bool {
	routeSegments := strings.Split(route, "/")
	patternSegments := strings.Split(pattern, "/")
	if len(routeSegments) != len(patternSegments) {
		return false
	}
	for i, segment := range patternSegments {
		isParam := strings.HasPrefix(segment, "{") && strings.HasSuffix(segment, "}")
		if !isParam && segment != routeSegments[i] {
			return false
		}
	}
	return true
}

func unmountedRoutes(note string, mounted []string) []string {
	var missing []string
	for _, route := range namedGoAPIRoutes(note) {
		found := false
		for _, pattern := range mounted {
			found = found || routeMatchesPattern(route, pattern)
		}
		if !found {
			missing = append(missing, route)
		}
	}
	return missing
}

func TestUnmountedRoutes(t *testing.T) {
	mounted := []string{"/health", "/v1/search/history", "/v1/tracks/{trackId}/retry", "/observe/metrics/live"}
	cases := []struct {
		name string
		note string
		want []string
	}{
		{"mounted route passes", "see `/v1/search/history`", nil},
		{"unmounted admin route is reported", "see `/admin/metrics/live`", []string{"/admin/metrics/live"}},
		{"concrete id matches a param segment", "`POST /v1/tracks/abc123/retry`", nil},
		{"query string is dropped", "`GET /observe/metrics/live?window_days=<n>&by=x`", nil},
		{"method prefix is dropped", "`GET /v1/search/gone`", []string{"/v1/search/gone"}},
		{"overseer route is ignored", "`/overseer/api/state`", nil},
		{"health matches exactly", "`/health` and `/healthz`", nil},
		{"longer route than pattern is a miss", "`/v1/search/history/extra`", []string{"/v1/search/history/extra"}},
		{"span outside backticks is ignored", "/admin/metrics/live", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := unmountedRoutes(c.note, mounted)
			if strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Errorf("unmountedRoutes(%q) = %v, want %v", c.note, got, c.want)
			}
		})
	}
}

func TestCapabilityNotes_NameMountedRoutes(t *testing.T) {
	var mounted []string
	err := chi.Walk(productionRouter(t), func(_, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		mounted = append(mounted, route)
		return nil
	})
	if err != nil {
		t.Fatalf("walk production router: %v", err)
	}
	notes, err := filepath.Glob("../../../../../docs/features/*/notes.md")
	if err != nil {
		t.Fatalf("glob capability notes: %v", err)
	}
	for _, notePath := range notes {
		body, err := os.ReadFile(notePath)
		if err != nil {
			t.Fatalf("read %s: %v", notePath, err)
		}
		for _, route := range unmountedRoutes(string(body), mounted) {
			t.Errorf("%s: %s is not mounted", notePath, route)
		}
	}
}

func TestRouter_PublicAuthFailureRouteIsAnonymousAndLibraryStaysAuthed(t *testing.T) {
	r := assembledRouter(t, jwksConfig(t), dbtest.Pool(t))

	rec := httptest.NewRecorder()
	body := strings.NewReader(`{"reason":"invalid_credentials","app_version":"1.2.3"}`)
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/public/auth-failures", body))
	if rec.Code != http.StatusNoContent {
		t.Errorf("POST /v1/public/auth-failures without Authorization = %d, want 204", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/library", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /v1/library without Authorization = %d, want 401", rec.Code)
	}
}

func TestRouter_PublicTelemetryRouteAcceptsASignedOutEventAndRefusesASignedInOne(t *testing.T) {
	pool := dbtest.Pool(t)
	r := assembledRouter(t, jwksConfig(t), pool)
	post := func(body string) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/public/telemetry/events", strings.NewReader(body))
		req.Header.Set("X-Altune-Platform", "web")
		req.Header.Set("X-Altune-App-Version", "1.2.3")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Code
	}
	id, corr := ids.NewEntityId().UUID().String(), ids.NewEntityId().UUID().String()

	accepted := post(`{"type":"signin_submitted","event_id":"` + id + `","correlation_id":"` + corr + `","payload":{}}`)
	refused := post(`{"type":"session_established","event_id":"` + id + `","correlation_id":"` + corr + `","payload":{}}`)

	if accepted != http.StatusNoContent || refused != http.StatusBadRequest {
		t.Errorf("accepted = %d refused = %d, want 204 and 400", accepted, refused)
	}
}

func TestRouter_EveryRouteButThePublicOnesAnswersAnAnonymousCallerWith401(t *testing.T) {
	r := productionRouter(t)
	type call struct{ method, path string }
	var calls []call
	err := chi.Walk(r, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		guarded := strings.HasPrefix(route, "/v1/") && !strings.HasPrefix(route, "/v1/public/") || strings.HasPrefix(route, "/observe/")
		if guarded {
			calls = append(calls, call{method, regexp.MustCompile(`\{[^}]*\}`).ReplaceAllString(route, "x")})
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk production router: %v", err)
	}
	if len(calls) == 0 {
		t.Fatal("walked no guarded route, so the router under test is not the production one")
	}
	for _, c := range calls {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), c.method, c.path, nil))
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("%s %s without Authorization = %d, want 401", c.method, c.path, rec.Code)
			}
		})
	}
}

func TestRouter_V1ResponsesCarryNosniffAndNoStore(t *testing.T) {
	r := assembledRouter(t, jwksConfig(t), dbtest.Pool(t))

	for _, tc := range []struct {
		name, method, path, body string
		want                     int
	}{
		{"authed route rejected", http.MethodGet, "/v1/library", "", http.StatusUnauthorized},
		{"search per-user route rejected", http.MethodGet, "/v1/search/history", "", http.StatusUnauthorized},
		{"event stream rejected", http.MethodGet, "/v1/events", "", http.StatusUnauthorized},
		{"client events rejected", http.MethodPost, "/v1/telemetry/events", `{"type":"screen_view"}`, http.StatusUnauthorized},
		{"audio stream rejected", http.MethodGet, "/v1/tracks/abc/audio", "", http.StatusUnauthorized},
		{"audio recover rejected", http.MethodPost, "/v1/tracks/abc/audio/recover", "", http.StatusUnauthorized},
		{"playback rejected", http.MethodGet, "/v1/playback/queue-state", "", http.StatusUnauthorized},
		{"public route", http.MethodPost, "/v1/public/auth-failures", `{"reason":"invalid_credentials","app_version":"1.2.3"}`, http.StatusNoContent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, strings.NewReader(tc.body)))
			if rec.Code != tc.want {
				t.Fatalf("%s %s = %d, want %d", tc.method, tc.path, rec.Code, tc.want)
			}
			if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
			}
			if got := rec.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", got)
			}
		})
	}
}

func TestRouter_OneClientsFailedTokensShareOneBudgetAcrossEveryV1Group(t *testing.T) {
	r := assembledRouter(t, jwksConfig(t), dbtest.Pool(t))
	const client = "198.51.100.77:4321"
	attempt := func(path string) int {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		req.RemoteAddr = client
		req.Header.Set("Authorization", "Bearer not-a-token")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec.Code
	}

	const attempts = 200
	throttled := false
	for range attempts {
		if attempt("/v1/library") == http.StatusTooManyRequests {
			throttled = true
			break
		}
	}
	if !throttled {
		t.Fatalf("%d failed tokens on a bounded route never ran out the failure budget", attempts)
	}

	for _, path := range []string{"/v1/events", "/v1/tracks/abc/audio"} {
		if got := attempt(path); got != http.StatusTooManyRequests {
			t.Errorf("GET %s after the client ran out its failure budget = %d, want 429 from the one shared throttle", path, got)
		}
	}
}

func TestRoutes_OnlyAWiredSchedulerMountsRetryAndReacquire(t *testing.T) {
	for _, tt := range []struct {
		name      string
		ytMusic   bool
		wantRoute bool
	}{
		{name: "no sources leaves acquisition unwired", ytMusic: false, wantRoute: false},
		{name: "a source wires the scheduler and its retry routes", ytMusic: true, wantRoute: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := newJWKSFixture(t)
			f.cfg.YtMusicEnabled = tt.ytMusic
			h := assembledHandler(t, f.cfg)
			token := signedToken(t, f.key, f.operator)

			for _, action := range []string{"retry", "reacquire"} {
				req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/tracks/"+ids.Real().String()+"/"+action, nil)
				req.RemoteAddr = "192.0.2.1:1234"
				req.Header.Set("Authorization", "Bearer "+token)
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, req)
				if mounted := rec.Code != http.StatusNotFound; mounted != tt.wantRoute {
					t.Errorf("POST %s answered %d: mounted = %v, want %v", action, rec.Code, mounted, tt.wantRoute)
				}
			}
		})
	}
}

func runUntilItReturns(t *testing.T, cfg *config.Config) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	return errtest.Surface(wiring.New(wiring.Deps{Config: cfg}).Run(ctx))
}

func TestRun_AnUnreachableDatabaseStopsStartup(t *testing.T) {
	cfg := jwksConfig(t)
	cfg.DatabaseURL = "postgres://nobody@127.0.0.1:1/none?connect_timeout=1"

	err := runUntilItReturns(t, cfg)

	if err == nil || !strings.HasPrefix(err.Error(), "database: ") {
		t.Fatalf("Run = %v, want the database error", err)
	}
}

func TestRun_AFailedAssemblyStopsStartup(t *testing.T) {
	dbtest.RequireIntegration(t)
	cfg := jwksConfig(t)
	cfg.DatabaseURL = dbtest.DatabaseURL(t)
	cfg.AuthJWKSURL = "http://keys.example.com/jwks.json"

	err := runUntilItReturns(t, cfg)

	if err == nil || !strings.HasPrefix(err.Error(), "auth: ") {
		t.Fatalf("Run = %v, want the assembly's auth error", err)
	}
}

func TestRun_APortAlreadyInUseIsReturnedInsteadOfServing(t *testing.T) {
	dbtest.RequireIntegration(t)
	taken := timingtest.Listen(t)
	t.Cleanup(func() { _ = taken.Close() })
	cfg := jwksConfig(t)
	cfg.DatabaseURL = dbtest.DatabaseURL(t)
	cfg.Host = "127.0.0.1"
	cfg.Port = taken.Addr().(*net.TCPAddr).Port

	logs := logging.CaptureText(t, slog.LevelInfo)

	err := runUntilItReturns(t, cfg)

	if err == nil || !strings.Contains(err.Error(), "address already in use") {
		t.Fatalf("Run = %v, want the listen error for the taken port", err)
	}
	if !strings.Contains(logs.String(), `msg="shutdown complete"`) {
		t.Errorf("Run returned the listen error without shutting the assembly down and closing the datastores; log:\n%s", logs.String())
	}
}

const (
	probeRequestLog = "request.complete"
	probeIDPrefix   = "probe-"
)

type probeRecord map[string]any

func (r probeRecord) text(key string) string {
	value, _ := r[key].(string)
	return value
}

func capturedRecords(t *testing.T, c *logging.Capture) []probeRecord {
	t.Helper()
	var records []probeRecord
	for _, line := range strings.Split(strings.TrimSpace(c.String()), "\n") {
		if line == "" {
			continue
		}
		var record probeRecord
		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("a captured log line is not JSON: %v: %s", err, line)
		}
		records = append(records, record)
	}
	return records
}

func recordsOfRequest(records []probeRecord, o specOperation, path string) []probeRecord {
	var mine []probeRecord
	for _, record := range records {
		if record.text("route") == o.path || record.text("path") == path {
			mine = append(mine, record)
		}
	}
	return mine
}

func streamsEvents(o specOperation) bool {
	for _, response := range asNode(o.op["responses"]) {
		if _, ok := asNode(asNode(asNode(response)["content"]))["text/event-stream"]; ok {
			return true
		}
	}
	return false
}

func containsMessage(records []probeRecord, msg string) bool {
	for _, record := range records {
		if record.text("msg") == msg {
			return true
		}
	}
	return false
}

func TestRouter_EverySpecOperationEchoesTheCallersIdAndLogsEveryRecordUnderIt(t *testing.T) {
	f := newJWKSFixture(t)
	f.cfg.YtDLPEnabled = true
	spec := buildProductionSpec(t, assembledRouter(t, f.cfg, unreachablePool(t)))
	doc, ops := specOperations(t, spec)
	router := routerOnAnUnreachableDatabase(t, f)
	now := clock.Now()
	apiToken, authToken := signedToken(t, f.key, f.operator), authAccessToken(t, now)
	logs := logging.CaptureJSON(t, slog.LevelDebug)

	for n, o := range ops {
		token := apiToken
		if strings.HasPrefix(o.path, authMount+"/") {
			token = authToken
		}
		t.Run(o.name(), func(t *testing.T) {
			req := requestFor(t, doc, o, token)
			probeOperation(t, router, logs, o, req, fmt.Sprintf("%s%d", probeIDPrefix, n))
		})
	}
}

func probeOperation(t *testing.T, router http.Handler, logs *logging.Capture, o specOperation, req *http.Request, id string) {
	t.Helper()
	req.Header.Set(httpserver.CorrelationIDHeader, id)
	if streamsEvents(o) {
		cancelled, cancel := context.WithCancel(req.Context())
		cancel()
		req = req.WithContext(cancelled)
	}
	logs.Reset()
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if got := rec.Header().Get(httpserver.CorrelationIDHeader); got != id {
		t.Errorf("the reply echoes %q, want %q", got, id)
	}
	mine := recordsOfRequest(capturedRecords(t, logs), o, req.URL.Path)
	if !containsMessage(mine, probeRequestLog) {
		t.Fatalf("no %s record was logged for the request, so its logs cannot be traced", probeRequestLog)
	}
	for _, record := range mine {
		got := record.text(logging.KeyCorrelationID)
		if strings.HasPrefix(got, probeIDPrefix) && got != id {
			continue
		}
		if got != id {
			t.Errorf("log %q carries %s %q, want %q", record.text("msg"), logging.KeyCorrelationID, got, id)
		}
	}
}
