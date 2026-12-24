package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"context"
	"errors"
	"net/http"

	apierror "altune/api/shared/apierror"

	"github.com/go-chi/chi/v5"
)

var (
	ErrAlbumViewerRequired = errors.New("album handler: a viewer is required")
	ErrAlbumLimitRequired  = errors.New("album handler: a complete request limit is required")
)

type AlbumViewer interface {
	View(ctx context.Context, request album.Request) (album.View, error)
}

type AlbumHandler struct {
	viewer  AlbumViewer
	limiter func(http.Handler) http.Handler
}

func NewAlbumHandler(viewer AlbumViewer, limit RequestLimit, now clock.Func) (*AlbumHandler, error) {
	if viewer == nil {
		return nil, ErrAlbumViewerRequired
	}
	if now == nil {
		return nil, core.ErrHandlerClockRequired
	}
	if !limit.complete() {
		return nil, ErrAlbumLimitRequired
	}
	return &AlbumHandler{viewer: viewer, limiter: newUserRateLimiter(limit, now)}, nil
}

func (h *AlbumHandler) Mount(r chi.Router) {
	apispec.Get(r.With(h.limiter), "/search/albums/{album}", h.handleAlbum,
		asUser(), apispec.Rate(rateContent),
		apispec.Returns[AlbumPageResponse](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryInvalidParam, apierror.CodeDiscoveryContentUnserved,
			apierror.CodeDiscoveryProviderTimeout, apierror.CodeDiscoveryProviderRateLimited, apierror.CodeDiscoveryProviderError))
}

func (h *AlbumHandler) handleAlbum(w http.ResponseWriter, r *http.Request) {
	httpserver.WriteJSON(w, http.StatusOK, AlbumPageResponse{})
}
