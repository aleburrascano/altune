package nearmiss

import "altune/api/search/internal/core"

func built() core.SearchResult {
	return core.SearchResult{}
}

var results = []core.SearchResult{built()}

var byKey = map[string]core.SearchResult{"a": built()}
