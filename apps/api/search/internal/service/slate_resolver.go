package service

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"slices"
)

type slateResolver struct {
	fan     *providerFanOut
	artwork ArtworkFill
	ranking *RankingExperiments
	cache   *searchResultCache
	facts   *Facts
	flights *sharedResolver
	ids     ids.Source
	now     clock.Func
}

type rankedResolution struct {
	ranked   []domain.SearchResult
	statuses []domain.ProviderSearchResponse
	partial  bool
	pending  bool
	cached   bool
	stages   stageTimings

	withoutFacts bool
}

func (r rankedResolution) isAuthoritative() bool {
	return len(r.ranked) > 0 && !r.partial && !r.pending && !r.withoutFacts
}

func (s *slateResolver) slateForPage(
	ctx context.Context,
	query *domain.SearchQuery,
	searchQuery, queryNorm string,
	continues ids.EntityId,
) (rankedResolution, ids.EntityId) {
	if held, ok := s.cache.heldSlate(ctx, continues, queryNorm, query.Kinds); ok {
		return rankedResolution{ranked: held, cached: true}, continues
	}
	return s.resolveRanked(ctx, query, searchQuery, queryNorm), s.ids.NewEntityId()
}

func (s *slateResolver) resolveRanked(
	ctx context.Context,
	query *domain.SearchQuery,
	searchQuery, queryNorm string,
) rankedResolution {
	if ranked, cached := s.cache.get(ctx, queryNorm, query.Kinds); cached {
		return rankedResolution{ranked: ranked, cached: true}
	}
	if queryNorm == "" {
		return s.resolveCold(ctx, query, searchQuery, queryNorm)
	}

	resolved := s.flights.resolve(ctx, s.cache.key(queryNorm, query.Kinds), func(flightCtx context.Context) (answer rankedResolution) {
		answer = rankedResolution{partial: true}
		defer background.RecoverContext(flightCtx, "search.v2.resolve_panic")
		return s.resolveCold(flightCtx, query, searchQuery, queryNorm)
	})
	resolved.ranked = slices.Clone(resolved.ranked)
	resolved.statuses = slices.Clone(resolved.statuses)
	return resolved
}

func (s *slateResolver) resolveCold(
	ctx context.Context,
	query *domain.SearchQuery,
	searchQuery, queryNorm string,
) rankedResolution {
	var stages stageTimings
	fanOutCtx, fanOutDone := timeStage(ctx, s.now, "fanout", &stages.fanOut)
	perProvider, statuses := s.fan.fanOut(fanOutCtx, searchQuery, query.Kinds)
	fanOutDone()
	filled := s.facts.Fill(ctx, perProvider, &stages.facts)
	resolution := rankedResolution{
		ranked:       s.mergeRankEnrich(ctx, filled.Groups, queryNorm, &stages),
		statuses:     statuses,
		withoutFacts: !filled.Complete,
	}
	s.facts.Settle(ctx, filled, resolution.ranked)
	resolution.stages = stages

	resolution.partial = anyProviderFailed(resolution.statuses)
	resolution.pending = anyProviderPending(resolution.statuses)
	if resolution.isAuthoritative() {
		s.cache.set(ctx, queryNorm, query.Kinds, resolution.ranked)
	}
	return resolution
}

func (s *slateResolver) mergeRankEnrich(
	ctx context.Context,
	perProvider [][]domain.SearchResult,
	queryNorm string,
	stages *stageTimings,
) []domain.SearchResult {
	_, rankDone := timeStage(ctx, s.now, "rank", &stages.rank)
	ranked := RankAsServed(perProvider, queryNorm, s.ranking.RankOptions())

	for i := range ranked {
		ranked[i].Signature = domain.ResultSignature(ranked[i])
	}
	rankDone()

	artworkCtx, artworkDone := timeStage(ctx, s.now, "artwork", &stages.artwork)
	ranked = s.artwork.Fill(artworkCtx, ranked)
	artworkDone()
	return ranked
}

func (s *slateResolver) providerAnswers(ctx context.Context, query *domain.SearchQuery) [][]domain.SearchResult {
	perProvider, _ := s.fan.fanOutLive(ctx, domain.SearchText(query.Raw), query.Kinds)
	return perProvider
}

func (s *slateResolver) inspect(
	ctx context.Context,
	query *domain.SearchQuery,
) ([]domain.SearchResult, []domain.ProviderSearchResponse) {
	searchQuery := domain.SearchText(query.Raw)
	queryNorm := music.NormalizeForMatch(searchQuery)
	perProvider, statuses := s.fan.fanOutLive(ctx, searchQuery, query.Kinds)
	ranked := s.mergeRankEnrich(ctx, perProvider, queryNorm, &stageTimings{})
	if query.Limit > 0 && len(ranked) > query.Limit {
		ranked = ranked[:query.Limit]
	}
	return ranked, statuses
}
