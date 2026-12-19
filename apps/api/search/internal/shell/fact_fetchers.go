package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"context"
	"fmt"
)

var _ ports.FactFetcher = (*FactFetchers)(nil)

type FetchKey struct {
	Provider core.Provider
	Kind     core.ResultKind
}

type FactFetchers struct {
	by map[FetchKey]ports.FactFetcher
}

func NewFactFetchers(by map[FetchKey]ports.FactFetcher) *FactFetchers {
	return &FactFetchers{by: by}
}

func (f *FactFetchers) Serves(ref core.SourceRef) bool {
	_, ok := f.by[FetchKey{ref.Provider, ref.Kind}]
	return ok
}

func (f *FactFetchers) Fetch(ctx context.Context, ref core.SourceRef) (core.ItemFacts, error) {
	fetcher, ok := f.by[FetchKey{ref.Provider, ref.Kind}]
	if !ok {
		return core.ItemFacts{}, fmt.Errorf("%s %s: %w", ref.Provider, ref.Kind, core.ErrNoFactFetcher)
	}
	facts, err := fetcher.Fetch(ctx, ref)
	if err != nil {
		return core.ItemFacts{}, fmt.Errorf("fetch %s facts: %w", ref.Provider, err)
	}
	return facts, nil
}
