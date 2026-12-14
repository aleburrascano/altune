package searchreplay

import "altune/api/search"

type Fact struct {
	ISRC  string   `json:"isrc,omitempty"`
	ISRCs []string `json:"isrcs,omitempty"`
	UPC   string   `json:"upc,omitempty"`
}

func (f Fact) Empty() bool { return f.ISRC == "" && len(f.ISRCs) == 0 && f.UPC == "" }

func hasFacts(records []Record) bool {
	for _, rec := range records {
		if len(rec.Facts) > 0 {
			return true
		}
	}
	return false
}

func WithFacts(groups [][]search.SearchResult, facts map[string]Fact) [][]search.SearchResult {
	filled := make([][]search.SearchResult, len(groups))
	for i, group := range groups {
		filled[i] = make([]search.SearchResult, len(group))
		for j, r := range group {
			filled[i][j] = fillFacts(r, facts)
		}
	}
	return filled
}

func fillFacts(r search.SearchResult, facts map[string]Fact) search.SearchResult {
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
