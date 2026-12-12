package memory

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	"context"
	"maps"
)

var _ service.ArtistIdentity = FixedIdentity{}

type FixedIdentity struct {
	MBID string
	Xref map[domain.Provider]string
}

func (f FixedIdentity) Identify(_ context.Context, provider domain.Provider, externalID string, known map[domain.Provider]string) (service.ResolvedArtistIdentity, bool) {
	identity := service.ResolvedArtistIdentity{ProviderIDs: map[domain.Provider]string{provider: externalID}}
	if f.MBID != "" && externalID != "" {
		identity.MBID = f.MBID
		maps.Copy(identity.ProviderIDs, f.searchableXref())
	}
	for name, id := range known {
		if identity.ProviderIDs[name] == "" && id != "" {
			identity.ProviderIDs[name] = id
		}
	}
	return identity, true
}

func (f FixedIdentity) searchableXref() map[domain.Provider]string {
	ids := map[domain.Provider]string{}
	for name, id := range f.Xref {
		if id != "" && name.Searchable() {
			ids[name] = id
		}
	}
	return ids
}
