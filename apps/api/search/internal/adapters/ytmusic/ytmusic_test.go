package ytmusic_test

import (
	"altune/api/search/internal/adapters/ytmusic"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/random"
	"altune/api/shared/random/randomtest"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type recordingRoundTripper struct{ called bool }

func (r *recordingRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	r.called = true
	return nil, errors.New("network call should not happen")
}

type statusCoder interface{ UpstreamStatus() int }

type alreadyRetrying struct{ http.RoundTripper }

func (alreadyRetrying) RetriesRequests() bool { return true }

type cannedRoundTripper struct {
	status int
	body   string
	calls  int
}

func (rt *cannedRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	rt.calls++
	return &http.Response{
		StatusCode: rt.status,
		Body:       io.NopCloser(strings.NewReader(rt.body)),
		Header:     make(http.Header),
	}, nil
}

func serveYTMFixture(t *testing.T, name string) *httptest.Server {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	}))
}

func pausingCatalog(t *testing.T, transport http.RoundTripper, sleep clock.Sleeper) *ytmusic.LiveCatalog {
	t.Helper()
	catalog, err := ytmusic.NewLiveCatalog(transport, sleep, randomtest.Fixed(0), slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("NewLiveCatalog: %v", err)
	}
	return catalog
}

func TestLiveCatalog_Search_RespectsCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	rt := &recordingRoundTripper{}
	catalog := liveCatalog(t, rt)
	query := mustQuery(t, "anything")

	_, err := catalog.Search(ctx, query)

	if err == nil {
		t.Fatal("want a context error, got nil")
	}
	if rt.called {
		t.Error("must not start a network call when the context is already cancelled")
	}
}

func TestLiveCatalog_Search_AThrottledAnswerCarriesItsStatusForTheBreaker(t *testing.T) {
	rt := &cannedRoundTripper{status: http.StatusTooManyRequests, body: `{"error":{"code":429,"message":"rate limited"}}`}

	_, err := askCatalog(t, liveCatalog(t, rt), "anything")

	var status statusCoder
	if !errors.As(err, &status) || status.UpstreamStatus() != http.StatusTooManyRequests {
		t.Fatalf("err = %v, want an error carrying UpstreamStatus() 429", err)
	}
}

func TestLiveCatalog_Search_DoesNotRetryAPermanent4xx(t *testing.T) {
	rt := &cannedRoundTripper{status: http.StatusNotFound, body: `{}`}

	if _, err := askCatalog(t, liveCatalog(t, rt), "anything"); err == nil {
		t.Fatal("want a status-bearing error on a 404")
	}
	if rt.calls != 1 {
		t.Errorf("calls = %d, want 1: a permanent 404 must not be reattempted", rt.calls)
	}
}

func TestLiveCatalog_Search_LeavesTransientRetriesToTheEgressTransport(t *testing.T) {
	for _, status := range []int{http.StatusServiceUnavailable, http.StatusTooManyRequests} {
		rt := &cannedRoundTripper{status: status, body: `{}`}

		if _, err := askCatalog(t, liveCatalog(t, alreadyRetrying{rt}), "anything"); err == nil {
			t.Fatalf("want a status-bearing error on a %d", status)
		}
		if rt.calls != 1 {
			t.Errorf("status %d: calls = %d, want 1: the egress transport already retries it", status, rt.calls)
		}
	}
}

func TestLiveCatalog_Search_RetriesOnceOnA403Challenge(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`<html><body>Access denied</body></html>`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(ytmNoResultsPage))
	}))
	defer srv.Close()

	if _, err := askCatalog(t, liveCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL}), "q"); err != nil {
		t.Fatalf("Search must succeed on the retry after a transient 403: %v", err)
	}
	if hits.Load() != 2 {
		t.Errorf("requests = %d, want 2 (one 403 + one retry)", hits.Load())
	}
}

func TestLiveCatalog_Search_AnAuthChallengeIsRetriedOnceAndNoMore(t *testing.T) {
	cases := map[string]struct {
		statuses  []int
		wantCalls int32
	}{
		"a persistent challenge":     {[]int{http.StatusForbidden}, 2},
		"a challenge then a 5xx":     {[]int{http.StatusForbidden, http.StatusServiceUnavailable}, 2},
		"a 401 challenge then a 403": {[]int{http.StatusUnauthorized, http.StatusForbidden}, 2},
		"a challenge then a 404":     {[]int{http.StatusForbidden, http.StatusNotFound}, 2},
		"a 5xx with no challenge":    {[]int{http.StatusServiceUnavailable}, 1},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				n := int(hits.Add(1))
				w.WriteHeader(tc.statuses[min(n, len(tc.statuses))-1])
			}))
			defer srv.Close()
			noWait := func(context.Context, time.Duration) error { return nil }

			catalog := pausingCatalog(t, alreadyRetrying{&contracttest.RedirectTransport{TargetURL: srv.URL}}, noWait)
			if _, err := askCatalog(t, catalog, "q"); err == nil {
				t.Fatal("Search succeeded against an upstream that never answered 200")
			}
			if hits.Load() != tc.wantCalls {
				t.Errorf("requests = %d, want %d: the catalog makes at most 2 calls", hits.Load(), tc.wantCalls)
			}
		})
	}
}

func TestLiveCatalog_Search_PausesForTheJitteredBackoffThroughTheGivenSleeper(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if hits.Add(1) == 1 {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(ytmNoResultsPage))
	}))
	defer srv.Close()
	var slept []time.Duration
	sleep := func(_ context.Context, d time.Duration) error {
		slept = append(slept, d)
		return nil
	}

	if _, err := askCatalog(t, pausingCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL}, sleep), "q"); err != nil {
		t.Fatalf("Search = %v, want the retry to succeed", err)
	}

	if want := []time.Duration{125 * time.Millisecond}; !slices.Equal(slept, want) {
		t.Fatalf("slept %v, want %v", slept, want)
	}
}

func TestNewLiveCatalog_RefusesAMissingSleeperOrJitterSource(t *testing.T) {
	cases := map[string]struct {
		sleep  clock.Sleeper
		jitter random.Unit
		want   error
	}{
		"sleeper": {nil, random.Real, core.ErrSleeperRequired},
		"jitter":  {clock.Sleep, nil, core.ErrJitterRequired},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			catalog, err := ytmusic.NewLiveCatalog(nil, tc.sleep, tc.jitter, slog.New(slog.NewTextHandler(io.Discard, nil)))

			if catalog != nil || !errors.Is(err, tc.want) || !strings.Contains(err.Error(), "NewLiveCatalog") {
				t.Errorf("catalog = (%v, %v), want a refusal naming the constructor wrapping %v", catalog, err, tc.want)
			}
		})
	}
}

func TestLiveCatalog_Search_APersistent403IsAnErrorAfterTwoTries(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`<html>Access denied</html>`))
	}))
	defer srv.Close()

	if _, err := askCatalog(t, liveCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL}), "q"); err == nil {
		t.Fatal("expected an error when both attempts 403")
	}
	if hits.Load() != 2 {
		t.Errorf("requests = %d, want exactly 2 attempts (one retry, no more)", hits.Load())
	}
}

func TestLiveCatalog_Search_AJSONBodyOn500CarriesItsStatusForTheBreaker(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	_, err := askCatalog(t, liveCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL}), "q")

	var status statusCoder
	if !errors.As(err, &status) || status.UpstreamStatus() != http.StatusInternalServerError {
		t.Fatalf("err = %v, want an error carrying UpstreamStatus() 500", err)
	}
}
