package memory

import (
	"altune/api/search/internal/core"
	"altune/api/shared/clock"
	"context"
	"fmt"
	"time"
)

type FakeProvider struct {
	Provider core.Provider
	Results  []core.SearchResult
	Err      error
	Delay    time.Duration
}

func (p *FakeProvider) Name() core.Provider { return p.Provider }

func (p *FakeProvider) Search(ctx context.Context, _ string, _ map[core.ResultKind]bool) ([]core.SearchResult, error) {
	if p.Delay <= 0 {
		return p.Results, p.Err
	}
	if err := clock.Sleep(ctx, p.Delay); err != nil {
		return nil, fmt.Errorf("sleep: %w", err)
	}
	return p.Results, p.Err
}

func (p *FakeProvider) SupportedKinds() map[core.ResultKind]bool {
	return map[core.ResultKind]bool{
		core.ResultKindTrack:  true,
		core.ResultKindAlbum:  true,
		core.ResultKindArtist: true,
	}
}

type QueryFakeProvider struct {
	Provider       core.Provider
	ResultsByQuery map[string][]core.SearchResult
}

func (p *QueryFakeProvider) Name() core.Provider { return p.Provider }

func (p *QueryFakeProvider) Search(_ context.Context, query string, _ map[core.ResultKind]bool) ([]core.SearchResult, error) {
	return p.ResultsByQuery[query], nil
}

func (p *QueryFakeProvider) SupportedKinds() map[core.ResultKind]bool {
	return map[core.ResultKind]bool{
		core.ResultKindTrack:  true,
		core.ResultKindAlbum:  true,
		core.ResultKindArtist: true,
	}
}

type CountingProvider struct {
	Provider core.Provider
	Results  []core.SearchResult
	Err      error
	Calls    int
}

func (p *CountingProvider) Name() core.Provider { return p.Provider }

func (p *CountingProvider) Search(_ context.Context, _ string, _ map[core.ResultKind]bool) ([]core.SearchResult, error) {
	p.Calls++
	return p.Results, p.Err
}

func (p *CountingProvider) SupportedKinds() map[core.ResultKind]bool {
	return map[core.ResultKind]bool{
		core.ResultKindTrack:  true,
		core.ResultKindAlbum:  true,
		core.ResultKindArtist: true,
	}
}

type FakeRelatedProvider struct {
	Results []core.SearchResult
	Err     error
}

func (f *FakeRelatedProvider) GetRelatedTracks(_ context.Context, _ core.Provider, _ string) ([]core.SearchResult, error) {
	return f.Results, f.Err
}
