package wiring

import (
	"altune/api/platform/requestmetrics/internal/adapters/observer"
	"altune/api/platform/requestmetrics/internal/adapters/persistence"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/ports"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"context"
	"fmt"
	"net/http"
)

type Deps struct {
	Now          clock.Func
	Database     persistence.Database
	CarriedToken func(rejectReason string) bool
}

type Parts struct {
	Now          clock.Func
	Store        ports.OutcomeStore
	CarriedToken func(rejectReason string) bool
}

type Module struct {
	registry *shell.Registry
	flusher  *shell.Flusher
	store    ports.OutcomeStore
	observe  httpserver.Observer
}

func New(d Deps) *Module {
	outcomes := persistence.OutcomesIn(d.Database)
	if outcomes == nil {
		panic("requestmetrics: New needs a database to store the route outcomes in")
	}
	return Build(Parts{Now: d.Now, Store: outcomes, CarriedToken: d.CarriedToken})
}

func Build(p Parts) *Module {
	registry := shell.New(p.Now)
	flusher, err := shell.NewFlusher(registry, p.Store)
	if err != nil {
		panic(err.Error())
	}
	return &Module{registry: registry, flusher: flusher, store: p.Store, observe: observer.New(registry.Record, p.CarriedToken)}
}

func (m *Module) Observe(r *http.Request) (*http.Request, func(httpserver.Outcome)) {
	return m.observe(r)
}

func (m *Module) Snapshot() shell.Snapshot {
	return m.registry.Snapshot()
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
