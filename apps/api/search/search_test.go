package search_test

import (
	"altune/api/platform/outbound"
	"altune/api/search"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/resilience"
	"altune/api/shared/telemetry"
	"altune/api/shared/timingtest"
	"bytes"
	"io"
	"log/slog"
	"math"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRecordings_AreMusicBrainzAndAbsentWithoutIt(t *testing.T) {
	if disc := newHarness(t, everyProviderOff()).start(); disc.Recordings != nil {
		t.Errorf("recordings = %#v without a MusicBrainz user agent, want a nil interface", disc.Recordings)
	}
	h := newHarness(t, everyProviderOn())
	disc := h.start()
	if disc.Recordings == nil {
		t.Fatal("no recording authority although MusicBrainz is on")
	}
	_, _ = disc.Recordings.RecordingsByISRC(t.Context(), "USRC17607839")
	if got := h.transport.timeoutsByHost()["musicbrainz.org"]; got != 10*time.Second {
		t.Errorf("recording lookup timeout = %v, want the 10s provider timeout", got)
	}
}

func TestCatalogMirror_WithAPoolItsClientsUseTheCatalogTransportWhileTheSharedOneRetries(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	h := newHarness(t, everyProviderOff())
	catalogTransport := &recordingTransport{}
	h.deps.Pool = pool
	h.deps.Transport = retryingTransport{h.transport}
	h.deps.CatalogTransport = catalogTransport
	h.deps.Providers.MusicBrainzToken = "replication-token"

	disc, err := search.New(t.Context(), h.deps)
	if err != nil {
		t.Fatalf("New = %v, want the catalog's no-retry clients built over the catalog transport", err)
	}
	if err := disc.LoadCatalog(t.Context()); err == nil {
		t.Fatal("LoadCatalog = nil, want the dump's 404 from the catalog transport to fail the load")
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO mb_feed (id, schema_sequence, replication_sequence, source_at, applied_at) VALUES (1, 31, 191282, now(), now())`); err != nil {
		t.Fatalf("seed the feed: %v", err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(timingtest.CleanupContext(t), `DELETE FROM mb_feed`); err != nil {
			t.Errorf("clear the feed: %v", err)
		}
	})
	if fed := disc.FeedCatalog(t.Context()); fed != nil {
		t.Fatalf("FeedCatalog = %v, want a packet not out yet to wait", fed)
	}

	if hosts := catalogTransport.hosts(); !slices.Contains(hosts, "data.metabrainz.org") || !slices.Contains(hosts, "metabrainz.org") {
		t.Errorf("catalog transport hosts = %v, want the dump at data.metabrainz.org and the packet at metabrainz.org", hosts)
	}
	if hosts := h.transport.hosts(); slices.Contains(hosts, "data.metabrainz.org") || slices.Contains(hosts, "metabrainz.org") {
		t.Errorf("shared transport hosts = %v, want no catalog call on the retrying transport", hosts)
	}
}

func TestCatalogMirror_WithAPoolAndNoCatalogTransportNewRefuses(t *testing.T) {
	h := newHarness(t, everyProviderOff())
	h.deps.Pool = unreachablePool(t)
	h.deps.CatalogTransport = nil

	if _, err := search.New(t.Context(), h.deps); err == nil || !strings.Contains(err.Error(), "CatalogTransport") {
		t.Errorf("New = %v, want a refusal naming the missing CatalogTransport", err)
	}
}

func TestNew_WithEveryKeySetBuildsTheStoreFillAndTheUnreleasedBuildOverATransportThatRetries(t *testing.T) {
	h := newHarness(t, everyProviderOn())
	h.deps.Transport = retryingTransport{RoundTripper: h.transport}
	h.deps.Pool = unreachablePool(t)
	h.deps.Search.StoreRead, h.deps.Search.StoreWrite = 50*time.Millisecond, 250*time.Millisecond

	var (
		disc *search.Module
		err  error
	)
	if panicked := background.Try("build the search module", func() { disc, err = search.New(t.Context(), h.deps) }); panicked != nil {
		t.Fatalf("New panicked: %v; want the background clients built over the live transport, which retries", panicked)
	}

	if err != nil || disc == nil {
		t.Fatalf("New = %v; want the module built", err)
	}
	if !disc.HasStoreFill() || !disc.HasUnreleasedBuild() || !disc.HasCatalogLoad() {
		t.Errorf("store fill %v, unreleased build %v, catalog load %v; want all three with every key and a pool", disc.HasStoreFill(), disc.HasUnreleasedBuild(), disc.HasCatalogLoad())
	}
}

func TestNew_WithoutTheirKeysBuildsNoStoreFillOrUnreleasedBuild(t *testing.T) {
	h := newHarness(t, everyProviderOff())
	h.deps.Pool = unreachablePool(t)
	h.deps.Search.StoreRead, h.deps.Search.StoreWrite = 50*time.Millisecond, 250*time.Millisecond

	disc := h.start()

	if disc.HasStoreFill() || disc.HasUnreleasedBuild() || disc.HasCatalogFeed() {
		t.Errorf("store fill %v, unreleased build %v, catalog feed %v; want none without a MusicBrainz user agent, Genius and sheet keys or a token", disc.HasStoreFill(), disc.HasUnreleasedBuild(), disc.HasCatalogFeed())
	}
}

func TestNew_BuildsNoUnreleasedBuildWhenAnyOneOfItsThreeKeysIsMissing(t *testing.T) {
	for name, drop := range map[string]func(*search.ProviderSettings){
		"sheets key":   func(p *search.ProviderSettings) { p.GoogleSheetsAPIKey = "" },
		"genius token": func(p *search.ProviderSettings) { p.GeniusAccessToken = "" },
		"user agent":   func(p *search.ProviderSettings) { p.MusicBrainzUserAgent = "" },
	} {
		providers := everyProviderOn()
		drop(&providers)
		h := newHarness(t, providers)
		h.deps.Pool = unreachablePool(t)
		h.deps.Search.StoreRead, h.deps.Search.StoreWrite = 50*time.Millisecond, 250*time.Millisecond

		if disc := h.start(); disc.HasUnreleasedBuild() {
			t.Errorf("without the %s: unreleased build built, want none", name)
		}
	}
}

func TestNew_RefusesDepsWithoutTheHandlesItNeeds(t *testing.T) {
	_, err := search.New(t.Context(), search.Deps{})
	if err == nil {
		t.Fatal("New accepted deps with no transport or logger")
	}
	want := "discovery: deps are missing Background, Logger, Activity, ClientEvents, Transport, CacheOps, ProviderTimeout"
	if !strings.HasSuffix(err.Error(), want) {
		t.Errorf("error = %q, want suffix %q", err, want)
	}
}

func TestNew_NamesOnlyTheHandleThatIsMissing(t *testing.T) {
	h := newHarness(t, everyProviderOn())
	h.deps.CacheOps = nil

	_, err := search.New(t.Context(), h.deps)
	if err == nil || !strings.HasSuffix(err.Error(), "discovery: deps are missing CacheOps") {
		t.Errorf("error = %v, want only CacheOps named", err)
	}
}

func TestNew_RefusesAnIncompleteEventsLimit(t *testing.T) {
	h := newHarness(t, everyProviderOff())
	h.deps.RateLimits.Events.Max = 0

	if _, err := search.New(t.Context(), h.deps); err == nil || !strings.Contains(err.Error(), "event handler") {
		t.Errorf("New = %v, want a refusal naming the event handler's limit", err)
	}
}

func TestNew_RefusesAnIncompleteAuthFailureLimit(t *testing.T) {
	h := newHarness(t, everyProviderOff())
	h.deps.RateLimits.AuthFailure = search.DefaultDiscoveryRateLimits.AuthFailure
	h.deps.RateLimits.AuthFailure.Max = 0

	if _, err := search.New(t.Context(), h.deps); err == nil || !strings.Contains(err.Error(), "auth failure") {
		t.Errorf("New = %v, want a refusal naming the auth failure limit", err)
	}
}

func TestDeps_RefusesAProviderTimeoutThatCannotOutlastTheLongestRateLimitQueueWait(t *testing.T) {
	for _, timeout := range []time.Duration{resilience.MaxQueueWait / 2, resilience.MaxQueueWait} {
		if _, err := search.New(t.Context(), depsWithProviderTimeout(timeout)); err == nil || !strings.Contains(err.Error(), "ProviderTimeout") {
			t.Errorf("ProviderTimeout %v: New = %v, want a refusal naming ProviderTimeout", timeout, err)
		}
	}
	if _, err := search.New(t.Context(), depsWithProviderTimeout(resilience.MaxQueueWait+time.Second)); err != nil {
		t.Errorf("a ProviderTimeout past the queue wait was refused: %v", err)
	}
}

func unreachablePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), "postgres://u:p@127.0.0.1:1/altune")
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

type retryingTransport struct{ http.RoundTripper }

func (retryingTransport) RetriesRequests() bool { return true }

type providerCall struct {
	host    string
	timeout time.Duration
}

type recordingTransport struct {
	mu    sync.Mutex
	calls []providerCall
}

func (rt *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var timeout time.Duration
	if deadline, ok := req.Context().Deadline(); ok {
		timeout = time.Duration(math.Round(deadline.Sub(clock.Now()).Seconds())) * time.Second
	}
	rt.mu.Lock()
	rt.calls = append(rt.calls, providerCall{host: req.URL.Host, timeout: timeout})
	rt.mu.Unlock()
	return &http.Response{
		StatusCode: http.StatusNotFound,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{}`)),
		Request:    req,
	}, nil
}

func (rt *recordingTransport) hosts() []string {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	hosts := make([]string, len(rt.calls))
	for i, call := range rt.calls {
		hosts[i] = call.host
	}
	return hosts
}

func (rt *recordingTransport) timeoutsByHost() map[string]time.Duration {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	timeouts := map[string]time.Duration{}
	for _, call := range rt.calls {
		timeouts[call.host] = call.timeout
	}
	return timeouts
}

func everyProviderOn() search.ProviderSettings {
	return search.ProviderSettings{
		MusicBrainzUserAgent: "altune-test/1.0",
		GeniusAccessToken:    "genius-token",
		GoogleSheetsAPIKey:   "sheets-key",
		TrackerHubSheetID:    "hub",
	}
}

func everyProviderOff() search.ProviderSettings {
	return search.ProviderSettings{TrackerHubSheetID: "hub"}
}

type harness struct {
	t         *testing.T
	transport *recordingTransport
	deps      search.Deps
}

func newHarness(t *testing.T, providers search.ProviderSettings) *harness {
	t.Helper()
	jobs := &background.Tracker{}
	t.Cleanup(jobs.Wait)
	transport := &recordingTransport{}
	return &harness{t: t, transport: transport, deps: search.Deps{
		Background:       jobs,
		Logger:           slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
		Transport:        transport,
		CatalogTransport: transport,
		Activity:         search.NoActivityFeed{},
		ClientEvents:     search.NoClientEvents{},
		ProviderTimeout:  10 * time.Second,
		CacheOps:         telemetry.NewRegistry().LabeledCounter("discovery_cache_ops"),
		Providers:        providers,
		RateLimits:       search.DefaultDiscoveryRateLimits,
	}}
}

func (h *harness) start() *search.Module {
	h.t.Helper()
	disc, err := search.New(h.t.Context(), h.deps)
	if err != nil {
		h.t.Fatalf("New: %v", err)
	}
	return disc
}

func depsWithProviderTimeout(timeout time.Duration) search.Deps {
	return search.Deps{
		Background:      &background.Tracker{},
		Logger:          slog.Default(),
		Transport:       outbound.DefaultTransport(),
		Activity:        search.NoActivityFeed{},
		ClientEvents:    search.NoClientEvents{},
		CacheOps:        telemetry.NewRegistry().LabeledCounter("discovery_cache_ops"),
		ProviderTimeout: timeout,
		RateLimits:      search.DefaultDiscoveryRateLimits,
	}
}
