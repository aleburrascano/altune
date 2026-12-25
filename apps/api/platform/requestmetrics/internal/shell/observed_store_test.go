package shell_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"maps"
	"testing"
	"time"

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

func ticking(step time.Duration) clock.Func {
	at := flushAt
	return func() time.Time {
		at = at.Add(step)
		return at
	}
}

type answers struct{ err error }

func (a *answers) Add(context.Context, []core.OutcomeDelta) error { return a.err }

func (a *answers) Counts(context.Context, core.OutcomeQuery) (core.OutcomeCounts, error) {
	return core.OutcomeCounts{}, a.err
}

func TestObserveStore_EachStoreCallIsASpanWithItsDurationAndResult(t *testing.T) {
	spans := recordSpans(t)
	metrics := telemetry.NewRegistry()
	answer := &answers{}
	store := shell.ObserveStore(answer, ticking(7*time.Millisecond), metrics)
	results := map[string]error{
		"ok":          nil,
		"unavailable": core.ErrOutcomeStoreUnavailable,
		"refused":     core.ErrOutcomeRefused,
		"unreadable":  core.ErrOutcomeUnreadable,
		"error":       errors.New("a fault the store names no kind for"),
	}
	for _, err := range results {
		answer.err = err
		if got := store.Add(t.Context(), []core.OutcomeDelta{{Hour: flushAt, Row: "GET /r", Count2xx: 1}}); !errors.Is(got, err) {
			t.Fatalf("Add answered %v, want the store's own answer %v", got, err)
		}
	}
	answer.err = nil
	if _, err := store.Counts(t.Context(), core.OutcomeQuery{}); err != nil {
		t.Fatalf("Counts answered %v, want the store's own answer <nil>", err)
	}

	ended := map[string]int{}
	for _, s := range spans.Ended() {
		ended[s.Name()+" "+s.Status().Code.String()]++
	}
	wantSpans := map[string]int{"requestmetrics.store.add Error": 4, "requestmetrics.store.add Unset": 1, "requestmetrics.store.counts Unset": 1}
	if !maps.Equal(ended, wantSpans) {
		t.Errorf("spans by name and status = %v, want %v", ended, wantSpans)
	}
	wantCalls := map[string]int64{"add.ok": 1, "add.unavailable": 1, "add.refused": 1, "add.unreadable": 1, "add.error": 1, "counts.ok": 1}
	if got := metrics.LabeledCounter(shell.StoreCallsVar).Values(); !maps.Equal(got, wantCalls) {
		t.Errorf("store calls by result = %v, want %v", got, wantCalls)
	}
	for name, calls := range map[string]uint64{shell.StoreAddMsVar: 5, shell.StoreCountsMsVar: 1} {
		if got := metrics.Histogram(name, nil).Snapshot(); got.Count != calls || got.Sum != 7*calls {
			t.Errorf("%s holds %d calls of %d ms in all, want %d calls of 7 ms each", name, got.Count, got.Sum, calls)
		}
	}
}
