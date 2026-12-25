package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"context"
	"errors"
	"fmt"

	"go.opentelemetry.io/otel/attribute"
)

const (
	storeCallsVar    = "requestmetrics_store_calls_total"
	storeAddMsVar    = "requestmetrics_store_add_ms"
	storeCountsMsVar = "requestmetrics_store_counts_ms"
	carriedRowsVar   = "requestmetrics_flush_carried_rows"
)

type StoreCallTimes struct {
	Count   uint64
	SumMs   uint64
	Buckets []BucketCount
}

type StoreHealth struct {
	StoreCalls  map[string]int64
	StoreAdd    StoreCallTimes
	StoreCounts StoreCallTimes
	CarriedRows int64
}

type StoreMetrics struct {
	calls    *telemetry.LabeledCounter
	addMs    *telemetry.Histogram
	countsMs *telemetry.Histogram
	carried  *telemetry.Gauge
}

func NewStoreMetrics(metrics *telemetry.Registry) (*StoreMetrics, error) {
	if metrics == nil {
		return nil, fmt.Errorf("%w, the store metrics: the metrics registry is missing", core.ErrMisconfigured)
	}
	bounds := core.BucketBoundsMs()
	return &StoreMetrics{
		calls:    metrics.LabeledCounter(storeCallsVar),
		addMs:    metrics.Histogram(storeAddMsVar, bounds[:]),
		countsMs: metrics.Histogram(storeCountsMsVar, bounds[:]),
		carried:  metrics.Gauge(carriedRowsVar),
	}, nil
}

func (m *StoreMetrics) StoreHealth() StoreHealth {
	return StoreHealth{
		StoreCalls:  m.calls.Values(),
		StoreAdd:    callTimes(m.addMs),
		StoreCounts: callTimes(m.countsMs),
		CarriedRows: m.carried.Value(),
	}
}

func callTimes(h *telemetry.Histogram) StoreCallTimes {
	snap := h.Snapshot()
	return StoreCallTimes{Count: snap.Count, SumMs: snap.Sum, Buckets: bucketCounts(snap.Buckets)}
}

func (m *StoreMetrics) Measure(store ports.OutcomeStore, now clock.Func) (ports.OutcomeStore, error) {
	if store == nil {
		return nil, fmt.Errorf("%w, a measured store: the outcome store is missing", core.ErrMisconfigured)
	}
	if now == nil {
		return nil, fmt.Errorf("%w, a measured store: the clock is missing", core.ErrMisconfigured)
	}
	return measuredStore{store: store, now: now, metrics: m}, nil
}

type measuredStore struct {
	store   ports.OutcomeStore
	now     clock.Func
	metrics *StoreMetrics
}

const outcomeTable = "route_outcomes"

func (s measuredStore) Add(ctx context.Context, deltas []core.OutcomeDelta) error {
	attrs := []attribute.KeyValue{attribute.String("db.collection.name", outcomeTable)}
	if len(deltas) > 1 {
		attrs = append(attrs, attribute.Int("db.operation.batch.size", len(deltas)))
	}
	ctx, stage := telemetry.StartStage(ctx, s.now, "requestmetrics.store.add", attrs...)
	err := s.store.Add(ctx, deltas)
	s.metrics.addMs.Observe(stage.End(err).Milliseconds())
	s.metrics.calls.Add("add."+resultOf(err), 1)
	return err
}

func (s measuredStore) Counts(ctx context.Context, q core.OutcomeQuery) (core.OutcomeCounts, error) {
	ctx, stage := telemetry.StartStage(ctx, s.now, "requestmetrics.store.counts", attribute.String("db.collection.name", outcomeTable))
	counts, err := s.store.Counts(ctx, q)
	s.metrics.countsMs.Observe(stage.End(err).Milliseconds())
	s.metrics.calls.Add("counts."+resultOf(err), 1)
	return counts, err
}

func resultOf(err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, core.ErrOutcomeStoreUnavailable):
		return "unavailable"
	case errors.Is(err, core.ErrOutcomeRefused):
		return "refused"
	case errors.Is(err, core.ErrOutcomeUnreadable):
		return "unreadable"
	default:
		return "error"
	}
}
