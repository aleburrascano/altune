package observer_test

import (
	"altune/api/platform/requestmetrics"
	"altune/api/platform/requestmetrics/internal/adapters/memory"
	"altune/api/platform/requestmetrics/internal/adapters/observer"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/wiring"
	"altune/api/shared/background"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

var observedAt = time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)

func fixedNow() time.Time { return observedAt }

func onlyAnExpiredTokenWasCarried(rejectReason string) bool {
	return rejectReason == "expired"
}

func routerRecordingWith(record func(core.Request), status int) http.Handler {
	return routerWith(httpserver.ObserveRequests(fixedNow, observer.New(record, onlyAnExpiredTokenWasCarried).Observe), status)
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
	panicRec := func(core.Request) { panic("boom") }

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
	panicRec := func(core.Request) { panic("histogram exploded") }
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/tracks/42", nil)
	req = req.WithContext(logging.ContextWithCorrelationID(t.Context(), "corr-reqm-3"))

	routerRecordingWith(panicRec, http.StatusOK).ServeHTTP(httptest.NewRecorder(), req)

	var found []logging.CapturedRecord
	for _, r := range ring.Snapshot() {
		if r.Message == "requestmetrics.record_panic" {
			found = append(found, r)
		}
	}
	if len(found) != 1 {
		t.Fatalf("captured %d requestmetrics.record_panic records, want exactly 1: a metrics panic must not be silent", len(found))
	}
	if found[0].Level != slog.LevelError.String() || found[0].Attrs["corr_id"] != "corr-reqm-3" {
		t.Errorf("record = level %s corr_id %q, want ERROR with the request's corr_id", found[0].Level, found[0].Attrs["corr_id"])
	}
	if !strings.Contains(found[0].Attrs["panic"], "histogram exploded") {
		t.Errorf("panic = %q, want the recovered value", found[0].Attrs["panic"])
	}
}

func TestNew_RefusesAnObserverWithNothingToRecordInto(t *testing.T) {
	err := background.Try("new observer", func() { observer.New(nil, onlyAnExpiredTokenWasCarried) })

	var panicked *background.PanicError
	if !errors.As(err, &panicked) || panicked.Value != "requestmetrics: an observer needs a record func" {
		t.Errorf("New(nil) gave %v, want a panic that names the missing record func", err)
	}
}

func TestNew_RefusesAnObserverThatCannotTellWhichRejectedRequestsCarriedAToken(t *testing.T) {
	err := background.Try("new observer", func() { observer.New(func(core.Request) {}, nil) })

	var panicked *background.PanicError
	if !errors.As(err, &panicked) || panicked.Value != "requestmetrics: an observer needs to know which rejected requests carried a token" {
		t.Errorf("New with no token rule gave %v, want a panic that names the missing rule", err)
	}
}

const allocRuns = 200

func capturingObserver(r *http.Request) (*http.Request, func(httpserver.Outcome)) {
	return r, func(httpserver.Outcome) { _ = r }
}

func observeOnce(observe httpserver.Observer, req *http.Request) {
	_, done := observe(req)
	done(httpserver.Outcome{Method: http.MethodGet, Route: "/v1/tracks/{trackId}", Status: http.StatusOK, Duration: time.Millisecond})
}

type keptRows struct {
	*memory.OutcomeStore
	rows []core.OutcomeDelta
}

func (s *keptRows) Add(ctx context.Context, deltas []core.OutcomeDelta) error {
	s.rows = append(s.rows, deltas...)
	if err := s.OutcomeStore.Add(ctx, deltas); err != nil {
		return fmt.Errorf("keep the rows: %w", err)
	}
	return nil
}

type measured struct {
	module *requestmetrics.Module
	kept   *keptRows
}

func newMeasured() measured {
	kept := &keptRows{OutcomeStore: memory.NewOutcomeStore()}
	return measured{
		module: wiring.Build(wiring.Parts{Now: fixedNow, Store: kept, Metrics: telemetry.NewRegistry(), CarriedToken: onlyAnExpiredTokenWasCarried}),
		kept:   kept,
	}
}

func (m measured) flushed(t *testing.T) []core.OutcomeDelta {
	t.Helper()
	if err := m.module.Flush(t.Context()); err != nil {
		t.Fatalf("Flush: %v", err)
	}
	return m.kept.rows
}

func TestObserver_RecordingIntoTheRecorderAllocatesNothingBeyondTheMeasurement(t *testing.T) {
	recording := httpserver.Observer(newMeasured().module.Observe)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/tracks/42", http.NoBody)
	observeOnce(recording, req)

	withRecorder := testing.AllocsPerRun(allocRuns, func() { observeOnce(recording, req) })
	withoutRecorder := testing.AllocsPerRun(allocRuns, func() { observeOnce(capturingObserver, req) })

	if withRecorder != withoutRecorder {
		t.Fatalf("a request recorded into a recorder = %v allocs, one that is only measured = %v, want the same", withRecorder, withoutRecorder)
	}
}

func TestObserver_NamesTheTokenRouteThroughTheMountsTheAuthSurfaceIsServedBehind(t *testing.T) {
	m := newMeasured()
	routes := chi.NewRouter()
	routes.Post("/token", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) })
	surface := chi.NewRouter()
	surface.Use(httpserver.ObserveRequests(fixedNow, m.module.Observe))
	surface.Mount("/", routes)
	root := chi.NewRouter()
	root.Mount("/auth/v1", surface)

	root.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/auth/v1/token", nil))

	deltas := m.flushed(t)
	if len(deltas) != 1 || deltas[0].Row != "POST /auth/v1/token" {
		t.Fatalf("outcome rows = %+v, want the one row POST /auth/v1/token the SLO reads", deltas)
	}
}

type meAnswer struct {
	status       int
	user, reason string
}

func meAnswering(m measured, answer meAnswer) http.Handler {
	r := chi.NewRouter()
	r.Use(httpserver.ObserveRequests(fixedNow, m.module.Observe))
	r.Get("/v1/me", func(w http.ResponseWriter, req *http.Request) {
		if answer.user != "" {
			httpserver.RecordRequestUser(req.Context(), answer.user)
		}
		if answer.reason != "" {
			httpserver.RecordRejectReason(req.Context(), answer.reason)
		}
		w.WriteHeader(answer.status)
	})
	return r
}

func rowsByRoute(deltas []core.OutcomeDelta) map[core.RowName]core.OutcomeDelta {
	rows := map[core.RowName]core.OutcomeDelta{}
	for _, d := range deltas {
		rows[d.Row] = d
	}
	return rows
}

func TestObserver_TheAuthenticatedRowHoldsEveryRequestThatCarriedAToken(t *testing.T) {
	cases := map[string]struct {
		answer      meAnswer
		wantCounted bool
	}{
		"a signed-in request counts":                       {answer: meAnswer{status: http.StatusOK, user: "user-1"}, wantCounted: true},
		"a request with an expired token counts":           {answer: meAnswer{status: http.StatusUnauthorized, reason: "expired"}, wantCounted: true},
		"a request with no user and no reason is left out": {answer: meAnswer{status: http.StatusTooManyRequests}},
		"a request with no bearer token is left out":       {answer: meAnswer{status: http.StatusUnauthorized, reason: "missing"}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			m := newMeasured()

			meAnswering(m, c.answer).ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/me", nil))

			rows := rowsByRoute(m.flushed(t))
			if me := rows["GET /v1/me"]; me.Count2xx+me.Count4xx != 1 {
				t.Fatalf("GET /v1/me = %+v, want the one request recorded", me)
			}
			auth, counted := rows["any authenticated"]
			if counted != c.wantCounted || (counted && auth.Count2xx+auth.Count4xx != 1) {
				t.Errorf("any authenticated row = %+v (present %v), want present %v with the one request", auth, counted, c.wantCounted)
			}
		})
	}
}

func TestObserver_FeedsTheOutcomesTheSLOsReadByMethodRouteAndRejectReason(t *testing.T) {
	m := newMeasured()
	r := chi.NewRouter()
	r.Use(httpserver.ObserveRequests(fixedNow, m.module.Observe))
	r.Route("/auth/v1", func(r chi.Router) {
		r.Post("/token", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) })
	})
	r.Get("/v1/me", func(w http.ResponseWriter, req *http.Request) {
		httpserver.RecordRejectReason(req.Context(), "expired")
		w.WriteHeader(http.StatusUnauthorized)
	})

	for _, call := range []struct{ method, path string }{{http.MethodPost, "/auth/v1/token"}, {http.MethodGet, "/v1/me"}} {
		r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), call.method, call.path, nil))
	}

	got := rowsByRoute(m.flushed(t))
	if d := got["POST /auth/v1/token"]; d.Count4xx != 1 || d.Reasons["status_429"] != 1 {
		t.Errorf("POST /auth/v1/token = %+v, want one 4xx counted as status_429", d)
	}
	if d := got["GET /v1/me"]; d.Count4xx != 1 || d.Reasons["expired"] != 1 {
		t.Errorf("GET /v1/me = %+v, want one 4xx counted as expired", d)
	}
}
