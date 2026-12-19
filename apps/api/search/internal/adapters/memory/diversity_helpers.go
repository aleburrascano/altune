package memory

import "altune/api/search/internal/core"

func TrackResult(provider core.Provider, extID, title, subtitle string, opts ...ResultOption) core.SearchResult {
	return With(core.SearchResult{
		Kind:     core.ResultKindTrack,
		Title:    title,
		Subtitle: subtitle,
		Sources:  []core.ProviderLink{{Provider: provider, ExternalID: core.ProviderExternalID(extID), URL: "https://example.com/" + extID}},
	}, opts...)
}

func ArtistResult(provider core.Provider, extID, name string, opts ...ResultOption) core.SearchResult {
	return With(core.SearchResult{
		Kind:    core.ResultKindArtist,
		Title:   name,
		Sources: []core.ProviderLink{{Provider: provider, ExternalID: core.ProviderExternalID(extID), URL: "https://example.com/" + extID}},
	}, opts...)
}

func AlbumResult(provider core.Provider, extID, title, subtitle string, opts ...ResultOption) core.SearchResult {
	return With(core.SearchResult{
		Kind:     core.ResultKindAlbum,
		Title:    title,
		Subtitle: subtitle,
		Sources:  []core.ProviderLink{{Provider: provider, ExternalID: core.ProviderExternalID(extID), URL: "https://example.com/" + extID}},
	}, opts...)
}

func With(r core.SearchResult, opts ...ResultOption) core.SearchResult {
	for _, o := range opts {
		o(&r)
	}
	return r
}
