package httpserver_test

import (
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/clock/clocktest"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func TestRequestLogger_DoesNotPanic(t *testing.T) {
	handler := httpserver.RequestLogger(clock.Now)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

func TestRequestLogger_LogsTheRoutePatternAndTheUserTheHandlerRecorded(t *testing.T) {
	ring := captureLogs(t)
	router := chi.NewRouter()
	router.Use(httpserver.RequestLogger(clock.Now))
	router.Get("/tracks/{trackId}", func(w http.ResponseWriter, r *http.Request) {
		httpserver.RecordRequestUser(r.Context(), "user-7")
		w.WriteHeader(http.StatusNoContent)
	})

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/tracks/abc-123", nil))

	complete := onlyRecord(t, ring, "request.complete")
	if complete.Attrs["route"] != "/tracks/{trackId}" || complete.Attrs["path"] != "/tracks/abc-123" || complete.Attrs["user_id"] != "user-7" {
		t.Fatalf("request.complete attrs = %v, want route /tracks/{trackId}, path /tracks/abc-123, user_id user-7", complete.Attrs)
	}
}

func TestRequestLogger_EveryLineOfARequestCarriesTheUserAndRouteOnceRecorded(t *testing.T) {
	ring := captureLogs(t)
	router := chi.NewRouter()
	router.Use(httpserver.RequestLogger(clock.Now))
	router.Get("/tracks/{trackId}", func(w http.ResponseWriter, r *http.Request) {
		slog.InfoContext(r.Context(), "before.auth")
		httpserver.RecordRequestUser(r.Context(), "user-7")
		slog.InfoContext(r.Context(), "deep.in.the.service")
		w.WriteHeader(http.StatusNoContent)
	})

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/tracks/abc-123", nil))

	before := onlyRecord(t, ring, "before.auth")
	if _, present := before.Attrs["user_id"]; present || before.Attrs["route"] != "/tracks/{trackId}" {
		t.Errorf("before.auth attrs = %v, want the route and no user yet", before.Attrs)
	}
	deep := onlyRecord(t, ring, "deep.in.the.service")
	if deep.Attrs["user_id"] != "user-7" || deep.Attrs["route"] != "/tracks/{trackId}" {
		t.Errorf("deep.in.the.service attrs = %v, want user_id user-7 and route /tracks/{trackId} bound by the request logger", deep.Attrs)
	}
}

func TestRequestLogger_WorkThatOutlivesItsRequestLogsThatRequestsRouteAfterChiRecyclesTheRouteContext(t *testing.T) {
	ring := captureLogs(t)
	router := chi.NewRouter()
	router.Use(httpserver.RequestLogger(clock.Now))
	nextRequestServed := make(chan struct{})
	logged := make(chan struct{})
	router.Get("/tracks/{trackId}", func(_ http.ResponseWriter, r *http.Request) {
		detached, cancel := background.Detach(r.Context(), time.Minute)
		go func() {
			defer close(logged)
			defer cancel()
			<-nextRequestServed
			slog.InfoContext(detached, "after.the.request")
		}()
	})
	router.Get("/playlists/{playlistId}", func(http.ResponseWriter, *http.Request) {})
	pooled := chi.NewRouteContext()

	router.ServeHTTP(httptest.NewRecorder(), withRouteContext(t, pooled, "/tracks/abc-123"))
	pooled.Reset()
	router.ServeHTTP(httptest.NewRecorder(), withRouteContext(t, pooled, "/playlists/p-1"))
	close(nextRequestServed)
	<-logged

	late := onlyRecord(t, ring, "after.the.request")
	if late.Attrs["route"] != "/tracks/{trackId}" {
		t.Errorf("after.the.request route = %q, want /tracks/{trackId}, the route of the request that started the work", late.Attrs["route"])
	}
}

func TestRequestLogger_LinesLoggedAsTheirRequestsEndReadTheRouteUnderTheScopeLock(t *testing.T) {
	const requests = 50
	ring := captureLogs(t)
	router := chi.NewRouter()
	router.Use(httpserver.RequestLogger(clock.Now))
	logged := make(chan struct{}, requests)
	router.Get("/tracks/{trackId}", func(_ http.ResponseWriter, r *http.Request) {
		detached, cancel := background.Detach(r.Context(), time.Minute)
		running := make(chan struct{})
		go func() {
			defer func() { logged <- struct{}{} }()
			defer cancel()
			close(running)
			slog.InfoContext(detached, "as.the.request.ends")
		}()
		<-running
	})

	for range requests {
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/tracks/abc-123", nil))
	}
	for range requests {
		<-logged
	}

	ending := recordsNamed(ring, "as.the.request.ends")
	if len(ending) != requests {
		t.Fatalf("as.the.request.ends records = %d, want %d", len(ending), requests)
	}
	for _, record := range ending {
		if record.Attrs["route"] != "/tracks/{trackId}" {
			t.Errorf("as.the.request.ends route = %q, want /tracks/{trackId}", record.Attrs["route"])
		}
	}
}

func withRouteContext(t *testing.T, rctx *chi.Context, path string) *http.Request {
	t.Helper()
	return httptest.NewRequestWithContext(context.WithValue(t.Context(), chi.RouteCtxKey, rctx), http.MethodGet, path, nil)
}

func TestRequestLogger_AnUnmatchedRouteIsOneBucketAndAnAnonymousRequestHasNoUser(t *testing.T) {
	ring := captureLogs(t)
	router := chi.NewRouter()
	router.Use(httpserver.RequestLogger(clock.Now))
	router.Get("/health", func(http.ResponseWriter, *http.Request) {})

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/no/such/route", nil))

	complete := onlyRecord(t, ring, "request.complete")
	if complete.Attrs["route"] != "unmatched" {
		t.Errorf("route = %q, want unmatched so scanners cannot mint a label per path", complete.Attrs["route"])
	}
	if _, present := complete.Attrs["user_id"]; present {
		t.Errorf("user_id = %q on a request nobody authenticated, want the key absent", complete.Attrs["user_id"])
	}
}

func TestRecordRequestUser_OutsideARequestLoggerIsANoOp(t *testing.T) {
	httpserver.RecordRequestUser(t.Context(), "user-7")
}

func TestRequestLogger_TracksStatusCode(t *testing.T) {
	handler := httpserver.RequestLogger(clock.Now)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/missing", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
}

func TestRequestLogger_RawQueryAbsentFromRing(t *testing.T) {
	ring := logging.CaptureRing(t, "debug")

	const secret = "queenssecretobsessionquery"
	handler := httpserver.RequestLogger(clock.Now)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/discovery/search?q="+secret+"&limit=5", nil)

	handler.ServeHTTP(httptest.NewRecorder(), req)

	sawRequestComplete := false
	for _, rec := range ring.Snapshot() {
		if rec.Message == "request.complete" {
			sawRequestComplete = true
		}
		if strings.Contains(rec.Message, secret) {
			t.Errorf("raw query leaked into ring message: %q", rec.Message)
		}
		for k, v := range rec.Attrs {
			if strings.Contains(v, secret) {
				t.Errorf("raw query leaked into ring attr %q = %q", k, v)
			}
		}
	}
	if !sawRequestComplete {
		t.Fatal("expected request.complete to be captured, so the redaction assertion is meaningful")
	}
}

func completedRequest(t *testing.T, h http.HandlerFunc) map[string]any {
	t.Helper()
	out := logging.CaptureJSON(t, slog.LevelDebug)

	httpserver.RequestLogger(clock.Now)(h).ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/probe", nil))

	dec := json.NewDecoder(strings.NewReader(out.String()))
	for dec.More() {
		var rec map[string]any
		if err := dec.Decode(&rec); err != nil {
			t.Fatalf("decode log line: %v", err)
		}
		if rec["msg"] == "request.complete" {
			return rec
		}
	}
	t.Fatal("no request.complete line was logged")
	return nil
}

func TestRequestLogger_LogsStatus200AndBytesWhenTheHandlerOnlyWrites(t *testing.T) {
	rec := completedRequest(t, func(w http.ResponseWriter, _ *http.Request) {
		if n, err := w.Write([]byte("hello")); n != 5 || err != nil {
			t.Errorf("Write = %d, %v; want 5, nil", n, err)
		}
	})
	if rec["status"] != float64(http.StatusOK) || rec["bytes"] != float64(5) || rec["level"] != "INFO" {
		t.Errorf("status, bytes, level = %v, %v, %v; want 200, 5, INFO", rec["status"], rec["bytes"], rec["level"])
	}
}

func TestRequestLogger_LogsTheWrittenStatusAndEveryByte(t *testing.T) {
	rec := completedRequest(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("abc"))
		_, _ = w.Write([]byte("de"))
	})
	if rec["status"] != float64(http.StatusCreated) || rec["bytes"] != float64(5) {
		t.Errorf("status, bytes = %v, %v; want 201, 5 (3+2)", rec["status"], rec["bytes"])
	}
}

func TestRequestLogger_LogsEveryOutcomeOnceAtInfoAndLeavesFaultsToTheBoundary(t *testing.T) {
	for _, status := range []int{http.StatusNoContent, http.StatusNotFound, http.StatusBadGateway} {
		rec := completedRequest(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) })
		if rec["level"] != "INFO" || rec["status"] != float64(status) {
			t.Errorf("status %d logged at %v with status %v, want INFO carrying the status", status, rec["level"], rec["status"])
		}
	}
}

func TestRequestLogger_WritesOneLinePerRequest(t *testing.T) {
	ring := captureLogs(t)

	httpserver.RequestLogger(clock.Now)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/probe", nil))

	if got := ring.Snapshot(); len(got) != 1 || got[0].Message != "request.complete" {
		t.Errorf("records = %+v, want only request.complete", got)
	}
}

func TestRequestLogger_LogsTheDurationTheInjectedClockMeasured(t *testing.T) {
	manual := clocktest.NewManual(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	ring := captureLogs(t)

	httpserver.RequestLogger(manual.Func())(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		manual.Advance(1500 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/probe", nil))

	complete := onlyRecord(t, ring, "request.complete")
	if got := complete.Attrs[logging.KeyDurationMS]; got != "1500" {
		t.Errorf("duration_ms = %v (%T), want 1500 from the injected clock", got, got)
	}
}

func TestRequestLogger_RefusesANilClock(t *testing.T) {
	timingtest.ExpectPanic(t, "RequestLogger(nil) did not panic, want a refusal at construction", func() {
		httpserver.RequestLogger(nil)
	})
}
