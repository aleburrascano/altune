package timingtest_test

import (
	"altune/go-api/internal/shared/timingtest"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGet_ReturnsTheServersAnswer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "pong") }))
	t.Cleanup(srv.Close)

	resp, err := timingtest.Get(t, srv.URL)
	if err != nil {
		t.Fatalf("Get = %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)

	if string(body) != "pong" {
		t.Fatalf("body = %q, want pong", body)
	}
}

func TestGetVia_UsesTheClientItIsGivenAndWrapsItsFailure(t *testing.T) {
	boom := errors.New("transport refused")
	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, boom })}

	resp, err := timingtest.GetVia(t, client, "http://example.invalid/x")
	if resp != nil {
		_ = resp.Body.Close()
	}

	if !errors.Is(err, boom) {
		t.Fatalf("GetVia = %v, want it to wrap the transport's error", err)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
