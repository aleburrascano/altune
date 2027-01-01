package contracttest

import (
	"altune/api/shared/clock"
	"altune/api/shared/resilience"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type RedirectTransport struct {
	TargetURL string
}

const slowServerGiveUp = 5 * time.Second

func (t *RedirectTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme = "http"
	req.URL.Host = strings.TrimPrefix(t.TargetURL, "http://")
	return http.DefaultTransport.RoundTrip(req)
}

func NewClient(serverURL string) *http.Client {
	return &http.Client{Transport: &RedirectTransport{TargetURL: serverURL}}
}

func CancelMidRequestServer(t *testing.T) (*httptest.Server, context.Context) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		cancel()
		giveUp, stop := clock.NewTimer(slowServerGiveUp)
		defer stop()
		select {
		case <-r.Context().Done():
		case <-giveUp:
			t.Error("client kept the request open after its context was cancelled")
		}
	}))
	t.Cleanup(func() {
		srv.Close()
		cancel()
	})
	return srv, ctx
}

type RewriteTransport struct {
	Base string
}

func (t *RewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.URL.Scheme = "http"
	req.URL.Host = t.Base[len("http://"):]
	return http.DefaultTransport.RoundTrip(req)
}

type FakeRoundTripper struct {
	Fn func(*http.Request) (*http.Response, error)
}

func (f FakeRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f.Fn(r) }

type PostMarks struct {
	Next     http.RoundTripper
	mu       sync.Mutex
	posts    int
	unmarked []string
}

func (m *PostMarks) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Method == http.MethodPost {
		m.record(r)
	}
	return m.Next.RoundTrip(r)
}

func (m *PostMarks) record(r *http.Request) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.posts++
	if !resilience.IsRetrySafe(r.Context()) {
		m.unmarked = append(m.unmarked, r.URL.Host+r.URL.Path)
	}
}

func (m *PostMarks) RequireEveryPostMarkedRetrySafe(t *testing.T, atLeast int) {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.posts < atLeast {
		t.Fatalf("saw %d POSTs, want at least %d", m.posts, atLeast)
	}
	if len(m.unmarked) > 0 {
		t.Fatalf("POSTs sent without resilience.MarkRetrySafe: %v; without the mark the transport never retries them", m.unmarked)
	}
}
