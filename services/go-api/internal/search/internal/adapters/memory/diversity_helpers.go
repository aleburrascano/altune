package memory

import "altune/go-api/internal/search/internal/domain"

func TrackResult(provider domain.ProviderName, extID, title, subtitle string, opts ...ResultOption) domain.SearchResult {
	return With(domain.SearchResult{
		Kind:     domain.ResultKindTrack,
		Title:    title,
		Subtitle: subtitle,
		Sources:  []domain.ProviderLink{{Provider: provider, ExternalID: domain.ProviderExternalID(extID), URL: "https://example.com/" + extID}},
	}, opts...)
}

func ArtistResult(provider domain.ProviderName, extID, name string, opts ...ResultOption) domain.SearchResult {
	return With(domain.SearchResult{
		Kind:    domain.ResultKindArtist,
		Title:   name,
		Sources: []domain.ProviderLink{{Provider: provider, ExternalID: domain.ProviderExternalID(extID), URL: "https://example.com/" + extID}},
	}, opts...)
}

func AlbumResult(provider domain.ProviderName, extID, title, subtitle string, opts ...ResultOption) domain.SearchResult {
	return With(domain.SearchResult{
		Kind:     domain.ResultKindAlbum,
		Title:    title,
		Subtitle: subtitle,
		Sources:  []domain.ProviderLink{{Provider: provider, ExternalID: domain.ProviderExternalID(extID), URL: "https://example.com/" + extID}},
	}, opts...)
}

func With(r domain.SearchResult, opts ...ResultOption) domain.SearchResult {
	for _, o := range opts {
		o(&r)
	}
	return r
}
