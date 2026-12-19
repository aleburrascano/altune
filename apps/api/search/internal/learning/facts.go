package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/core"
)

func hasFacts(records []capture.Record) bool {
	for _, rec := range records {
		if len(rec.Facts) > 0 {
			return true
		}
	}
	return false
}

func WithFacts(groups [][]core.SearchResult, facts map[string]capture.Fact) [][]core.SearchResult {
	filled := make([][]core.SearchResult, len(groups))
	for i, group := range groups {
		filled[i] = make([]core.SearchResult, len(group))
		for j, r := range group {
			filled[i][j] = fillFacts(r, facts)
		}
	}
	return filled
}

func fillFacts(r core.SearchResult, facts map[string]capture.Fact) core.SearchResult {
	for _, key := range sourceKeys(r) {
		fact, ok := facts[key]
		if !ok {
			continue
		}
		if r.ISRC == "" {
			r.ISRC = fact.ISRC
		}
		if r.UPC == "" {
			r.UPC = fact.UPC
		}
	}
	return r
}
