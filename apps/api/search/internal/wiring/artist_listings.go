package wiring

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"context"
	"fmt"
)

var _ ports.ReleaseLister = artistListings{}

type artistListings struct {
	artist *service.GetArtistContentService
}

func (a artistListings) ReleaseListings(ctx context.Context, provider domain.Provider, externalID string, known map[domain.Provider]string) ([]domain.ReleaseListing, bool, error) {
	listings, partial, err := a.artist.AlbumListingsOrError(ctx, provider, externalID, known)
	out := make([]domain.ReleaseListing, len(listings))
	for i, l := range listings {
		out[i] = domain.ReleaseListing{Provider: l.Provider, Releases: l.Releases}
	}
	if err != nil {
		return out, partial, fmt.Errorf("list the releases of %s: %w", provider, err)
	}
	return out, partial, nil
}
