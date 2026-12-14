package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"time"
)

const factsCircuit domain.Provider = "facts_store"

type FactsDeps struct {
	Reader  ports.FactsReader
	Writer  ports.FactsWriter
	Breaker *CircuitBreaker
	Tracker *background.Tracker
	Now     clock.Func
	Timeout time.Duration
}

type Facts struct {
	reader   ports.FactsReader
	writer   ports.FactsWriter
	breaker  *CircuitBreaker
	bg       *background.Tracker
	now      clock.Func
	timeout  time.Duration
	disabled bool
}

func NewFacts(d FactsDeps) (*Facts, error) {
	if err := requireCollaborators("the facts service",
		collaborator{"a reader", d.Reader == nil},
		collaborator{"a writer", d.Writer == nil},
		collaborator{"a circuit breaker", d.Breaker == nil},
		collaborator{"a background tracker", d.Tracker == nil},
		collaborator{"a clock", d.Now == nil},
	); err != nil {
		return nil, err
	}
	if d.Timeout <= 0 {
		return nil, fmt.Errorf("%w: the facts timeout must be positive, got %s", domain.ErrInvalidSearchOption, d.Timeout)
	}
	return &Facts{reader: d.Reader, writer: d.Writer, breaker: d.Breaker, bg: d.Tracker, now: d.Now, timeout: d.Timeout}, nil
}

func AbsentFacts() *Facts {
	return &Facts{disabled: true, now: clock.Now}
}

type FactsFilled struct {
	Groups   [][]domain.SearchResult
	Complete bool
	observed []domain.Observation
}

func (f *Facts) Fill(ctx context.Context, groups [][]domain.SearchResult, took *time.Duration) FactsFilled {
	filled := FactsFilled{Groups: groups, Complete: true}
	if f.disabled {
		return filled
	}
	stageCtx, done := timeStage(ctx, f.now, "facts", took)
	defer done()
	filled.observed = domain.ObservedFacts(groups)
	missing := domain.MissingFacts(groups)
	if len(missing) == 0 {
		return filled
	}
	found, err := f.read(stageCtx, missing)
	if err != nil {
		slog.WarnContext(ctx, "search.facts.read_failed", logging.KeyError, err)
		filled.Complete = false
		return filled
	}
	filled.Groups = domain.FillFacts(groups, found)
	return filled
}

func (f *Facts) read(ctx context.Context, refs []domain.SourceRef) (map[domain.SourceRef]domain.ItemFacts, error) {
	readCtx, cancel := context.WithTimeout(ctx, f.timeout)
	defer cancel()
	found, err := GuardedFetch(ctx, f.breaker, factsCircuit, func() (map[domain.SourceRef]domain.ItemFacts, error) {
		return f.reader.FactsFor(readCtx, refs)
	})
	if err != nil {
		return nil, fmt.Errorf("read item facts: %w", err)
	}
	return found, nil
}

func (f *Facts) Settle(ctx context.Context, filled FactsFilled) {
	if f.disabled || len(filled.observed) == 0 {
		return
	}
	f.bg.LaunchWithin(ctx, "search.facts.observe", f.timeout, func(ctx context.Context) {
		if err := f.writer.Observe(ctx, filled.observed); err != nil {
			slog.WarnContext(ctx, "search.facts.observe_failed", logging.KeyError, err)
		}
	})
}
