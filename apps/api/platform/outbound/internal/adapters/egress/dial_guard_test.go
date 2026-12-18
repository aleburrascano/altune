package egress_test

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"altune/api/shared/timingtest"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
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
