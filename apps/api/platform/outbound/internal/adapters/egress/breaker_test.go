package egress_test

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func getAndClose(t *testing.T, client *http.Client, target string) error {
	t.Helper()
	resp, err := timingtest.GetVia(t, client, target)
	if err != nil {
		return errtest.Surface(err)
	}
	_ = resp.Body.Close()
	return nil
}

func TestBreakerTransport_OpensAfterRepeatedFailuresAndRefusesWithoutCallingTheService(t *testing.T) {
	var hits atomic.Int64
	srv := failingServer(t, http.StatusInternalServerError, &hits)
	now := clock.Now()
	client := &http.Client{Transport: egress.NewBreakerTransport("probe", http.DefaultTransport, func() time.Time { return now })}

	for range 5 {
		if err := getAndClose(t, client, srv.URL); err != nil {
			t.Fatalf("Get while closed: %v", err)
		}
	}
	err := getAndClose(t, client, srv.URL)

	if !errors.Is(err, egress.ErrCircuitOpen) {
		t.Fatalf("err = %v, want ErrCircuitOpen once the failures reached the threshold", err)
	}
	if got := hits.Load(); got != 5 {
		t.Fatalf("server saw %d requests, want 5: the open circuit must not call it", got)
	}
}

type stubbedRoundTrip func(*http.Request) (*http.Response, error)

func (f stubbedRoundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func answering(status int, err error) stubbedRoundTrip {
	return func(*http.Request) (*http.Response, error) {
		if err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: status, Body: http.NoBody}, nil
	}
}

func breakerAfterFive(t *testing.T, failure stubbedRoundTrip) error {
	t.Helper()
	now := clock.Now()
	rt := egress.NewBreakerTransport("probe", failure, func() time.Time { return now })
	for range 5 {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.test/x", http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		if resp, err := rt.RoundTrip(req); err == nil {
			_ = resp.Body.Close()
		}
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.test/x", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := rt.RoundTrip(req)
	if err == nil {
		_ = resp.Body.Close()
	}
	return errtest.Surface(err)
}

func TestBreakerTransport_CountsEachFailureClassAndNothingElse(t *testing.T) {
	cases := []struct {
		name     string
		answer   stubbedRoundTrip
		wantOpen bool
	}{
		{name: "429", answer: answering(http.StatusTooManyRequests, nil), wantOpen: true},
		{name: "500", answer: answering(http.StatusInternalServerError, nil), wantOpen: true},
		{name: "transport error", answer: answering(0, errors.New("connection reset")), wantOpen: true},
		{name: "404", answer: answering(http.StatusNotFound, nil), wantOpen: false},
		{name: "403", answer: answering(http.StatusForbidden, nil), wantOpen: false},
		{name: "cancelled by the caller", answer: answering(0, context.Canceled), wantOpen: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := breakerAfterFive(t, c.answer)

			if open := errors.Is(err, egress.ErrCircuitOpen); open != c.wantOpen {
				t.Fatalf("after five %s answers the sixth call got %v, want the circuit open = %v", c.name, err, c.wantOpen)
			}
		})
	}
}

func TestBreakerTransport_ProbesAfterTheOpenPeriodAndClosesOnSuccess(t *testing.T) {
	var status atomic.Int64
	status.Store(http.StatusInternalServerError)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(int(status.Load())) }))
	t.Cleanup(srv.Close)
	now := clock.Now()
	client := &http.Client{Transport: egress.NewBreakerTransport("probe", http.DefaultTransport, func() time.Time { return now })}
	for range 5 {
		if err := getAndClose(t, client, srv.URL); err != nil {
			t.Fatalf("Get while closed: %v", err)
		}
	}
	status.Store(http.StatusOK)
	now = now.Add(time.Minute)

	if err := getAndClose(t, client, srv.URL); err != nil {
		t.Fatalf("probe after the open period: %v", err)
	}
	if err := getAndClose(t, client, srv.URL); err != nil {
		t.Fatalf("Get after recovery: %v", err)
	}
}

func TestNewClient_BreakerByClientStopsCallingAFailingService(t *testing.T) {
	var hits atomic.Int64
	srv := failingServer(t, http.StatusInternalServerError, &hits)
	client := egress.MustNewClient("probe", statedPolicy(egress.RetryNone, egress.BreakerByClient), nil)

	var last error
	for range 8 {
		last = getAndClose(t, client, srv.URL)
	}

	if !errors.Is(last, egress.ErrCircuitOpen) || hits.Load() >= 8 {
		t.Fatalf("last err = %v after %d hits, want the circuit open before the eighth call", last, hits.Load())
	}
}
