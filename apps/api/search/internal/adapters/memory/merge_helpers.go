package memory

import "altune/api/search/internal/core"

func Res(kind core.ResultKind, title, subtitle string, provider core.Provider, opts ...ResultOption) core.SearchResult {
	return With(core.SearchResult{
		Kind:     kind,
		Title:    title,
		Subtitle: subtitle,
		Sources: []core.ProviderLink{
			{Provider: provider, ExternalID: core.ProviderExternalID(title + ":" + provider.String()), URL: "https://x/" + title},
		},
	}, opts...)
}

func Track(title, artist string, provider core.Provider, opts ...ResultOption) core.SearchResult {
	return Res(core.ResultKindTrack, title, artist, provider, opts...)
}
