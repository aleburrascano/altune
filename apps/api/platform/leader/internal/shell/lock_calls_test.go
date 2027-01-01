package shell_test

import (
	"altune/api/platform/leader"
	"altune/api/shared/telemetry"
	"maps"
	"strings"
	"testing"
	"testing/synctest"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func recordSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })
	return recorder
}

func TestElection_EachLockCallIsASpanWithItsDurationAndResult(t *testing.T) {
	for _, tc := range acquireCases() {
		t.Run(tc.name, func(t *testing.T) {
			spans := recordSpans(t)
			synctest.Test(t, func(t *testing.T) {
				metrics := telemetry.NewRegistry()

				runOneTick(t, tc.store, func(d *leader.Deps) { d.Metrics = metrics })

				lockCalls{spans: spans, metrics: metrics}.check(t, tc.calls)
			})
		})
	}
}

type lockCalls struct {
	spans   *tracetest.SpanRecorder
	metrics *telemetry.Registry
}

func (r lockCalls) check(t *testing.T, want map[string]int64) {
	t.Helper()
	if got := r.metrics.LabeledCounter("leader_lock_calls_total").Values(); !maps.Equal(got, want) {
		t.Errorf("lock calls by result = %v, want %v", got, want)
	}
	ended := map[string]int64{}
	for _, span := range r.spans.Ended() {
		ended[span.Name()]++
	}
	for call, n := range want {
		name, _, _ := strings.Cut(call, ".")
		if ended["leader.lock."+name] != n {
			t.Errorf("spans = %v, want %d leader.lock.%s", ended, n, name)
		}
		if timed := r.metrics.Histogram("leader_lock_"+name+"_ms", nil).Snapshot().Count; timed != uint64(n) {
			t.Errorf("leader_lock_%s_ms timed %d calls, want %d", name, timed, n)
		}
	}
}
