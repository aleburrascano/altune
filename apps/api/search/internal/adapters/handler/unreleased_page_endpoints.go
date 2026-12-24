package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/unreleased"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"context"
	"errors"
	"net/http"

	apierror "altune/api/shared/apierror"

	"github.com/go-chi/chi/v5"
)

var (
	ErrUnreleasedViewerRequired = errors.New("unreleased handler: a viewer is required")
	ErrUnreleasedLimitRequired  = errors.New("unreleased handler: a complete request limit is required")
)

type UnreleasedViewer interface {
	Artist(ctx context.Context, req unreleased.Request) (unreleased.View, error)
	Search(ctx context.Context, req unreleased.SearchRequest) ([]unreleased.Item, error)
}

type UnreleasedHandler struct {
	viewer  UnreleasedViewer
	limiter func(http.Handler) http.Handler
}

func NewUnreleasedHandler(viewer UnreleasedViewer, limit RequestLimit, now clock.Func) (*UnreleasedHandler, error) {
	if viewer == nil {
		return nil, ErrUnreleasedViewerRequired
	}
	if now == nil {
		return nil, core.ErrHandlerClockRequired
	}
	if !limit.complete() {
		return nil, ErrUnreleasedLimitRequired
	}
	return &UnreleasedHandler{viewer: viewer, limiter: newUserRateLimiter(limit, now)}, nil
}

func (h *UnreleasedHandler) Mount(r chi.Router) {
	apispec.Get(r.With(h.limiter), "/search/artists/{channel}/unreleased", h.handleArtist, apispec.Query[artistUnreleasedPageQuery](),
		asUser(), apispec.Rate(rateContent),
		apispec.Returns[UnreleasedPageResponse](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryInvalidParam, apierror.CodeServiceUnavailable))
	apispec.Get(r.With(h.limiter), "/search/unreleased", h.handleSearch, apispec.Query[textQuery](),
		asUser(), apispec.Rate(rateContent),
		apispec.Returns[UnreleasedHitsResponse](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryInvalidParam, apierror.CodeServiceUnavailable))
}

func (h *UnreleasedHandler) handleArtist(w http.ResponseWriter, r *http.Request) {}

func (h *UnreleasedHandler) handleSearch(w http.ResponseWriter, r *http.Request) {}
