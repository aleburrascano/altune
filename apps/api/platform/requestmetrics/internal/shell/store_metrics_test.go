package shell_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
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

func lasting(milliseconds ...int64) clock.Func {
	at, started := flushAt, false
	return func() time.Time {
		if started {
			at = at.Add(time.Duration(milliseconds[0]) * time.Millisecond)
			milliseconds = milliseconds[1:]
		}
		started = !started
		return at
	}
}

type answers struct{ err error }

func (a *answers) Add(context.Context, []core.OutcomeDelta) error { return a.err }

func (a *answers) Counts(context.Context, core.OutcomeQuery) (core.OutcomeCounts, error) {
	return core.OutcomeCounts{}, a.err
}

func TestStoreMetrics_RefusesAMissingPartWhenItIsBuilt(t *testing.T) {
	cases := map[string]struct {
		registry *telemetry.Registry
		store    ports.OutcomeStore
		now      clock.Func
		missing  string
	}{
		"no registry":                   {store: &answers{}, now: fixedNow, missing: "the metrics registry is missing"},
		"no store to measure":           {registry: telemetry.NewRegistry(), now: fixedNow, missing: "the outcome store is missing"},
		"no clock to time the calls by": {registry: telemetry.NewRegistry(), store: &answers{}, missing: "the clock is missing"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			var err error
			panicked := background.Try(name, func() {
				var metrics *shell.StoreMetrics
				if metrics, err = shell.NewStoreMetrics(c.registry); err == nil {
					_, err = metrics.Measure(c.store, c.now)
				}
			})

			if panicked != nil || !errors.Is(err, core.ErrMisconfigured) || !strings.Contains(fmt.Sprint(err), c.missing) {
				t.Errorf("building store metrics with %s = panic %v and error %v, want ErrMisconfigured that says %q", name, panicked, err, c.missing)
			}
		})
	}
}

func TestStoreMetrics_EachStoreCallIsASpanWithItsDurationAndResult(t *testing.T) {
	spans := recordSpans(t)
	answer := &answers{}
	metrics, store := measured(t, answer, ticking(7*time.Millisecond))
	results := map[string]error{
		"ok":          nil,
		"unavailable": core.ErrOutcomeStoreUnavailable,
		"refused":     core.ErrOutcomeRefused,
		"unreadable":  core.ErrOutcomeUnreadable,
		"error":       errors.New("a fault the store names no kind for"),
	}
	for _, err := range results {
		answer.err = err
		if got := store.Add(t.Context(), []core.OutcomeDelta{{Hour: core.HourOf(flushAt), Row: "GET /r", Count2xx: 1}}); !errors.Is(got, err) {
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
	got := metrics.StoreHealth()
	wantCalls := map[string]int64{"add.ok": 1, "add.unavailable": 1, "add.refused": 1, "add.unreadable": 1, "add.error": 1, "counts.ok": 1}
	if !maps.Equal(got.StoreCalls, wantCalls) {
		t.Errorf("store calls by result = %v, want %v", got.StoreCalls, wantCalls)
	}
	for name, c := range map[string]struct {
		times shell.StoreCallTimes
		calls uint64
	}{"adds": {got.StoreAdd, 5}, "counts": {got.StoreCounts, 1}} {
		if c.times.Count != c.calls || c.times.SumMs != 7*c.calls {
			t.Errorf("the timed %s hold %d calls of %d ms in all, want %d calls of 7 ms each", name, c.times.Count, c.times.SumMs, c.calls)
		}
	}
}

func spanAttributes(s sdktrace.ReadOnlySpan) string {
	attrs := make([]string, 0, len(s.Attributes()))
	for _, kv := range s.Attributes() {
		attrs = append(attrs, string(kv.Key)+"="+kv.Value.String())
	}
	slices.Sort(attrs)
	return strings.Join(attrs, " ")
}

func TestStoreMetrics_EachStoreSpanNamesTheTableAndABatchByTheDatabaseConventions(t *testing.T) {
	rows := func(n int) []core.OutcomeDelta {
		deltas := make([]core.OutcomeDelta, n)
		for i := range deltas {
			deltas[i] = core.OutcomeDelta{Hour: core.HourOf(flushAt), Row: core.RowName(fmt.Sprintf("GET /r%d", i)), Count2xx: 1}
		}
		return deltas
	}
	cases := map[string]struct {
		call func(ports.OutcomeStore) error
		want string
	}{
		"an add of 3 rows is a batch of 3": {
			call: func(s ports.OutcomeStore) error { return s.Add(t.Context(), rows(3)) },
			want: "db.collection.name=route_outcomes db.operation.batch.size=3",
		},
		"an add of 1 row is no batch": {
			call: func(s ports.OutcomeStore) error { return s.Add(t.Context(), rows(1)) },
			want: "db.collection.name=route_outcomes",
		},
		"a count reads the table": {
			call: func(s ports.OutcomeStore) error { _, err := s.Counts(t.Context(), core.OutcomeQuery{}); return err },
			want: "db.collection.name=route_outcomes",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			spans := recordSpans(t)
			_, store := measured(t, &answers{}, fixedNow)

			if err := c.call(store); err != nil {
				t.Fatalf("the store call answered %v, want <nil>", err)
			}

			ended := spans.Ended()
			if len(ended) != 1 || spanAttributes(ended[0]) != c.want {
				got := make([]string, 0, len(ended))
				for _, s := range ended {
					got = append(got, spanAttributes(s))
				}
				t.Errorf("span attributes = %q, want one span with %q", got, c.want)
			}
		})
	}
}

func TestStoreMetrics_StoreHealthReadsBackTheCallTimesInTheirBucketsAndTheRowsAFailedFlushCarried(t *testing.T) {
	metrics, store := measured(t, &answers{}, lasting(3, 40, 700))
	for range 2 {
		if err := store.Add(t.Context(), []core.OutcomeDelta{{Hour: core.HourOf(flushAt), Row: "GET /r", Count2xx: 1}}); err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if _, err := store.Counts(t.Context(), core.OutcomeQuery{}); err != nil {
		t.Fatalf("Counts: %v", err)
	}
	rec := shell.NewRecorder(fixedNow)
	for _, route := range []string{"/a", "/b", "/c", "/d"} {
		recordSeen(rec, core.Seen{Method: "GET", Route: route, Status: 200})
	}
	f, err := shell.NewFlusher(rec, &answers{err: core.ErrOutcomeStoreUnavailable}, metrics)
	if err != nil {
		t.Fatalf("NewFlusher: %v", err)
	}
	_ = f.Flush(t.Context())

	got := metrics.StoreHealth()

	if got.CarriedRows != 4 {
		t.Errorf("StoreHealth carried rows = %d, want the 4 rows the failed flush kept", got.CarriedRows)
	}
	if adds := filledBuckets(got.StoreAdd); got.StoreAdd.Count != 2 || got.StoreAdd.SumMs != 43 || adds != "5:1 50:1" {
		t.Errorf("StoreHealth adds = %d taking %d ms in buckets %q, want 2 taking 43 ms in \"5:1 50:1\"", got.StoreAdd.Count, got.StoreAdd.SumMs, adds)
	}
	if counts := filledBuckets(got.StoreCounts); got.StoreCounts.Count != 1 || got.StoreCounts.SumMs != 700 || counts != "1000:1" {
		t.Errorf("StoreHealth counts = %d taking %d ms in buckets %q, want 1 taking 700 ms in \"1000:1\"", got.StoreCounts.Count, got.StoreCounts.SumMs, counts)
	}
	if labels := leLabelsOf(got.StoreAdd); !slices.Equal(labels, bucketLabels) {
		t.Errorf("StoreHealth adds are in buckets %q, want the latency buckets %q", labels, bucketLabels)
	}
}

func leLabelsOf(times shell.StoreCallTimes) []string {
	labels := make([]string, 0, len(times.Buckets))
	for _, b := range times.Buckets {
		labels = append(labels, b.LeMs)
	}
	return labels
}

func filledBuckets(times shell.StoreCallTimes) string {
	filled := ""
	for _, b := range times.Buckets {
		if b.Count > 0 {
			filled += fmt.Sprintf(" %s:%d", b.LeMs, b.Count)
		}
	}
	if filled == "" {
		return ""
	}
	return filled[1:]
}
