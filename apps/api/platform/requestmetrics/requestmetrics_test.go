package requestmetrics_test

import (
	"altune/api/platform/requestmetrics"
	"altune/api/platform/requestmetrics/requestmetricstest"
	"altune/api/shared/httpserver"
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"go.yaml.in/yaml/v3"
)

type routeSource struct {
	Route           string `yaml:"route"`
	NotStatus       int    `yaml:"notStatus"`
	NotRejectReason string `yaml:"notRejectReason"`
}

func goodRouteSourceOf(t *testing.T, node map[string]any) (routeSource, bool) {
	t.Helper()
	source, ok := node["metricSource"].(map[string]any)
	if !ok || source["metricSourceRef"] != "api-routes" {
		return routeSource{}, false
	}
	raw, err := yaml.Marshal(source["spec"])
	var spec routeSource
	if err == nil {
		err = yaml.Unmarshal(raw, &spec)
	}
	if err != nil {
		t.Fatalf("read the api-routes spec %v: %v", source["spec"], err)
	}
	return spec, spec.NotStatus != 0 || spec.NotRejectReason != ""
}

func goodRouteSourcesIn(t *testing.T, node any) []routeSource {
	t.Helper()
	var found []routeSource
	switch v := node.(type) {
	case map[string]any:
		if spec, ok := goodRouteSourceOf(t, v); ok {
			found = append(found, spec)
		}
		for _, child := range v {
			found = append(found, goodRouteSourcesIn(t, child)...)
		}
	case []any:
		for _, child := range v {
			found = append(found, goodRouteSourcesIn(t, child)...)
		}
	}
	return found
}

func sloRouteSources(t *testing.T) []routeSource {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "..", "spec", "slo", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("find the SLO specs: %d files, %v", len(files), err)
	}
	var sources []routeSource
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		decoder := yaml.NewDecoder(bytes.NewReader(raw))
		var doc any
		err = decoder.Decode(&doc)
		for ; err == nil; err = decoder.Decode(&doc) {
			sources = append(sources, goodRouteSourcesIn(t, doc)...)
			doc = nil
		}
		if !errors.Is(err, io.EOF) {
			t.Fatalf("parse %s: %v", file, err)
		}
	}
	if len(sources) == 0 {
		t.Fatal("the SLO specs name no api-routes source with a status or reason to leave out")
	}
	return sources
}

func badRequestsOf(source routeSource) requestmetrics.BadRequests {
	if source.NotStatus != 0 {
		return requestmetrics.BadStatus(source.NotStatus)
	}
	return requestmetrics.BadRejectReason(source.NotRejectReason)
}

func outcomesFor(source routeSource) (good, bad httpserver.Outcome) {
	good = httpserver.Outcome{Method: http.MethodGet, Route: "/v1/me", Status: http.StatusOK, UserID: "user-1"}
	if method, route, ok := strings.Cut(source.Route, " "); ok && strings.HasPrefix(route, "/") {
		good = httpserver.Outcome{Method: method, Route: route, Status: http.StatusOK}
	}
	bad = good
	bad.UserID = ""
	bad.Status, bad.RejectReason = http.StatusUnauthorized, source.NotRejectReason
	if source.NotStatus != 0 {
		bad.Status, bad.RejectReason = source.NotStatus, ""
	}
	return good, bad
}

func TestModule_CountsEveryRouteRowTheSLOSpecsReadWithTheirBadRequestsApart(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)
	for _, source := range sloRouteSources(t) {
		t.Run(source.Route, func(t *testing.T) {
			module := requestmetricstest.New(requestmetricstest.Deps{
				Now:          func() time.Time { return at },
				CarriedToken: func(rejectReason string) bool { return rejectReason != "" },
			})
			good, bad := outcomesFor(source)
			for _, outcome := range []httpserver.Outcome{good, good, bad} {
				_, done := module.Observe(httptest.NewRequestWithContext(t.Context(), outcome.Method, "/", http.NoBody))
				done(outcome)
			}
			if err := module.Flush(t.Context()); err != nil {
				t.Fatalf("Flush: %v", err)
			}

			got, err := module.Counts(t.Context(), requestmetrics.OutcomeFilter{
				Row: requestmetrics.RowName(source.Route), Bad: badRequestsOf(source),
				Since: at.Truncate(time.Hour), Until: at.Truncate(time.Hour).Add(time.Hour),
			})

			if err != nil || got.Total() != 3 || got.Good() != 2 {
				t.Errorf("counts of the SLO row %q leaving out status %d and reason %q = %d in all and %d good, %v; want 3 in all and 2 good",
					source.Route, source.NotStatus, source.NotRejectReason, got.Total(), got.Good(), err)
			}
		})
	}
}

func TestModule_CountsARequestNoRouteMatchedUnderUnmatched(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)
	fixedNow := func() time.Time { return at }
	module := requestmetricstest.New(requestmetricstest.Deps{Now: fixedNow})
	router := chi.NewRouter()
	router.Use(httpserver.ObserveRequests(fixedNow, module.Observe))
	router.Get("/v1/known", func(http.ResponseWriter, *http.Request) {})

	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/no/such/route", http.NoBody))

	routes := module.Snapshot().Routes
	if got := routes["unmatched"].Count; got != 1 || len(routes) != 2 {
		t.Fatalf("requests counted under unmatched = %d of routes %+v, want 1 and no route of its own for the request no route matched", got, routes)
	}
}

func FuzzObserve_AnyClientMethodAndRouteMakeARowTheTableHolds(f *testing.F) {
	f.Add("GET", "/v1/tracks/{trackId}", 200, "")
	f.Add("get", "", 404, "")
	f.Add("\xff\xfe", strings.Repeat("é", 201), 401, "expired")
	f.Add("BREW", "unmatched", 600, "\x00")
	at := time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)
	f.Fuzz(func(t *testing.T, method, route string, status int, rejectReason string) {
		module := requestmetricstest.New(requestmetricstest.Deps{Now: func() time.Time { return at }})
		_, done := module.Observe(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", http.NoBody))
		done(httpserver.Outcome{Method: method, Route: route, Status: status, RejectReason: rejectReason, UserID: "user-1"})

		err := module.Flush(t.Context())
		got, countErr := module.Counts(t.Context(), requestmetrics.OutcomeFilter{
			Row: "any authenticated", Bad: requestmetrics.BadStatus(500), Since: at.Truncate(time.Hour), Until: at.Truncate(time.Hour).Add(time.Hour),
		})

		want := uint64(0)
		if (status >= 200 && status < 300) || (status >= 400 && status < 600) {
			want = 1
		}
		if err != nil || countErr != nil || got.Total() != want {
			t.Errorf("a request of method %q, route %q, status %d and reason %q gave Flush %v and an authenticated count of %d, %v; want a row the table holds, counting %d: a 2xx, 4xx or 5xx once, any other status not",
				method, route, status, rejectReason, err, got.Total(), countErr, want)
		}
	})
}

func TestNewModule_StartsWithOnlyTheUnmatchedAndOverflowRoutesWhateverAnotherModuleSaw(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)
	fixedNow := func() time.Time { return at }
	used := requestmetricstest.New(requestmetricstest.Deps{Now: fixedNow})
	_, done := used.Observe(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/used/1", http.NoBody))
	done(httpserver.Outcome{Method: http.MethodGet, Route: "/v1/used/{id}", Status: http.StatusOK, Duration: time.Millisecond})

	routes := requestmetricstest.New(requestmetricstest.Deps{Now: fixedNow}).Snapshot().Routes

	unmatched, hasUnmatched := routes["unmatched"]
	overflow, hasOverflow := routes["overflow"]
	if len(routes) != 2 || !hasUnmatched || !hasOverflow || unmatched.Count != 0 || overflow.Count != 0 {
		t.Fatalf("a new module's routes = %+v, want only unmatched and overflow, both at zero", routes)
	}
}
