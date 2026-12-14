package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/logging"
	"context"
	"log/slog"
	"sync"
	"time"
)

type factQueue struct {
	fetcher *FactFetchers
	writer  ports.FactsWriter
	lane    ports.FetchLane
	bg      *background.Tracker
	budget  time.Duration
	size    int

	mu      sync.Mutex
	pending []domain.SourceRef
	queued  map[domain.SourceRef]bool
	settled map[domain.SourceRef]bool
	history []domain.SourceRef
	running bool
}

func newFactQueue(fetcher *FactFetchers, writer ports.FactsWriter, lane ports.FetchLane, bg *background.Tracker, budget time.Duration, size int) *factQueue {
	return &factQueue{
		fetcher: fetcher, writer: writer, lane: lane, bg: bg, budget: budget, size: size,
		queued: make(map[domain.SourceRef]bool), settled: make(map[domain.SourceRef]bool),
	}
}

func (q *factQueue) offer(ctx context.Context, refs []domain.SourceRef) {
	q.add(ctx, refs, func(ref domain.SourceRef) bool { return q.settled[ref] })
}

func (q *factQueue) reoffer(ctx context.Context, refs []domain.SourceRef) {
	q.add(ctx, refs, func(domain.SourceRef) bool { return false })
}

func (q *factQueue) add(ctx context.Context, refs []domain.SourceRef, skip func(domain.SourceRef) bool) {
	q.mu.Lock()
	for _, ref := range refs {
		if !q.fetcher.Serves(ref) || q.queued[ref] || skip(ref) || len(q.pending) >= q.size {
			continue
		}
		q.queued[ref] = true
		q.pending = append(q.pending, ref)
	}
	start := !q.running && len(q.pending) > 0
	q.running = q.running || start
	q.mu.Unlock()
	if start {
		q.launch(ctx)
	}
}

func (q *factQueue) launch(ctx context.Context) {
	if !q.bg.LaunchWithin(ctx, "search.facts.fetch", q.budget, q.fetchNext) {
		q.mu.Lock()
		q.running = false
		q.mu.Unlock()
	}
}

func (q *factQueue) next() (domain.SourceRef, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.pending) == 0 {
		q.running = false
		return domain.SourceRef{}, false
	}
	ref := q.pending[0]
	q.pending = q.pending[1:]
	return ref, true
}

func (q *factQueue) forget(ref domain.SourceRef) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.queued, ref)
}

func (q *factQueue) settle(ref domain.SourceRef) {
	q.mu.Lock()
	defer q.mu.Unlock()
	delete(q.queued, ref)
	if q.settled[ref] {
		return
	}
	q.settled[ref] = true
	q.history = append(q.history, ref)
	if len(q.history) > q.size {
		delete(q.settled, q.history[0])
		q.history = q.history[1:]
	}
}

func (q *factQueue) fetchNext(ctx context.Context) {
	ref, ok := q.next()
	if !ok {
		return
	}
	q.fetchOne(ctx, ref)
	q.launch(ctx)
}

func (q *factQueue) fetchOne(ctx context.Context, ref domain.SourceRef) {
	facts, err := q.fetcher.Fetch(q.lane.Enter(ctx), ref)
	switch {
	case err != nil && q.lane.Refused(err):
		q.forget(ref)
		return
	case err != nil:
		slog.WarnContext(ctx, "search.facts.fetch_failed", "provider", ref.Provider.String(), logging.KeyError, err)
		q.settle(ref)
		return
	}
	q.settle(ref)
	if facts.Empty() {
		return
	}
	if err := q.writer.Observe(ctx, []domain.Observation{{Ref: ref, Origin: domain.FactOriginDetail, Facts: facts}}); err != nil {
		slog.WarnContext(ctx, "search.facts.observe_failed", logging.KeyError, err)
	}
}
