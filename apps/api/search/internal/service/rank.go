package service

import (
	"altune/api/search/internal/domain"
	"sort"
)

type scored struct {
	result domain.SearchResult
	key    domain.Key
}

func RankWith(entities []Entity, queryNorm string, opts RankOptions) []domain.SearchResult {
	results := rankScored(entities, queryNorm, opts)
	out := make([]domain.SearchResult, len(results))
	for i, s := range results {
		out[i] = s.result
	}
	return out
}

func rankScored(entities []Entity, queryNorm string, opts RankOptions) []scored {
	eligible, rows := voteRows(entities, queryNorm, opts.Relevance)

	results := make([]scored, len(eligible))
	for i, e := range eligible {
		r := e.Result
		results[i] = scored{result: r, key: domain.Key{
			Score:    opts.Votes.Score(rows[i]),
			Subtitle: r.Subtitle,
			Title:    r.Title,
		}}
	}

	sort.SliceStable(results, func(i, j int) bool { return domain.Less(results[i].key, results[j].key) })
	return results
}

func VoteRows(entities []Entity, queryNorm string) ([]Entity, [][]float64) {
	return voteRows(entities, queryNorm, nil)
}

func voteRows(entities []Entity, queryNorm string, stored domain.Relevance) ([]Entity, [][]float64) {
	eligible := make([]Entity, 0, len(entities))
	for _, e := range entities {
		if eligibleFor(e.Result, queryNorm, stored) && hasBrowseableSource(e.Result) {
			eligible = append(eligible, e)
		}
	}

	relevance := relevanceOf(queryNorm, stored, eligible)
	width := domain.VoteFeatureCount()
	flat := make([]float64, width*len(eligible))
	rows := make([][]float64, len(eligible))
	for i, e := range eligible {
		rows[i] = flat[i*width : (i+1)*width : (i+1)*width]
		domain.FillVoteFeatures(rows[i], domain.VoteInputs{
			BestRank:          e.BestRank,
			TopPick:           e.Result.Extras.TopPick,
			Relevance:         relevance(e.Result),
			LowConfidenceTail: isLowConfidenceTail(e.Result),
		})
	}
	return eligible, rows
}

func eligibleFor(r domain.SearchResult, queryNorm string, stored domain.Relevance) bool {
	if stored == nil {
		return domain.SharesQueryWord(r, queryNorm)
	}
	_, ok := stored.Of(r)
	return ok
}

func relevanceOf(queryNorm string, stored domain.Relevance, eligible []Entity) func(domain.SearchResult) float64 {
	if stored != nil {
		return func(r domain.SearchResult) float64 {
			score, _ := stored.Of(r)
			return score
		}
	}
	return domain.NewScorer(queryNorm, resultsOf(eligible)).Score
}

func VoteSlate(perProvider [][]domain.SearchResult, queryNorm string, model domain.Matcher) ([]domain.SearchResult, [][]float64) {
	eligible, rows := VoteRows(Merge(perProvider, model), queryNorm)
	return resultsOf(eligible), rows
}

func VoteSlateStored(perProvider [][]domain.SearchResult, stored domain.Relevance, model domain.Matcher) ([]domain.SearchResult, [][]float64) {
	eligible, rows := voteRows(Merge(perProvider, model), "", stored)
	return resultsOf(eligible), rows
}

func resultsOf(entities []Entity) []domain.SearchResult {
	out := make([]domain.SearchResult, len(entities))
	for i, e := range entities {
		out[i] = e.Result
	}
	return out
}

func hasBrowseableSource(r domain.SearchResult) bool {
	if r.Kind == domain.ResultKindTrack {
		return true
	}
	for _, s := range r.Sources {
		if domain.IsCanonicalContentProvider(s.Provider) {
			return true
		}
	}
	return false
}

func providerOrderScore(bestRank map[domain.Provider]int) float64 {
	s := 0.0
	for _, rank := range bestRank {
		s += 1.0 / float64(1+rank)
	}
	return s
}

func isLowConfidenceTail(r domain.SearchResult) bool {
	provs := providersOf(r)
	if len(provs) != 1 {
		return false
	}
	if !provs[domain.ProviderSoundCloud] {
		return false
	}
	return r.ISRC == "" && r.Album == ""
}

func TailNoiseInTopK(results []domain.SearchResult, k int) int {
	n := 0
	for i, r := range results {
		if i >= k {
			break
		}
		if isLowConfidenceTail(r) {
			n++
		}
	}
	return n
}

func RankAsServed(perProvider [][]domain.SearchResult, queryNorm string, opts RankOptions) []domain.SearchResult {
	return foldArtistCards(RankWith(Merge(perProvider, opts.Matcher), queryNorm, opts))
}

func foldArtistCards(ranked []domain.SearchResult) []domain.SearchResult {
	return CollapseArtistDuplicates(DropCollabArtistCards(ranked))
}

type RankOptions struct {
	Matcher   domain.Matcher
	Votes     domain.Votes
	Relevance domain.Relevance
}

func RankByProviderOrder(perProvider [][]domain.SearchResult, model domain.Matcher) []domain.SearchResult {
	entities := Merge(perProvider, model)
	sort.SliceStable(entities, func(i, j int) bool {
		return providerOrderScore(entities[i].BestRank) > providerOrderScore(entities[j].BestRank)
	})
	return resultsOf(entities)
}
