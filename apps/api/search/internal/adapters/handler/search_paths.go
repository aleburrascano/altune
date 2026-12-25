package handler

import (
	apierror "altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/httpserver"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (h *DiscoveryHandler) SearchRoutes(r chi.Router) {
	history := r.With(h.search.historyLimiter)
	apispec.Get(history, "/search/history", notBuilt, apispec.Query[searchHistoryQuery](),
		asUser(), apispec.Rate(rateSearchHistory),
		apispec.Returns[SearchHistoryResponse](http.StatusOK), discoveryErrors(apierror.CodeDiscoveryInvalidParam))
	apispec.Post(r.With(h.search.historyLimiter, httpserver.MaxBodySize(maxHistoryBodyBytes)), "/search/history", notBuilt,
		asUser(), apispec.Rate(rateSearchHistory), apispec.Write(apispec.WriteNatural),
		apispec.Body[RecordSearchHistoryRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(apierror.CodeDiscoveryInvalidParam))
	apispec.Delete(history, "/search/history", notBuilt,
		asUser(), apispec.Rate(rateSearchHistory), apispec.Write(apispec.WriteNatural),
		apispec.Status(http.StatusNoContent), discoveryErrors())

	favorites := r.With(h.favorites.limiter, httpserver.MaxBodySize(maxFavoriteBodyBytes))
	apispec.Get(r.With(h.favorites.limiter), "/search/favorites", notBuilt,
		asUser(), apispec.Rate(rateFavorites),
		apispec.Returns[FavoritesResponse](http.StatusOK), discoveryErrors())
	apispec.Put(favorites, "/search/favorites", notBuilt,
		asUser(), apispec.Rate(rateFavorites), apispec.Write(apispec.WriteNatural),
		apispec.Body[FavoriteRequest](), apispec.Returns[FavoriteDTO](http.StatusOK),
		bodyErrors(apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidFavorite, apierror.CodeDiscoveryFavoritesFull))
	apispec.Delete(favorites, "/search/favorites", notBuilt,
		asUser(), apispec.Rate(rateFavorites), apispec.Write(apispec.WriteNatural),
		apispec.Body[FavoriteRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidFavorite))

	apispec.Post(r.With(h.events.limiter, httpserver.MaxBodySize(maxEventBodyBytes)), "/search/events", notBuilt,
		asUser(), apispec.Rate(rateDiscoveryEvents), apispec.Write(apispec.WriteNatural),
		apispec.Body[DiscoveryEventRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(apierror.CodeDiscoveryInvalidEventType, apierror.CodeDiscoveryInvalidEvent))
}

func notBuilt(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
