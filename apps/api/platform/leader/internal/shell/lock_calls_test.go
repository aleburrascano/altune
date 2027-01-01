package shell_test

import (
	"altune/api/platform/leader"
	"altune/api/platform/leader/leadertest"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"log/slog"
	"maps"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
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

type spanLog struct {
	mu    sync.Mutex
	spans map[string][]trace.SpanContext
}

func newSpanLog() *spanLog { return &spanLog{spans: map[string][]trace.SpanContext{}} }

func (h *spanLog) Enabled(context.Context, slog.Level) bool { return true }

func (h *spanLog) Handle(ctx context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.spans[r.Message] = append(h.spans[r.Message], trace.SpanContextFromContext(ctx))
	return nil
}

func (h *spanLog) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h *spanLog) WithGroup(string) slog.Handler { return h }

func (h *spanLog) of(event string) []trace.SpanContext {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.spans[event]
}

type loggedFailure struct {
	name   string
	store  *store
	event  string
	failed string
}

func loggedFailures() []loggedFailure {
	var cases []loggedFailure
	for _, c := range acquireFailures() {
		cases = append(cases, loggedFailure{name: c.name, store: c.store, event: c.event, failed: c.failed})
	}
	ping, unlock := newSession(), newSession()
	ping.pingErr = errors.New("session terminated")
	unlock.unlockErr = errors.New("unlock refused")
	return append(cases,
		loggedFailure{name: "a failed ping", store: storeOf(ping), event: "leader.lost", failed: "ping"},
		loggedFailure{name: "a failed unlock", store: storeOf(unlock), event: "leader.unlock_failed", failed: "unlock"},
	)
}

func TestElection_EachFailureIsLoggedInsideTheSpanOfTheCallThatFailed(t *testing.T) {
	for _, tc := range loggedFailures() {
		t.Run(tc.name, func(t *testing.T) {
			spans := recordSpans(t)
			synctest.Test(t, func(t *testing.T) {
				logged := newSpanLog()
				e := newElection(t, leadertest.Deps(tc.store.locks(), every(fastInterval), func(d *leader.Deps) { d.Logger = slog.New(logged) }))
				e.Start(t.Context())
				time.Sleep(2 * fastInterval)
				synctest.Wait()

				e.Shutdown(t.Context())

				tc.check(t, logged, spans)
			})
		})
	}
}

func (tc loggedFailure) check(t *testing.T, logged *spanLog, spans *tracetest.SpanRecorder) {
	t.Helper()
	records := logged.of(tc.event)
	if len(records) == 0 {
		t.Fatalf("no %s line was logged", tc.event)
	}
	call := "leader.lock." + tc.failed
	for _, record := range records {
		if !record.IsValid() {
			t.Errorf("%s was logged in span %q, outside any span, so no trace_id can be stamped on it; want it inside the %s span or its parent", tc.event, record.SpanID(), call)
			continue
		}
		if !holdsCall(spans.Ended(), record, call) {
			t.Errorf("%s was logged in span %s, which is neither a %s span nor its parent", tc.event, record.SpanID(), call)
		}
	}
}

func holdsCall(ended []sdktrace.ReadOnlySpan, record trace.SpanContext, call string) bool {
	for _, span := range ended {
		if span.Name() != call || span.SpanContext().TraceID() != record.TraceID() {
			continue
		}
		if span.SpanContext().SpanID() == record.SpanID() || span.Parent().SpanID() == record.SpanID() {
			return true
		}
	}
	return false
}
