package service

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/background"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"log/slog"
	"slices"
	"time"
)

type slateResolver struct {
	fan        *providerFanOut
	correction *CorrectionService
	artwork    ArtworkFill
	ranking    *RankingExperiments
	cache      *searchResultCache
	flights    *sharedResolver
	ids        ids.Source
	now        clock.Func
}

type rankedResolution struct {
	ranked         []domain.SearchResult
	statuses       []domain.ProviderSearchResponse
	correctedQuery string
	originalQuery  string
	partial        bool
	pending        bool
	cached         bool
	stages         stageTimings
}

func (r rankedResolution) isAuthoritative() bool {
	return len(r.ranked) > 0 && !r.partial && !r.pending && r.correctedQuery == ""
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
	resolution := rankedResolution{
		ranked:   s.mergeRankEnrich(ctx, perProvider, queryNorm, &stages),
		statuses: statuses,
	}
	if len(resolution.ranked) == 0 {
		resolution = s.correctedResolution(ctx, query, statuses)
	}
	resolution.stages = stages

	resolution.partial = anyProviderFailed(resolution.statuses)
	resolution.pending = anyProviderPending(resolution.statuses)
	if resolution.isAuthoritative() {
		s.cache.set(ctx, queryNorm, query.Kinds, resolution.ranked)
	}
	return resolution
}

func (s *slateResolver) correctedResolution(
	ctx context.Context,
	query *domain.SearchQuery,
	fanOutStatuses []domain.ProviderSearchResponse,
) rankedResolution {
	if AllProvidersFailed(fanOutStatuses) {
		return rankedResolution{statuses: fanOutStatuses}
	}
	correctedQuery, originalQuery, ranked, corrStatuses := s.tryCorrection(ctx, query)
	if correctedQuery == "" {
		return rankedResolution{ranked: ranked, statuses: fanOutStatuses}
	}
	return rankedResolution{
		ranked:         ranked,
		statuses:       mergedStatuses(fanOutStatuses, corrStatuses),
		correctedQuery: correctedQuery,
		originalQuery:  originalQuery,
	}
}

func (s *slateResolver) mergeRankEnrich(
	ctx context.Context,
	perProvider [][]domain.SearchResult,
	queryNorm string,
	stages *stageTimings,
) []domain.SearchResult {
	_, rankDone := timeStage(ctx, s.now, "rank", &stages.rank)
	ranked := RankPipelineWith(perProvider, queryNorm, s.ranking.RankOptions())

	for i := range ranked {
		ranked[i].Signature = domain.ResultSignature(ranked[i])
	}
	rankDone()

	artworkCtx, artworkDone := timeStage(ctx, s.now, "artwork", &stages.artwork)
	ranked = s.artwork.Fill(artworkCtx, ranked)
	artworkDone()
	return ranked
}

func (s *slateResolver) rankVariants(
	ctx context.Context,
	query *domain.SearchQuery,
) (withReshape, withoutReshape []domain.SearchResult) {
	searchQuery := domain.SearchText(query.Raw)
	queryNorm := music.NormalizeForMatch(searchQuery)
	perProvider, _ := s.fan.fanOutLive(ctx, searchQuery, query.Kinds)
	return RankPipeline(perProvider, queryNorm), RankPipelineNoReshape(perProvider, queryNorm)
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

const correctionTimeout = 1500 * time.Millisecond

func (s *slateResolver) lookupCorrection(ctx context.Context, raw string) *CorrectionResult {
	corrCtx, cancel := context.WithTimeout(ctx, correctionTimeout)
	defer cancel()
	return s.correction.CorrectAggressive(corrCtx, raw)
}

func (s *slateResolver) tryCorrection(ctx context.Context, query *domain.SearchQuery) (corrected, original string, results []domain.SearchResult, statuses []domain.ProviderSearchResponse) {
	result := s.lookupCorrection(ctx, query.Raw)
	if result == nil {
		return "", "", nil, nil
	}
	corrNorm := music.NormalizeForMatch(result.Corrected)
	if corrNorm == music.NormalizeForMatch(query.Raw) {
		return "", "", nil, nil
	}

	slog.InfoContext(ctx, "search.v2.correcting",
		logging.SearchTextAttr(query.Raw),
		slog.Group("corrected", logging.SearchTextAttr(result.Corrected)),
		"confidence", result.Confidence,
	)

	perProvider, corrStatuses := s.fan.fanOut(ctx, result.Corrected, query.Kinds)
	results = s.mergeRankEnrich(ctx, perProvider, corrNorm, &stageTimings{})
	if len(results) == 0 {
		return "", "", nil, nil
	}
	return result.Corrected, query.Raw, results, corrStatuses
}

func mergedStatuses(fanOut, corrected []domain.ProviderSearchResponse) []domain.ProviderSearchResponse {
	merged := make([]domain.ProviderSearchResponse, 0, len(corrected))
	for _, status := range corrected {
		merged = append(merged, worseOfPasses(status, fanOut))
	}
	return merged
}

func worseOfPasses(corrected domain.ProviderSearchResponse, fanOut []domain.ProviderSearchResponse) domain.ProviderSearchResponse {
	if corrected.Status != domain.ProviderStatusOK {
		return corrected
	}
	for _, status := range fanOut {
		if status.Provider == corrected.Provider && status.Status != domain.ProviderStatusOK {
			return status
		}
	}
	return corrected
}
