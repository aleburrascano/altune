package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/unreleased"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"context"
	"errors"
	"fmt"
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

func (h *UnreleasedHandler) handleArtist(w http.ResponseWriter, r *http.Request) {
	channel, err := artist.NewChannel(httpserver.URLParam(r, "channel"))
	if err != nil {
		httpserver.HandleServiceError(w, r, unreleasedProblem(err))
		return
	}
	q, ok := textParam(w, r, "q")
	if !ok {
		return
	}
	limit, err := limitOf(r)
	if err != nil {
		httpserver.HandleServiceError(w, r, unreleasedProblem(err))
		return
	}
	view, err := h.viewer.Artist(r.Context(), unreleased.Request{Channel: channel, Q: q, Limit: limit, Listener: requestuser.UserID(r)})
	if err != nil {
		httpserver.HandleServiceError(w, r, unreleasedProblem(err))
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, UnreleasedPageResponse{Items: unreleasedSongsOf(view.Items), Count: view.Count, Pending: view.Pending})
}

func limitOf(r *http.Request) (unreleased.Limit, error) {
	n, err := httpserver.ParseQueryInt(r, "limit", 0, 1, unreleased.MaxLimit, apierror.CodeDiscoveryInvalidParam)
	if err != nil {
		return unreleased.Limit{}, fmt.Errorf("%w: %w", unreleased.ErrLimitOutOfRange, err)
	}
	if n == 0 {
		return unreleased.AllSongs, nil
	}
	limit, err := unreleased.NewLimit(n)
	if err != nil {
		return unreleased.Limit{}, fmt.Errorf("read the limit: %w", err)
	}
	return limit, nil
}

func (h *UnreleasedHandler) handleSearch(w http.ResponseWriter, r *http.Request) {
	q, ok := textParam(w, r, "q")
	if !ok {
		return
	}
	items, err := h.viewer.Search(r.Context(), unreleased.SearchRequest{Q: q, Listener: requestuser.UserID(r)})
	if err != nil {
		httpserver.HandleServiceError(w, r, unreleasedProblem(err))
		return
	}
	hits := unreleasedSongsOf(items)
	for i, item := range items {
		hits[i].ArtistName = item.Artist
	}
	httpserver.WriteJSON(w, http.StatusOK, UnreleasedHitsResponse{Items: hits})
}

func unreleasedSongsOf(items []unreleased.Item) []UnreleasedSongDTO {
	out := make([]UnreleasedSongDTO, len(items))
	for i, item := range items {
		out[i] = unreleasedSongOf(item)
	}
	return out
}

func unreleasedSongOf(item unreleased.Item) UnreleasedSongDTO {
	s := item.Song
	dto := UnreleasedSongDTO{
		Title: s.Title, IdentityKey: unreleased.OwnershipKey(s, item.Artist), BestVersionTitle: s.BestVersion().Title,
		AudioLinks: audioLinkDTOs(s.AudioLinks), OpenURL: s.OpenURL, OpenHost: s.OpenHost, GeniusURL: s.GeniusURL, HasMedia: s.HasMedia,
		ReleaseDate: s.Released.String(), Quality: s.Quality, OffStreaming: s.OffStreaming, CoverURL: s.CoverURL,
		Versions: make([]UnreleasedSongVersion, len(s.Versions)),
	}
	for i, v := range s.Versions {
		dto.Versions[i] = UnreleasedSongVersion{Title: v.Title, Label: v.Label, Quality: v.Quality, OpenURL: v.OpenURL, OpenHost: v.OpenHost, AudioLinks: audioLinkDTOs(v.AudioLinks)}
	}
	if item.Owns {
		dto.Owned = &OwnedTrackDTO{TrackID: core.OwnedTrackID(item.Owned.Track.String()), Status: item.Owned.Status.Wire()}
	}
	return dto
}
