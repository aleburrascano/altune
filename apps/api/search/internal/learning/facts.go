package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
)

func hasFacts(records []capture.Record) bool {
	for _, rec := range records {
		if len(rec.Facts) > 0 {
			return true
		}
	}
	return false
}

func WithFacts(groups [][]domain.SearchResult, facts map[string]capture.Fact) [][]domain.SearchResult {
	filled := make([][]domain.SearchResult, len(groups))
	for i, group := range groups {
		filled[i] = make([]domain.SearchResult, len(group))
		for j, r := range group {
			filled[i][j] = fillFacts(r, facts)
		}
	}
	return filled
}

func fillFacts(r domain.SearchResult, facts map[string]capture.Fact) domain.SearchResult {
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
