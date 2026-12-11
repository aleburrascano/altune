package egress_test

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"altune/api/shared/timingtest"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testPolicy(timeout time.Duration) egress.Policy {
	return egress.Policy{Timeout: timeout, Retry: egress.RetryNone, Breaker: egress.BreakerNone}
}

type retryingTransport struct{ http.RoundTripper }

func (retryingTransport) RetriesRequests() bool { return true }

func statedPolicy(retry egress.RetryMode, breaker egress.BreakerMode) egress.Policy {
	return egress.Policy{Timeout: 5 * time.Second, Retry: retry, Breaker: breaker}
}

func failingServer(t *testing.T, status int, hits *atomic.Int64) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(status)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestNewClient_RefusesRetryNoneOnATransportThatRetries(t *testing.T) {
	transport := retryingTransport{http.DefaultTransport}

	client, err := egress.NewClient("probe", statedPolicy(egress.RetryNone, egress.BreakerNone), transport)

	if !errors.Is(err, egress.ErrTransportRetries) || client != nil {
		t.Fatalf("NewClient = %v, %v, want nil and ErrTransportRetries", client, err)
	}
	if _, err := egress.NewCappedClient("probe", statedPolicy(egress.RetryNone, egress.BreakerNone), transport, 64); !errors.Is(err, egress.ErrTransportRetries) {
		t.Fatalf("NewCappedClient err = %v, want ErrTransportRetries", err)
	}
}

func TestNewClient_RetryByTransportKeepsATransportThatAlreadyRetries(t *testing.T) {
	transport := retryingTransport{http.DefaultTransport}

	client, err := egress.NewClient("probe", statedPolicy(egress.RetryByTransport, egress.BreakerNone), transport)

	if err != nil || client.Transport != transport {
		t.Fatalf("transport = %v, err = %v, want the given transport kept so attempts never multiply", client.Transport, err)
	}
}

func TestNewClient_RetryByTransportAddsTheRetryLayerWhenTheTransportHasNone(t *testing.T) {
	var hits atomic.Int64
	srv := failingServer(t, http.StatusServiceUnavailable, &hits)
	client := egress.MustNewClient("probe", statedPolicy(egress.RetryByTransport, egress.BreakerNone), nil)

	resp, err := timingtest.GetVia(t, client, srv.URL)

	if err == nil {
		_ = resp.Body.Close()
	}
	if got := hits.Load(); got < 2 {
		t.Fatalf("server saw %d requests of a GET answered 503, want the stated retry to send more than one", got)
	}
}

func TestNewClient_RetryNoneSendsOneAttempt(t *testing.T) {
	var hits atomic.Int64
	srv := failingServer(t, http.StatusServiceUnavailable, &hits)
	client := egress.MustNewClient("probe", statedPolicy(egress.RetryNone, egress.BreakerNone), nil)

	resp, err := timingtest.GetVia(t, client, srv.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	_ = resp.Body.Close()

	if got := hits.Load(); got != 1 {
		t.Fatalf("server saw %d requests, want 1", got)
	}
}

func TestNewClient_RefusesANonPositiveTimeout(t *testing.T) {
	for _, timeout := range []time.Duration{0, -time.Second} {
		if _, err := egress.NewClient("probe", testPolicy(timeout), nil); !errors.Is(err, egress.ErrClientTimeoutRequired) {
			t.Fatalf("timeout %v: err = %v, want ErrClientTimeoutRequired", timeout, err)
		}
	}
}

func TestNewClient_RefusesAnEmptyName(t *testing.T) {
	if _, err := egress.NewClient("", testPolicy(time.Second), nil); !errors.Is(err, egress.ErrClientNameRequired) {
		t.Fatalf("err = %v, want ErrClientNameRequired", err)
	}
	if _, err := egress.NewCappedClient("", testPolicy(time.Second), nil, 64); !errors.Is(err, egress.ErrClientNameRequired) {
		t.Fatalf("capped err = %v, want ErrClientNameRequired", err)
	}
}

func TestNewClient_NamesTheClientInItsError(t *testing.T) {
	_, err := egress.NewClient("jwks", egress.Policy{}, nil)

	if err == nil || !strings.Contains(err.Error(), "jwks") {
		t.Fatalf("err = %v, want it to name the client jwks", err)
	}
}

func TestNewClient_RefusesAPolicyThatLeavesAModeUnstated(t *testing.T) {
	cases := map[string]struct {
		policy egress.Policy
		want   error
	}{
		"no retry mode":          {egress.Policy{Timeout: time.Second, Breaker: egress.BreakerNone}, egress.ErrClientRetryRequired},
		"a retry mode past last": {egress.Policy{Timeout: time.Second, Retry: egress.RetryByTransport + 1, Breaker: egress.BreakerNone}, egress.ErrClientRetryRequired},
		"no breaker mode":        {egress.Policy{Timeout: time.Second, Retry: egress.RetryNone}, egress.ErrClientBreakerRequired},
		"a breaker mode past":    {egress.Policy{Timeout: time.Second, Retry: egress.RetryByTransport, Breaker: egress.BreakerByClient + 1}, egress.ErrClientBreakerRequired},
		"the zero policy":        {egress.Policy{}, egress.ErrClientTimeoutRequired},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if client, err := egress.NewClient("probe", tc.policy, nil); !errors.Is(err, tc.want) || client != nil {
				t.Fatalf("NewClient = %v, %v, want nil and %v", client, err, tc.want)
			}
			if client, err := egress.NewCappedClient("probe", tc.policy, nil, 64); !errors.Is(err, tc.want) || client != nil {
				t.Fatalf("NewCappedClient = %v, %v, want nil and %v", client, err, tc.want)
			}
		})
	}
}

func TestNewClient_AcceptsEveryStatedMode(t *testing.T) {
	for _, retry := range []egress.RetryMode{egress.RetryNone, egress.RetryByTransport} {
		for _, breaker := range []egress.BreakerMode{egress.BreakerNone, egress.BreakerByClient} {
			if _, err := egress.NewClient("probe", egress.Policy{Timeout: time.Second, Retry: retry, Breaker: breaker}, nil); err != nil {
				t.Fatalf("retry %d breaker %d: %v", retry, breaker, err)
			}
		}
	}
}

func TestMustNewClient_PanicsOnAnIncompletePolicy(t *testing.T) {
	timingtest.ExpectPanic(t, "MustNewClient(zero policy) did not panic", func() {
		egress.MustNewClient("probe", egress.Policy{}, nil)
	})
}

func TestNewClient_NilTransportKeepsTheNetHTTPDefault(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	t.Cleanup(srv.Close)
	client, err := egress.NewClient("probe", testPolicy(time.Second), nil)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	resp, err := timingtest.GetVia(t, client, srv.URL)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	_ = resp.Body.Close()

	if client.Timeout != time.Second || client.Transport != nil {
		t.Fatalf("timeout = %v, transport = %v, want 1s and nil", client.Timeout, client.Transport)
	}
}

func TestNewClient_UsesTheGivenTransport(t *testing.T) {
	errGiven := errors.New("given transport")
	given := roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, errGiven })
	client, err := egress.NewClient("probe", testPolicy(time.Second), given)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	resp, err := timingtest.GetVia(t, client, "http://example.invalid/")
	if err == nil {
		_ = resp.Body.Close()
	}

	if !errors.Is(err, errGiven) {
		t.Fatalf("err = %v, want the given transport's error", err)
	}
}

func TestDefaultTransport_IsTheNetHTTPDefault(t *testing.T) {
	if egress.DefaultTransport() != http.DefaultTransport {
		t.Fatal("DefaultTransport is not http.DefaultTransport")
	}
}

func TestNewTransport_CarriesEveryOptionAndNothingElse(t *testing.T) {
	o := egress.TransportOptions{
		DialTimeout:           10 * time.Second,
		TLSHandshakeTimeout:   11 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConns:          10,
		MaxIdleConnsPerHost:   9,
	}

	tr := egress.NewTransport(o)

	if tr.TLSHandshakeTimeout != o.TLSHandshakeTimeout || tr.ResponseHeaderTimeout != o.ResponseHeaderTimeout ||
		tr.IdleConnTimeout != o.IdleConnTimeout || tr.MaxIdleConns != o.MaxIdleConns || tr.MaxIdleConnsPerHost != o.MaxIdleConnsPerHost {
		t.Fatalf("transport fields = %+v, want the options %+v", tr, o)
	}
	if tr.DialContext == nil || tr.Proxy != nil || tr.ForceAttemptHTTP2 || tr.MaxConnsPerHost != 0 {
		t.Fatal("transport has a dialer and no proxy, no HTTP/2 upgrade and no per-host cap, like the literal it replaces")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
