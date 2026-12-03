package handler_test

import (
	"altune/go-api/internal/platform/monitoring/internal/adapters/handler"
	"altune/go-api/internal/platform/monitoring/internal/service"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/errtest"
	"altune/go-api/internal/shared/events"
	"altune/go-api/internal/shared/events/eventstest"
	"altune/go-api/internal/shared/httpserver"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/logging"
	"altune/go-api/internal/shared/requestuser"
	"altune/go-api/internal/shared/timingtest"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	streamWait       = 5 * time.Second
	eventFeedCeiling = 16
	keepaliveFrame   = ": keepalive\n\n"
)

var observeStreamPaths = []string{"/events/stream", "/logs/stream"}

type streamFixture struct {
	tap  *service.EventTap
	ring *logging.RingBuffer
	deps handler.Deps
}

func newStreamFixture(t *testing.T) streamFixture {
	t.Helper()
	ring := logging.CaptureRing(t, "error")
	tap := service.MustNewEventTap(events.NewInProcessBus(t.Context(), clock.Now, filepath.Join(t.TempDir(), "event-id-floor")), clock.Now)
	feed := service.NewEventFeed()
	ctx, stopFeed := context.WithCancel(t.Context())
	feed.Start(ctx, tap)
	t.Cleanup(func() {
		stopFeed()
		feed.Shutdown(timingtest.CleanupContext(t))
	})
	return streamFixture{tap: tap, ring: ring, deps: handler.Deps{Events: feed, Logs: ring}}
}

func streamRouter(deps handler.Deps, middlewares ...func(http.Handler) http.Handler) *chi.Mux {
	return routerFor(observe(deps), middlewares...)
}

func boundedRouter(deps handler.Deps, bounds handler.StreamBounds, middlewares ...func(http.Handler) http.Handler) *chi.Mux {
	return routerFor(observe(withStreams(deps, bounds)), middlewares...)
}

func routerFor(h *handler.Handler, middlewares ...func(http.Handler) http.Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(middlewares...)
	h.Register(r)
	return r
}

func shortBounds(change func(*handler.StreamBounds)) handler.StreamBounds {
	bounds := handler.DefaultStreamBounds()
	change(&bounds)
	return bounds
}

type sseConn struct {
	cancel context.CancelFunc
	header http.Header
	lines  chan string
}

func (c *sseConn) close() { c.cancel() }

func (c *sseConn) awaitData(t *testing.T, want string) string {
	t.Helper()
	deadline := timingtest.After(streamWait)
	for {
		select {
		case line, open := <-c.lines:
			if !open {
				t.Fatalf("stream closed before a frame containing %q arrived", want)
			}
			if strings.HasPrefix(line, "data: ") && strings.Contains(line, want) {
				return strings.TrimPrefix(line, "data: ")
			}
		case <-deadline:
			t.Fatalf("no data frame containing %q within %s", want, streamWait)
		}
	}
}

func dialStream(t *testing.T, srv *httptest.Server, path string) (int, *sseConn, string) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+path, http.NoBody)
	if err != nil {
		cancel()
		t.Fatalf("new request: %v", err)
	}
	resp, err := srv.Client().Do(req)
	if err != nil {
		cancel()
		t.Fatalf("dial %s: %v", path, err)
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		cancel()
		return resp.StatusCode, nil, string(body)
	}
	conn := &sseConn{cancel: cancel, header: resp.Header, lines: make(chan string, 256)}
	go readLines(resp.Body, conn.lines)
	t.Cleanup(conn.close)
	return http.StatusOK, conn, ""
}

func readLines(body io.ReadCloser, lines chan<- string) {
	defer close(lines)
	defer func() { _ = body.Close() }()
	sc := bufio.NewScanner(body)
	for sc.Scan() {
		select {
		case lines <- sc.Text():
		default:
		}
	}
}

func openStream(t *testing.T, srv *httptest.Server, path string) *sseConn {
	t.Helper()
	status, conn, body := dialStream(t, srv, path)
	if status != http.StatusOK {
		t.Fatalf("GET %s: status %d, want 200 (body %s)", path, status, body)
	}
	return conn
}

func decodeFrame(t *testing.T, frame string) map[string]json.RawMessage {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal([]byte(frame), &fields); err != nil {
		t.Fatalf("decode frame %s: %v", frame, err)
	}
	return fields
}

func withCorrelation(t *testing.T, id string) context.Context {
	t.Helper()
	return logging.ContextWithCorrelationID(t.Context(), id)
}

func assertCode(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, wantStatus, rec.Body.String())
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode %s: %v", rec.Body.String(), err)
	}
	if body.Code != wantCode {
		t.Errorf("code = %q, want %q", body.Code, wantCode)
	}
}

func serveOnce(t *testing.T, deps handler.Deps, path string) *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	rec := httptest.NewRecorder()
	streamRouter(deps).ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, path, http.NoBody))
	return rec
}

func TestStreamEvents_ForwardsEachPublishedEventAsADataFrame(t *testing.T) {
	fx := newStreamFixture(t)
	srv := httptest.NewServer(streamRouter(fx.deps))
	t.Cleanup(srv.Close)
	conn := openStream(t, srv, "/events/stream")

	marker := "event-" + ids.Real().String()
	fx.tap.Publish(t.Context(), ids.NewUserId(ids.Real()), eventstest.Fielded(events.EventType(marker), map[string]any{"track_id": "trk-1"}))

	fields := decodeFrame(t, conn.awaitData(t, marker))
	if string(fields["type"]) != `"`+marker+`"` || string(fields["subject"]) != `"trk-1"` {
		t.Errorf("frame = %v, want type %s and subject trk-1", fields, marker)
	}
}

func TestStreamLogs_ForwardsEachRingRecordAsADataFrame(t *testing.T) {
	fx := newStreamFixture(t)
	srv := httptest.NewServer(streamRouter(fx.deps))
	t.Cleanup(srv.Close)
	conn := openStream(t, srv, "/logs/stream")

	marker := "log-" + ids.Real().String()
	slog.WarnContext(t.Context(), marker, slog.String("stage", "resolve"))

	fields := decodeFrame(t, conn.awaitData(t, marker))
	if string(fields["level"]) != `"WARN"` || !strings.Contains(string(fields["attrs"]), `"stage":"resolve"`) {
		t.Errorf("frame = %v, want level WARN and attr stage=resolve", fields)
	}
}

func TestStreamEvents_FrameCarriesTheUserDigestNeverTheRawID(t *testing.T) {
	fx := newStreamFixture(t)
	srv := httptest.NewServer(streamRouter(fx.deps))
	t.Cleanup(srv.Close)
	conn := openStream(t, srv, "/events/stream")
	user := ids.NewUserId(ids.Real())

	marker := "private-" + ids.Real().String()
	fx.tap.Publish(t.Context(), user, eventstest.Fielded(events.EventType(marker), map[string]any{"query": "my private query"}))

	frame := conn.awaitData(t, marker)
	if strings.Contains(frame, user.String()) || strings.Contains(frame, "my private query") {
		t.Fatalf("frame leaks the raw user or search text: %s", frame)
	}
	sum := sha256.Sum256([]byte(user.String()))
	if want := `"user":"` + hex.EncodeToString(sum[:4]) + `"`; !strings.Contains(frame, want) {
		t.Errorf("frame %s lacks the user digest %s", frame, want)
	}
}

func TestStreamEvents_FrameCarriesTheOriginatingCorrID(t *testing.T) {
	fx := newStreamFixture(t)
	srv := httptest.NewServer(streamRouter(fx.deps))
	t.Cleanup(srv.Close)
	conn := openStream(t, srv, "/events/stream")

	marker := "corr-" + ids.Real().String()
	fx.tap.Publish(withCorrelation(t, "evt-corr-1"), ids.NewUserId(ids.Real()), eventstest.Named(events.EventType(marker)))

	if frame := conn.awaitData(t, marker); !strings.Contains(frame, `"corr_id":"evt-corr-1"`) {
		t.Errorf("frame %s lacks the originating corr_id", frame)
	}
}

func TestStreamLogs_FrameIsTheRedactedRecordWithItsCorrID(t *testing.T) {
	fx := newStreamFixture(t)
	srv := httptest.NewServer(streamRouter(fx.deps))
	t.Cleanup(srv.Close)
	conn := openStream(t, srv, "/logs/stream")

	marker := "redacted-" + ids.Real().String()
	slog.InfoContext(withCorrelation(t, "log-corr-1"), marker,
		slog.String("password", "hunter2"),
		slog.String("query", "my private query"),
	)

	frame := conn.awaitData(t, marker)
	if strings.Contains(frame, "hunter2") || strings.Contains(frame, "my private query") {
		t.Fatalf("log frame carries a value the redactor drops: %s", frame)
	}
	if !strings.Contains(frame, `"corr_id":"log-corr-1"`) {
		t.Errorf("log frame %s lacks the originating corr_id", frame)
	}
}

func TestStreamEvents_AbsentOrIdleFeedIsUnavailable(t *testing.T) {
	cases := []struct {
		name string
		feed *service.EventFeed
	}{
		{"no feed wired", nil},
		{"feed never started", service.NewEventFeed()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serveOnce(t, handler.Deps{Events: tc.feed}, "/events/stream")

			assertCode(t, rec, http.StatusServiceUnavailable, "observe.event_feed_unavailable")
		})
	}
}

func TestStreamLogs_AbsentRingIsUnavailable(t *testing.T) {
	rec := serveOnce(t, handler.Deps{}, "/logs/stream")

	assertCode(t, rec, http.StatusServiceUnavailable, "observe.stream_unavailable")
	if !strings.Contains(rec.Body.String(), `"detail":"logs stream unavailable"`) {
		t.Errorf("body = %s, want the logs stream named in detail", rec.Body.String())
	}
}

func TestStreams_SendEventStreamNoCacheHeaders(t *testing.T) {
	fx := newStreamFixture(t)
	for _, path := range observeStreamPaths {
		t.Run(path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			ctx, cancel := context.WithCancel(t.Context())
			cancel()

			streamRouter(fx.deps).ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, path, http.NoBody))

			want := map[string]string{"Content-Type": "text/event-stream", "Cache-Control": "no-cache"}
			for header, value := range want {
				if got := rec.Header().Get(header); got != value {
					t.Errorf("%s = %q, want %q", header, got, value)
				}
			}
			if !strings.HasPrefix(rec.Body.String(), keepaliveFrame) {
				t.Errorf("body %q does not open with the keepalive frame", rec.Body.String())
			}
		})
	}
}

func TestStreams_OpenWritesOneObserveReadAuditLine(t *testing.T) {
	fx := newStreamFixture(t)
	for _, path := range observeStreamPaths {
		t.Run(path, func(t *testing.T) {
			logs := logging.CaptureJSON(t, slog.LevelInfo)
			principal := ids.NewUserId(ids.Real())
			ctx, cancel := context.WithCancel(requestuser.ContextWithUserID(withCorrelation(t, "audit-corr-1"), principal))
			cancel()

			streamRouter(fx.deps).ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodGet, path, http.NoBody))

			if n := strings.Count(logs.String(), `"msg":"observe.read"`); n != 1 {
				t.Fatalf("observe.read lines = %d, want 1; logs %s", n, logs.String())
			}
			for _, want := range []string{`"actor":"` + principal.String() + `"`, `"method":"GET"`, `"path":"` + path + `"`, `"corr_id":"audit-corr-1"`} {
				if !strings.Contains(logs.String(), want) {
					t.Errorf("audit line %s lacks %s", logs.String(), want)
				}
			}
		})
	}
}

func TestStreams_AuditNamesAnUnknownActorWhenNoSubjectReachedIt(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelInfo)

	serveOnce(t, handler.Deps{}, "/logs/stream")

	if !strings.Contains(logs.String(), `"actor":"unknown"`) {
		t.Errorf("audit line %s does not name the actor unknown", logs.String())
	}
}

func serveStream(t *testing.T, deps handler.Deps, req *http.Request) <-chan struct{} {
	t.Helper()
	return serveStreamOn(t, streamRouter(deps), req)
}

func serveStreamOn(t *testing.T, router http.Handler, req *http.Request) <-chan struct{} {
	t.Helper()
	ctx, endRequest := context.WithCancel(req.Context())
	returned := make(chan struct{})
	go func() {
		defer close(returned)
		router.ServeHTTP(httptest.NewRecorder(), req.WithContext(ctx))
	}()
	t.Cleanup(func() {
		endRequest()
		<-returned
	})
	return returned
}

func assertEndsWithin(t *testing.T, returned <-chan struct{}, limit time.Duration, why string) {
	t.Helper()
	select {
	case <-returned:
	case <-timingtest.After(limit):
		t.Fatal(why)
	}
}

func assertStillOpen(t *testing.T, returned <-chan struct{}, why string) {
	t.Helper()
	synctest.Wait()
	select {
	case <-returned:
		t.Fatal(why)
	default:
	}
}

func TestStreams_EndAtMaxLifetime(t *testing.T) {
	fx := newStreamFixture(t)
	router := boundedRouter(fx.deps, shortBounds(func(b *handler.StreamBounds) { b.MaxLifetime = 50 * time.Millisecond }))
	for _, path := range observeStreamPaths {
		t.Run(path, func(t *testing.T) {
			returned := serveStreamOn(t, router, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))

			assertEndsWithin(t, returned, 2*time.Second, "stream outlived its max lifetime")
		})
	}
}

func TestStreams_DefaultBoundsMatchTheAdminStreams(t *testing.T) {
	defaults := handler.DefaultStreamBounds()
	bounds := []struct {
		name string
		got  time.Duration
		want time.Duration
	}{
		{"max lifetime", defaults.MaxLifetime, 15 * time.Minute},
		{"write idle", defaults.WriteIdle, 10 * time.Second},
		{"heartbeat", defaults.Heartbeat, 25 * time.Second},
	}
	for _, bound := range bounds {
		if bound.got != bound.want {
			t.Errorf("%s = %s, want %s", bound.name, bound.got, bound.want)
		}
	}
}

func TestStreams_KeepForwardingAfterTheFirstFrame(t *testing.T) {
	fx := newStreamFixture(t)
	srv := httptest.NewServer(streamRouter(fx.deps))
	t.Cleanup(srv.Close)
	conn := openStream(t, srv, "/events/stream")
	user := ids.NewUserId(ids.Real())

	first, second := "first-"+ids.Real().String(), "second-"+ids.Real().String()
	fx.tap.Publish(t.Context(), user, eventstest.Named(events.EventType(first)))
	conn.awaitData(t, first)
	fx.tap.Publish(t.Context(), user, eventstest.Named(events.EventType(second)))

	conn.awaitData(t, second)
}

func TestStreams_EndAtTokenExpiry(t *testing.T) {
	fx := newStreamFixture(t)
	for _, path := range observeStreamPaths {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody)
			req = req.WithContext(requestuser.ContextWithTokenExpiry(req.Context(), clock.Now().Add(50*time.Millisecond)))

			returned := serveStream(t, fx.deps, req)

			assertEndsWithin(t, returned, 2*time.Second, "stream outlived the token that authenticated it")
		})
	}
}

func TestStreams_EndWhenShutdownBeginsWhileIdle(t *testing.T) {
	for _, path := range observeStreamPaths {
		t.Run(path, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				fx := newStreamFixture(t)
				shutdown := make(chan struct{})
				deps := fx.deps
				deps.Shutdown = shutdown
				returned := serveStream(t, deps, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))
				assertStillOpen(t, returned, "stream ended before shutdown began")

				close(shutdown)

				assertEndsWithin(t, returned, 2*time.Second, "idle stream held its handler open after shutdown began")
			})
		})
	}
}

func TestStreams_OpenedAfterShutdownEndPromptly(t *testing.T) {
	fx := newStreamFixture(t)
	for _, path := range observeStreamPaths {
		t.Run(path, func(t *testing.T) {
			shutdown := make(chan struct{})
			close(shutdown)
			deps := fx.deps
			deps.Shutdown = shutdown

			returned := serveStream(t, deps, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))

			assertEndsWithin(t, returned, 2*time.Second, "stream opened during shutdown stayed open")
		})
	}
}

func TestStreams_WithoutShutdownRunUntilTheRequestEnds(t *testing.T) {
	for _, path := range observeStreamPaths {
		t.Run(path, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				fx := newStreamFixture(t)
				ctx, endRequest := context.WithCancel(t.Context())
				returned := serveStream(t, fx.deps, httptest.NewRequestWithContext(ctx, http.MethodGet, path, http.NoBody))
				assertStillOpen(t, returned, "stream with no shutdown channel ended on its own")

				endRequest()

				assertEndsWithin(t, returned, 2*time.Second, "stream outlived its request")
			})
		})
	}
}

func fillSubscriberSlots(t *testing.T, fx streamFixture, path string) {
	t.Helper()
	subscribers := map[string]struct {
		limit     int
		subscribe func() (func(), error)
	}{
		"/events/stream": {eventFeedCeiling, func() (func(), error) {
			_, cancel, err := fx.deps.Events.Subscribe()
			return cancel, errtest.Surface(err)
		}},
		"/logs/stream": {logging.MaxSubscribers, func() (func(), error) {
			_, cancel, err := fx.deps.Logs.Subscribe()
			return cancel, errtest.Surface(err)
		}},
	}
	limit, subscribe := subscribers[path].limit, subscribers[path].subscribe
	for i := 0; i < limit; i++ {
		cancel, err := subscribe()
		if err != nil {
			t.Fatalf("subscriber %d of %d: %v", i+1, limit, err)
		}
		t.Cleanup(cancel)
	}
}

func TestStreams_SubscriberPastTheCeilingGets429(t *testing.T) {
	for _, path := range observeStreamPaths {
		t.Run(path, func(t *testing.T) {
			fx := newStreamFixture(t)
			fillSubscriberSlots(t, fx, path)

			rec := serveOnce(t, fx.deps, path)

			assertCode(t, rec, http.StatusTooManyRequests, "observe.stream_subscriber_limit")
		})
	}
}

func TestStreams_SubscribeFailureOtherThanTheCeilingIs503(t *testing.T) {
	tap := service.MustNewEventTap(events.NewInProcessBus(t.Context(), clock.Now, filepath.Join(t.TempDir(), "event-id-floor")), clock.Now)
	feed := service.NewEventFeed()
	feed.Start(t.Context(), tap)
	feed.Shutdown(timingtest.CleanupContext(t))
	feed.Start(t.Context(), tap)
	t.Cleanup(func() { feed.Shutdown(timingtest.CleanupContext(t)) })

	rec := serveOnce(t, handler.Deps{Events: feed}, "/events/stream")

	assertCode(t, rec, http.StatusServiceUnavailable, "observe.stream_unavailable")
}

func TestStreams_SixteenthSubscriberIsStillAdmitted(t *testing.T) {
	fx := newStreamFixture(t)
	srv := httptest.NewServer(streamRouter(fx.deps))
	t.Cleanup(srv.Close)
	for _, path := range observeStreamPaths {
		t.Run(path, func(t *testing.T) {
			for i := 0; i < eventFeedCeiling-1; i++ {
				openStream(t, srv, path)
			}

			status, _, body := dialStream(t, srv, path)

			if status != http.StatusOK {
				t.Fatalf("subscriber %d: status %d, want 200 (body %s)", eventFeedCeiling, status, body)
			}
		})
	}
}

type unflushableWriter struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (w *unflushableWriter) Header() http.Header    { return w.header }
func (w *unflushableWriter) WriteHeader(status int) { w.status = status }
func (w *unflushableWriter) Write(b []byte) (int, error) {
	n, err := w.body.Write(b)
	return n, errtest.Surface(err)
}

func TestStreams_UnflushableWriterIsRefusedWithACodedError(t *testing.T) {
	fx := newStreamFixture(t)
	for _, path := range observeStreamPaths {
		t.Run(path, func(t *testing.T) {
			w := &unflushableWriter{header: make(http.Header)}

			streamRouter(fx.deps).ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, http.NoBody))

			if w.status != http.StatusInternalServerError || !strings.Contains(w.body.String(), `"code":"observe.streaming_unsupported"`) {
				t.Errorf("status %d body %s, want 500 observe.streaming_unsupported", w.status, w.body.String())
			}
		})
	}
}

type failingWriter struct {
	header   http.Header
	accepted chan struct{}
	writes   int
}

func (w *failingWriter) Header() http.Header { return w.header }
func (w *failingWriter) WriteHeader(int)     {}
func (w *failingWriter) Flush()              {}
func (w *failingWriter) Write(b []byte) (int, error) {
	w.writes++
	if w.writes == 1 {
		close(w.accepted)
		return len(b), nil
	}
	return 0, errors.New("connection reset")
}

func TestStreams_EndOnAWriteFailure(t *testing.T) {
	fx := newStreamFixture(t)
	w := &failingWriter{header: make(http.Header), accepted: make(chan struct{})}
	returned := make(chan struct{})
	go func() {
		defer close(returned)
		streamRouter(fx.deps).ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/events/stream", http.NoBody))
	}()
	<-w.accepted

	fx.tap.Publish(t.Context(), ids.NewUserId(ids.Real()), eventstest.Named("after-reset"))

	assertEndsWithin(t, returned, 2*time.Second, "stream held its slot after every write failed")
}

func idleBounds(idle, heartbeat time.Duration) handler.StreamBounds {
	return shortBounds(func(b *handler.StreamBounds) {
		b.WriteIdle = idle
		b.Heartbeat = heartbeat
	})
}

func awaitKeepalives(t *testing.T, conn *sseConn, want int) {
	t.Helper()
	deadline := timingtest.After(streamWait)
	for seen := 0; seen < want; {
		select {
		case line, open := <-conn.lines:
			if !open {
				t.Fatalf("stream closed after %d of %d keepalives", seen, want)
			}
			if line == ": keepalive" {
				seen++
			}
		case <-deadline:
			t.Fatalf("saw %d of %d keepalives within %s", seen, want, streamWait)
		}
	}
}

func TestStreams_IdleStreamEmitsKeepalives(t *testing.T) {
	const heartbeat = 150 * time.Millisecond
	fx := newStreamFixture(t)
	srv := httptest.NewServer(boundedRouter(fx.deps, idleBounds(10*time.Second, heartbeat)))
	t.Cleanup(srv.Close)
	conn := openStream(t, srv, "/events/stream")

	deadline := timingtest.After(6 * heartbeat)
	for seen := 0; seen < 3; {
		select {
		case line := <-conn.lines:
			if line == ": keepalive" {
				seen++
			}
		case <-deadline:
			t.Fatalf("saw %d keepalives in %s, want the opening one plus 2", seen, 6*heartbeat)
		}
	}
}

func TestStreams_NonPositiveBoundsKeepTheDefaults(t *testing.T) {
	fx := newStreamFixture(t)
	bounds := handler.StreamBounds{WriteIdle: -time.Second, Heartbeat: 0, MaxLifetime: -time.Second}
	srv := httptest.NewServer(boundedRouter(fx.deps, bounds))
	t.Cleanup(srv.Close)
	conn := openStream(t, srv, "/events/stream")

	marker := "bounded-" + ids.Real().String()
	fx.tap.Publish(t.Context(), ids.NewUserId(ids.Real()), eventstest.Named(events.EventType(marker)))

	conn.awaitData(t, marker)
}

func TestStreams_ANonPositiveMaxLifetimeKeepsTheStreamOpen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fx := newStreamFixture(t)
		bounds := handler.StreamBounds{WriteIdle: -time.Second, Heartbeat: 0, MaxLifetime: -time.Second}
		returned := serveStreamOn(t, boundedRouter(fx.deps, bounds), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/events/stream", http.NoBody))

		time.Sleep(time.Second)

		assertStillOpen(t, returned, "a non-positive MaxLifetime ended the stream instead of keeping the default")
	})
}

func TestStreams_OutliveTheRouteWriteDeadline(t *testing.T) {
	const routeDeadline = 150 * time.Millisecond
	fx := newStreamFixture(t)
	srv := httptest.NewServer(boundedRouter(fx.deps, idleBounds(10*time.Second, routeDeadline), httpserver.WriteDeadline(clock.Now, routeDeadline), httpserver.RequestLogger(clock.Now)))
	t.Cleanup(srv.Close)
	emit := map[string]func(string){
		"/events/stream": func(marker string) {
			fx.tap.Publish(t.Context(), ids.NewUserId(ids.Real()), eventstest.Named(events.EventType(marker)))
		},
		"/logs/stream": func(marker string) { slog.ErrorContext(t.Context(), marker) },
	}
	for _, path := range observeStreamPaths {
		t.Run(path, func(t *testing.T) {
			conn := openStream(t, srv, path)
			awaitKeepalives(t, conn, 4)

			marker := "late-" + ids.Real().String()
			emit[path](marker)

			conn.awaitData(t, marker)
		})
	}
}

func openStalledStream(t *testing.T, srv *httptest.Server) {
	t.Helper()
	conn, br := timingtest.SendGet(t, srv, "/events/stream", nil)
	resp := timingtest.ReadResponse(t, conn, br)
	t.Cleanup(func() { _ = resp.Body.Close() })
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("stalled client status = %d, want 200", resp.StatusCode)
	}
}

func stallClients(t *testing.T, tap *service.EventTap) {
	t.Helper()
	user := ids.NewUserId(ids.Real())
	payload := map[string]any{"track_id": strings.Repeat("x", 16<<10)}
	for i := 0; i < 4*eventFeedCeiling; i++ {
		tap.Publish(t.Context(), user, eventstest.Fielded("stall.filler", payload))
	}
}

func probeStream(t *testing.T, srv *httptest.Server) int {
	t.Helper()
	status, conn, _ := dialStream(t, srv, "/events/stream")
	if conn != nil {
		conn.close()
	}
	return status
}

func slotReleasedWithin(t *testing.T, srv *httptest.Server, limit time.Duration) bool {
	t.Helper()
	return timingtest.Within(limit, func() bool { return probeStream(t, srv) == http.StatusOK })
}

func TestStreams_StalledClientReleasesItsSlotAtTheWriteDeadline(t *testing.T) {
	const idle = 200 * time.Millisecond
	fx := newStreamFixture(t)
	srv := timingtest.NewSmallBufferServer(t, boundedRouter(fx.deps, idleBounds(idle, 5*idle), httpserver.RequestLogger(clock.Now)))
	for i := 0; i < eventFeedCeiling; i++ {
		openStalledStream(t, srv)
	}
	if status := probeStream(t, srv); status != http.StatusTooManyRequests {
		t.Fatalf("status with every slot taken = %d, want 429", status)
	}

	stallClients(t, fx.tap)

	if !slotReleasedWithin(t, srv, 20*idle) {
		t.Fatalf("no subscriber slot came back within %s: a stalled client still holds it", 20*idle)
	}
}

func stoppableEventsDeps(t *testing.T) (handler.Deps, *service.EventTap, func()) {
	t.Helper()
	tap := service.MustNewEventTap(events.NewInProcessBus(t.Context(), clock.Now, filepath.Join(t.TempDir(), "event-id-floor")), clock.Now)
	feed := service.NewEventFeed()
	ctx, cancel := context.WithCancel(t.Context())
	feed.Start(ctx, tap)
	stop := func() {
		cancel()
		feed.Shutdown(timingtest.CleanupContext(t))
	}
	t.Cleanup(stop)
	return handler.Deps{Events: feed}, tap, stop
}

func TestStreamEvents_EndsWhenTheFeedStopsWhileIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deps, _, stopFeed := stoppableEventsDeps(t)
		returned := serveStream(t, deps, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/events/stream", http.NoBody))
		assertStillOpen(t, returned, "events stream ended before the feed stopped")

		stopFeed()

		assertEndsWithin(t, returned, 2*time.Second, "events stream outlived its feed")
	})
}

func TestStreamEvents_EndsWhenTheFeedStopsMidSend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deps, tap, stopFeed := stoppableEventsDeps(t)
		returned := serveStream(t, deps, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/events/stream", http.NoBody))
		assertStillOpen(t, returned, "events stream ended before the feed stopped")
		publishing := make(chan struct{})
		quit := make(chan struct{})
		go func() {
			defer close(publishing)
			user := ids.NewUserId(ids.Real())
			for {
				select {
				case <-quit:
					return
				default:
					tap.Publish(t.Context(), user, eventstest.Named("mid-send"))
				}
			}
		}()
		t.Cleanup(func() {
			close(quit)
			<-publishing
		})

		stopFeed()

		assertEndsWithin(t, returned, 2*time.Second, "events stream kept running while events were still being published after its feed stopped")
	})
}

func TestStreamEvents_OpenedAfterTheFeedStoppedDoesNotHang(t *testing.T) {
	deps, _, stopFeed := stoppableEventsDeps(t)
	stopFeed()

	returned := serveStream(t, deps, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/events/stream", http.NoBody))

	assertEndsWithin(t, returned, 2*time.Second, "events stream opened on a stopped feed stayed open")
}

func TestStreamEvents_EveryOpenStreamEndsWhenTheFeedStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deps, _, stopFeed := stoppableEventsDeps(t)
		streams := make([]<-chan struct{}, 0, eventFeedCeiling)
		for i := 0; i < eventFeedCeiling; i++ {
			streams = append(streams, serveStream(t, deps, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/events/stream", http.NoBody)))
		}
		assertStillOpen(t, streams[0], "events stream ended before the feed stopped")

		stopFeed()

		for _, returned := range streams {
			assertEndsWithin(t, returned, 2*time.Second, "one of the open events streams outlived its feed")
		}
	})
}

func withStreams(deps handler.Deps, bounds handler.StreamBounds) handler.Deps {
	deps.Streams = bounds
	return deps
}
