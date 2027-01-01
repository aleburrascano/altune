package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/favorite"
	shellfavorite "altune/api/search/internal/shell/favorite"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

var (
	ErrFavoriteServiceRequired = errors.New("favourite handler: a favourite service is required")
	ErrFavoriteLimitRequired   = errors.New("favourite handler: a complete request limit is required")
)

type FavoriteHandler struct {
	svc         *shellfavorite.Service
	limiter     func(http.Handler) http.Handler
	youTubeOnly bool
}

func NewFavoriteHandler(svc *shellfavorite.Service, limit RequestLimit, now clock.Func) (*FavoriteHandler, error) {
	if svc == nil {
		return nil, ErrFavoriteServiceRequired
	}
	if !limit.complete() {
		return nil, ErrFavoriteLimitRequired
	}
	if now == nil {
		return nil, core.ErrHandlerClockRequired
	}
	return &FavoriteHandler{svc: svc, limiter: newUserRateLimiter(limit, now), youTubeOnly: true}, nil
}

func (h *FavoriteHandler) Mount(r chi.Router) {
	h.mount(r, "/search/favorites")
}

func (h *FavoriteHandler) handleListFavorites(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	favorites, err := h.svc.List(r.Context(), userId)
	if err != nil {
		handleError(w, r, err)
		return
	}

	items := httpserver.MapSlice(favorites, func(f favorite.Favorite) FavoriteDTO {
		if h.youTubeOnly && f.Provider != core.ProviderYouTube {
			f.Provider, f.ExternalID = "", ""
		}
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

func (h *FavoriteHandler) handleAddFavorite(w http.ResponseWriter, r *http.Request) {
	userId, kind, req, ok := h.decodeFavorite(w, r, h.refusal)
	if !ok {
		return
	}

	fav := favorite.Favorite{
		Kind:     kind,
		Title:    req.Title,
		Subtitle: req.Subtitle,
		ImageURL: req.ImageURL,

		Provider:   req.Provider,
		ExternalID: req.ExternalID,
	}
	stored, err := h.svc.Add(r.Context(), userId, fav)
	if err != nil {
		handleError(w, r, err)
		return
	}

	httpserver.WriteJSON(w, http.StatusOK, FavoriteDTO{
		Kind:     resultKindToWire(kind),
		Key:      favorite.FavoriteKey(kind, req.Title, req.Subtitle),
		Title:    req.Title,
		Subtitle: req.Subtitle,
		ImageURL: req.ImageURL,

		Provider:   stored.Provider,
		ExternalID: stored.ExternalID,
	})
}

func (h *FavoriteHandler) handleRemoveFavorite(w http.ResponseWriter, r *http.Request) {
	userId, kind, req, ok := h.decodeFavorite(w, r, h.removalRefusal)
	if !ok {
		return
	}

	if err := h.svc.Remove(r.Context(), userId, kind, req.Title, req.Subtitle); err != nil {
		handleError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *FavoriteHandler) removalRefusal(req FavoriteRequest) error {
	req.Provider, req.ExternalID = "", ""
	return h.refusal(req)
}

func (h *FavoriteHandler) decodeFavorite(w http.ResponseWriter, r *http.Request, refusal func(FavoriteRequest) error) (ids.UserId, core.ResultKind, FavoriteRequest, bool) {
	userId := requestuser.UserID(r)

	var req FavoriteRequest
	if !httpserver.DecodeJSONWithCode(w, r, &req, apierror.CodeDiscoveryInvalidBody) {
		return userId, core.ResultKindUnknown, req, false
	}
	kind, err := core.ParseResultKind(req.Kind)
	if err != nil {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryInvalidKind, "invalid kind"))
		return userId, core.ResultKindUnknown, req, false
	}
	if problem := refusal(req); problem != nil {
		httpserver.HandleServiceError(w, r, problem)
		return userId, kind, req, false
	}
	return userId, kind, req, true
}

func (h *FavoriteHandler) refusal(req FavoriteRequest) error {
	switch {
	case req.Title == "" && h.youTubeOnly:
		return apierror.NewError(apierror.CodeDiscoveryInvalidFavorite, "title is required")
	case req.Title == "":
		return invalidParam("title is required")
	case h.youTubeOnly && req.Provider != "" && req.Provider != core.ProviderYouTube:
		return apierror.NewError(apierror.CodeDiscoveryInvalidFavorite, "only a youtube source is known")
	}
	return nil
}

func (h *FavoriteHandler) mount(r chi.Router, path string) {
	addCodes := []apierror.Code{apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidParam, apierror.CodeDiscoveryInvalidFavorite}
	if h.youTubeOnly {
		addCodes = []apierror.Code{apierror.CodeDiscoveryInvalidKind, apierror.CodeDiscoveryInvalidFavorite}
	}
	apispec.Get(r.With(h.limiter), path, h.handleListFavorites,
		asUser(), apispec.Rate(rateFavorites),
		apispec.Returns[FavoritesResponse](http.StatusOK), discoveryErrors())
	apispec.Put(r.With(h.limiter, httpserver.MaxBodySize(maxFavoriteBodyBytes)), path, h.handleAddFavorite,
		asUser(), apispec.Rate(rateFavorites), apispec.Write(apispec.WriteNatural),
		apispec.Body[FavoriteRequest](), apispec.Returns[FavoriteDTO](http.StatusOK),
		bodyErrors(append(addCodes, apierror.CodeDiscoveryFavoritesFull)...))
	apispec.Delete(r.With(h.limiter, httpserver.MaxBodySize(maxFavoriteBodyBytes)), path, h.handleRemoveFavorite,
		asUser(), apispec.Rate(rateFavorites), apispec.Write(apispec.WriteNatural),
		apispec.Body[FavoriteRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(addCodes...))
}
