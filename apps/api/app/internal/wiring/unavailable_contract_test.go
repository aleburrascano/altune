package wiring_test

import (
	"altune/api/app/internal/server"
	"altune/api/app/internal/wiring"
	"altune/api/auth"
	"altune/api/platform/requestmetrics/requestmetricstest"
	"altune/api/shared/clock"
	"altune/api/shared/config"
	"altune/api/shared/ids"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"
)

const probeUUID = "00000000-0000-4000-8000-000000000001"

type specNode = map[string]any

type specOperation struct {
	method, path string
	op           specNode
}

func (o specOperation) name() string { return o.method + " " + o.path }

func asNode(v any) specNode {
	node, _ := v.(specNode)
	return node
}

func asList(v any) []any {
	list, _ := v.([]any)
	return list
}

func specOperations(t *testing.T, raw []byte) (specNode, []specOperation) {
	t.Helper()
	var doc specNode
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode the spec: %v", err)
	}
	var ops []specOperation
	for path, item := range asNode(doc["paths"]) {
		for method, op := range asNode(item) {
			ops = append(ops, specOperation{method: strings.ToUpper(method), path: path, op: asNode(op)})
		}
	}
	sort.Slice(ops, func(i, j int) bool { return ops[i].name() < ops[j].name() })
	if len(ops) == 0 {
		t.Fatal("the spec holds no operation, so this test would check nothing")
	}
	return doc, ops
}

func resolve(doc, schema specNode) specNode {
	ref, ok := schema["$ref"].(string)
	if !ok {
		return schema
	}
	name := strings.TrimPrefix(ref, "#/components/schemas/")
	return asNode(asNode(asNode(doc["components"])["schemas"])[name])
}

func schemaType(schema specNode) string {
	switch kind := schema["type"].(type) {
	case string:
		return kind
	case []any:
		for _, k := range kind {
			if s, _ := k.(string); s != "null" {
				return s
			}
		}
	}
	return ""
}

func sampleString(schema specNode) string {
	switch schema["format"] {
	case "uuid":
		return probeUUID
	case "date-time":
		return "2026-01-02T03:04:05Z"
	case "email":
		return "probe@example.com"
	case "uri":
		return "https://example.com/x"
	}
	text := "probe-value-0123456789"
	if n, ok := schema["minLength"].(float64); ok && int(n) > len(text) {
		text += strings.Repeat("x", int(n)-len(text))
	}
	return text
}

func sampleNumber(schema specNode) any {
	value := 1.0
	if d, ok := schema["default"].(float64); ok {
		value = d
	}
	if lo, ok := schema["minimum"].(float64); ok && value < lo {
		value = lo
	}
	if hi, ok := schema["maximum"].(float64); ok && value > hi {
		value = hi
	}
	return value
}

func sampleObject(doc, schema specNode, depth int) any {
	out := map[string]any{}
	for name, prop := range asNode(schema["properties"]) {
		out[name] = sample(doc, asNode(prop), depth+1)
	}
	return out
}

func sampleAllOf(doc, schema specNode, depth int) any {
	merged := map[string]any{}
	for _, part := range asList(schema["allOf"]) {
		if obj, ok := sample(doc, asNode(part), depth+1).(map[string]any); ok {
			for k, v := range obj {
				merged[k] = v
			}
		}
	}
	return merged
}

func sample(doc, schema specNode, depth int) any {
	schema = resolve(doc, schema)
	switch {
	case depth > 6:
		return nil
	case schema["const"] != nil:
		return schema["const"]
	case len(asList(schema["enum"])) > 0:
		return asList(schema["enum"])[0]
	case len(asList(schema["oneOf"])) > 0:
		return sample(doc, asNode(asList(schema["oneOf"])[0]), depth+1)
	case len(asList(schema["allOf"])) > 0:
		return sampleAllOf(doc, schema, depth)
	}
	switch schemaType(schema) {
	case "string":
		return sampleString(schema)
	case "integer", "number":
		return sampleNumber(schema)
	case "boolean":
		return false
	case "array":
		return []any{sample(doc, asNode(schema["items"]), depth+1)}
	case "object":
		return sampleObject(doc, schema, depth)
	}
	return nil
}

type probeShape struct {
	query   url.Values
	body    string
	headers map[string]string
}

func pathValue(name string) string {
	switch name {
	case "provider":
		return "deezer"
	case "externalId":
		return "1234"
	case "channel":
		return "UCmapleSailsChannel00001"
	case "album":
		return "MPREb_mapleLow001"
	}
	return probeUUID
}

func shapeOverrides() map[string]probeShape {
	favorite := `{"kind":"track","title":"Song","subtitle":"Artist","image_url":"https://example.com/a.jpg"}`
	return map[string]probeShape{
		"PUT /v1/discovery/favorites":           {body: favorite},
		"DELETE /v1/discovery/favorites":        {body: favorite},
		"PUT /v1/search/favorites":              {body: favorite},
		"DELETE /v1/search/favorites":           {body: favorite},
		"GET /v1/discovery/enrichment":          {query: url.Values{"kind": {"track"}, "title": {"Song"}}},
		"GET /v1/discovery/enrichment/deezer":   {query: url.Values{"kind": {"track"}, "title": {"Song"}}},
		"GET /v1/discovery/lyrics":              {query: url.Values{"kind": {"track"}, "title": {"Song"}}},
		"GET /v1/playback/lyrics":               {query: url.Values{"kind": {"track"}, "title": {"Song"}}},
		"GET /v1/tracks/featuring":              {query: url.Values{"name": {"Artist"}}},
		"POST /v1/tracks":                       {body: `{"title":"Song","artist":"Artist"}`},
		"POST /v1/audio-urls":                   {body: `{"track_ids":["` + probeUUID + `"]}`},
		"PUT /v1/playback/queue-state":          {body: `{"track_ids":[],"repeat_mode":"off","source_id":"library"}`},
		"POST /v1/public/auth-failures":         {body: `{"reason":"unknown","app_version":"1.0.0"}`},
		"PUT /v1/playback/queue-state/position": {body: `{"current_index":0,"current_track_id":"` + probeUUID + `","position_ms":0}`},
		"POST /v1/telemetry/events":             {body: `{"type":"screen_view","event_id":"` + probeUUID + `","correlation_id":"` + probeUUID + `","client_occurred_at":"2026-01-02T03:04:05Z","payload":{}}`},
		"POST /v1/public/telemetry/events":      {headers: map[string]string{"X-Altune-Platform": "web", "X-Altune-App-Version": "1.2.3"}, body: `{"type":"signin_submitted","event_id":"` + probeUUID + `","correlation_id":"` + probeUUID + `","client_occurred_at":"2026-01-02T03:04:05Z","payload":{}}`},
		"POST /v1/discovery/events":             {body: `{"type":"play","event_id":"` + probeUUID + `","correlation_id":"` + probeUUID + `","client_occurred_at":"2026-01-02T03:04:05Z","search_id":"` + probeUUID + `","payload":{}}`},
		"POST /v1/search/events":                {body: `{"type":"play","event_id":"` + probeUUID + `","correlation_id":"` + probeUUID + `","client_occurred_at":"2026-01-02T03:04:05Z","search_id":"` + probeUUID + `","payload":{}}`},
		"GET /auth/v1/authorize":                {query: url.Values{"provider": {"google"}, "code_challenge": {strings.Repeat("a", 43)}, "code_challenge_method": {"s256"}}},
		"POST /auth/v1/token":                   {query: url.Values{"grant_type": {"password"}}, body: `{"email":"probe@example.com","password":"correct-horse-battery"}`},
		"POST /auth/v1/signup":                  {body: `{"email":"probe@example.com","password":"correct-horse-battery"}`},
		"POST /auth/v1/recover":                 {body: `{"email":"probe@example.com"}`},
		"GET /auth/v1/verify":                   {query: url.Values{"token": {strings.Repeat("a", 32)}, "type": {"signup"}}},
		"POST /auth/v1/verify":                  {body: `{"type":"signup","token_hash":"` + strings.Repeat("a", 32) + `"}`},
		"PUT /auth/v1/user":                     {body: `{"data":{"name":"x"}}`},
	}
}

func requestFor(t *testing.T, doc specNode, o specOperation, token string) *http.Request {
	t.Helper()
	override := shapeOverrides()[o.name()]
	path := o.path
	query := url.Values{}
	for _, p := range asList(o.op["parameters"]) {
		param := asNode(p)
		name, _ := param["name"].(string)
		switch param["in"] {
		case "path":
			path = strings.ReplaceAll(path, "{"+name+"}", pathValue(name))
		case "query":
			if required, _ := param["required"].(bool); required {
				query.Set(name, fmt.Sprint(sample(doc, asNode(param["schema"]), 0)))
			}
		}
	}
	for name, values := range override.query {
		query[name] = values
	}
	var payload []byte
	if rb := asNode(o.op["requestBody"]); rb != nil {
		payload = bodyFor(t, doc, o, rb, override)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	req := httptest.NewRequestWithContext(ctx, o.method, path+"?"+query.Encode(), bytes.NewReader(payload))
	req.RemoteAddr = "192.0.2.1:1234"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	for name, value := range override.headers {
		req.Header.Set(name, value)
	}
	return req
}

func bodyFor(t *testing.T, doc specNode, o specOperation, rb specNode, override probeShape) []byte {
	t.Helper()
	if override.body != "" {
		return []byte(override.body)
	}
	media := asNode(asNode(rb["content"])["application/json"])
	encoded, err := json.Marshal(sample(doc, asNode(media["schema"]), 0))
	if err != nil {
		t.Fatalf("%s: encode the sample body: %v", o.name(), err)
	}
	return encoded
}

func declared503Codes(o specOperation) []string {
	content := asNode(asNode(asNode(asNode(o.op["responses"])["503"])["content"])["application/problem+json"])
	var codes []string
	for _, part := range asList(asNode(content["schema"])["allOf"]) {
		for _, c := range asList(asNode(asNode(asNode(part)["properties"])["code"])["enum"]) {
			codes = append(codes, fmt.Sprint(c))
		}
	}
	return codes
}

func unavailableCodeFor(o specOperation) string {
	switch {
	case strings.HasPrefix(o.path, "/v1/playback/"):
		return "playback.unavailable"
	case strings.HasSuffix(o.path, "/retry"), strings.HasSuffix(o.path, "/reacquire"):
		return "service.unavailable"
	case strings.HasPrefix(o.path, "/v1/tracks"), strings.HasPrefix(o.path, "/v1/playlists"),
		strings.HasPrefix(o.path, "/v1/library/"), o.path == "/v1/audio-urls":
		return "catalog.temporarily_unavailable"
	}
	return "service.unavailable"
}

type touchKey struct{}

type touchTracer struct{}

func (touchTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceQueryStartData) context.Context {
	return ctx
}

func (touchTracer) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}

func (touchTracer) TraceAcquireStart(ctx context.Context, _ *pgxpool.Pool, _ pgxpool.TraceAcquireStartData) context.Context {
	if touched, ok := ctx.Value(touchKey{}).(*atomic.Bool); ok {
		touched.Store(true)
	}
	return ctx
}

func (touchTracer) TraceAcquireEnd(context.Context, *pgxpool.Pool, pgxpool.TraceAcquireEndData) {}

func touchedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg, err := pgxpool.ParseConfig("postgres://nobody@127.0.0.1:1/none?connect_timeout=1")
	if err != nil {
		t.Fatalf("pgxpool.ParseConfig: %v", err)
	}
	cfg.ConnConfig.Tracer = touchTracer{}
	pool, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatalf("pgxpool.NewWithConfig: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func authSettingsFor(cfg *config.Config) auth.Settings {
	cfg.Auth.Enabled = true
	cfg.Auth.JWTSecret = authSecret
	cfg.Auth.JWTIssuer = authIssuer
	cfg.Auth.JWTAud = "authenticated"
	cfg.Auth.DefaultRole = "authenticated"
	cfg.Auth.JWTExp = time.Hour
	cfg.Auth.OTPExp = time.Hour
	cfg.Auth.FlowLifetime = 5 * time.Minute
	cfg.Auth.SiteURL = "https://altune.test"
	cfg.Auth.ExternalURL = "https://altune.test"
	cfg.Auth.SignupEnabled = true
	cfg.Auth.GoogleClientID, cfg.Auth.GoogleSecret = "google-client", "google-secret"
	cfg.Auth.GoogleRedirectURI = "https://altune.test/auth/v1/callback"
	cfg.Auth.PasswordMinLength = 8
	cfg.Auth.SMTPHost = "smtp.altune.test"
	cfg.Auth.SMTPPort = 465
	cfg.Auth.SMTPAdminEmail = "noreply@altune.test"
	cfg.Auth.ExternalTimeout = 10 * time.Second
	for _, rate := range []*config.Rate{&cfg.Auth.RateSignIn, &cfg.Auth.RateSignUp, &cfg.Auth.RateReset, &cfg.Auth.RateVerify} {
		*rate = config.Rate{Count: 1000, Window: time.Minute}
	}
	return wiring.AuthSettings(cfg)
}

const (
	authSecret = "a-long-enough-secret-for-the-test"
	authIssuer = "https://altune.test/auth/v1"
)

func authAccessToken(t *testing.T, now time.Time) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iss": authIssuer, "aud": "authenticated", "sub": probeUUID, "session_id": probeUUID,
		"iat": now.Add(-time.Minute).Unix(), "exp": now.Add(time.Hour).Unix(), "role": "authenticated",
	})
	signed, err := token.SignedString([]byte(authSecret))
	if err != nil {
		t.Fatalf("sign the auth access token: %v", err)
	}
	return signed
}

func routerOnAnUnreachableDatabase(t *testing.T, f jwksFixture) http.Handler {
	t.Helper()
	f.cfg.YtDLPEnabled = true
	redisClient := goredis.NewClient(&goredis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = redisClient.Close() })
	ctx, cancel := context.WithCancel(t.Context())
	assembly, err := wiring.Assemble(ctx, f.cfg, wiring.Handles{Pool: touchedPool(t), Redis: redisClient, Transport: refuseEgress{}, Tracker: testTracker(t)})
	if err != nil {
		t.Fatalf("Assemble: %v", err)
	}
	t.Cleanup(func() {
		cancel()
		assembly.Shutdown(t.Context())
	})
	authRoutes, err := auth.New(auth.Deps{
		Pool: touchedPool(t), Transport: refuseEgress{}, IDs: ids.Real, Now: clock.Now, Settings: authSettingsFor(f.cfg),
	})
	if err != nil {
		t.Fatalf("auth.New: %v", err)
	}
	surface := server.BuildOpenRouter(server.RouterSettings{WriteTimeout: time.Minute, RequestMetrics: requestmetricstest.New(requestmetricstest.Deps{Now: metricsNow})})
	surface.Mount("/", authRoutes)
	root := chi.NewRouter()
	root.Mount(authMount, surface)
	root.Mount("/", assembly.Handler())
	return root
}

type probeOutcome struct {
	op      specOperation
	status  int
	body    string
	touched bool
}

func (p probeOutcome) code() string {
	var problem struct {
		Code      string `json:"code"`
		ErrorCode string `json:"error_code"`
	}
	_ = json.Unmarshal([]byte(p.body), &problem)
	return cmpFirst(problem.Code, problem.ErrorCode)
}

func cmpFirst(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func TestWire_EveryRouteThatReachesTheDatabaseAnswers503WithItsModulesCodeWhileItIsUnreachable(t *testing.T) {
	t.Parallel()
	f := newJWKSFixture(t)
	f.cfg.YtDLPEnabled = true
	spec := buildProductionSpec(t, assembledRouter(t, f.cfg, unreachablePool(t)))
	doc, ops := specOperations(t, spec)
	router := routerOnAnUnreachableDatabase(t, f)
	now := clock.Now()
	apiToken, authToken := signedToken(t, f.key, f.operator), authAccessToken(t, now)

	var reachedMu sync.Mutex
	reached := map[string]int{}
	t.Run("routes", func(t *testing.T) {
		for _, o := range ops {
			t.Run(o.name(), func(t *testing.T) {
				t.Parallel()
				token := apiToken
				if strings.HasPrefix(o.path, authMount+"/") {
					token = authToken
				}
				touched := &atomic.Bool{}
				req := requestFor(t, doc, o, token)
				req = req.WithContext(context.WithValue(req.Context(), touchKey{}, touched))
				rec := httptest.NewRecorder()

				router.ServeHTTP(rec, req)

				out := probeOutcome{op: o, status: rec.Code, body: strings.TrimSpace(rec.Body.String()), touched: touched.Load()}
				checkProbe(t, out)
				if out.touched && out.status == http.StatusServiceUnavailable {
					reachedMu.Lock()
					reached[out.code()]++
					reachedMu.Unlock()
				}
			})
		}
	})

	t.Logf("%d operations probed; 503s from routes that reached the database, by code: %v", len(ops), reached)
	for _, want := range []string{"catalog.temporarily_unavailable", "playback.unavailable", "service.unavailable", "unexpected_failure"} {
		if reached[want] == 0 {
			t.Errorf("no route that reached the database answered %q; reached = %v, so this test no longer covers that module", want, reached)
		}
	}
}

func requireAuthUnavailable(t *testing.T, out probeOutcome) {
	t.Helper()
	if out.code() != "unexpected_failure" {
		t.Errorf("%s answered 503 %s, want error_code unexpected_failure", out.op.name(), out.body)
	}
}

func checkProbe(t *testing.T, out probeOutcome) {
	t.Helper()
	o := out.op
	if slices.Contains([]int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity, http.StatusInternalServerError}, out.status) {
		t.Errorf("%s answered %d %s: the sample request is refused before any work, or a dependency failure became a 500", o.name(), out.status, out.body)
		return
	}
	if out.status != http.StatusServiceUnavailable || out.code() == "" {
		return
	}
	if strings.HasPrefix(o.path, authMount+"/") {
		requireAuthUnavailable(t, out)
		return
	}
	if !slices.Contains(declared503Codes(o), out.code()) {
		t.Errorf("%s answered 503 %s, which its spec does not list among %v", o.name(), out.code(), declared503Codes(o))
	}
	if want := unavailableCodeFor(o); out.touched && want != "service.unavailable" && out.code() != want {
		t.Errorf("%s reached the database and answered 503 %s, want its module's code %s", o.name(), out.code(), want)
	}
}
