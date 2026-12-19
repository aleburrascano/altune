package memory

import "altune/api/search/internal/core"

func DeezerTrack(title, artist string, pop float64) core.SearchResult {
	return Track(title, artist, core.ProviderDeezer, WithPopularity(pop))
}

func DeezerArtist(name string, pop float64) core.SearchResult {
	return Res(core.ResultKindArtist, name, "", core.ProviderDeezer, WithPopularity(pop))
}

func DeezerAlbum(title, artist string, pop float64) core.SearchResult {
	return Res(core.ResultKindAlbum, title, artist, core.ProviderDeezer, WithPopularity(pop))
}

func Titles(results []core.SearchResult) []string {
	out := make([]string, len(results))
	for i, r := range results {
		out[i] = r.Title
	}
	return out
}
