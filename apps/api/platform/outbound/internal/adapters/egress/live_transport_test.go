package egress_test

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewLiveTransport_RefusesToDialALoopbackUpstreamOnceWithoutARetry(t *testing.T) {
	var requests atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer upstream.Close()
	var retried []string
	rt, err := egress.NewLiveTransport(func(host string) { retried = append(retried, host) })
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, upstream.URL, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := rt.RoundTrip(req)
	if resp != nil {
		_ = resp.Body.Close()
	}

	if !errors.Is(err, egress.ErrNonPublicAddr) {
		t.Fatalf("err = %v, want the non-public address refusal", err)
	}
	if requests.Load() != 0 {
		t.Errorf("upstream saw %d requests, want 0", requests.Load())
	}
	if len(retried) != 0 {
		t.Errorf("retry recorder saw %v, want none: a refused address is final", retried)
	}
}

func TestNewLiveTransport_RecordsEachRetryOfAFailedLookup(t *testing.T) {
	var retried []string
	rt, err := egress.NewLiveTransport(func(host string) { retried = append(retried, host) })
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://outbound-probe.invalid/", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	resp, err := rt.RoundTrip(req)
	if resp != nil {
		_ = resp.Body.Close()
	}

	if err == nil {
		t.Fatal("a lookup of a .invalid name succeeded, want a transport error")
	}
	if len(retried) != 2 || retried[0] != "outbound-probe.invalid" {
		t.Errorf("retry recorder saw %v, want the two retries of the failed lookup", retried)
	}
}

func TestNewLiveTransport_RefusesAMissingRetryRecorder(t *testing.T) {
	rt, err := egress.NewLiveTransport(nil)

	if err == nil || !strings.Contains(err.Error(), "live transport needs a retry recorder") {
		t.Fatalf("err = %v, want the missing retry recorder refusal", err)
	}
	if rt != nil {
		t.Errorf("transport = %v, want none", rt)
	}
}

func TestNewLiveTransport_WorksWithAnIgnoringRetryRecorder(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer upstream.Close()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, upstream.URL, http.NoBody)
	if err != nil {
		t.Fatal(err)
	}

	rt, err := egress.NewLiveTransport(func(string) {})
	if err != nil {
		t.Fatal(err)
	}

	resp, err := rt.RoundTrip(req)
	if resp != nil {
		_ = resp.Body.Close()
	}

	if !errors.Is(err, egress.ErrNonPublicAddr) {
		t.Fatalf("err = %v, want the non-public address refusal", err)
	}
}
