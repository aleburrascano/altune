package wiring

import (
	"altune/api/platform/requestmetrics/internal/adapters/observer"
	"altune/api/platform/requestmetrics/internal/adapters/persistence"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/telemetry"
	"context"
	"fmt"
)

type Deps struct {
	Now          clock.Func
	Database     persistence.Database
	Metrics      *telemetry.Registry
	CarriedToken func(rejectReason string) bool
}

type Parts struct {
	Now          clock.Func
	Store        ports.OutcomeStore
	Metrics      *telemetry.Registry
	CarriedToken func(rejectReason string) bool
}

type (
	requestObserver = observer.Observer

	liveSnapshot interface {
		Snapshot() shell.Snapshot
	}

	storeHealth interface {
		StoreHealth() shell.StoreHealth
	}
)

type Module struct {
	requestObserver
	liveSnapshot
	storeHealth
	flusher *shell.Flusher
	store   ports.OutcomeStore
}

func New(d Deps) *Module {
	outcomes := persistence.OutcomesIn(d.Database)
	if outcomes == nil {
		panic("requestmetrics: New needs a database to store the route outcomes in")
	}
	return Build(Parts{Now: d.Now, Store: outcomes, Metrics: d.Metrics, CarriedToken: d.CarriedToken})
}

func Build(p Parts) *Module {
	if p.Metrics == nil {
		panic("requestmetrics: Build needs a metrics registry to report the store calls in")
	}
	recorder := shell.NewRecorder(p.Now, core.Route(httpserver.UnmatchedRoute))
	storeMetrics, err := shell.NewStoreMetrics(p.Metrics)
	if err != nil {
		panic(err.Error())
	}
	store, err := storeMetrics.Measure(p.Store, p.Now)
	if err != nil {
		panic(err.Error())
	}
	flusher, err := shell.NewFlusher(recorder, store, storeMetrics)
	if err != nil {
		panic(err.Error())
	}
	return &Module{requestObserver: observer.New(recorder.Record, p.CarriedToken), liveSnapshot: recorder, storeHealth: storeMetrics, flusher: flusher, store: store}
}

func (m *Module) Flush(ctx context.Context) error {
	if err := m.flusher.Flush(ctx); err != nil {
		return fmt.Errorf("requestmetrics: %w", err)
	}
	return nil
}

func (m *Module) Counts(ctx context.Context, f core.OutcomeFilter) (core.OutcomeCounts, error) {
	q, err := core.ParseOutcomeQuery(f)
	if err != nil {
		return core.OutcomeCounts{}, fmt.Errorf("requestmetrics: %w", err)
	}
	counts, err := m.store.Counts(ctx, q)
	if err != nil {
		return core.OutcomeCounts{}, fmt.Errorf("requestmetrics: %w", err)
	}
	return counts, nil
}
