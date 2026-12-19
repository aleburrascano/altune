package shell

import (
	"altune/api/search/internal/core"
	"context"
)

type ResolvedArtistIdentity struct {
	MBID        string
	ProviderIDs map[core.Provider]string
}

type ArtistIdentity interface {
	Identify(ctx context.Context, provider core.Provider, externalID string, known map[core.Provider]string) (identity ResolvedArtistIdentity, servesIdentityPath bool)
}

type SeedPathIdentity struct{}

func (SeedPathIdentity) Identify(_ context.Context, provider core.Provider, externalID string, known map[core.Provider]string) (ResolvedArtistIdentity, bool) {
	identity := ResolvedArtistIdentity{ProviderIDs: map[core.Provider]string{provider: externalID}}
	mergeKnownIDs(identity, known)
	return identity, len(known) > 0
}

func mergeKnownIDs(identity ResolvedArtistIdentity, known map[core.Provider]string) {
	for name, id := range known {
		if identity.ProviderIDs[name] == "" && id != "" {
			identity.ProviderIDs[name] = id
		}
	}
}

var catalogProviders = []core.Provider{
	core.ProviderDeezer, core.ProviderAppleMusic, core.ProviderITunes, core.ProviderSpotify,
}

func (id ResolvedArtistIdentity) knownToACatalog() bool {
	for _, name := range catalogProviders {
		if id.ProviderIDs[name] != "" {
			return true
		}
	}
	return false
}

func providerContentID(identity ResolvedArtistIdentity, name core.Provider) string {
	if id := identity.ProviderIDs[name]; id != "" {
		return id
	}
	if name == core.ProviderAppleMusic {
		return identity.ProviderIDs[core.ProviderITunes]
	}
	return ""
}
