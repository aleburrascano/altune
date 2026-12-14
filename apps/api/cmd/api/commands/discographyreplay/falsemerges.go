package discographyreplay

import "altune/api/search"

func (r *Result) observeFalseMerges(merged []search.SearchResult, listings [][]search.SearchResult) {
	upcOf := map[string]string{}
	for _, releases := range listings {
		for _, release := range releases {
			for _, link := range release.Sources {
				upcOf[string(link.Provider)+":"+string(link.ExternalID)] = release.UPC
			}
		}
	}
	held := 0
	for _, m := range merged {
		if holdsTwoUPCsOfOneProvider(m, upcOf) {
			held++
		}
	}
	r.FalseMerges += held
	if held > 0 {
		r.FalseMergePages++
	}
}

func holdsTwoUPCsOfOneProvider(release search.SearchResult, upcOf map[string]string) bool {
	seen := map[string]string{}
	for _, link := range release.Sources {
		upc := upcOf[string(link.Provider)+":"+string(link.ExternalID)]
		if upc == "" {
			continue
		}
		if first, ok := seen[string(link.Provider)]; ok && first != upc {
			return true
		}
		seen[string(link.Provider)] = upc
	}
	return false
}
