package wiring

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"altune/api/search/internal/service"
	"context"
)

var _ ports.ReleaseLister = artistListings{}

type artistListings struct {
	artist *service.GetArtistContentService
}

func (a artistListings) ReleaseListings(ctx context.Context, provider domain.Provider, externalID string, known map[domain.Provider]string) ([]domain.ReleaseListing, bool) {
	listings, partial := a.artist.AlbumListings(ctx, provider, externalID, known)
	out := make([]domain.ReleaseListing, len(listings))
	for i, l := range listings {
		out[i] = domain.ReleaseListing{Provider: l.Provider, Releases: l.Releases}
	}
	return out, partial
}
