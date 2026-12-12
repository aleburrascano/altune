package egress_test

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/timingtest"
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
