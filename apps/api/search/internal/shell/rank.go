package shell

import (
	"altune/api/search/internal/core"
	"sort"
)

type scored struct {
	result core.SearchResult
	key    core.Key
}

func RankWith(entities []Entity, queryNorm string, opts RankOptions) []core.SearchResult {
	results := rankScored(entities, queryNorm, opts)
	out := make([]core.SearchResult, len(results))
	for i, s := range results {
		out[i] = s.result
	}
	return out
}

func rankScored(entities []Entity, queryNorm string, opts RankOptions) []scored {
	eligible, rows := voteRows(entities, relevanceFor(entities, queryNorm, opts.Relevance))

	results := make([]scored, len(eligible))
	for i, e := range eligible {
		r := e.Result
		results[i] = scored{result: r, key: core.Key{
			Score:    opts.Votes.Score(rows[i]),
			Subtitle: r.Subtitle,
			Title:    r.Title,
		}}
	}

	sort.SliceStable(results, func(i, j int) bool { return core.Less(results[i].key, results[j].key) })
	return results
}

func relevanceFor(entities []Entity, queryNorm string, stored core.Relevance) core.Relevance {
	if stored != nil {
		return stored
	}
	return core.RelevanceOf(queryNorm, [][]core.SearchResult{resultsOf(entities)})
}

func voteRows(entities []Entity, relevance core.Relevance) ([]Entity, [][]float64) {
	eligible := make([]Entity, 0, len(entities))
	for _, e := range entities {
		if _, ok := relevance.Of(e.Result); ok && hasBrowseableSource(e.Result) {
			eligible = append(eligible, e)
		}
	}

	width := core.VoteFeatureCount()
	flat := make([]float64, width*len(eligible))
	rows := make([][]float64, len(eligible))
	for i, e := range eligible {
		rows[i] = flat[i*width : (i+1)*width : (i+1)*width]
		score, _ := relevance.Of(e.Result)
		core.FillVoteFeatures(rows[i], core.VoteInputs{
			BestRank:          e.BestRank,
			TopPick:           e.Result.Extras.TopPick,
			Relevance:         score,
			LowConfidenceTail: isLowConfidenceTail(e.Result),
		})
	}
	return eligible, rows
}

func VoteSlate(perProvider [][]core.SearchResult, queryNorm string, model core.Matcher) ([]core.SearchResult, [][]float64) {
	return VoteSlateStored(perProvider, core.RelevanceOf(queryNorm, perProvider), model)
}

func VoteSlateStored(perProvider [][]core.SearchResult, stored core.Relevance, model core.Matcher) ([]core.SearchResult, [][]float64) {
	eligible, rows := voteRows(Merge(perProvider, model), stored)
	return resultsOf(eligible), rows
}

func resultsOf(entities []Entity) []core.SearchResult {
	out := make([]core.SearchResult, len(entities))
	for i, e := range entities {
		out[i] = e.Result
	}
	return out
}

func hasBrowseableSource(r core.SearchResult) bool {
	if r.Kind == core.ResultKindTrack {
		return true
	}
	for _, s := range r.Sources {
		if core.IsCanonicalContentProvider(s.Provider) {
			return true
		}
	}
	return false
}

func providerOrderScore(bestRank map[core.Provider]int) float64 {
	s := 0.0
	for _, rank := range bestRank {
		s += 1.0 / float64(1+rank)
	}
	return s
}

func isLowConfidenceTail(r core.SearchResult) bool {
	provs := providersOf(r)
	if len(provs) != 1 {
		return false
	}
	if !provs[core.ProviderSoundCloud] {
		return false
	}
	return r.ISRC == "" && r.Album == ""
}

func TailNoiseInTopK(results []core.SearchResult, k int) int {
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

func RankAsServed(perProvider [][]core.SearchResult, queryNorm string, opts RankOptions) []core.SearchResult {
	if opts.Relevance == nil {
		opts.Relevance = core.RelevanceOf(queryNorm, perProvider)
	}
	return foldArtistCards(RankWith(Merge(perProvider, opts.Matcher), queryNorm, opts))
}

func foldArtistCards(ranked []core.SearchResult) []core.SearchResult {
	return CollapseArtistDuplicates(DropCollabArtistCards(ranked))
}

type RankOptions struct {
	Matcher   core.Matcher
	Votes     core.Votes
	Relevance core.Relevance
}

func RankByProviderOrder(perProvider [][]core.SearchResult, model core.Matcher) []core.SearchResult {
	entities := Merge(perProvider, model)
	sort.SliceStable(entities, func(i, j int) bool {
		return providerOrderScore(entities[i].BestRank) > providerOrderScore(entities[j].BestRank)
	})
	return resultsOf(entities)
}
