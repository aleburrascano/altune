package libraryfromsearch

import (
	"altune/api/library"
	"altune/api/search"
	"context"
	"fmt"
)

type FeaturedArtistSource interface {
	FeaturedArtists(ctx context.Context, artist, title string) ([]search.FeaturedArtist, error)
}

type featuredArtistCredits struct {
	source FeaturedArtistSource
}

func NewFeaturedArtistCredits(source FeaturedArtistSource) library.FeaturedArtistCreditSource {
	return featuredArtistCredits{source: source}
}

func (c featuredArtistCredits) FeaturedArtistCredits(ctx context.Context, artist, title string) ([]library.FeaturedArtistCredit, error) {
	feats, err := c.source.FeaturedArtists(ctx, artist, title)
	if err != nil {
		return nil, fmt.Errorf("find featured artists: %w", err)
	}
	credits := make([]library.FeaturedArtistCredit, len(feats))
	for i, f := range feats {
		credits[i] = library.FeaturedArtistCredit{Name: f.Name, MBID: string(f.MBID), DeezerID: int64(f.DeezerID)}
	}
	return credits, nil
}
