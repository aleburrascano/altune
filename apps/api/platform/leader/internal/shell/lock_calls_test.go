package shell_test

import (
	"altune/api/platform/leader"
	"altune/api/shared/telemetry"
	"errors"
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
	lost, refused := newSession(), newSession()
	lost.lockLost = true
	refused.lockErr = errors.New("connection reset by peer")
	cases := []struct {
		name  string
		store *store
		calls map[string]int64
	}{
		{"a win held until shutdown", storeOf(newSession()), map[string]int64{"acquire.ok": 1, "try_lock.ok": 1, "unlock.ok": 1}},
		{"a lost race", storeOf(lost), map[string]int64{"acquire.ok": 1, "try_lock.contended": 1}},
		{"a failed lock query", storeOf(refused), map[string]int64{"acquire.ok": 1, "try_lock.error": 1}},
		{"a failed pool acquire", &store{err: errors.New("pool exhausted"), acquired: newSignal()}, map[string]int64{"acquire.error": 1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spans := recordSpans(t)
			synctest.Test(t, func(t *testing.T) {
				metrics := telemetry.NewRegistry()

				runOneTick(t, tc.store, func(d *leader.Deps) { d.Metrics = metrics })

				checkLockCalls(t, spans, metrics, tc.calls)
			})
		})
	}
}

func checkLockCalls(t *testing.T, spans *tracetest.SpanRecorder, metrics *telemetry.Registry, want map[string]int64) {
	t.Helper()
	if got := metrics.LabeledCounter("leader_lock_calls_total").Values(); !maps.Equal(got, want) {
		t.Errorf("lock calls by result = %v, want %v", got, want)
	}
	ended := map[string]int64{}
	for _, span := range spans.Ended() {
		ended[span.Name()]++
	}
	for call, n := range want {
		name, _, _ := strings.Cut(call, ".")
		if ended["leader.lock."+name] != n {
			t.Errorf("spans = %v, want %d leader.lock.%s", ended, n, name)
		}
		if timed := metrics.Histogram("leader_lock_"+name+"_ms", nil).Snapshot().Count; timed != uint64(n) {
			t.Errorf("leader_lock_%s_ms timed %d calls, want %d", name, timed, n)
		}
	}
}
