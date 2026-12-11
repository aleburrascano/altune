package service

import (
	"altune/api/search/internal/domain"
	"context"
)

type ResolvedArtistIdentity struct {
	MBID        string
	ProviderIDs map[domain.Provider]string
}

type ArtistIdentity interface {
	Identify(ctx context.Context, provider domain.Provider, externalID string, known map[domain.Provider]string) (identity ResolvedArtistIdentity, servesIdentityPath bool)
}

type SeedPathIdentity struct{}

func (SeedPathIdentity) Identify(_ context.Context, provider domain.Provider, externalID string, known map[domain.Provider]string) (ResolvedArtistIdentity, bool) {
	identity := ResolvedArtistIdentity{ProviderIDs: map[domain.Provider]string{provider: externalID}}
	mergeKnownIDs(identity, known)
	return identity, len(known) > 0
}

func mergeKnownIDs(identity ResolvedArtistIdentity, known map[domain.Provider]string) {
	for name, id := range known {
		if identity.ProviderIDs[name] == "" && id != "" {
			identity.ProviderIDs[name] = id
		}
	}
}

var catalogProviders = []domain.Provider{
	domain.ProviderDeezer, domain.ProviderAppleMusic, domain.ProviderITunes, domain.ProviderSpotify,
}

func (id ResolvedArtistIdentity) knownToACatalog() bool {
	for _, name := range catalogProviders {
		if id.ProviderIDs[name] != "" {
			return true
		}
	}
	return false
}

func providerContentID(identity ResolvedArtistIdentity, name domain.Provider) string {
	if id := identity.ProviderIDs[name]; id != "" {
		return id
	}
	if name == domain.ProviderAppleMusic {
		return identity.ProviderIDs[domain.ProviderITunes]
	}
	return ""
}
