package memory

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"time"
)

type FakeProvider struct {
	Provider domain.Provider
	Results  []domain.SearchResult
	Err      error
	Delay    time.Duration
}

func (p *FakeProvider) Name() domain.Provider { return p.Provider }

func (p *FakeProvider) Search(ctx context.Context, _ string, _ map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	if p.Delay <= 0 {
		return p.Results, p.Err
	}
	if err := clock.Sleep(ctx, p.Delay); err != nil {
		return nil, fmt.Errorf("sleep: %w", err)
	}
	return p.Results, p.Err
}

func (p *FakeProvider) SupportedKinds() map[domain.ResultKind]bool {
	return map[domain.ResultKind]bool{
		domain.ResultKindTrack:  true,
		domain.ResultKindAlbum:  true,
		domain.ResultKindArtist: true,
	}
}

type QueryFakeProvider struct {
	Provider       domain.Provider
	ResultsByQuery map[string][]domain.SearchResult
}

func (p *QueryFakeProvider) Name() domain.Provider { return p.Provider }

func (p *QueryFakeProvider) Search(_ context.Context, query string, _ map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	return p.ResultsByQuery[query], nil
}

func (p *QueryFakeProvider) SupportedKinds() map[domain.ResultKind]bool {
	return map[domain.ResultKind]bool{
		domain.ResultKindTrack:  true,
		domain.ResultKindAlbum:  true,
		domain.ResultKindArtist: true,
	}
}

type CountingProvider struct {
	Provider domain.Provider
	Results  []domain.SearchResult
	Err      error
	Calls    int
}

func (p *CountingProvider) Name() domain.Provider { return p.Provider }

func (p *CountingProvider) Search(_ context.Context, _ string, _ map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	p.Calls++
	return p.Results, p.Err
}

func (p *CountingProvider) SupportedKinds() map[domain.ResultKind]bool {
	return map[domain.ResultKind]bool{
		domain.ResultKindTrack:  true,
		domain.ResultKindAlbum:  true,
		domain.ResultKindArtist: true,
	}
}

type FakeRelatedProvider struct {
	Results []domain.SearchResult
	Err     error
}

func (f *FakeRelatedProvider) GetRelatedTracks(_ context.Context, _ domain.Provider, _ string) ([]domain.SearchResult, error) {
	return f.Results, f.Err
}
