package memory

import (
	"altune/api/search/internal/domain"
	"context"
	"sync"
)

type FakeFacts struct {
	Found map[domain.SourceRef]domain.ItemFacts
	Err   error
	Hang  bool

	mu       sync.Mutex
	reads    int
	observed []domain.Observation
}

func (f *FakeFacts) FactsFor(ctx context.Context, _ []domain.SourceRef) (map[domain.SourceRef]domain.ItemFacts, error) {
	f.mu.Lock()
	f.reads++
	f.mu.Unlock()
	if f.Hang {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return f.Found, f.Err
}

func (f *FakeFacts) Observe(_ context.Context, observations []domain.Observation) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.observed = append(f.observed, observations...)
	return f.Err
}

func (f *FakeFacts) Reads() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reads
}

func (f *FakeFacts) Observed() []domain.Observation {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]domain.Observation(nil), f.observed...)
}
