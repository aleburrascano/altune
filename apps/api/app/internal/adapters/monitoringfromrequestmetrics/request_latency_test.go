package monitoringfromrequestmetrics_test

import (
	"altune/api/app/internal/adapters/monitoringfromrequestmetrics"
	"altune/api/platform/monitoring"
	"altune/api/platform/requestmetrics/requestmetricstest"
	"altune/api/shared/httpserver"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

var servedAt = time.Date(2026, 12, 11, 10, 30, 0, 0, time.UTC)

func fixedNow() time.Time { return servedAt }

func TestRequestLatency_CarriesEveryCountBucketAndStatusClassOfARoute(t *testing.T) {
	requestMetrics := requestmetricstest.New(requestmetricstest.Deps{Now: fixedNow})
	observe := requestMetrics.Observe
	for _, served := range []struct {
		d      time.Duration
		status int
	}{{5 * time.Millisecond, 200}, {7 * time.Millisecond, 404}, {9 * time.Millisecond, 503}} {
		_, done := observe(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/tracks/1", http.NoBody))
		done(httpserver.Outcome{Method: http.MethodGet, Route: "/v1/tracks/{id}", Status: served.status, Duration: served.d})
	}

	got := monitoringfromrequestmetrics.NewRequestLatency(requestMetrics).RequestLatency()

	want := requestMetrics.Snapshot().Routes["/v1/tracks/{id}"]
	route, ok := got.Routes["/v1/tracks/{id}"]
	if !ok {
		t.Fatalf("route missing from %+v", got)
	}
	if route.Count != want.Count || route.SumMs != want.SumMs {
		t.Errorf("count/sum = %d/%d, want %d/%d", route.Count, route.SumMs, want.Count, want.SumMs)
	}
	if route.Status != (monitoring.StatusClasses{Count2xx: want.Status.Count2xx, Count4xx: want.Status.Count4xx, Count5xx: want.Status.Count5xx}) {
		t.Errorf("status = %+v, want %+v", route.Status, want.Status)
	}
	if len(route.Buckets) != len(want.Buckets) || len(route.Buckets) == 0 {
		t.Fatalf("buckets = %d, want %d", len(route.Buckets), len(want.Buckets))
	}
	for i, b := range route.Buckets {
		if b.LeMs != want.Buckets[i].LeMs || b.Count != want.Buckets[i].Count {
			t.Errorf("bucket %d = %+v, want %+v", i, b, want.Buckets[i])
		}
	}
}

func TestRequestLatency_AModuleThatObservedNothingCountsNoRequestOnAnyRoute(t *testing.T) {
	got := monitoringfromrequestmetrics.NewRequestLatency(requestmetricstest.New(requestmetricstest.Deps{Now: fixedNow})).RequestLatency()

	for route, latency := range got.Routes {
		if latency.Count != 0 {
			t.Errorf("route %q count = %d, want 0", route, latency.Count)
		}
	}
}
