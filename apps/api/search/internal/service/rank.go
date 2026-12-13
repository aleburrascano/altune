package service

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/music"
	"regexp"
	"sort"
)

const rrfK = 60

type demoteFunc func(domain.SearchResult) bool

func demoteNothing(domain.SearchResult) bool { return false }

type scored struct {
	result domain.SearchResult
	key    domain.Key
}

type rankConfig struct {
	demote demoteFunc
}

func Rank(entities []Entity, queryNorm string) []domain.SearchResult {
	return rankWith(entities, queryNorm, RankOptions{}.config())
}

func rankWith(entities []Entity, queryNorm string, cfg rankConfig) []domain.SearchResult {
	results := rankScored(entities, queryNorm, cfg)
	out := make([]domain.SearchResult, len(results))
	for i, s := range results {
		out[i] = s.result
	}
	return out
}

func rankScored(entities []Entity, queryNorm string, cfg rankConfig) []scored {
	eligible := make([]Entity, 0, len(entities))
	for _, e := range entities {
		if domain.SharesQueryWord(e.Result, queryNorm) && hasBrowseableSource(e.Result) {
			eligible = append(eligible, e)
		}
	}

	scorer := domain.NewScorer(queryNorm, resultsOf(eligible))

	results := make([]scored, 0, len(eligible))
	for _, e := range eligible {
		r := e.Result
		results = append(results, scored{result: r, key: domain.Key{
			Relevance: scorer.Score(r),
			RRF:       rrfScore(e.BestRank),
			Demoted:   cfg.demote(r),
			TopPick:   r.Extras.TopPick,
			Subtitle:  r.Subtitle,
			Title:     r.Title,
		}})
	}

	sort.SliceStable(results, func(i, j int) bool { return domain.Less(results[i].key, results[j].key) })
	return results
}

func resultsOf(entities []Entity) []domain.SearchResult {
	out := make([]domain.SearchResult, len(entities))
	for i, e := range entities {
		out[i] = e.Result
	}
	return out
}

var creditSeparatorRe = regexp.MustCompile(`(?i)\s*(?:&|,|\s+x\s+|\b(?:featuring|feat|ft)\b\.?)\s*`)

func matchName(s string) string {
	if norm := music.NormalizeForMatch(s); norm != "" {
		return norm
	}
	return music.FoldName(s)
}

func creditNames(credit string) []string {
	var names []string
	for _, part := range creditSeparatorRe.Split(credit, -1) {
		if name := matchName(part); name != "" {
			names = append(names, name)
		}
	}
	return names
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

func rrfScore(bestRank map[domain.Provider]int) float64 {
	s := 0.0
	for _, rank := range bestRank {
		s += 1.0 / float64(rrfK+rank)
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

func RankPipeline(perProvider [][]domain.SearchResult, queryNorm string) []domain.SearchResult {
	return RankAsServed(perProvider, queryNorm, RankOptions{})
}

func RankAsServed(perProvider [][]domain.SearchResult, queryNorm string, opts RankOptions) []domain.SearchResult {
	return foldArtistCards(RankWith(Merge(perProvider), queryNorm, opts))
}

func foldArtistCards(ranked []domain.SearchResult) []domain.SearchResult {
	return CollapseArtistDuplicates(DropCollabArtistCards(ranked))
}

type RankOptions struct {
	TailDemotion bool
}

func (o RankOptions) config() rankConfig {
	cfg := rankConfig{demote: demoteNothing}
	if o.TailDemotion {
		cfg.demote = isLowConfidenceTail
	}
	return cfg
}

func RankWith(entities []Entity, queryNorm string, opts RankOptions) []domain.SearchResult {
	return rankWith(entities, queryNorm, opts.config())
}

func RankByProviderOrder(perProvider [][]domain.SearchResult) []domain.SearchResult {
	entities := Merge(perProvider)
	sort.SliceStable(entities, func(i, j int) bool {
		return rrfScore(entities[i].BestRank) > rrfScore(entities[j].BestRank)
	})
	return resultsOf(entities)
}
