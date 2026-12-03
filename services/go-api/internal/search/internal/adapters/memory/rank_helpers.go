package memory

import "altune/go-api/internal/search/internal/domain"

func DeezerTrack(title, artist string, pop float64) domain.SearchResult {
	return Track(title, artist, domain.ProviderDeezer, WithPopularity(pop))
}

func DeezerArtist(name string, pop float64) domain.SearchResult {
	return Res(domain.ResultKindArtist, name, "", domain.ProviderDeezer, WithPopularity(pop))
}

func DeezerAlbum(title, artist string, pop float64) domain.SearchResult {
	return Res(domain.ResultKindAlbum, title, artist, domain.ProviderDeezer, WithPopularity(pop))
}

func Titles(results []domain.SearchResult) []string {
	out := make([]string, len(results))
	for i, r := range results {
		out[i] = r.Title
	}
	return out
}
