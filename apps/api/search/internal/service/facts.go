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

type FactsSettings struct {
	Timeout      time.Duration
	WriteTimeout time.Duration
	QueueSize    int
	FetchBudget  time.Duration
}

type FactsDeps struct {
	Reader   ports.FactsReader
	Writer   ports.FactsWriter
	Fetchers *FactFetchers
	Lane     ports.FetchLane
	Breaker  *CircuitBreaker
	Tracker  *background.Tracker
	Now      clock.Func
	Settings FactsSettings
}

type Facts struct {
	reader   ports.FactsReader
	writer   ports.FactsWriter
	queue    *factQueue
	breaker  *CircuitBreaker
	bg       *background.Tracker
	now      clock.Func
	timeout  time.Duration
	write    time.Duration
	disabled bool
}

func NewFacts(d FactsDeps) (*Facts, error) {
	if err := requireCollaborators("the facts service",
		collaborator{"a reader", d.Reader == nil},
		collaborator{"a writer", d.Writer == nil},
		collaborator{"fetchers", d.Fetchers == nil},
		collaborator{"a fetch lane", d.Lane == nil},
		collaborator{"a circuit breaker", d.Breaker == nil},
		collaborator{"a background tracker", d.Tracker == nil},
		collaborator{"a clock", d.Now == nil},
	); err != nil {
		return nil, err
	}
	s := d.Settings
	if s.Timeout <= 0 || s.WriteTimeout <= 0 || s.QueueSize <= 0 || s.FetchBudget <= 0 {
		return nil, fmt.Errorf("%w: facts read timeout, write timeout, queue size and fetch budget must be positive, got %s, %s, %d, %s",
			domain.ErrInvalidSearchOption, s.Timeout, s.WriteTimeout, s.QueueSize, s.FetchBudget)
	}
	return &Facts{
		reader:  d.Reader,
		writer:  d.Writer,
		queue:   newFactQueue(d.Fetchers, d.Writer, d.Lane, d.Tracker, s.FetchBudget, s.QueueSize),
		breaker: d.Breaker,
		bg:      d.Tracker,
		now:     d.Now,
		timeout: s.Timeout,
		write:   s.WriteTimeout,
	}, nil
}

func AbsentFacts() *Facts {
	return &Facts{disabled: true, now: clock.Now}
}

type FactsFilled struct {
	Groups   [][]domain.SearchResult
	Complete bool
	observed []domain.Observation
	missing  []domain.SourceRef
	found    map[domain.SourceRef]domain.ItemFacts
}

func (f *Facts) Fill(ctx context.Context, groups [][]domain.SearchResult, took *time.Duration) FactsFilled {
	filled := FactsFilled{Groups: groups, Complete: true}
	if f.disabled {
		return filled
	}
	stageCtx, done := timeStage(ctx, f.now, "facts", took)
	defer done()
	filled.observed = domain.ObservedFacts(groups)
	filled.missing = domain.MissingFacts(groups)
	if len(filled.missing) == 0 {
		return filled
	}
	found, err := f.read(stageCtx, filled.missing)
	if err != nil {
		slog.WarnContext(ctx, "search.facts.read_failed", logging.KeyError, err)
		filled.Complete = false
		return filled
	}
	filled.found = found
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

func (f *Facts) Settle(ctx context.Context, filled FactsFilled, merged []domain.SearchResult) {
	if f.disabled {
		return
	}
	conflicts := domain.DisagreeingSources(merged, knownFacts(filled))
	unknown := filled.unknown()
	if len(filled.observed) == 0 && len(unknown) == 0 && len(conflicts) == 0 {
		return
	}
	f.bg.LaunchWithin(ctx, "search.facts.observe", f.write, func(ctx context.Context) {
		if err := f.writer.Observe(ctx, filled.observed); err != nil {
			slog.WarnContext(ctx, "search.facts.observe_failed", logging.KeyError, err)
		}
		f.queue.reoffer(ctx, conflicts)
		f.queue.offer(ctx, unknown)
	})
}

func (f FactsFilled) unknown() []domain.SourceRef {
	if !f.Complete {
		return nil
	}
	var unknown []domain.SourceRef
	for _, ref := range f.missing {
		if !f.found[ref].Has(ref.Kind) {
			unknown = append(unknown, ref)
		}
	}
	return unknown
}

func knownFacts(filled FactsFilled) map[domain.SourceRef]domain.ItemFacts {
	known := make(map[domain.SourceRef]domain.ItemFacts, len(filled.found)+len(filled.observed))
	for ref, facts := range filled.found {
		known[ref] = facts
	}
	for _, o := range filled.observed {
		known[o.Ref] = mergeFacts(known[o.Ref], o.Facts)
	}
	return known
}

func mergeFacts(a, b domain.ItemFacts) domain.ItemFacts {
	a.ISRCs = append(a.ISRCs, b.ISRCs...)
	a.UPCs = append(a.UPCs, b.UPCs...)
	return a
}
