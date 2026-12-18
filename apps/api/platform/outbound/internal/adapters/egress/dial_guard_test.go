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
)

func liveTransport(t *testing.T) http.RoundTripper {
	t.Helper()
	rt, err := egress.NewLiveTransport(func(string) {})
	if err != nil {
		t.Fatal(err)
	}
	return rt
}

func TestNewLiveTransport_RefusesToDialALoopbackUpstreamAndRecordsEachRetry(t *testing.T) {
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
	if len(retried) != 2 || retried[0] != "127.0.0.1" {
		t.Errorf("retry recorder saw %v, want the two retries of the refused dial", retried)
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

type loopbackThenGuard struct {
	guarded http.RoundTripper
}

func (l loopbackThenGuard) RoundTrip(req *http.Request) (*http.Response, error) {
	if strings.HasPrefix(req.URL.Host, "127.0.0.1:") {
		return http.DefaultTransport.RoundTrip(req)
	}
	return l.guarded.RoundTrip(req)
}

func TestRefuseNonPublicDial_RefusesARedirectToTheMetadataAddress(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
	}))
	defer upstream.Close()
	client := &http.Client{Transport: loopbackThenGuard{guarded: liveTransport(t)}}

	resp, err := timingtest.GetVia(t, client, upstream.URL)
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("the redirect to the metadata address was followed")
	}
	if !errors.Is(err, egress.ErrNonPublicAddr) {
		t.Errorf("error = %v, want the non-public address refusal", err)
	}
}
