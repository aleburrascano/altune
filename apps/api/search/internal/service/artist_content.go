package service

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/ports"
	"context"
)

type GetArtistContentService struct {
	providers  map[domain.Provider]ports.ArtistContentProvider
	tracklists tracklistLister
	identity   ArtistIdentity
	content    identityContent
	breaker    *CircuitBreaker
}

func NewGetArtistContentService(
	providers map[domain.Provider]ports.ArtistContentProvider,
	tracklists map[domain.Provider]ports.AlbumContentProvider,
	identity ArtistIdentity,
	anchoring Anchoring,
	discography DiscographyObserver,
	breaker *CircuitBreaker,
	facts *Facts,
	models *ModelHolder,
) (*GetArtistContentService, error) {
	if err := requireCollaborators("the artist content service",
		collaborator{"providers", providers == nil},
		collaborator{"tracklist providers", tracklists == nil},
		collaborator{"an artist identity", identity == nil},
		collaborator{"an anchoring strategy", anchoring == nil},
		collaborator{"a discography observer", discography == nil},
		collaborator{"a circuit breaker", breaker == nil},
		collaborator{"a facts service", facts == nil},
		collaborator{"a model holder", models == nil},
	); err != nil {
		return nil, err
	}
	return &GetArtistContentService{
		providers:  providers,
		tracklists: tracklistLister{providers: tracklists},
		identity:   identity,
		content:    identityContent{providers: providers, anchoring: anchoring, discography: discography, breaker: breaker, facts: facts, models: models},
		breaker:    breaker,
	}, nil
}

func (s *GetArtistContentService) GetTopTracks(ctx context.Context, providerName domain.Provider, externalID string, known map[domain.Provider]string, limit int) (*ContentFetchResponse, error) {
	if identity, serves := s.identity.Identify(ctx, providerName, externalID, known); serves {
		tracks, partial := s.content.identityTopTracks(ctx, identity)
		return s.identityAnswer(providerName, tracks, partial, limit), nil
	}
	return s.seedTopTracks(ctx, providerName, externalID, limit), nil
}

func (s *GetArtistContentService) identityAnswer(providerName domain.Provider, items []domain.SearchResult, partial bool, limit int) *ContentFetchResponse {
	if _, served := s.providers[providerName]; !served && len(items) == 0 {
		return UnservedContentResponse(providerName)
	}
	return withPartial(OkContentResponse(providerName, items, limit), partial)
}

func withPartial(resp *ContentFetchResponse, partial bool) *ContentFetchResponse {
	resp.Partial = partial
	return resp
}

func (s *GetArtistContentService) seedTopTracks(ctx context.Context, providerName domain.Provider, externalID string, limit int) *ContentFetchResponse {
	provider, ok := s.providers[providerName]
	if !ok {
		return UnservedContentResponse(providerName)
	}
	results, partial, degraded := FetchProviderContent(ctx, s.breaker, providerName, externalID, "artist_top_tracks.provider_failed",
		func(ctx context.Context, pn domain.Provider, id string) ([]domain.SearchResult, error) {
			return provider.GetArtistTopTracks(ctx, pn, id)
		})
	if degraded != nil {
		return degraded
	}
	return withPartial(OkContentResponse(providerName, results, limit), partial)
}

func (s *GetArtistContentService) GetAlbums(ctx context.Context, providerName domain.Provider, externalID string, known map[domain.Provider]string, limit int) (*ContentFetchResponse, error) {
	if identity, serves := s.identity.Identify(ctx, providerName, externalID, known); serves {
		albums, partial := s.content.identityAlbums(ctx, identity, domain.SourceKey(providerName, externalID))
		return s.identityAnswer(providerName, albums, partial, limit), nil
	}
	return s.seedAlbums(ctx, providerName, externalID, limit), nil
}

func (s *GetArtistContentService) AlbumListings(ctx context.Context, providerName domain.Provider, externalID string, known map[domain.Provider]string) (listings []ReleaseListing, partial bool) {
	listings, partial, _ = s.AlbumListingsOrError(ctx, providerName, externalID, known)
	return listings, partial
}

func (s *GetArtistContentService) AlbumListingsOrError(ctx context.Context, providerName domain.Provider, externalID string, known map[domain.Provider]string) (listings []ReleaseListing, partial bool, err error) {
	identity, _ := s.identity.Identify(ctx, providerName, externalID, known)
	return s.content.albumListings(ctx, identity)
}

func (s *GetArtistContentService) seedAlbums(ctx context.Context, providerName domain.Provider, externalID string, limit int) *ContentFetchResponse {
	provider, ok := s.providers[providerName]
	if !ok {
		return UnservedContentResponse(providerName)
	}
	results, partial, degraded := FetchProviderContent(ctx, s.breaker, providerName, externalID, "artist_albums.provider_failed",
		func(ctx context.Context, pn domain.Provider, id string) ([]domain.SearchResult, error) {
			return provider.GetArtistAlbums(ctx, pn, id)
		})
	if degraded != nil {
		return degraded
	}
	results = domain.DedupAlbums(results)
	domain.NormalizeAlbumYears(results)
	domain.SortByReleaseDateDesc(results, domain.AlbumReleaseSortKey)
	return withPartial(OkContentResponse(providerName, results, limit), partial)
}

var _ ports.ArtistCatalogTitles = (*GetArtistContentService)(nil)

func (s *GetArtistContentService) CatalogTitles(ctx context.Context, provider domain.Provider, externalID string, known map[domain.Provider]string) ([]string, error) {
	tracks, err := s.GetTopTracks(ctx, provider, externalID, known, catalogTitlesTrackLimit)
	if err != nil {
		return nil, err
	}
	albums, err := s.GetAlbums(ctx, provider, externalID, known, catalogTitlesAlbumLimit)
	if err != nil {
		return nil, err
	}
	var items []domain.SearchResult
	for _, resp := range []*ContentFetchResponse{tracks, albums} {
		if resp != nil {
			items = append(items, resp.Items...)
		}
	}
	albumTracks, tracklistsComplete := s.tracklists.albumTracklistTitles(ctx, albumsOf(albums))
	titles := make([]string, 0, len(items)+len(albumTracks))
	for _, item := range items {
		titles = append(titles, item.Title)
	}
	titles = append(titles, albumTracks...)
	if !tracklistsComplete || isPartial(tracks) || isPartial(albums) {
		return titles, domain.ErrPartialCatalog
	}
	return titles, nil
}
