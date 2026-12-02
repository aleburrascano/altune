package memory

import "altune/go-api/internal/search/internal/domain"

func Res(kind domain.ResultKind, title, subtitle string, provider domain.ProviderName, opts ...ResultOption) domain.SearchResult {
	return applied(domain.SearchResult{
		Kind:     kind,
		Title:    title,
		Subtitle: subtitle,
		Sources: []domain.ProviderLink{
			{Provider: provider, ExternalID: domain.ProviderExternalID(title + ":" + provider.String()), URL: "https://x/" + title},
		},
	}, opts)
}

func Track(title, artist string, provider domain.ProviderName, opts ...ResultOption) domain.SearchResult {
	return Res(domain.ResultKindTrack, title, artist, provider, opts...)
}
