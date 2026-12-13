package handler

import (
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type favoritesHandler struct {
	favoritesSvc *service.FavoritesService
	limiter      func(http.Handler) http.Handler
}

func (h *favoritesHandler) handleListFavorites(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	favorites, err := h.favoritesSvc.List(r.Context(), userId)
	if err != nil {
		handleError(w, r, err)
		return
	}

	items := httpserver.MapSlice(favorites, func(f domain.Favorite) FavoriteDTO {
		return FavoriteDTO{
			Kind:     resultKindToWire(f.Kind),
			Key:      f.Key,
			Title:    f.Title,
			Subtitle: f.Subtitle,
			ImageURL: f.ImageURL,

			Provider:   f.Provider,
			ExternalID: f.ExternalID,
		}
	})

	httpserver.WriteJSON(w, http.StatusOK, FavoritesResponse(httpserver.NewList(items)))
}

func (h *favoritesHandler) handleAddFavorite(w http.ResponseWriter, r *http.Request) {
	userId, kind, req, ok := decodeFavorite(w, r)
	if !ok {
		return
	}

	fav := domain.Favorite{
		Kind:     kind,
		Title:    req.Title,
		Subtitle: req.Subtitle,
		ImageURL: req.ImageURL,

		Provider:   req.Provider,
		ExternalID: req.ExternalID,
	}
	stored, err := h.favoritesSvc.Add(r.Context(), userId, fav)
	if err != nil {
		handleError(w, r, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, FavoriteDTO{
		Kind:     resultKindToWire(kind),
		Key:      domain.FavoriteKey(kind, req.Title, req.Subtitle),
		Title:    req.Title,
		Subtitle: req.Subtitle,
		ImageURL: req.ImageURL,

		Provider:   stored.Provider,
		ExternalID: stored.ExternalID,
	})
}

func (h *favoritesHandler) handleRemoveFavorite(w http.ResponseWriter, r *http.Request) {
	userId, kind, req, ok := decodeFavorite(w, r)
	if !ok {
		return
	}

	if err := h.favoritesSvc.Remove(r.Context(), userId, kind, req.Title, req.Subtitle); err != nil {
		handleError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func decodeFavorite(w http.ResponseWriter, r *http.Request) (ids.UserId, domain.ResultKind, FavoriteRequest, bool) {
	userId := requestuser.UserID(r)

	var req FavoriteRequest
	if !httpserver.DecodeJSONWithCode(w, r, &req, apierror.CodeDiscoveryInvalidBody) {
		return userId, domain.ResultKindUnknown, req, false
	}
	kind, err := domain.ParseResultKind(req.Kind)
	if err != nil {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryInvalidKind, "invalid kind"))
		return userId, domain.ResultKindUnknown, req, false
	}
	if req.Title == "" {
		httpserver.HandleServiceError(w, r, invalidParam("title is required"))
		return userId, kind, req, false
	}
	return userId, kind, req, true
}

func (h *favoritesHandler) mount(r chi.Router) {
	apispec.Get(r.With(h.limiter), "/favorites", h.handleListFavorites,
		asUser(), apispec.Rate(rateFavorites),
		apispec.Returns[FavoritesResponse](http.StatusOK), discoveryErrors())
	apispec.Put(r.With(h.limiter, httpserver.MaxBodySize(maxFavoriteBodyBytes)), "/favorites", h.handleAddFavorite,
		asUser(), apispec.Rate(rateFavorites), apispec.Write(apispec.WriteNatural),
		apispec.Body[FavoriteRequest](), apispec.Returns[FavoriteDTO](http.StatusOK),
		bodyErrors(apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidParam, apierror.CodeDiscoveryInvalidFavorite,
			apierror.CodeDiscoveryFavoritesFull))
	apispec.Delete(r.With(h.limiter, httpserver.MaxBodySize(maxFavoriteBodyBytes)), "/favorites", h.handleRemoveFavorite,
		asUser(), apispec.Rate(rateFavorites), apispec.Write(apispec.WriteNatural),
		apispec.Body[FavoriteRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidParam, apierror.CodeDiscoveryInvalidFavorite))
}
