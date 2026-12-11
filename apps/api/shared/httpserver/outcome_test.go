package httpserver_test

import (
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/timingtest"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func recordingObserver(seen *[]httpserver.Outcome) httpserver.Observer {
	return func(r *http.Request) (*http.Request, func(httpserver.Outcome)) {
		return r, func(o httpserver.Outcome) { *seen = append(*seen, o) }
	}
}

func TestObserveRequests_EveryObserverReadsTheSameOutcomeFromOneMeasurement(t *testing.T) {
	var first, second []httpserver.Outcome
	reads := 0
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	now := func() time.Time {
		reads++
		return base.Add(time.Duration(reads-1) * 250 * time.Millisecond)
	}
	router := chi.NewRouter()
	router.Use(httpserver.ObserveRequests(now, recordingObserver(&first), recordingObserver(&second)))
	router.Get("/tracks/{id}", func(w http.ResponseWriter, r *http.Request) {
		httpserver.RecordRequestUser(r.Context(), "user-9")
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("abc"))
	})

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/tracks/7", nil))

	want := httpserver.Outcome{
		Method: http.MethodGet, Path: "/tracks/7", Route: "/tracks/{id}",
		Status: http.StatusTeapot, Bytes: 3, Duration: 250 * time.Millisecond, UserID: "user-9",
	}
	if len(first) != 1 || len(second) != 1 || first[0] != want || second[0] != want {
		t.Fatalf("outcomes = %+v and %+v, want one identical %+v each", first, second, want)
	}
	if reads != 2 {
		t.Fatalf("clock read %d times, want 2 (start and end of one measurement)", reads)
	}
}

func TestRecordRejectReason_ReachesTheOutcomeAndIsANoOpOutsideARequest(t *testing.T) {
	var seen []httpserver.Outcome
	router := chi.NewRouter()
	router.Use(httpserver.ObserveRequests(clock.Now, recordingObserver(&seen)))
	router.Get("/guarded", func(w http.ResponseWriter, r *http.Request) {
		httpserver.RecordRejectReason(r.Context(), "expired")
		w.WriteHeader(http.StatusUnauthorized)
	})
	router.Get("/open", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/guarded", nil))
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/open", nil))
	httpserver.RecordRejectReason(t.Context(), "expired")

	if len(seen) != 2 || seen[0].RejectReason != "expired" || seen[1].RejectReason != "" {
		t.Fatalf("outcomes = %+v, want the reason on the guarded request only", seen)
	}
}

func TestObserveRoutes_OnlyTheRoutesUnderItAreObservedAndShareTheOneMeasurement(t *testing.T) {
	var global, routed []httpserver.Outcome
	router := chi.NewRouter()
	router.Use(httpserver.ObserveRequests(clock.Now, recordingObserver(&global)))
	router.Group(func(r chi.Router) {
		r.Use(httpserver.ObserveRoutes(recordingObserver(&routed)))
		r.Get("/observed", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) })
	})
	router.Get("/plain", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/plain", nil))
	if len(routed) != 0 {
		t.Fatalf("a route outside the group was observed: %+v", routed)
	}
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/observed", nil))

	if len(global) != 2 || len(routed) != 1 {
		t.Fatalf("global = %d outcomes, routed = %d, want 2 and 1", len(global), len(routed))
	}
	if routed[0] != global[1] || routed[0].Route != "/observed" || routed[0].Status != http.StatusAccepted {
		t.Errorf("routed outcome = %+v, want the global measurement of the same request %+v", routed[0], global[1])
	}
}

func TestObserveRequests_FinishersRunInReverseOrderAndAPanickingOneDoesNotStopTheRest(t *testing.T) {
	var order []string
	observer := func(name string, boom bool) httpserver.Observer {
		return func(r *http.Request) (*http.Request, func(httpserver.Outcome)) {
			return r, func(httpserver.Outcome) {
				order = append(order, name)
				if boom {
					panic("observer blew up")
				}
			}
		}
	}
	handler := httpserver.ObserveRequests(clock.Now, observer("outer", false), observer("middle", true), observer("inner", false))(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want the response untouched by an observer panic", rec.Code)
	}
	if got := order; len(got) != 3 || got[0] != "inner" || got[1] != "middle" || got[2] != "outer" {
		t.Fatalf("finish order = %v, want inner, middle, outer", got)
	}
}

func TestObserveRequests_AnObserverMayDeclineARequest(t *testing.T) {
	declining := func(r *http.Request) (*http.Request, func(httpserver.Outcome)) { return r, nil }
	handler := httpserver.ObserveRequests(clock.Now, declining)(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))
}

func TestObserveRequests_RefusesANilClock(t *testing.T) {
	timingtest.ExpectPanic(t, "ObserveRequests(nil) did not panic, want a refusal at construction", func() {
		httpserver.ObserveRequests(nil)
	})
}
