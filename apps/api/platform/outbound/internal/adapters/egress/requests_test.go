package egress_test

import (
	"altune/api/platform/outbound/internal/adapters/egress"
	"altune/api/platform/outbound/internal/adapters/pacing"
	"altune/api/platform/outbound/internal/adapters/retry"
	"altune/api/shared/clock"
	"altune/api/shared/correlation"
	"altune/api/shared/errtest"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"altune/api/shared/resilience"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestStatusError_NamesWhatTheStatusMeansSoACallerNeedNotReadTheNumber(t *testing.T) {
	cases := []struct {
		status        int
		rateLimited   bool
		serverFailure bool
	}{
		{http.StatusNotFound, false, false},
		{http.StatusTooManyRequests, true, false},
		{http.StatusInternalServerError, false, true},
		{http.StatusServiceUnavailable, false, true},
	}
	for _, tc := range cases {
		err := egress.StatusError{Status: tc.status}
		if err.RateLimited() != tc.rateLimited || err.ServerFailure() != tc.serverFailure {
			t.Errorf("status %d: RateLimited=%v ServerFailure=%v, want %v and %v",
				tc.status, err.RateLimited(), err.ServerFailure(), tc.rateLimited, tc.serverFailure)
		}
	}
}

func TestGetJSON_anUpstreamStatusIsNeverAnsweredAsOurs(t *testing.T) {
	for _, upstream := range []int{http.StatusUnauthorized, http.StatusNotFound, http.StatusTooManyRequests} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(upstream)
		}))
		var dst map[string]any
		err := egress.GetJSON(t.Context(), srv.Client(), srv.URL, &dst)
		srv.Close()

		rec := httptest.NewRecorder()
		httpserver.HandleServiceError(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/discovery/search", nil), err)

		if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), `"code":"internal"`) {
			t.Errorf("upstream %d answered %d %s, want our own 500 internal", upstream, rec.Code, rec.Body.String())
		}
	}
}

func TestGetBytes_non200ReturnsStatusAndBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"detail":"slow down"}`))
	}))
	defer srv.Close()

	status, body, err := egress.GetBytes(t.Context(), srv.Client(), srv.URL)
	if err == nil {
		t.Fatal("expected an error on 429, got nil")
	}
	if status != http.StatusTooManyRequests {
		t.Errorf("status = %d, want 429 (callers branch on it)", status)
	}
	if !strings.Contains(string(body), "slow down") {
		t.Errorf("body = %q, want the 429 body returned for inspection", body)
	}
}

func TestGetBytes_transportErrorZeroStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	srv.Close()

	status, _, err := egress.GetBytes(t.Context(), http.DefaultClient, srv.URL)
	if err == nil {
		t.Fatal("expected a transport error against a closed server")
	}
	if status != 0 {
		t.Errorf("status = %d, want 0 on a transport error", status)
	}
}

func TestPostJSON_non200IsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	var dst map[string]any
	status, err := egress.PostJSON(t.Context(), srv.Client(), srv.URL, []byte(`{}`), &dst)
	if err == nil || !strings.Contains(err.Error(), "http status 500") {
		t.Fatalf("err = %v, want an http status 500 error", err)
	}
	if status != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500 (callers branch on it)", status)
	}
}

func TestPostJSON_forwardsBodyAndDecodes(t *testing.T) {
	var posted string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		posted = string(b)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	var dst struct {
		OK bool `json:"ok"`
	}
	status, err := egress.PostJSON(t.Context(), srv.Client(), srv.URL, []byte(`{"q":1}`), &dst)
	if err != nil {
		t.Fatalf("PostJSON: %v", err)
	}
	if status != http.StatusOK {
		t.Errorf("status = %d, want 200", status)
	}
	if posted != `{"q":1}` {
		t.Errorf("posted body = %q, want the payload forwarded", posted)
	}
	if !dst.OK {
		t.Error("want the response decoded into dst")
	}
}

func TestPostBytesCapped_non200ReturnsStatusAndBodyWithoutError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"detail":"boom"}`))
	}))
	defer srv.Close()

	status, body, err := egress.PostBytesCapped(t.Context(), srv.Client(), srv.URL, strings.NewReader("q"), 1<<20)
	if err != nil {
		t.Fatalf("PostBytesCapped must not gate on status (callers branch on it): %v", err)
	}
	if status != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", status)
	}
	if !strings.Contains(string(body), "boom") {
		t.Errorf("body = %q, want the 500 body returned for inspection", body)
	}
}

func TestPostBytesCappedOK_non200IsStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	status, _, err := egress.PostBytesCappedOK(t.Context(), srv.Client(), srv.URL, strings.NewReader("q"), 1<<20)
	want := "http status 502 from " + strings.TrimPrefix(srv.URL, "http://")
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want exactly %q", err, want)
	}
	if status != http.StatusBadGateway {
		t.Errorf("status = %d, want 502", status)
	}
}

func TestPostBytesCappedOK_200ReturnsBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`ok`))
	}))
	defer srv.Close()

	status, body, err := egress.PostBytesCappedOK(t.Context(), srv.Client(), srv.URL, nil, 1<<20)
	if err != nil {
		t.Fatalf("PostBytesCappedOK: %v", err)
	}
	if status != http.StatusOK || string(body) != "ok" {
		t.Errorf("status, body = %d, %q, want 200, %q", status, body, "ok")
	}
}

func TestPostBytesCappedOK_transportErrorHasZeroStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	srv.Close()

	status, _, err := egress.PostBytesCappedOK(t.Context(), http.DefaultClient, srv.URL, nil, 1<<20)
	if err == nil || strings.Contains(err.Error(), "http status") {
		t.Fatalf("err = %v, want the transport error, not a status error", err)
	}
	if status != 0 {
		t.Errorf("status = %d, want 0 when no response arrived", status)
	}
}

const providerKeyInQuery = "0123456789abcdeflastfmkey"

func closedMidRequestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			t.Errorf("Hijack: %v", err)
			return
		}
		_ = conn.Close()
	}))
}

func requestHelpers() map[string]func(context.Context, *http.Client, string) error {
	return map[string]func(context.Context, *http.Client, string) error{
		"GetJSON": func(ctx context.Context, c *http.Client, u string) error {
			var dst map[string]any
			return egress.GetJSON(ctx, c, u, &dst)
		},
		"GetBytes": func(ctx context.Context, c *http.Client, u string) error {
			_, _, err := egress.GetBytes(ctx, c, u)
			return errtest.Surface(err)
		},
		"PostJSON": func(ctx context.Context, c *http.Client, u string) error {
			var dst map[string]any
			_, err := egress.PostJSON(ctx, c, u, []byte(`{}`), &dst)
			return errtest.Surface(err)
		},
		"PostBytesCapped": func(ctx context.Context, c *http.Client, u string) error {
			_, _, err := egress.PostBytesCapped(ctx, c, u, strings.NewReader("q"), 1<<20)
			return errtest.Surface(err)
		},
	}
}

func TestRequestHelpers_TransportErrorDropsQueryCredential(t *testing.T) {
	srv := closedMidRequestServer(t)
	defer srv.Close()
	target := srv.URL + "/2.0/?method=artist.getinfo&api_key=" + providerKeyInQuery

	for name, call := range requestHelpers() {
		t.Run(name, func(t *testing.T) {
			err := call(t.Context(), srv.Client(), target)
			if err == nil {
				t.Fatal("expected a transport error when the connection closes mid-request")
			}
			if strings.Contains(err.Error(), providerKeyInQuery) {
				t.Errorf("provider key survived in the error text: %v", err)
			}
			if !strings.Contains(err.Error(), "/2.0/") {
				t.Errorf("host and path must survive for diagnosis: %v", err)
			}
		})
	}
}

func TestWithHeader_emptyValueNotSet(t *testing.T) {
	var gotUA string
	var uaPresent bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, uaPresent = r.Header["X-Custom"]
		gotUA = r.Header.Get("X-Other")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	var dst map[string]any
	err := egress.GetJSON(t.Context(), srv.Client(), srv.URL, &dst,
		egress.WithHeader("X-Custom", ""),
		egress.WithHeader("X-Other", "set"))
	if err != nil {
		t.Fatalf("GetJSON: %v", err)
	}
	if uaPresent {
		t.Error("WithHeader with an empty value must not set the header")
	}
	if gotUA != "set" {
		t.Errorf("X-Other = %q, want %q", gotUA, "set")
	}
}

type recordingProvider struct {
	srv  *httptest.Server
	mu   sync.Mutex
	seen []http.Header
}

func newRecordingProvider(t *testing.T) *recordingProvider {
	t.Helper()
	p := &recordingProvider{}
	p.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		p.seen = append(p.seen, r.Header.Clone())
		first := len(p.seen) == 1
		p.mu.Unlock()
		if first {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(p.srv.Close)
	return p
}

func (p *recordingProvider) retryingClient(t *testing.T) *http.Client {
	t.Helper()
	noSleep := func(context.Context, time.Duration) error { return nil }
	pacer, err := pacing.New(clock.Now, noSleep)
	if err != nil {
		t.Fatal(err)
	}
	options := retry.SystemOptions()
	options.Sleep = noSleep
	transport, err := retry.New(p.srv.Client().Transport, pacer, options)
	if err != nil {
		t.Fatal(err)
	}
	return egress.MustNewClient("probe", egress.Policy{Timeout: time.Second, Retry: egress.RetryByTransport, Breaker: egress.BreakerNone}, transport)
}

func (p *recordingProvider) correlationHeadersSeen() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	var found []string
	for _, header := range p.seen {
		for name := range header {
			if strings.EqualFold(name, httpserver.CorrelationIDHeader) {
				found = append(found, name)
			}
		}
	}
	return found
}

func (p *recordingProvider) requestCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.seen)
}

func noError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func sendHead(t *testing.T, ctx context.Context, client *http.Client, url string) {
	t.Helper()
	head, err := egress.NewHeadRequest(ctx, url)
	noError(t, err)
	resp, err := egress.Send(client, head)
	noError(t, err)
	_ = resp.Body.Close()
}

func everyRequestHelper(ctx context.Context, client *http.Client, url string) map[string]func(t *testing.T) {
	var dst map[string]any
	return map[string]func(t *testing.T){
		"GetJSON through a retry": func(t *testing.T) { noError(t, egress.GetJSON(ctx, client, url, &dst)) },
		"GetBytes": func(t *testing.T) {
			_, _, err := egress.GetBytes(ctx, client, url)
			noError(t, err)
		},
		"GetText": func(t *testing.T) {
			_, err := egress.GetText(ctx, client, url, 64, "probe")
			noError(t, err)
		},
		"PostJSON": func(t *testing.T) {
			_, err := egress.PostJSON(ctx, client, url, []byte(`{}`), &dst)
			noError(t, err)
		},
		"PostBytesCapped": func(t *testing.T) {
			_, _, err := egress.PostBytesCapped(ctx, client, url, strings.NewReader("{}"), 64)
			noError(t, err)
		},
		"Send a HEAD": func(t *testing.T) { sendHead(t, ctx, client, url) },
	}
}

func TestRequests_NeverCarryTheCorrelationIdToAProvider(t *testing.T) {
	provider := newRecordingProvider(t)
	client := provider.retryingClient(t)
	ctx := resilience.MarkRetrySafe(logging.ContextWithCorrelationID(t.Context(), correlation.New()))
	calls := everyRequestHelper(ctx, client, provider.srv.URL)

	for name, call := range calls {
		t.Run(name, call)
	}

	if got := provider.requestCount(); got <= len(calls) {
		t.Fatalf("the provider saw %d requests, want more than %d, so the retried one is covered", got, len(calls))
	}
	if leaked := provider.correlationHeadersSeen(); len(leaked) > 0 {
		t.Errorf("the provider received %v", leaked)
	}
}

func postHelpers() map[string]func(context.Context, *http.Client, string) error {
	return map[string]func(context.Context, *http.Client, string) error{
		"PostJSON": func(ctx context.Context, client *http.Client, url string) error {
			var dst map[string]any
			_, err := egress.PostJSON(ctx, client, url, []byte(`{}`), &dst)
			return errtest.Surface(err)
		},
		"PostBytesCappedOK": func(ctx context.Context, client *http.Client, url string) error {
			_, _, err := egress.PostBytesCappedOK(ctx, client, url, strings.NewReader("{}"), 64)
			return errtest.Surface(err)
		},
	}
}

func TestPostHelpers_SendAPostOnceUnlessTheCallerMarksItSafeToRetry(t *testing.T) {
	for name, post := range postHelpers() {
		t.Run(name, func(t *testing.T) {
			unmarked := newRecordingProvider(t)
			marked := newRecordingProvider(t)

			unmarkedErr := post(t.Context(), unmarked.retryingClient(t), unmarked.srv.URL)
			markedErr := post(resilience.MarkRetrySafe(t.Context()), marked.retryingClient(t), marked.srv.URL)

			if unmarkedErr == nil || unmarked.requestCount() != 1 {
				t.Errorf("unmarked POST: err %v after %d requests, want the 503 back after one request", unmarkedErr, unmarked.requestCount())
			}
			if markedErr != nil || marked.requestCount() != 2 {
				t.Errorf("marked POST: err %v after %d requests, want success on the retry", markedErr, marked.requestCount())
			}
		})
	}
}

func oversizedJSONServer(t *testing.T) *httptest.Server {
	t.Helper()
	payload := `{"blob":"` + strings.Repeat("x", int(egress.BodyCap)+1024) + `"}`
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
}

func TestGetJSONWithStatus_okDecodesAndReturnsStatus(t *testing.T) {
	var gotHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Test")
		_, _ = w.Write([]byte(`{"k":"v"}`))
	}))
	defer srv.Close()

	var dst map[string]string
	status, err := egress.GetJSONWithStatus(t.Context(), srv.Client(), srv.URL, &dst, egress.WithHeader("X-Test", "yes"))
	if err != nil {
		t.Fatalf("GetJSONWithStatus: %v", err)
	}
	if status != http.StatusOK {
		t.Errorf("status = %d, want 200", status)
	}
	if dst["k"] != "v" {
		t.Errorf("dst = %v, want k=v decoded", dst)
	}
	if gotHeader != "yes" {
		t.Errorf("X-Test = %q, want the ReqOption applied", gotHeader)
	}
}

func TestGetJSONWithStatus_non200ReturnsStatusAndError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	var dst map[string]any
	status, err := egress.GetJSONWithStatus(t.Context(), srv.Client(), srv.URL, &dst)
	want := "http status 401 from " + strings.TrimPrefix(srv.URL, "http://")
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
	if status != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401 (auth-retry callers branch on it)", status)
	}
}

func TestGetJSONWithStatus_malformedBodyReturns200AndError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html>not json</html>`))
	}))
	defer srv.Close()

	var dst map[string]any
	status, err := egress.GetJSONWithStatus(t.Context(), srv.Client(), srv.URL, &dst)
	if err == nil {
		t.Fatal("expected a decode error, got nil")
	}
	if status != http.StatusOK {
		t.Errorf("status = %d, want 200 (decode failure is not a status failure)", status)
	}
}

func TestGetJSONWithStatus_transportErrorReturnsZeroStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	client := srv.Client()
	u := srv.URL
	srv.Close()

	var dst map[string]any
	status, err := egress.GetJSONWithStatus(t.Context(), client, u, &dst)
	if err == nil {
		t.Fatal("expected a transport error against a closed server, got nil")
	}
	if status != 0 {
		t.Errorf("status = %d, want 0 when no response arrived", status)
	}
}

func TestPostJSON_oversizedBodyIsRejected(t *testing.T) {
	srv := oversizedJSONServer(t)
	defer srv.Close()

	var dst struct {
		Blob string `json:"blob"`
	}
	status, err := egress.PostJSON(t.Context(), srv.Client(), srv.URL, []byte(`{}`), &dst)
	if err == nil {
		t.Fatalf("PostJSON decoded a %d-byte blob past the %d-byte cap; want the body capped and decode rejected", len(dst.Blob), egress.BodyCap)
	}
	if status != http.StatusOK {
		t.Errorf("status = %d, want 200 (the cap is a body failure, not a status one)", status)
	}
	if len(dst.Blob) > int(egress.BodyCap) {
		t.Errorf("len(dst.Blob) = %d, want nothing beyond the %d-byte cap buffered", len(dst.Blob), egress.BodyCap)
	}
}

func TestGetJSON_malformedBodyIsMarkedBadPayload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`<html>not json</html>`))
	}))
	defer srv.Close()

	var dst map[string]any
	err := egress.GetJSON(t.Context(), srv.Client(), srv.URL, &dst)
	marker, ok := err.(interface{ BadPayload() bool })
	if !ok || !marker.BadPayload() {
		t.Fatalf("err = %v, want a bad payload error", err)
	}
}

func TestGetJSON_bare403IsNotMarkedPersistent(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	var dst map[string]any
	err := egress.GetJSON(t.Context(), srv.Client(), srv.URL, &dst)
	if _, marked := err.(interface{ PersistentAuthFailure() bool }); err == nil || marked {
		t.Fatalf("err = %v, want a plain 403 without the persistent marker", err)
	}
}

func TestGetText_200ReturnsBodyAndSendsUserAgent(t *testing.T) {
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte("hello"))
	}))
	defer srv.Close()

	got, err := egress.GetText(t.Context(), srv.Client(), srv.URL, 1024, "test-agent/1")
	if err != nil || got != "hello" {
		t.Fatalf("got %q, %v; want hello, nil", got, err)
	}
	if gotUA != "test-agent/1" {
		t.Fatalf("User-Agent = %q, want test-agent/1", gotUA)
	}
}

func TestGetText_503ReturnsStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	_, err := egress.GetText(t.Context(), srv.Client(), srv.URL+"/page?key=secret-key", 1024, "ua")

	var status egress.StatusError
	if !errors.As(err, &status) || status.Status != http.StatusServiceUnavailable || !status.ServerFailure() {
		t.Fatalf("err = %v, want a StatusError for 503 so a caller can read what it means", err)
	}
	if strings.Contains(err.Error(), "secret-key") || !strings.Contains(err.Error(), "/page") {
		t.Fatalf("err = %q, want the path named and the query left out", err)
	}
}

func TestGetText_emptyBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()

	got, err := egress.GetText(t.Context(), srv.Client(), srv.URL, 1024, "ua")
	if err != nil || got != "" {
		t.Fatalf("got %q, %v; want empty, nil", got, err)
	}
}

func TestNewHeadRequest_setsMethodAndOptions(t *testing.T) {
	req, err := egress.NewHeadRequest(t.Context(), "https://example.test/x", egress.WithHeader("Accept", "image/*"))
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != http.MethodHead {
		t.Fatalf("method = %s, want HEAD", req.Method)
	}
	if got := req.Header.Get("Accept"); got != "image/*" {
		t.Fatalf("Accept = %q, want image/*", got)
	}
}

const readCap = 10

func cappedReads() map[string]func(context.Context, *http.Client, string) ([]byte, error) {
	return map[string]func(context.Context, *http.Client, string) ([]byte, error){
		"DoCapped": func(ctx context.Context, c *http.Client, u string) ([]byte, error) {
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, http.NoBody)
			if err != nil {
				return nil, errtest.Surface(err)
			}
			_, body, err := egress.DoCapped(c, req, readCap)
			return body, errtest.Surface(err)
		},
		"GetBytesCapped": func(ctx context.Context, c *http.Client, u string) ([]byte, error) {
			_, body, err := egress.GetBytesCapped(ctx, c, u, readCap)
			return body, errtest.Surface(err)
		},
		"PostBytesCapped": func(ctx context.Context, c *http.Client, u string) ([]byte, error) {
			_, body, err := egress.PostBytesCapped(ctx, c, u, strings.NewReader("q"), readCap)
			return body, errtest.Surface(err)
		},
		"PostBytesCappedOK": func(ctx context.Context, c *http.Client, u string) ([]byte, error) {
			_, body, err := egress.PostBytesCappedOK(ctx, c, u, strings.NewReader("q"), readCap)
			return body, errtest.Surface(err)
		},
		"GetText": func(ctx context.Context, c *http.Client, u string) ([]byte, error) {
			text, err := egress.GetText(ctx, c, u, readCap, "ua")
			return []byte(text), errtest.Surface(err)
		},
	}
}

func answering200(t *testing.T, size int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", size)))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestCappedReads_GiveABodyOfExactlyTheCapWhole(t *testing.T) {
	srv := answering200(t, readCap)
	for name, read := range cappedReads() {
		body, err := read(t.Context(), srv.Client(), srv.URL)

		if err != nil || len(body) != readCap {
			t.Errorf("%s: len(body) = %d, err = %v; want the whole %d bytes and no error", name, len(body), err, readCap)
		}
	}
}

func TestCappedReads_FailWithBodyTooLargeOneByteOverTheCapAndGiveNoBody(t *testing.T) {
	srv := answering200(t, readCap+1)
	for name, read := range cappedReads() {
		body, err := read(t.Context(), srv.Client(), srv.URL)

		if !errors.Is(err, egress.ErrBodyTooLarge) {
			t.Errorf("%s: err = %v, want ErrBodyTooLarge instead of a body cut at the cap", name, err)
		}
		if len(body) != 0 {
			t.Errorf("%s: gave %d bytes of a body past its cap, want none", name, len(body))
		}
	}
}

func TestGetJSON_ABodyPastTheCapIsTooLargeNotMalformed(t *testing.T) {
	srv := oversizedJSONServer(t)
	defer srv.Close()
	var dst struct {
		Blob string `json:"blob"`
	}

	err := egress.GetJSON(t.Context(), srv.Client(), srv.URL, &dst)

	if !errors.Is(err, egress.ErrBodyTooLarge) {
		t.Fatalf("err = %v, want ErrBodyTooLarge", err)
	}
}

func TestGetBytesPrefix_GivesTheStartOfALongerBodyWithoutAnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("0123456789abcdef"))
	}))
	defer srv.Close()

	status, body, err := egress.GetBytesPrefix(t.Context(), srv.Client(), srv.URL, readCap)

	if err != nil || status != http.StatusOK || string(body) != "0123456789" {
		t.Fatalf("GetBytesPrefix = (%d, %q, %v), want (200, %q, nil)", status, body, err, "0123456789")
	}
}

func TestGetBytesPrefix_AnswersAFailedStatusAsAStatusError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte("slow down"))
	}))
	defer srv.Close()

	status, body, err := egress.GetBytesPrefix(t.Context(), srv.Client(), srv.URL, readCap)

	var statusErr egress.StatusError
	if !errors.As(err, &statusErr) || status != http.StatusTooManyRequests || string(body) != "slow down" {
		t.Fatalf("GetBytesPrefix = (%d, %q, %v), want 429 with its body and a StatusError", status, body, err)
	}
}

func TestCappedReads_StopAnEndlessBodyAtTheCapInsteadOfReadingItAll(t *testing.T) {
	chunk := []byte(strings.Repeat("a", 4096))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for r.Context().Err() == nil {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	t.Cleanup(srv.Close)
	for name, read := range cappedReads() {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)

		_, err := read(ctx, srv.Client(), srv.URL)
		cancel()

		if !errors.Is(err, egress.ErrBodyTooLarge) {
			t.Errorf("%s: err = %v, want ErrBodyTooLarge before the deadline", name, err)
		}
	}
}

func TestGetText_ABodyPastTheCapNamesThePathOnceAndNotTheQuery(t *testing.T) {
	srv := answering200(t, readCap+1)

	_, err := egress.GetText(t.Context(), srv.Client(), srv.URL+"/page?key=secret-key", readCap, "ua")

	if !errors.Is(err, egress.ErrBodyTooLarge) || strings.Count(err.Error(), "/page") != 1 || strings.Contains(err.Error(), "secret-key") {
		t.Fatalf("err = %v, want ErrBodyTooLarge naming /page once and no query", err)
	}
}
