package handler

import (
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

func (h *DiscoveryHandler) Routes() chi.Router {
	r := chi.NewRouter()
	apispec.Get(r.With(h.searchLimiter), "/search", h.handleSearch, apispec.Query[searchQuery](), apispec.Status(http.StatusOK))
	apispec.Get(r.With(h.suggestLimiter), "/suggest", h.handleSuggest, apispec.Query[suggestQuery](), apispec.Status(http.StatusOK))
	apispec.Get(r.With(h.historyLimiter), "/search-history", h.handleSearchHistory, apispec.Query[limitQuery](), apispec.Status(http.StatusOK))
	apispec.Post(r.With(h.historyLimiter, httpserver.MaxBodySize(maxHistoryBodyBytes)), "/search-history", h.handleRecordSearchHistory,
		apispec.Status(http.StatusNoContent))
	apispec.Delete(r.With(h.historyLimiter), "/search-history", h.handleClearSearchHistory, apispec.Status(http.StatusNoContent))
	apispec.Post(r.With(h.eventLimiter, httpserver.MaxBodySize(maxEventBodyBytes)), "/events", h.handleRecordEvent,
		apispec.Status(http.StatusNoContent))
	apispec.Get(r.With(h.favoritesLimiter), "/favorites", h.handleListFavorites, apispec.Status(http.StatusOK))
	apispec.Put(r.With(h.favoritesLimiter, httpserver.MaxBodySize(maxFavoriteBodyBytes)), "/favorites", h.handleAddFavorite,
		apispec.Status(http.StatusOK))
	apispec.Delete(r.With(h.favoritesLimiter, httpserver.MaxBodySize(maxFavoriteBodyBytes)), "/favorites", h.handleRemoveFavorite,
		apispec.Status(http.StatusNoContent))
	r.Group(h.contentRoutes)
	return r
}

func (h *DiscoveryHandler) contentRoutes(r chi.Router) {
	r.Use(h.contentLimiter)
	ok := apispec.Status(http.StatusOK)
	apispec.Get(r, "/albums/{provider}/{externalId}/tracks", h.handleAlbumTracks, apispec.Query[albumTracksQuery](), ok)
	apispec.Get(r, "/artists/{provider}/{externalId}/content", h.handleArtistContent, apispec.Query[artistContentQuery](), ok)
	apispec.Get(r, "/artists/{provider}/{externalId}/top-tracks", h.handleArtistTopTracks, apispec.Query[artistListQuery](), ok)
	apispec.Get(r, "/artists/{provider}/{externalId}/albums", h.handleArtistAlbums, apispec.Query[artistListQuery](), ok)
	apispec.Get(r, "/artists/{provider}/{externalId}/unreleased", h.handleArtistUnreleased, apispec.Query[artistUnreleasedQuery](), ok)
	apispec.Get(r, "/unreleased/search", h.handleUnreleasedSearch, apispec.Query[textQuery](), ok)
	apispec.Get(r, "/tracks/{provider}/{externalId}/related", h.handleRelatedTracks, apispec.Query[limitQuery](), ok)
	apispec.Get(r, "/enrichment", h.handleEnrichment, apispec.Query[enrichmentQuery](), ok)
	apispec.Get(r, "/enrichment/deezer", h.handleDeezerEnrichment, apispec.Query[namedEnrichmentQuery](), ok)
	apispec.Get(r, "/lyrics", h.handleLyrics, apispec.Query[namedEnrichmentQuery](), ok)
}

func (h *DiscoveryHandler) PublicRoutes(r chi.Router, limit RequestLimit) {
	apispec.Post(r.With(newClientRateLimiter(limit, h.now), httpserver.MaxBodySize(maxAuthFailureBodyBytes)),
		"/public/auth-failures", h.handleAuthFailure, apispec.Status(http.StatusNoContent))
}
