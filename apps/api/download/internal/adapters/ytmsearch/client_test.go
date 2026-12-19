package ytmsearch_test

import (
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/core"
	"altune/api/platform/outbound"
	"altune/api/platform/outbound/outboundtest"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/alicebob/miniredis/v2"
	goredis "github.com/redis/go-redis/v9"
)

const songsFilter = "EgWKAQIIAWoMEA4QChADEAQQCRAF"

func isSourceUnavailable(err error) bool {
	var unavailable *core.SourceUnavailableError
	return errors.As(err, &unavailable)
}

type recordedRequest struct {
	path string
	body map[string]any
}

func decodeRequestBody(raw []byte) (map[string]any, error) {
	var body map[string]any
	if len(raw) == 0 {
		return body, nil
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, fmt.Errorf("unmarshal request body: %w", err)
	}
	return body, nil
}

func fixtureServer(t *testing.T, requests *[]recordedRequest) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		body, err := decodeRequestBody(raw)
		if err != nil {
			t.Errorf("decode the request body %q: %v", raw, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		*requests = append(*requests, recordedRequest{path: r.URL.Path, body: body})
		switch r.URL.Path {
		case "/youtubei/v1/next":
			_, _ = w.Write(fixture(t, "next_"+body["videoId"].(string)+".json"))
		case "/youtubei/v1/search":
			_, _ = w.Write(fixture(t, "search_lucki_2021_vibes.json"))
		case "/oembed":
			id := strings.TrimPrefix(r.URL.Query().Get("url"), "https://www.youtube.com/watch?v=")
			_, _ = w.Write(fixture(t, "oembed_"+id+".json"))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func clientFor(srv *httptest.Server, timeout time.Duration) *ytmsearch.Client {
	client, err := ytmsearch.New(ytmsearch.Config{HTTP: &http.Client{}, MusicURL: srv.URL, OEmbedURL: srv.URL + "/oembed", Timeout: timeout})
	if err != nil {
		panic(fmt.Sprintf("clientFor: a valid test config was refused: %v", err))
	}
	return client
}

func TestNewYtmSearch_RefusesWithoutAnHTTPClientOrATimeout(t *testing.T) {
	tests := map[string]struct {
		cfg  ytmsearch.Config
		want error
	}{
		"no HTTP client": {ytmsearch.Config{Timeout: time.Second}, ytmsearch.ErrHTTPRequired},
		"no timeout":     {ytmsearch.Config{HTTP: &http.Client{}}, ytmsearch.ErrTimeoutRequired},
		"negative":       {ytmsearch.Config{HTTP: &http.Client{}, Timeout: -time.Second}, ytmsearch.ErrTimeoutRequired},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			client, err := ytmsearch.New(tt.cfg)
			if !errors.Is(err, tt.want) || client != nil {
				t.Errorf("NewYtmSearch = (%v, %v), want (nil, %v)", client, err, tt.want)
			}
		})
	}
}

func TestClientWatch_PostsTheWebRemixNextRequestAndParsesIt(t *testing.T) {
	var requests []recordedRequest
	client := clientFor(fixtureServer(t, &requests), time.Second)

	got, err := client.Watch(t.Context(), "u4GAeAYGAqE")
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}

	if got.Type != ytmsearch.VideoTypeOfficialVideo {
		t.Errorf("Type = %q, want OMV", got.Type)
	}
	if len(requests) != 1 || requests[0].path != "/youtubei/v1/next" {
		t.Fatalf("requests = %+v, want one POST to /youtubei/v1/next", requests)
	}
	clientCtx := requests[0].body["context"].(map[string]any)["client"].(map[string]any)
	if clientCtx["clientName"] != "WEB_REMIX" {
		t.Errorf("clientName = %v, want WEB_REMIX", clientCtx["clientName"])
	}
	if requests[0].body["videoId"] != "u4GAeAYGAqE" {
		t.Errorf("videoId = %v", requests[0].body["videoId"])
	}
}

func TestClientSearchSongs_PostsTheQueryWithTheSongsFilter(t *testing.T) {
	var requests []recordedRequest
	client := clientFor(fixtureServer(t, &requests), time.Second)

	songs, err := client.SearchSongs(t.Context(), "2021 Vibes LUCKI")
	if err != nil {
		t.Fatalf("SearchSongs: %v", err)
	}

	if len(songs) == 0 || songs[0].VideoID != "88oFlVnMEsc" {
		t.Fatalf("songs = %+v, want the clean master first", songs)
	}
	body := requests[0].body
	if body["query"] != "2021 Vibes LUCKI" || body["params"] != songsFilter {
		t.Errorf("body = %+v, want the query and the songs filter", body)
	}
}

func TestClientOEmbed_FetchesTheWatchURL(t *testing.T) {
	var requests []recordedRequest
	client := clientFor(fixtureServer(t, &requests), time.Second)

	got, err := client.OEmbed(t.Context(), "XDC3uH1FSgw")
	if err != nil {
		t.Fatalf("OEmbed: %v", err)
	}

	if got.Author != "slayr - Topic" {
		t.Errorf("Author = %q", got.Author)
	}
}

func TestClient_NonOKStatusIsAnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	client := clientFor(srv, time.Second)

	if _, err := client.Watch(t.Context(), "XDC3uH1FSgw"); err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("err = %v, want a 429 error", err)
	}
	if _, err := client.OEmbed(t.Context(), "XDC3uH1FSgw"); err == nil {
		t.Fatal("want an oembed status error")
	}
}

func TestClient_TimeoutBoundsAHungEndpoint(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	client := clientFor(srv, 30*time.Millisecond)

	start := clock.Now()
	_, err := client.SearchSongs(t.Context(), "anything")

	if err == nil {
		t.Fatal("want a timeout error")
	}
	if elapsed := clock.Now().Sub(start); elapsed > 2*time.Second {
		t.Fatalf("took %v, the timeout did not bound the call", elapsed)
	}
}

func TestClient_AnOutageIsAnUnavailableYtmsearch(t *testing.T) {
	statusServer := func(status int) *httptest.Server {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
		t.Cleanup(srv.Close)
		return srv
	}
	refused := httptest.NewServer(http.NotFoundHandler())
	refused.Close()
	hung := make(chan struct{})
	hangingServer := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) { <-hung }))
	t.Cleanup(hangingServer.Close)
	t.Cleanup(func() { close(hung) })
	unparsable := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("not json")) }))
	t.Cleanup(unparsable.Close)

	cases := []struct {
		name    string
		srv     *httptest.Server
		timeout time.Duration
	}{
		{"429", statusServer(http.StatusTooManyRequests), time.Second},
		{"503", statusServer(http.StatusServiceUnavailable), time.Second},
		{"500", statusServer(http.StatusInternalServerError), time.Second},
		{"502", statusServer(http.StatusBadGateway), time.Second},
		{"400", statusServer(http.StatusBadRequest), time.Second},
		{"404", statusServer(http.StatusNotFound), time.Second},
		{"refused connection", refused, time.Second},
		{"the client's own timeout", hangingServer, 30 * time.Millisecond},
		{"an unparsable body", unparsable, time.Second},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			client := clientFor(tc.srv, tc.timeout)

			_, searchErr := client.SearchSongs(t.Context(), "anything")
			_, watchErr := client.Watch(t.Context(), "XDC3uH1FSgw")

			for name, err := range map[string]error{"SearchSongs": searchErr, "Watch": watchErr} {
				var outage *core.SourceUnavailableError
				if !errors.As(err, &outage) || outage.Source != core.SourceName("ytmsearch") {
					t.Errorf("%s err = %v, want ytmsearch named as the unavailable source", name, err)
				}
				if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
					t.Errorf("%s err = %v, must not read as a cancellation", name, err)
				}
			}
		})
	}
}

func TestClient_ACancelledCallerIsNotAnOutage(t *testing.T) {
	hung := make(chan struct{})
	arrived := make(chan struct{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		select {
		case arrived <- struct{}{}:
		default:
		}
		<-hung
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(hung) })
	client := clientFor(srv, time.Minute)
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	go func() {
		select {
		case <-arrived:
			cancel()
		case <-ctx.Done():
		}
	}()

	_, searchErr := client.SearchSongs(ctx, "anything")
	_, watchErr := client.Watch(ctx, "XDC3uH1FSgw")

	for name, err := range map[string]error{"SearchSongs": searchErr, "Watch": watchErr} {
		if !errors.Is(err, context.Canceled) || isSourceUnavailable(err) {
			t.Errorf("%s err = %v, want the caller's cancellation, not an outage", name, err)
		}
	}
}

func TestClient_AnOutageNamesYtmsearchAsTheUnavailableSource(t *testing.T) {
	for _, status := range []int{http.StatusInternalServerError, http.StatusBadGateway, http.StatusNotFound} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
		t.Cleanup(srv.Close)
		client := clientFor(srv, time.Second)

		_, searchErr := client.SearchSongs(t.Context(), "anything")
		_, watchErr := client.Watch(t.Context(), "XDC3uH1FSgw")

		for name, err := range map[string]error{"SearchSongs": searchErr, "Watch": watchErr} {
			var unavailable *core.SourceUnavailableError
			if !errors.As(err, &unavailable) || unavailable.Source != core.SourceName("ytmsearch") {
				t.Errorf("status %d: %s err = %v, want SourceUnavailableError{Source: ytmsearch}", status, name, err)
			}
		}
	}
}

func TestClient_ACallerDeadlineIsNotAnOutage(t *testing.T) {
	hung := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) { <-hung }))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(hung) })
	client := clientFor(srv, time.Minute)

	for name, call := range map[string]func(context.Context) error{
		"SearchSongs": func(ctx context.Context) error {
			_, err := client.SearchSongs(ctx, "anything")
			return errtest.Surface(err)
		},
		"Watch": func(ctx context.Context) error {
			_, err := client.Watch(ctx, "XDC3uH1FSgw")
			return errtest.Surface(err)
		},
	} {
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
		err := call(ctx)
		cancel()
		if !errors.Is(err, context.DeadlineExceeded) || isSourceUnavailable(err) {
			t.Errorf("%s err = %v, want the caller's deadline, not an outage", name, err)
		}
	}
}

func TestClient_AnAlreadyCancelledCallerIsNotAnOutageEvenWhenTheServerIsDown(t *testing.T) {
	refused := httptest.NewServer(http.NotFoundHandler())
	refused.Close()
	client := clientFor(refused, time.Second)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, searchErr := client.SearchSongs(ctx, "anything")
	_, watchErr := client.Watch(ctx, "XDC3uH1FSgw")

	for name, err := range map[string]error{"SearchSongs": searchErr, "Watch": watchErr} {
		if !errors.Is(err, context.Canceled) || isSourceUnavailable(err) {
			t.Errorf("%s err = %v, want the caller's cancellation, not an outage", name, err)
		}
	}
}

func TestClient_AConnectionDroppedMidResponseIsSourceUnavailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100000")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"contents":`))
		w.(http.Flusher).Flush()
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_ = conn.Close()
		}
	}))
	t.Cleanup(srv.Close)
	client := clientFor(srv, time.Second)

	_, searchErr := client.SearchSongs(t.Context(), "anything")
	_, watchErr := client.Watch(t.Context(), "XDC3uH1FSgw")

	for name, err := range map[string]error{"SearchSongs": searchErr, "Watch": watchErr} {
		if !isSourceUnavailable(err) || errors.Is(err, context.Canceled) {
			t.Errorf("%s err = %v, want source unavailable", name, err)
		}
	}
}

type hungTransport struct{}

func (hungTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	<-r.Context().Done()
	return nil, r.Context().Err()
}

func TestClient_AHungCallEndsAtItsOwnTimeoutAndSaysSo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const timeout = 30 * time.Second
		client, err := ytmsearch.New(ytmsearch.Config{HTTP: &http.Client{Transport: hungTransport{}}, Timeout: timeout})
		if err != nil {
			t.Fatalf("build the client: %v", err)
		}
		calls := map[string]func() error{
			"SearchSongs": func() error { _, err := client.SearchSongs(t.Context(), "anything"); return errtest.Surface(err) },
			"Watch":       func() error { _, err := client.Watch(t.Context(), "XDC3uH1FSgw"); return errtest.Surface(err) },
		}
		for name, call := range calls {
			start := clock.Now()
			err := call()
			if err == nil || !strings.Contains(err.Error(), "timed out after 30s") {
				t.Errorf("%s err = %v, want it to say it timed out after 30s", name, err)
			}
			if took := clock.Now().Sub(start); took != timeout {
				t.Errorf("%s took %v, want exactly the client's own timeout of %v", name, took, timeout)
			}
		}
	})
}

func TestClient_WaitsForASharedBudgetSlotBeyondTheTimeout(t *testing.T) {
	const interval, timeout = 300 * time.Millisecond, 50 * time.Millisecond
	const budgetKey = "ytminnertube:budget"
	redisServer := miniredis.RunT(t)
	redisClient := goredis.NewClient(&goredis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = redisClient.Close() })
	budget, err := outbound.NewYouTubeMusicBudget(redisClient, outbound.YouTubeMusicBudgetSettings{MinInterval: interval, Cooldown: time.Minute}, clock.Now, clock.Sleep)
	if err != nil {
		t.Fatal(err)
	}
	if err := budget.Wait(t.Context()); err != nil {
		t.Fatal(err)
	}
	slotBefore := budgetSlot(t, redisServer, budgetKey)

	var requests []recordedRequest
	srv := fixtureServer(t, &requests)
	client, err := ytmsearch.New(ytmsearch.Config{
		HTTP:      &http.Client{Transport: budget.Transport(outbound.DefaultTransport())},
		MusicURL:  srv.URL,
		OEmbedURL: srv.URL + "/oembed",
		Timeout:   timeout,
	})
	if err != nil {
		t.Fatalf("build the client: %v", err)
	}

	_, err = client.SearchSongs(t.Context(), "waits for the shared budget")
	if errors.Is(err, outboundtest.ErrYouTubeMusicBudgetRefused) {
		t.Fatalf("slot %v out under a %v timeout was refused: %v", interval, timeout, err)
	}
	if err != nil {
		t.Fatalf("search err = %v, want the slot wait outside the %v request timeout", err, timeout)
	}
	if taken := budgetSlot(t, redisServer, budgetKey) - slotBefore; taken != interval.Milliseconds() {
		t.Fatalf("the search advanced the shared slot by %dms, want exactly one interval of %v", taken, interval)
	}
}

func budgetSlot(t *testing.T, server *miniredis.Miniredis, key string) int64 {
	t.Helper()
	raw, err := server.Get(key)
	if err != nil {
		t.Fatal(err)
	}
	slot, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return slot
}
