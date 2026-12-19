package shell

import (
	"altune/api/search/internal/core"
	"altune/api/shared/parallel"
	"context"
)

const albumFeaturedConcurrency = 5

type FeaturedEnrichment interface {
	enrich(ctx context.Context, results []core.SearchResult, answered map[int]bool)
}

type NoFeaturedEnrichment struct{}

func (NoFeaturedEnrichment) enrich(context.Context, []core.SearchResult, map[int]bool) {}

type DeezerFeaturedEnrichment struct {
	lookup  DeezerFeaturedLookup
	breaker *CircuitBreaker
}

func NewDeezerFeaturedEnrichment(lookup DeezerFeaturedLookup, breaker *CircuitBreaker) (*DeezerFeaturedEnrichment, error) {
	if err := requireCollaborators("the Deezer featured enrichment",
		collaborator{"a Deezer featured lookup", lookup == nil},
		collaborator{"a circuit breaker", breaker == nil},
	); err != nil {
		return nil, err
	}
	return &DeezerFeaturedEnrichment{lookup: lookup, breaker: breaker}, nil
}

func (e *DeezerFeaturedEnrichment) enrich(ctx context.Context, results []core.SearchResult, answered map[int]bool) {
	g := parallel.New("album_tracks.featured_panic", albumFeaturedConcurrency)
	for i := range results {
		if !answered[i] && hasDeezerTrackID(results[i]) {
			g.Go(ctx, func() {
				e.lookupFeatured(ctx, &results[i])
			}, "external_id", results[i].Sources[0].ExternalID)
		}
	}
	_ = g.Wait()
}

func hasDeezerTrackID(r core.SearchResult) bool {
	return r.Kind == core.ResultKindTrack && len(r.Sources) > 0 &&
		core.IsCanonicalContentProvider(r.Sources[0].Provider) && r.Sources[0].ExternalID != ""
}

func (e *DeezerFeaturedEnrichment) lookupFeatured(ctx context.Context, track *core.SearchResult) {
	trackID := track.Sources[0].ExternalID
	feats, err := GuardedFetch(ctx, e.breaker, core.CanonicalContentProvider, func() ([]core.FeaturedArtist, error) {
		return e.lookup.LookupTrackFeatured(ctx, string(trackID))
	})
	if err == nil && len(feats) > 0 {
		track.Extras.FeaturedArtists = feats
	}
}
