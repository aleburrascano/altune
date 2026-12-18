package egress_test

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"altune/api/shared/errtest"
	"altune/api/shared/timingtest"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"
)

func chunkedServer(t *testing.T, size int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		flusher, _ := w.(http.Flusher)
		_, _ = io.WriteString(w, strings.Repeat("x", size/2))
		if flusher != nil {
			flusher.Flush()
		}
		_, _ = io.WriteString(w, strings.Repeat("x", size-size/2))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func readAll(t *testing.T, client *http.Client, target string) ([]byte, error) {
	t.Helper()
	resp, err := timingtest.GetVia(t, client, target)
	if err != nil {
		return nil, errtest.Surface(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	return body, errtest.Surface(err)
}

func cappedClient(t *testing.T, transport http.RoundTripper, bodyCap int64) *http.Client {
	t.Helper()
	client, err := egress.NewCappedClient("capped", testPolicy(time.Second), transport, bodyCap)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestNewCappedClient_FailsAStreamedBodyOverTheCap(t *testing.T) {
	srv := chunkedServer(t, 100)
	client := cappedClient(t, nil, 64)

	got, err := readAll(t, client, srv.URL)

	if !errors.Is(err, egress.ErrBodyTooLarge) {
		t.Fatalf("err = %v, want ErrBodyTooLarge", err)
	}
	if len(got) > 64 {
		t.Fatalf("read %d bytes, want at most the cap of 64", len(got))
	}
}

func TestNewCappedClient_PassesABodyAtTheCap(t *testing.T) {
	srv := chunkedServer(t, 64)
	client := cappedClient(t, nil, 64)

	got, err := readAll(t, client, srv.URL)

	if err != nil || len(got) != 64 {
		t.Fatalf("got %d bytes, err %v, want 64 bytes and no error", len(got), err)
	}
}

func TestNewCappedClient_RefusesAnAnnouncedLengthOverTheCap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, strings.Repeat("x", 100))
	}))
	t.Cleanup(srv.Close)
	client := cappedClient(t, nil, 64)

	_, err := readAll(t, client, srv.URL)

	if !errors.Is(err, egress.ErrBodyTooLarge) {
		t.Fatalf("err = %v, want ErrBodyTooLarge", err)
	}
}

func TestNewCappedClient_RefusesAnAnnouncedLengthOneByteOverTheCapBeforeReading(t *testing.T) {
	announced := func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, ContentLength: 65, Body: io.NopCloser(strings.NewReader(strings.Repeat("x", 65)))}, nil
	}
	client := cappedClient(t, stubbedRoundTrip(announced), 64)

	resp, err := timingtest.GetVia(t, client, "https://example.test/x")
	if err == nil {
		_ = resp.Body.Close()
	}

	if !errors.Is(err, egress.ErrBodyTooLarge) {
		t.Fatalf("err = %v, want ErrBodyTooLarge from the round trip, before any byte is read", err)
	}
}

func TestNewClient_WithoutABodyCapReadsTheWholeBody(t *testing.T) {
	srv := chunkedServer(t, 4096)
	client := egress.MustNewClient("plain", testPolicy(time.Second), nil)

	got, err := readAll(t, client, srv.URL)

	if err != nil || len(got) != 4096 {
		t.Fatalf("got %d bytes, err %v, want 4096 bytes and no error", len(got), err)
	}
}

func streamingBody(size int) stubbedRoundTrip {
	return func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, ContentLength: -1, Body: io.NopCloser(strings.NewReader(strings.Repeat("x", size)))}, nil
	}
}

func TestNewCappedClient_AnyStreamedBodyReadsAtMostTheCapAndFailsOnlyPastIt(t *testing.T) {
	rapid.Check(t, func(r *rapid.T) {
		bodyCap := rapid.Int64Range(1, 4096).Draw(r, "cap")
		size := rapid.IntRange(0, 8192).Draw(r, "size")
		client := cappedClient(t, streamingBody(size), bodyCap)

		got, err := readAll(t, client, "https://example.test/x")

		if int64(len(got)) > bodyCap {
			r.Fatalf("cap %d, body %d: read %d bytes", bodyCap, size, len(got))
		}
		if tooLarge := errors.Is(err, egress.ErrBodyTooLarge); tooLarge != (int64(size) > bodyCap) {
			r.Fatalf("cap %d, body %d: err = %v, want ErrBodyTooLarge only past the cap", bodyCap, size, err)
		}
	})
}

func TestNewCappedClient_RefusesANonPositiveBodyCap(t *testing.T) {
	for _, limit := range []int64{0, -1} {
		if client, err := egress.NewCappedClient("capped", testPolicy(time.Second), nil, limit); !errors.Is(err, egress.ErrBodyCapNotPositive) || client != nil {
			t.Fatalf("body cap %d = (%v, %v), want ErrBodyCapNotPositive and no client", limit, client, err)
		}
	}
}

func TestDoCapped_ReturnsAnErrorStatusWithItsBodyAndNoError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		_, _ = io.WriteString(w, "short and stout")
	}))
	t.Cleanup(srv.Close)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL, http.NoBody)
	if err != nil {
		t.Fatalf("NewRequestWithContext: %v", err)
	}

	status, body, err := egress.DoCapped(srv.Client(), req, 5)

	if err != nil || status != http.StatusTeapot || string(body) != "short" {
		t.Fatalf("status %d body %q err %v, want 418, the first 5 bytes and no error", status, body, err)
	}
}
