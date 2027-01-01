package contracttest_test

import (
	"altune/api/search/internal/contracttest"
	"altune/api/shared/timingtest"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewClient_RewritesHostKeepsPath(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
	}))
	defer srv.Close()

	resp, err := timingtest.GetVia(t, contracttest.NewClient(srv.URL), "https://theaudiodb.com/x")
	if err != nil || resp == nil {
		t.Fatalf("Get: resp %v, err %v", resp, err)
	}
	_ = resp.Body.Close()
	if gotPath != "/x" {
		t.Errorf("server saw path %q, want /x", gotPath)
	}
}

func TestCancelMidRequestServer_CancelsContextOnRequest(t *testing.T) {
	srv, ctx := contracttest.CancelMidRequestServer(t)
	if ctx.Err() != nil {
		t.Fatal("context cancelled before any request")
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, http.NoBody)
	resp, err := http.DefaultClient.Do(req)
	if err == nil {
		_ = resp.Body.Close()
		t.Fatal("expected the request to fail once cancelled")
	}
	select {
	case <-ctx.Done():
	case <-time.After(time.Second):
		t.Fatal("context not cancelled after request reached the server")
	}
}
