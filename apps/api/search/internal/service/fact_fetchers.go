package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"context"
	"fmt"
)

var _ ports.FactFetcher = (*FactFetchers)(nil)

type FetchKey struct {
	Provider domain.Provider
	Kind     domain.ResultKind
}

type FactFetchers struct {
	by map[FetchKey]ports.FactFetcher
}

func NewFactFetchers(by map[FetchKey]ports.FactFetcher) *FactFetchers {
	return &FactFetchers{by: by}
}

func (f *FactFetchers) Serves(ref domain.SourceRef) bool {
	_, ok := f.by[FetchKey{ref.Provider, ref.Kind}]
	return ok
}

func (f *FactFetchers) Fetch(ctx context.Context, ref domain.SourceRef) (domain.ItemFacts, error) {
	fetcher, ok := f.by[FetchKey{ref.Provider, ref.Kind}]
	if !ok {
		return domain.ItemFacts{}, fmt.Errorf("%s %s: %w", ref.Provider, ref.Kind, domain.ErrNoFactFetcher)
	}
	facts, err := fetcher.Fetch(ctx, ref)
	if err != nil {
		return domain.ItemFacts{}, fmt.Errorf("fetch %s facts: %w", ref.Provider, err)
	}
	return facts, nil
}
