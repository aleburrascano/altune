package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/shell"
	"context"
	"maps"
)

var _ shell.ArtistIdentity = FixedIdentity{}

type FixedIdentity struct {
	MBID string
	Xref map[core.Provider]string
}

func (f FixedIdentity) Identify(_ context.Context, provider core.Provider, externalID string, known map[core.Provider]string) (shell.ResolvedArtistIdentity, bool) {
	identity := shell.ResolvedArtistIdentity{ProviderIDs: map[core.Provider]string{provider: externalID}}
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

func (f FixedIdentity) searchableXref() map[core.Provider]string {
	ids := map[core.Provider]string{}
	for name, id := range f.Xref {
		if id != "" && name.Searchable() {
			ids[name] = id
		}
	}
	return ids
}
