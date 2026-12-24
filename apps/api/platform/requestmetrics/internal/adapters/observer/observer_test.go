package observer_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/observer"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-chi/chi/v5"
)

func routerRecordingWith(record func(shell.Request), status int) http.Handler {
	return routerWith(httpserver.ObserveRequests(clock.Now, observer.New(record)), status)
}

func routerWith(mw func(http.Handler) http.Handler, status int) http.Handler {
	r := chi.NewRouter()
	r.Use(mw)
	r.Get("/v1/tracks/{trackId}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte("ok"))
	})
	return r
}

func serveTrack(t *testing.T, h http.Handler) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/tracks/42", nil))
	return rec
}

func TestObserver_RecordPanicDoesNotFailRequest(t *testing.T) {
	panicRec := func(shell.Request) { panic("boom") }

	rec := serveTrack(t, routerRecordingWith(panicRec, http.StatusTeapot))

	if rec.Code != http.StatusTeapot {
		t.Fatalf("status = %d, want %d, a recording panic must not fail the request", rec.Code, http.StatusTeapot)
	}
	if rec.Body.String() != "ok" {
		t.Fatalf("body = %q, want %q", rec.Body.String(), "ok")
	}
}

func TestObserver_RecordPanicIsLoggedOnceWithTheRequestID(t *testing.T) {
	ring := logging.CaptureRing(t, "error")
	panicRec := func(shell.Request) { panic("histogram exploded") }
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/tracks/42", nil)
	req = req.WithContext(logging.ContextWithCorrelationID(t.Context(), "corr-reqm-3"))

	routerRecordingWith(panicRec, http.StatusOK).ServeHTTP(httptest.NewRecorder(), req)

	var found []logging.CapturedRecord
	for _, r := range ring.Snapshot() {
		if r.Message == "reqmetrics.record_panic" {
			found = append(found, r)
		}
	}
	if len(found) != 1 {
		t.Fatalf("captured %d reqmetrics.record_panic records, want exactly 1: a metrics panic must not be silent", len(found))
	}
	if found[0].Level != slog.LevelError.String() || found[0].Attrs["corr_id"] != "corr-reqm-3" {
		t.Errorf("record = level %s corr_id %q, want ERROR with the request's corr_id", found[0].Level, found[0].Attrs["corr_id"])
	}
	if !strings.Contains(found[0].Attrs["panic"], "histogram exploded") {
		t.Errorf("panic = %q, want the recovered value", found[0].Attrs["panic"])
	}
}

func TestObserver_RecordsRoutePattern(t *testing.T) {
	var gotRoute atomic.Value
	rec := func(req shell.Request) { gotRoute.Store(req.Route) }

	serveTrack(t, routerRecordingWith(rec, http.StatusOK))

	if got := gotRoute.Load(); got != "/v1/tracks/{trackId}" {
		t.Fatalf("recorded route = %v, want /v1/tracks/{trackId}", got)
	}
}

func TestObserver_RecordsTheUnmatchedRouteOutsideARouter(t *testing.T) {
	gotRoute := "unset"
	rec := func(req shell.Request) { gotRoute = req.Route }
	h := httpserver.ObserveRequests(clock.Now, observer.New(rec))(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	serveTrack(t, h)

	if gotRoute != "unmatched" {
		t.Fatalf("recorded route = %q, want unmatched when no router matched", gotRoute)
	}
}

func TestObserver_RecordsResponseStatus(t *testing.T) {
	var gotStatus atomic.Int64
	rec := func(req shell.Request) { gotStatus.Store(int64(req.Status)) }

	serveTrack(t, routerRecordingWith(rec, http.StatusServiceUnavailable))

	if got := gotStatus.Load(); got != http.StatusServiceUnavailable {
		t.Fatalf("recorded status = %d, want %d", got, http.StatusServiceUnavailable)
	}
}

const allocTrials = 40

func steadyStateAllocs(f func()) float64 {
	fewest := math.MaxFloat64
	for range allocTrials {
		fewest = min(fewest, testing.AllocsPerRun(1, f))
	}
	return fewest
}

func capturingObserver(r *http.Request) (*http.Request, func(httpserver.Outcome)) {
	return r, func(httpserver.Outcome) { _ = r }
}

func TestObserver_RecordingIntoTheRegistryAllocatesNothingBeyondTheMeasurement(t *testing.T) {
	recording := routerWith(httpserver.ObserveRequests(clock.Now, observer.New(shell.New().Record)), http.StatusOK)
	measuringOnly := routerWith(httpserver.ObserveRequests(clock.Now, capturingObserver), http.StatusOK)
	serveTrack(t, recording)

	withRegistry := steadyStateAllocs(func() { serveTrack(t, recording) })
	withoutRegistry := steadyStateAllocs(func() { serveTrack(t, measuringOnly) })

	if withRegistry != withoutRegistry {
		t.Fatalf("a request recorded into a registry = %v allocs, one that is only measured = %v, want the same", withRegistry, withoutRegistry)
	}
}

func TestObserver_NamesTheTokenRouteThroughTheMountsTheAuthSurfaceIsServedBehind(t *testing.T) {
	reg := shell.New()
	routes := chi.NewRouter()
	routes.Post("/token", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) })
	surface := chi.NewRouter()
	surface.Use(httpserver.ObserveRequests(clock.Now, observer.New(reg.Record)))
	surface.Mount("/", routes)
	root := chi.NewRouter()
	root.Mount("/auth/v1", surface)

	root.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/auth/v1/token", nil))

	deltas := reg.Drain()
	if len(deltas) != 1 || deltas[0].Route != "POST /auth/v1/token" {
		t.Fatalf("outcome rows = %+v, want the one row POST /auth/v1/token the SLO reads", deltas)
	}
}

func meAnswering(reg *shell.Registry, status int, user, reason string) http.Handler {
	r := chi.NewRouter()
	r.Use(httpserver.ObserveRequests(clock.Now, observer.New(reg.Record)))
	r.Get("/v1/me", func(w http.ResponseWriter, req *http.Request) {
		if user != "" {
			httpserver.RecordRequestUser(req.Context(), user)
		}
		if reason != "" {
			httpserver.RecordRejectReason(req.Context(), reason)
		}
		w.WriteHeader(status)
	})
	return r
}

func rowsByRoute(deltas []core.OutcomeDelta) map[string]core.OutcomeDelta {
	rows := map[string]core.OutcomeDelta{}
	for _, d := range deltas {
		rows[d.Route] = d
	}
	return rows
}

func TestObserver_TheAuthenticatedRowHoldsEveryRequestThatCarriedAToken(t *testing.T) {
	cases := map[string]struct {
		status      int
		user        string
		reason      string
		wantCounted bool
	}{
		"a signed-in request counts":                       {status: http.StatusOK, user: "user-1", wantCounted: true},
		"a request with an expired token counts":           {status: http.StatusUnauthorized, reason: "expired", wantCounted: true},
		"a request with no user and no reason is left out": {status: http.StatusTooManyRequests},
		"a request with no bearer token is left out":       {status: http.StatusUnauthorized, reason: "missing"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			reg := shell.New()

			meAnswering(reg, c.status, c.user, c.reason).ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/me", nil))

			rows := rowsByRoute(reg.Drain())
			if me := rows["GET /v1/me"]; me.Count2xx+me.Count4xx != 1 {
				t.Fatalf("GET /v1/me = %+v, want the one request recorded", me)
			}
			auth, counted := rows[shell.AuthenticatedRoute]
			if counted != c.wantCounted || (counted && auth.Count2xx+auth.Count4xx != 1) {
				t.Errorf("%s row = %+v (present %v), want present %v with the one request", shell.AuthenticatedRoute, auth, counted, c.wantCounted)
			}
		})
	}
}

func TestObserver_FeedsTheOutcomesTheSLOsReadByMethodRouteRejectReasonAndAuthentication(t *testing.T) {
	reg := shell.New()
	r := chi.NewRouter()
	r.Use(httpserver.ObserveRequests(clock.Now, observer.New(reg.Record)))
	r.Route("/auth/v1", func(r chi.Router) {
		r.Post("/token", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) })
	})
	r.Get("/v1/me", func(w http.ResponseWriter, req *http.Request) {
		httpserver.RecordRejectReason(req.Context(), "expired")
		w.WriteHeader(http.StatusUnauthorized)
	})
	r.Get("/v1/ok", func(w http.ResponseWriter, req *http.Request) {
		httpserver.RecordRequestUser(req.Context(), "user-1")
		w.WriteHeader(http.StatusOK)
	})

	for _, call := range []struct{ method, path string }{{http.MethodPost, "/auth/v1/token"}, {http.MethodGet, "/v1/me"}, {http.MethodGet, "/v1/ok"}} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), call.method, call.path, nil))
	}

	got := map[string]core.OutcomeDelta{}
	for _, d := range reg.Drain() {
		got[d.Route] = d
	}
	if d := got["POST /auth/v1/token"]; d.Count4xx != 1 || d.Reasons["status_429"] != 1 {
		t.Errorf("POST /auth/v1/token = %+v, want one 4xx counted as status_429", d)
	}
	if d := got["GET /v1/me"]; d.Count4xx != 1 || d.Reasons["expired"] != 1 {
		t.Errorf("GET /v1/me = %+v, want one 4xx counted as expired", d)
	}
	if d := got[shell.AuthenticatedRoute]; d.Count2xx != 1 || d.Count4xx != 1 || d.Reasons["expired"] != 1 {
		t.Errorf("%s = %+v, want the signed-in 2xx and the expired 4xx, and not the token route", shell.AuthenticatedRoute, d)
	}
}
