package discographyreplay

import "altune/api/search"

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
