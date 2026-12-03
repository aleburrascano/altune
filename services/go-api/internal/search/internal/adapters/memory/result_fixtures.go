package memory

import "altune/go-api/internal/search/internal/domain"

func TrackFrom(provider domain.ProviderName, id, title, artist string) domain.SearchResult {
	return domain.SearchResult{
		Kind:     domain.ResultKindTrack,
		Title:    title,
		Subtitle: artist,
		Sources:  []domain.ProviderLink{{Provider: provider, ExternalID: domain.ProviderExternalID(id)}},
	}
}

func AlbumFrom(provider domain.ProviderName, id, title string, opts ...ResultOption) domain.SearchResult {
	return With(domain.SearchResult{
		Kind:     domain.ResultKindAlbum,
		Title:    title,
		Subtitle: "Che",
		Sources:  []domain.ProviderLink{{Provider: provider, ExternalID: domain.ProviderExternalID(id)}},
	}, opts...)
}
