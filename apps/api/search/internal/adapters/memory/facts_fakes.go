package memory

import (
	"altune/api/search/internal/core"
	"altune/api/shared/clock"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type FakeFacts struct {
	Found map[core.SourceRef]core.ItemFacts
	Err   error
	Hang  bool

	ObserveDelay time.Duration

	mu       sync.Mutex
	reads    int
	observed []core.Observation
}

func (f *FakeFacts) FactsFor(ctx context.Context, _ []core.SourceRef) (map[core.SourceRef]core.ItemFacts, error) {
	f.mu.Lock()
	f.reads++
	f.mu.Unlock()
	if f.Hang {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return f.Found, f.Err
}

func (f *FakeFacts) Observe(ctx context.Context, observations []core.Observation) error {
	if err := clock.Sleep(ctx, f.ObserveDelay); err != nil {
		return fmt.Errorf("fake facts observe: %w", err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.observed = append(f.observed, observations...)
	return f.Err
}

type FakeFetcher struct {
	Facts       map[core.SourceRef]core.ItemFacts
	Err         error
	RefuseFirst int

	mu      sync.Mutex
	refused int
	fetched []core.SourceRef
	lanes   []bool
}

func (f *FakeFetcher) Fetch(ctx context.Context, ref core.SourceRef) (core.ItemFacts, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fetched = append(f.fetched, ref)
	f.lanes = append(f.lanes, ctx.Value(FakeLane{}) != nil)
	if f.refused < f.RefuseFirst {
		f.refused++
		return core.ItemFacts{}, ErrFakeNoSpareCapacity
	}
	return f.Facts[ref], f.Err
}

func (f *FakeFetcher) Fetched() []core.SourceRef {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]core.SourceRef(nil), f.fetched...)
}

func (f *FakeFetcher) AllInTheBackgroundLane() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, in := range f.lanes {
		if !in {
			return false
		}
	}
	return len(f.lanes) > 0
}

var ErrFakeNoSpareCapacity = errors.New("no spare capacity")

type FakeLane struct{}

func (FakeLane) Enter(ctx context.Context) context.Context {
	return context.WithValue(ctx, FakeLane{}, true)
}

func (FakeLane) Refused(err error) bool { return errors.Is(err, ErrFakeNoSpareCapacity) }

func (f *FakeFacts) Reads() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.reads
}

func (f *FakeFacts) Observed() []core.Observation {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]core.Observation(nil), f.observed...)
}
