package handler

import (
	"altune/go-api/internal/shared/apierror"
	"altune/go-api/internal/shared/apispec"
	"altune/go-api/internal/shared/httpserver"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Routes struct {
	discovery *DiscoveryHandler
}

func NewRoutes(discovery *DiscoveryHandler) Routes { return Routes{discovery: discovery} }

func (rt Routes) Bounded(r chi.Router) {
	r.Mount("/discovery", rt.discovery.Routes())
}

func (rt Routes) LongLived(chi.Router) {}

const maxEventBodyBytes = 32 << 10

const maxFavoriteBodyBytes = 16 << 10

const maxHistoryBodyBytes = 4 << 10

func discoveryErrors(extra ...apierror.Code) apispec.Option {
	return apispec.Errors(append([]apierror.Code{
		apierror.CodeInternal,
		apierror.CodeDiscoveryRateLimited,
	}, extra...)...)
}

func bodyErrors(extra ...apierror.Code) apispec.Option {
	return discoveryErrors(append([]apierror.Code{
		apierror.CodeDiscoveryInvalidBody,
		apierror.CodeRequestTooLarge,
	}, extra...)...)
}

func contentErrors(extra ...apierror.Code) apispec.Option {
	return discoveryErrors(append([]apierror.Code{
		apierror.CodeDiscoveryInvalidProvider,
		apierror.CodeDiscoveryInvalidParam,
		apierror.CodeDiscoveryContentUnserved,
		apierror.CodeDiscoveryProviderTimeout,
		apierror.CodeDiscoveryProviderRateLimited,
		apierror.CodeDiscoveryProviderCircuitOpen,
		apierror.CodeDiscoveryProviderError,
	}, extra...)...)
}

func (h *DiscoveryHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Get(r.With(h.searchLimiter), "/search", h.handleSearch, apispec.Query[searchQuery](),
		apispec.Returns[DiscoverySearchResponse](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryQueryRequired, apierror.CodeDiscoveryInvalidParam, apierror.CodeDiscoveryInvalidKind,
			apierror.CodeDiscoveryAllProvidersFailed))
	apispec.Get(r.With(h.suggestLimiter), "/suggest", h.handleSuggest, apispec.Query[suggestQuery](),
		apispec.Returns[SuggestResponse](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryQueryRequired, apierror.CodeDiscoveryInvalidParam))
	apispec.Get(r.With(h.historyLimiter), "/search-history", h.handleSearchHistory, apispec.Query[searchHistoryQuery](),
		apispec.Returns[SearchHistoryResponse](http.StatusOK), discoveryErrors(apierror.CodeDiscoveryInvalidParam))
	apispec.Post(r.With(h.historyLimiter, httpserver.MaxBodySize(maxHistoryBodyBytes)), "/search-history", h.handleRecordSearchHistory,
		apispec.Body[RecordSearchHistoryRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(apierror.CodeDiscoveryInvalidParam))
	apispec.Delete(r.With(h.historyLimiter), "/search-history", h.handleClearSearchHistory,
		apispec.Status(http.StatusNoContent), discoveryErrors())
	apispec.Post(r.With(h.eventLimiter, httpserver.MaxBodySize(maxEventBodyBytes)), "/events", h.handleRecordEvent,
		apispec.Body[DiscoveryEventRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(apierror.CodeDiscoveryInvalidEventType, apierror.CodeDiscoveryInvalidEvent))
	apispec.Get(r.With(h.favoritesLimiter), "/favorites", h.handleListFavorites,
		apispec.Returns[FavoritesResponse](http.StatusOK), discoveryErrors())
	apispec.Put(r.With(h.favoritesLimiter, httpserver.MaxBodySize(maxFavoriteBodyBytes)), "/favorites", h.handleAddFavorite,
		apispec.Body[FavoriteRequest](), apispec.Returns[FavoriteDTO](http.StatusOK),
		bodyErrors(apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidParam, apierror.CodeDiscoveryInvalidFavorite,
			apierror.CodeDiscoveryFavoritesFull))
	apispec.Delete(r.With(h.favoritesLimiter, httpserver.MaxBodySize(maxFavoriteBodyBytes)), "/favorites", h.handleRemoveFavorite,
		apispec.Body[FavoriteRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidParam, apierror.CodeDiscoveryInvalidFavorite))
	r.Group(h.contentRoutes)
	return r
}

func (h *DiscoveryHandler) contentRoutes(r chi.Router) {
	r.Use(h.contentLimiter)
	tracks := apispec.Returns[ContentFetchResponseDTO](http.StatusOK)
	apispec.Get(r, "/albums/{provider}/{externalId}/tracks", h.handleAlbumTracks, apispec.Query[albumTracksQuery](), tracks, contentErrors())
	apispec.Get(r, "/artists/{provider}/{externalId}/content", h.handleArtistContent, apispec.Query[artistContentQuery](),
		apispec.Returns[ArtistContentResponseDTO](http.StatusOK), contentErrors())
	apispec.Get(r, "/artists/{provider}/{externalId}/top-tracks", h.handleArtistTopTracks, apispec.Query[topTracksQuery](), tracks, contentErrors())
	apispec.Get(r, "/artists/{provider}/{externalId}/albums", h.handleArtistAlbums, apispec.Query[artistAlbumsQuery](), tracks, contentErrors())
	apispec.Get(r, "/artists/{provider}/{externalId}/unreleased", h.handleArtistUnreleased, apispec.Query[artistUnreleasedQuery](),
		apispec.Returns[UnreleasedResponseDTO](http.StatusOK), contentErrors())
	apispec.Get(r, "/unreleased/search", h.handleUnreleasedSearch, apispec.Query[textQuery](),
		apispec.Returns[UnreleasedSearchResponseDTO](http.StatusOK), discoveryErrors(apierror.CodeDiscoveryInvalidParam))
	apispec.Get(r, "/tracks/{provider}/{externalId}/related", h.handleRelatedTracks, apispec.Query[relatedTracksQuery](), tracks, contentErrors())
	apispec.Get(r, "/enrichment", h.handleEnrichment, apispec.Query[enrichmentQuery](),
		apispec.Returns[EnrichmentResponseDTO](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidParam, apierror.CodeEnrichmentUnavailable))
	apispec.Get(r, "/enrichment/deezer", h.handleDeezerEnrichment, apispec.Query[namedEnrichmentQuery](),
		apispec.Returns[DeezerEnrichmentResponseDTO](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidParam, apierror.CodeEnrichmentUnavailable))
	apispec.Get(r, "/lyrics", h.handleLyrics, apispec.Query[namedEnrichmentQuery](),
		apispec.Returns[LyricsResponseDTO](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidParam, apierror.CodeEnrichmentUnavailable))
}

func (h *DiscoveryHandler) PublicRoutes(r chi.Router, limit RequestLimit) {
	apispec.Post(r.With(newClientRateLimiter(limit, h.now), httpserver.MaxBodySize(maxAuthFailureBodyBytes)),
		"/public/auth-failures", h.handleAuthFailure, apispec.Body[authFailureRequest](), apispec.Status(http.StatusNoContent), apispec.Public(),
		apispec.Errors(apierror.CodeInternal, apierror.CodeAuthFailureInvalidBody, apierror.CodeRequestTooLarge, apierror.CodeDiscoveryRateLimited))
}
