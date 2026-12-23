package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"context"
	"errors"
	"net/http"

	apierror "altune/api/shared/apierror"

	"github.com/go-chi/chi/v5"
)

var (
	ErrViewerRequired      = errors.New("artist handler: a viewer is required")
	ErrArtistLimitRequired = errors.New("artist handler: a complete request limit is required")
)

type ArtistViewer interface {
	View(ctx context.Context, channel artist.Channel) (artist.View, error)
}

type ArtistHandler struct {
	viewer  ArtistViewer
	limiter func(http.Handler) http.Handler
}

func NewArtistHandler(viewer ArtistViewer, limit RequestLimit, now clock.Func) (*ArtistHandler, error) {
	if viewer == nil {
		return nil, ErrViewerRequired
	}
	if now == nil {
		return nil, core.ErrHandlerClockRequired
	}
	if !limit.complete() {
		return nil, ErrArtistLimitRequired
	}
	return &ArtistHandler{viewer: viewer, limiter: newUserRateLimiter(limit, now)}, nil
}

func (h *ArtistHandler) Mount(r chi.Router) {
	apispec.Get(r.With(h.limiter), "/search/artists/{channel}", h.handleArtist,
		asUser(), apispec.Rate(rateContent),
		apispec.Returns[ArtistPageResponse](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryInvalidParam, apierror.CodeDiscoveryContentUnserved,
			apierror.CodeDiscoveryProviderTimeout, apierror.CodeDiscoveryProviderRateLimited, apierror.CodeDiscoveryProviderError))
}

func (h *ArtistHandler) handleArtist(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}
