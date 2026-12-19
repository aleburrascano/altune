package wiring

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/shell"
	"context"
	"fmt"
)

var _ ports.ReleaseLister = artistListings{}

type artistListings struct {
	artist *shell.GetArtistContentService
}

func (a artistListings) ReleaseListings(ctx context.Context, provider core.Provider, externalID string, known map[core.Provider]string) ([]core.ReleaseListing, bool, error) {
	listings, partial, err := a.artist.AlbumListingsOrError(ctx, provider, externalID, known)
	out := make([]core.ReleaseListing, len(listings))
	for i, l := range listings {
		out[i] = core.ReleaseListing{Provider: l.Provider, Releases: l.Releases}
	}
	if err != nil {
		return out, partial, fmt.Errorf("list the releases of %s: %w", provider, err)
	}
	return out, partial, nil
}
