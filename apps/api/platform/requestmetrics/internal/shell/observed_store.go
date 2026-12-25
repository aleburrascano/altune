package shell

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/telemetry"
	"context"
	"errors"

	"go.opentelemetry.io/otel/attribute"
)

const (
	StoreCallsVar    = "requestmetrics_store_calls_total"
	StoreAddMsVar    = "requestmetrics_store_add_ms"
	StoreCountsMsVar = "requestmetrics_store_counts_ms"
	CarriedRowsVar   = "requestmetrics_flush_carried_rows"
)

type observedStore struct {
	store    ports.OutcomeStore
	now      clock.Func
	calls    *telemetry.LabeledCounter
	addMs    *telemetry.Histogram
	countsMs *telemetry.Histogram
}

func ObserveStore(store ports.OutcomeStore, now clock.Func, metrics *telemetry.Registry) ports.OutcomeStore {
	bounds := core.BucketBoundsMs()
	return observedStore{
		store:    store,
		now:      now,
		calls:    metrics.LabeledCounter(StoreCallsVar),
		addMs:    metrics.Histogram(StoreAddMsVar, bounds[:]),
		countsMs: metrics.Histogram(StoreCountsMsVar, bounds[:]),
	}
}

func (s observedStore) Add(ctx context.Context, deltas []core.OutcomeDelta) error {
	ctx, stage := telemetry.StartStage(ctx, s.now, "requestmetrics.store.add", attribute.Int("rows", len(deltas)))
	err := s.store.Add(ctx, deltas)
	s.addMs.Observe(stage.End(err).Milliseconds())
	s.calls.Add("add."+resultOf(err), 1)
	return err
}

func (s observedStore) Counts(ctx context.Context, q core.OutcomeQuery) (core.OutcomeCounts, error) {
	ctx, stage := telemetry.StartStage(ctx, s.now, "requestmetrics.store.counts")
	counts, err := s.store.Counts(ctx, q)
	s.countsMs.Observe(stage.End(err).Milliseconds())
	s.calls.Add("counts."+resultOf(err), 1)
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
