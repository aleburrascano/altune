package service_test

import (
	"altune/api/overseer/internal/adapters/env"
	"altune/api/overseer/internal/adapters/goapi"
	"altune/api/overseer/internal/adapters/handler"
	"altune/api/overseer/internal/adapters/history"
	"altune/api/overseer/internal/adapters/tokenverify"
	"altune/api/overseer/internal/adapters/webui"
	"altune/api/overseer/internal/domain"
	"altune/api/overseer/internal/service"
	"altune/api/shared/background"
	"altune/api/shared/childprocess"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

const (
	serveWait   = 5 * time.Second
	stopWait    = 10 * time.Second
	settleWait  = 20 * time.Second
	ownerUserID = "owner-sub"
	ownerKeyID  = "owner-kid"
)

var httpClient = &http.Client{Timeout: 2 * time.Second}

var ownerSigner = sync.OnceValues(func() (*ecdsa.PrivateKey, string) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		panic(fmt.Sprintf("generate the owner signing key: %v", err))
	}
	pub, err := key.PublicKey.Bytes()
	if err != nil {
		panic(fmt.Sprintf("encode the owner public key: %v", err))
	}
	const coord = 32
	doc := map[string]any{"keys": []map[string]any{{
		"kty": "EC", "crv": "P-256", "alg": "ES256", "use": "sig", "kid": ownerKeyID,
		"x": base64.RawURLEncoding.EncodeToString(pub[1 : 1+coord]),
		"y": base64.RawURLEncoding.EncodeToString(pub[1+coord : 1+2*coord]),
	}}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if err := json.NewEncoder(w).Encode(doc); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	return key, srv.URL
})

func testConfig(historyPath string) *env.Config {
	_, jwksURL := ownerSigner()
	return &env.Config{
		Host:                 "127.0.0.1",
		OwnerUserID:          ownerUserID,
		AuthURL:              "https://x.auth.test",
		AuthJWKSURL:          jwksURL,
		TickInterval:         time.Hour,
		BucketTimeout:        time.Second,
		HistoryPath:          historyPath,
		HistorySchemaTimeout: time.Minute,
	}
}

func newConfig(t *testing.T) *env.Config {
	t.Helper()
	return testConfig(filepath.Join(t.TempDir(), "history.db"))
}

type running struct {
	cfg    *env.Config
	base   string
	cancel context.CancelFunc
	done   chan struct{}
	err    error
}

func freePort(t *testing.T) (int, error) {
	t.Helper()
	l := timingtest.Listen(t)
	port := l.Addr().(*net.TCPAddr).Port
	return port, errtest.Surface(l.Close())
}

func launch(t *testing.T, cfg *env.Config, buckets []domain.Bucket) (*running, error) {
	t.Helper()
	port, err := freePort(t)
	if err != nil {
		return nil, err
	}
	cfg.Host, cfg.Port = "127.0.0.1", port
	ctx, cancel := context.WithCancel(t.Context())
	a := newApp(ctx, cfg, buckets)
	r := &running{cfg: cfg, base: fmt.Sprintf("http://127.0.0.1:%d", port), cancel: cancel, done: make(chan struct{})}
	go func() {
		r.err = a.Run(ctx)
		close(r.done)
	}()
	err = r.awaitServing(ctx)
	return r, err
}

func (r *running) awaitServing(ctx context.Context) error {
	served := func() bool {
		if _, _, err := r.get(ctx, "/health", ""); err == nil {
			return true
		}
		return isClosed(r.done)
	}
	if !timingtest.Within(serveWait, served) {
		r.cancel()
		return fmt.Errorf("the app did not answer /health within %v", serveWait)
	}
	if isClosed(r.done) {
		return fmt.Errorf("Run returned before serving: %w", r.err)
	}
	return nil
}

func (r *running) get(ctx context.Context, path, token string) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, r.base+path, http.NoBody)
	if err != nil {
		return 0, nil, errtest.Surface(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, nil, errtest.Surface(err)
	}
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, body, errors.Join(err, resp.Body.Close())
}

func (r *running) stop(within time.Duration) error {
	r.cancel()
	select {
	case <-r.done:
		return r.err
	case <-timingtest.After(within):
		return fmt.Errorf("Run did not return within %v of its context being cancelled", within)
	}
}

func boot(t *testing.T, cfg *env.Config, buckets ...domain.Bucket) *running {
	t.Helper()
	r, err := launch(t, cfg, buckets)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.stop(stopWait) })
	return r
}

func (r *running) halt(t *testing.T) {
	t.Helper()
	if err := r.stop(stopWait); err != nil {
		t.Fatalf("Run: %v", err)
	}
}

type healthBody struct {
	Status        string `json:"status"`
	LastCycle     string `json:"last_cycle"`
	BucketsOK     int    `json:"buckets_ok"`
	BucketsFailed int    `json:"buckets_failed"`
}

func (r *running) health(t *testing.T) (int, healthBody) {
	t.Helper()
	code, body, err := r.get(t.Context(), "/health", "")
	if err != nil {
		t.Fatalf("GET /health: %v", err)
	}
	var h healthBody
	if err := json.Unmarshal(body, &h); err != nil {
		t.Fatalf("GET /health body %q: %v", body, err)
	}
	return code, h
}

func ownerToken(cfg *env.Config) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   cfg.OwnerUserID,
		Issuer:    cfg.IssuerURL(),
		Audience:  jwt.ClaimStrings{"authenticated"},
		ExpiresAt: jwt.NewNumericDate(clock.Now().Add(time.Hour)),
	}
	key, _ := ownerSigner()
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["kid"] = ownerKeyID
	signed, err := token.SignedString(key)
	return signed, errtest.Surface(err)
}

func (r *running) ownerGet(t *testing.T, path string) []byte {
	t.Helper()
	token, err := ownerToken(r.cfg)
	if err != nil {
		t.Fatalf("sign owner token: %v", err)
	}
	code, body, err := r.get(t.Context(), path, token)
	if err != nil || code != http.StatusOK {
		t.Fatalf("GET %s as the owner = %d %q, %v; want 200", path, code, body, err)
	}
	return body
}

type seriesPoint struct {
	At time.Time `json:"at"`
	V  float64   `json:"v"`
}

func (r *running) series(t *testing.T, bucket string) map[string][]seriesPoint {
	t.Helper()
	body := r.ownerGet(t, "/api/buckets/"+bucket+"/series")
	var resp struct {
		Series map[string][]seriesPoint `json:"series"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("series body %q: %v", body, err)
	}
	return resp.Series
}

type logBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *logBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n, err := l.buf.Write(p)
	return n, errtest.Surface(err)
}

func (l *logBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

func (l *logBuffer) named(msg string) []map[string]any {
	var matched []map[string]any
	for _, line := range bytes.Split([]byte(l.String()), []byte("\n")) {
		var rec map[string]any
		if json.Unmarshal(line, &rec) == nil && rec["msg"] == msg {
			matched = append(matched, rec)
		}
	}
	return matched
}

func captureLog(t *testing.T) *logBuffer {
	t.Helper()
	logs := &logBuffer{}
	t.Cleanup(logging.Swap(slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))))
	return logs
}

func collectorEventually(t *testing.T, cond func() bool, msg string) {
	t.Helper()
	timingtest.Until(t, settleWait, msg, cond)
}

func isClosed(ch <-chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

type fakeBucket struct {
	domain.Inert
	id       domain.BucketID
	collect  func(ctx context.Context, call int32) ([]domain.Signal, error)
	store    func([]domain.Signal)
	collects atomic.Int32
	stores   atomic.Int32
}

func plain(id domain.BucketID) *fakeBucket { return &fakeBucket{id: id} }

func (b *fakeBucket) Meta() domain.Meta { return domain.Meta{ID: b.id} }

func (b *fakeBucket) Collect(ctx context.Context) ([]domain.Signal, error) {
	call := b.collects.Add(1)
	if b.collect == nil {
		return []domain.Signal{{Text: "ok"}}, nil
	}
	return b.collect(ctx, call)
}

func (b *fakeBucket) Store(_ context.Context, signals []domain.Signal) {
	b.stores.Add(1)
	if b.store != nil {
		b.store(signals)
	}
}

func (*fakeBucket) Snapshot() domain.Snapshot { return domain.Snapshot{} }

func (b *fakeBucket) collectedAtLeast(n int32) func() bool {
	return func() bool { return b.collects.Load() >= n }
}

func failing(id domain.BucketID) *fakeBucket {
	return &fakeBucket{id: id, collect: func(context.Context, int32) ([]domain.Signal, error) {
		return nil, errors.New("source down")
	}}
}

func panicking(id domain.BucketID, where string) *fakeBucket {
	b := &fakeBucket{id: id}
	switch where {
	case "collect":
		b.collect = func(context.Context, int32) ([]domain.Signal, error) { panic("collect blew up") }
	default:
		b.store = func([]domain.Signal) { panic("store blew up") }
	}
	return b
}

type metaPanicsBucket struct {
	*fakeBucket
	armed atomic.Bool
}

func (b *metaPanicsBucket) Meta() domain.Meta {
	if b.armed.Load() {
		panic("meta boom")
	}
	return b.fakeBucket.Meta()
}

func TestAPanicInACollectCycleIsLoggedAtOnceAndCollectionGoesOn(t *testing.T) {
	logs := captureLog(t)
	cfg := newConfig(t)
	cfg.TickInterval = 5 * time.Millisecond
	bucket := &metaPanicsBucket{fakeBucket: plain("fragile")}
	r := boot(t, cfg, bucket)
	collectorEventually(t, bucket.collectedAtLeast(1), "the bucket never collected before the panic")

	bucket.armed.Store(true)
	collectorEventually(t, func() bool { return len(logs.named("overseer.collect.tick_loop_panicked")) > 0 }, "a panicking cycle was not logged while the overseer kept running")
	bucket.armed.Store(false)
	before := bucket.collects.Load()
	collectorEventually(t, bucket.collectedAtLeast(before+2), "the tick loop stopped collecting after a panicking cycle")

	r.halt(t)
}

func wantCounts(t *testing.T, r *running, ok, failed int) {
	t.Helper()
	code, h := r.health(t)
	if code != http.StatusOK || h.Status != "ok" {
		t.Errorf("GET /health = %d %q; want 200 ok", code, h.Status)
	}
	if h.BucketsOK != ok || h.BucketsFailed != failed {
		t.Errorf("GET /health counts = ok:%d failed:%d; want ok:%d failed:%d", h.BucketsOK, h.BucketsFailed, ok, failed)
	}
}

func wantCycleLine(t *testing.T, logs *logBuffer, ok, failed int) {
	t.Helper()
	cycles := logs.named("overseer.collect.cycle")
	if len(cycles) == 0 {
		t.Fatal("the app logged no overseer.collect.cycle heartbeat")
	}
	if cycles[0]["ok"] != float64(ok) || cycles[0]["failed"] != float64(failed) {
		t.Errorf("heartbeat = ok:%v failed:%v; want ok:%d failed:%d", cycles[0]["ok"], cycles[0]["failed"], ok, failed)
	}
}

func TestACycleCountsItsHealthyAndFailedBuckets(t *testing.T) {
	logs := captureLog(t)

	r := boot(t, newConfig(t), plain("healthy"), failing("down"))

	wantCounts(t, r, 1, 1)
	r.halt(t)
	wantCycleLine(t, logs, 1, 1)
}

func TestHealthIsOkWithItsCountsRightAfterTheFirstCycle(t *testing.T) {
	captureLog(t)

	r := boot(t, newConfig(t), plain("healthy"))

	wantCounts(t, r, 1, 0)
	if _, h := r.health(t); h.LastCycle == "" {
		t.Error("GET /health reports no last cycle after one completed")
	}
}

func TestAStorePanicCountsAsAFailedBucketAndSparesItsSibling(t *testing.T) {
	logs := captureLog(t)

	r := boot(t, newConfig(t), panicking("boom", "store"), plain("healthy"))

	wantCounts(t, r, 1, 1)
	r.halt(t)
	wantCycleLine(t, logs, 1, 1)
}

func TestACollectPanicIsContainedAndLoggedOnceAtError(t *testing.T) {
	logs := captureLog(t)
	cfg := newConfig(t)
	cfg.TickInterval = 5 * time.Millisecond
	boom := panicking("boom", "collect")

	r := boot(t, cfg, boom)
	collectorEventually(t, boom.collectedAtLeast(4), "the panicking bucket was not collected on later ticks; the loop died with it")
	wantCounts(t, r, 0, 1)
	r.halt(t)

	panics := logs.named("overseer.collect.bucket_panic")
	if len(panics) != 1 {
		t.Fatalf("a panicking bucket logged bucket_panic %d times over 3 cycles; want 1", len(panics))
	}
	if panics[0]["level"] != "ERROR" || panics[0]["stage"] != "Collect" {
		t.Errorf("bucket_panic = level %v stage %v; want ERROR Collect", panics[0]["level"], panics[0]["stage"])
	}
	if got := len(logs.named("overseer.collect.source_down")); got != 0 {
		t.Errorf("a panic was re-logged as source_down %d times; a crash must not be downgraded to WARN", got)
	}
	if got := boom.stores.Load(); got != 0 {
		t.Errorf("the panicking bucket was handed signals to Store %d times; a contained panic yields none", got)
	}
}

func TestASustainedOutageLogsOneTransitionNotAFloodPerTick(t *testing.T) {
	logs := captureLog(t)
	cfg := newConfig(t)
	cfg.TickInterval = 5 * time.Millisecond
	var down atomic.Bool
	down.Store(true)
	goapiBucket := &fakeBucket{id: "goapi", collect: func(context.Context, int32) ([]domain.Signal, error) {
		if down.Load() {
			return nil, errors.New("source down")
		}
		return []domain.Signal{{Text: "ok"}}, nil
	}}

	r := boot(t, cfg, goapiBucket)
	collectorEventually(t, goapiBucket.collectedAtLeast(6), "the outage did not last 5 cycles")
	down.Store(false)
	collectorEventually(t, goapiBucket.collectedAtLeast(goapiBucket.collects.Load()+2), "no cycle completed after the source recovered")
	r.halt(t)

	if got := len(logs.named("overseer.collect.source_down")); got != 1 {
		t.Errorf("a multi-cycle outage logged source_down %d times; want 1 transition, not a per-tick flood", got)
	}
	if got := len(logs.named("overseer.collect.source_up")); got != 1 {
		t.Errorf("recovery logged source_up %d times; want exactly 1", got)
	}
}

func TestAStalledBucketIsCutOffAtItsDeadlineAndItsSiblingStillStores(t *testing.T) {
	logs := captureLog(t)
	cfg := newConfig(t)
	cfg.BucketTimeout = 50 * time.Millisecond
	cancelled := make(chan struct{})
	stalled := &fakeBucket{id: "a-stalled", collect: func(ctx context.Context, _ int32) ([]domain.Signal, error) {
		<-ctx.Done()
		close(cancelled)
		return nil, ctx.Err()
	}}
	healthy := plain("z-healthy")

	r := boot(t, cfg, stalled, healthy)

	if !isClosed(cancelled) {
		t.Error("the stalled bucket's Collect was not cancelled; the per-bucket deadline did not fire")
	}
	if healthy.stores.Load() != 1 {
		t.Error("the bucket queued behind the stalled one never stored; the cycle was starved")
	}
	wantCounts(t, r, 1, 1)
	r.halt(t)
	wantCycleLine(t, logs, 1, 1)
}

func TestHealthGoesStalledWhenTheCollectLoopWedges(t *testing.T) {
	captureLog(t)
	cfg := newConfig(t)
	cfg.TickInterval = 10 * time.Millisecond
	cfg.BucketTimeout = 10 * time.Millisecond
	release := make(chan struct{})
	releaseOnce := sync.OnceFunc(func() { close(release) })
	wedged := &fakeBucket{id: "wedged", collect: func(_ context.Context, call int32) ([]domain.Signal, error) {
		if call > 1 {
			<-release
		}
		return []domain.Signal{{Text: "ok"}}, nil
	}}

	r := boot(t, cfg, wedged)
	t.Cleanup(releaseOnce)
	collectorEventually(t, func() bool {
		code, h := r.health(t)
		return code == http.StatusServiceUnavailable && h.Status == "collect_stalled"
	}, "GET /health stayed green on a wedged collect loop well past its staleness budget")

	releaseOnce()
	r.halt(t)
}

func TestStartedBackgroundWorkKeepsRunningUntilRunStops(t *testing.T) {
	captureLog(t)
	scheduler := &startedBucket{fakeBucket: plain("scheduler"), stopped: make(chan struct{})}

	r := boot(t, newConfig(t), scheduler)
	collectorEventually(t, func() bool { return scheduler.refreshes.Load() >= 2 },
		"background work fired fewer than 2 refreshes through the Start hook; it froze after one, the #1812 regression")
	r.halt(t)

	select {
	case <-scheduler.stopped:
	case <-timingtest.After(2 * time.Second):
		t.Fatal("background work did not drain within 2s of Run returning; the goroutine leaked past shutdown")
	}
}

func TestABucketWithoutAStartHookStillCollectsEveryTick(t *testing.T) {
	captureLog(t)
	cfg := newConfig(t)
	cfg.TickInterval = 5 * time.Millisecond
	b := plain("plain")

	r := boot(t, cfg, b)

	collectorEventually(t, b.collectedAtLeast(3), "a bucket with no Start hook stopped being collected after start-up")
	wantCounts(t, r, 1, 0)
}

type startedBucket struct {
	*fakeBucket
	refreshes atomic.Int32
	stopped   chan struct{}
}

func (s *startedBucket) Start(ctx context.Context) {
	go func() {
		defer close(s.stopped)
		ticks, stop := clock.NewTicker(time.Millisecond)
		defer stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticks:
				s.refreshes.Add(1)
			}
		}
	}()
}

var ownerHealthDir = flag.String("owner-health-dir", "", "serve one app, write its GET /api/health body into this dir and exit")

func TestOwnerHealthWriter(t *testing.T) {
	if *ownerHealthDir == "" {
		t.Skip("runs only as the fresh process of ownerHealthInAFreshProcess")
	}
	if err := writeOwnerHealth(t, *ownerHealthDir); err != nil {
		t.Fatal(err)
	}
}

func writeOwnerHealth(t *testing.T, dir string) error {
	t.Helper()
	cfg := testConfig(filepath.Join(dir, "history.db"))
	r, err := launch(t, cfg, nil)
	if err != nil {
		return err
	}
	token, err := ownerToken(cfg)
	if err != nil {
		return errors.Join(err, r.stop(stopWait))
	}
	code, body, err := r.get(t.Context(), "/api/health", token)
	if err := errors.Join(err, r.stop(stopWait)); err != nil {
		return err
	}
	if code != http.StatusOK {
		return fmt.Errorf("GET /api/health as the owner = %d %q; want 200", code, body)
	}
	return errtest.Surface(os.WriteFile(filepath.Join(dir, "owner-health.json"), body, 0o600))
}

type ownerHealth struct {
	Credential *struct {
		PasswordGrant bool `json:"passwordGrant"`
	} `json:"credential"`
}

func ownerHealthInAFreshProcess(t *testing.T, mode string, vars ...string) ownerHealth {
	t.Helper()
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	stdout, stderr, err := childprocess.RunWithEnv(ctx, vars, os.Args[0], "-test.run=^TestOwnerHealthWriter$", "-owner-health-dir="+dir)
	out := stdout + stderr
	if err != nil {
		t.Fatalf("the app in a fresh process failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "mode="+mode) {
		t.Fatalf("the fresh process did not select the %s token source:\n%s", mode, out)
	}
	body, err := os.ReadFile(filepath.Join(dir, "owner-health.json"))
	if err != nil {
		t.Fatalf("read the child's /api/health body: %v", err)
	}
	var h ownerHealth
	if err := json.Unmarshal(body, &h); err != nil {
		t.Fatalf("GET /api/health body %q: %v", body, err)
	}
	return h
}

func TestOwnerHealthReportsARefreshingCredentialsOwnState(t *testing.T) {
	h := ownerHealthInAFreshProcess(t, "refreshing",
		"OVERSEER_AUTH_URL=https://x.auth.test",
		"OVERSEER_GOAPI_READONLY_REFRESH_TOKEN=seed-refresh",
		"OVERSEER_GOAPI_READONLY_EMAIL=readonly@altune.test",
		"OVERSEER_GOAPI_READONLY_PASSWORD=password",
		"OVERSEER_GOAPI_READONLY_REFRESH_TOKEN_FILE="+filepath.Join(t.TempDir(), "refresh_token"),
	)

	if h.Credential == nil {
		t.Fatal("a refreshing token source wired no credential health into GET /api/health")
	}
	if !h.Credential.PasswordGrant {
		t.Error("the credential health on GET /api/health is not the refreshing source's own state")
	}
}

func TestOwnerHealthOmitsCredentialsForAStaticToken(t *testing.T) {
	h := ownerHealthInAFreshProcess(t, "static", "OVERSEER_GOAPI_READONLY_TOKEN=static-jwt")

	if h.Credential != nil {
		t.Error("a static token has no refresh state to report, yet GET /api/health carries credential health")
	}
}

type seriesBucket struct {
	*fakeBucket
	t      *testing.T
	panics bool
}

func (s seriesBucket) UseSeries(series domain.Series) {
	if s.panics {
		panic("UseSeries blew up")
	}
	series.Record(s.t.Context(), string(s.id), "up", domain.Point{At: clock.Now(), Value: 1})
}

func wantOnePoint(t *testing.T, r *running, bucket string) {
	t.Helper()
	if got := r.series(t, bucket)["up"]; len(got) != 1 || got[0].V != 1 {
		t.Fatalf("history series %s/up = %+v; want the one point the bucket recorded through the series it was handed", bucket, got)
	}
}

func TestACorruptHistoryFileStillBootsAndSaysSo(t *testing.T) {
	cfg := newConfig(t)
	if err := os.WriteFile(cfg.HistoryPath, []byte(strings.Repeat("garbage, not sqlite ", 300)), 0o600); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	logs := captureLog(t)

	r := boot(t, cfg, plain("reliability"))

	if code, _ := r.health(t); code != http.StatusOK {
		t.Errorf("GET /health over a corrupt history file = %d; want 200", code)
	}
	if !strings.Contains(logs.String(), "history: unavailable") {
		t.Errorf("log does not say history is unavailable: %s", logs.String())
	}
	if got := r.series(t, "reliability"); len(got) != 0 {
		t.Errorf("history over a corrupt file lists %v; want empty", got)
	}
}

func TestEverySeriesWriterIsHandedTheHistoryStore(t *testing.T) {
	captureLog(t)

	r := boot(t, newConfig(t), seriesBucket{t: t, fakeBucket: plain("writer")}, plain("plain"))

	wantOnePoint(t, r, "writer")
}

func TestAPanickingSeriesWriterDoesNotStopTheNextOneGettingTheStore(t *testing.T) {
	logs := captureLog(t)

	r := boot(t, newConfig(t), seriesBucket{t: t, fakeBucket: plain("a-boom"), panics: true}, seriesBucket{t: t, fakeBucket: plain("b-writer")})

	wantOnePoint(t, r, "b-writer")
	panics := logs.named("overseer.start.bucket_panic")
	if len(panics) != 1 || panics[0]["stage"] != "UseSeries" || panics[0]["bucket"] != "a-boom" {
		t.Errorf("start bucket_panic lines = %v; want one for a-boom at stage UseSeries", panics)
	}
}

func TestRunReturnsNilSoonAfterItsContextIsCancelled(t *testing.T) {
	captureLog(t)
	r := boot(t, newConfig(t), plain("plain"))

	if err := r.stop(2 * time.Second); err != nil {
		t.Fatalf("Run after cancel: %v; the history pruner or store outlived shutdown", err)
	}
}

type lateWriterBucket struct {
	*fakeBucket
	series  domain.Series
	running *timingtest.Group
}

func (b *lateWriterBucket) UseSeries(series domain.Series) { b.series = series }

func (b *lateWriterBucket) Start(ctx context.Context) {
	b.running.Go(ctx, func() {
		<-ctx.Done()
		yield()
		late, cancel := background.Detach(ctx, time.Second)
		defer cancel()
		b.series.Record(late, string(b.id), "late", domain.Point{At: clock.Now(), Value: 1})
	})
}

func (b *lateWriterBucket) Wait() { b.running.Wait() }

func TestRunJoinsStartedBucketsBeforeClosingHistory(t *testing.T) {
	logs := captureLog(t)
	cfg := newConfig(t)
	since := clock.Now().Add(-time.Minute)

	boot(t, cfg, &lateWriterBucket{fakeBucket: plain("late"), running: timingtest.NewGroup(t)}).halt(t)

	store := history.Open(t.Context(), cfg.HistoryPath, clock.Now, clock.NewTicker, history.Settings{SchemaTimeout: time.Minute})
	t.Cleanup(func() { _ = store.Close() })
	points, err := store.Query(t.Context(), "late", "late", since, clock.Now().Add(time.Minute))
	if err != nil || len(points) != 1 {
		t.Fatalf("the started bucket's shutdown write = %+v, %v; want 1 point stored before history closed", points, err)
	}
	if failed := logs.named("history.write_failed"); len(failed) != 0 {
		t.Fatalf("a write reached the history store after it closed: %v", failed)
	}
}

const shutdownBudget = 50 * time.Millisecond

func TestRunReturnsWithinTheShutdownBudgetWhenTheTickLoopIgnoresCtxAndBlocks(t *testing.T) {
	logs := captureLog(t)
	cfg := newConfig(t)
	cfg.TickInterval = 5 * time.Millisecond
	cfg.BucketTimeout = time.Hour
	cfg.ShutdownBudget = shutdownBudget
	entered := make(chan struct{})
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	wedged := &fakeBucket{id: "wedged", collect: func(_ context.Context, call int32) ([]domain.Signal, error) {
		if call == 2 {
			close(entered)
			<-release
		}
		return []domain.Signal{{Text: "ok"}}, nil
	}}
	r := boot(t, cfg, wedged)
	select {
	case <-entered:
	case <-timingtest.After(settleWait):
		t.Fatal("the wedged bucket never entered its second, ctx-ignoring Collect call")
	}

	if err := r.stop(shutdownBudget + 5*time.Second); err != nil {
		t.Fatalf("Run with a wedged tick loop: %v", err)
	}

	warnings := logs.named("overseer.shutdown.tick_loop_did_not_stop")
	if len(warnings) != 1 {
		t.Fatalf("Run gave up on the wedged tick loop with %d tick_loop_did_not_stop warnings; want 1", len(warnings))
	}
	if got := warnings[0]["budget"]; got != float64(shutdownBudget) {
		t.Errorf("tick_loop_did_not_stop budget = %v, want the configured %d", got, shutdownBudget)
	}
}

func TestAnUnsetBudgetWaitsForAWedgedTickLoopInsteadOfGivingUpAtOnce(t *testing.T) {
	logs := captureLog(t)
	cfg := newConfig(t)
	cfg.TickInterval = 5 * time.Millisecond
	cfg.BucketTimeout = time.Hour
	entered := make(chan struct{})
	release := make(chan struct{})
	releaseOnce := sync.OnceFunc(func() { close(release) })
	wedged := &fakeBucket{id: "wedged", collect: func(_ context.Context, call int32) ([]domain.Signal, error) {
		if call == 2 {
			close(entered)
			<-release
		}
		return []domain.Signal{{Text: "ok"}}, nil
	}}
	r := boot(t, cfg, wedged)
	t.Cleanup(releaseOnce)
	select {
	case <-entered:
	case <-timingtest.After(settleWait):
		t.Fatal("the wedged bucket never entered its second Collect call")
	}

	r.cancel()
	if timingtest.Within(200*time.Millisecond, func() bool { return isClosed(r.done) }) {
		t.Fatalf("Run returned (%v) at once while its tick loop was wedged; an unset ShutdownBudget must keep the 15s default, not mean zero", r.err)
	}
	releaseOnce()
	r.halt(t)

	if got := len(logs.named("overseer.shutdown.tick_loop_did_not_stop")); got != 0 {
		t.Errorf("a tick loop released within the default budget logged %d tick_loop_did_not_stop warnings; want none", got)
	}
}

type testServer struct{ srv *http.Server }

func (s testServer) Serve() error {
	if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return errtest.Surface(err)
	}
	return nil
}

func (s testServer) Shutdown(ctx context.Context) error { return errtest.Surface(s.srv.Shutdown(ctx)) }

type failingServer struct {
	stopped  chan struct{}
	serveErr error
}

func (s failingServer) Serve() error {
	<-s.stopped
	return s.serveErr
}

func (s failingServer) Shutdown(context.Context) error {
	close(s.stopped)
	return nil
}

func TestRunReturnsTheServeErrorThatArrivesDuringShutdown(t *testing.T) {
	cfg := newConfig(t)
	errServe := errors.New("serve failed while stopping")
	ctx, cancel := context.WithCancel(t.Context())
	collector := service.NewCollector(service.CollectorDeps{
		Registry:       domain.NewRegistry(),
		History:        history.Open(ctx, cfg.HistoryPath, clock.Now, clock.NewTicker, history.Settings{SchemaTimeout: cfg.HistorySchemaTimeout}),
		Server:         failingServer{stopped: make(chan struct{}), serveErr: errServe},
		BucketTimeout:  cfg.BucketTimeout,
		TickInterval:   cfg.TickInterval,
		ShutdownBudget: cfg.ShutdownBudget,
		Now:            clock.Now,
		NewTicker:      clock.NewTicker,
	})
	done := make(chan error, 1)
	go func() { done <- collector.Run(ctx) }()
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, errServe) {
			t.Fatalf("Run returned %v, want the serve error %v", err, errServe)
		}
	case <-timingtest.After(stopWait):
		t.Fatal("Run did not return after its context was cancelled")
	}
}

func newApp(ctx context.Context, cfg *env.Config, buckets []domain.Bucket) *service.Collector {
	credentials := goapi.SelectTokenSource(ctx, dbtest.Getenv, goapi.Clock{Now: clock.Now, NewTimer: clock.NewTimer})
	registry := domain.NewRegistry()
	for _, b := range buckets {
		registry.Register(b)
	}
	static, err := webui.FS()
	if err != nil {
		static = embed.FS{}
	}
	store := history.Open(ctx, cfg.HistoryPath, clock.Now, clock.NewTicker, history.Settings{SchemaTimeout: cfg.HistorySchemaTimeout})
	server := &http.Server{Addr: fmt.Sprintf("%s:%d", cfg.Host, cfg.Port), ReadHeaderTimeout: time.Second}
	collector := service.NewCollector(service.CollectorDeps{
		Registry:       registry,
		History:        store,
		Server:         testServer{srv: server},
		BucketTimeout:  cfg.BucketTimeout,
		TickInterval:   cfg.TickInterval,
		ShutdownBudget: cfg.ShutdownBudget,
		Now:            clock.Now,
		NewTicker:      clock.NewTicker,
	})
	server.Handler = handler.New(handler.Deps{
		Registry:         registry,
		Verifier:         tokenverify.New(cfg.JWKSURL(), cfg.IssuerURL(), nil, clock.Now),
		OwnerUserID:      cfg.OwnerUserID,
		Static:           static,
		StreamInterval:   time.Second,
		CollectStatus:    collector.Status,
		CredentialHealth: credentials.Health,
		History:          store,
		Now:              clock.Now,
		NewTicker:        clock.NewTicker,
	}).Router()
	return collector
}
