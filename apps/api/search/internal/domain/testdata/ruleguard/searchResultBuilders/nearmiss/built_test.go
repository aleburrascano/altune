package nearmiss

import "altune/api/search/internal/domain"

func built() domain.SearchResult {
	return domain.SearchResult{}
}

var results = []domain.SearchResult{built()}

var byKey = map[string]domain.SearchResult{"a": built()}
