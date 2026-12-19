package shell

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/music"
	"context"
)

type providerAnswers struct {
	cache ports.ProviderResultCache
	key   string
	keyed bool
}

func newProviderAnswers(cache ports.ProviderResultCache, searchQuery string, kinds core.ResultKindSet) providerAnswers {
	queryNorm := music.NormalizeForMatch(searchQuery)
	if queryNorm == "" {
		return providerAnswers{cache: cache}
	}
	return providerAnswers{cache: cache, key: queryNorm + "|" + kinds.Key(), keyed: true}
}

func (a providerAnswers) get(ctx context.Context, provider core.Provider) ([]core.SearchResult, bool) {
	if !a.keyed {
		return nil, false
	}
	return a.cache.Get(ctx, provider, a.key)
}

func (a providerAnswers) set(ctx context.Context, provider core.Provider, results []core.SearchResult) {
	if !a.keyed {
		return
	}
	a.cache.Set(ctx, provider, a.key, results)
}

func cachedStatus(provider core.Provider, results []core.SearchResult) core.ProviderSearchResponse {
	return core.ProviderSearchResponse{
		Provider:    provider,
		Results:     results,
		Status:      core.ProviderStatusOK,
		ResultCount: len(results),
	}
}
