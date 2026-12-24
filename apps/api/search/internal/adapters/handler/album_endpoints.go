package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/find"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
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
	id, err := album.NewID(httpserver.URLParam(r, "album"))
	if err != nil {
		httpserver.HandleServiceError(w, r, albumProblem(err))
		return
	}
	view, err := h.viewer.View(r.Context(), album.Request{Album: id, Listener: requestuser.UserID(r)})
	if err != nil {
		httpserver.HandleServiceError(w, r, albumProblem(err))
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, albumResponseOf(view))
}

func albumResponseOf(view album.View) AlbumPageResponse {
	tracks := make([]AlbumTrackDTO, len(view.Tracks))
	for i, row := range view.Tracks {
		tracks[i] = albumTrackOf(row)
	}
	return AlbumPageResponse{Album: albumOf(view.Album), Tracks: tracks}
}

func albumOf(a album.About) AlbumDTO {
	dto := AlbumDTO{
		Title: a.Title, Artists: listOf(a.Artists), Year: a.Year, ReleaseType: albumReleaseTypeOf(a.Release), Explicit: a.Explicit,
		ImageURL: a.Image, Label: a.Label, Genres: listOf(a.Genres), Copyright: a.Copyright,
		Sources: providerLinksOf([]core.ProviderLink{a.Source}), IdentityKey: identityKeyOf(foundNameOf(find.KindAlbum, a.Title, leadArtistOf(a.Artists))),
	}
	if a.Rating.Known {
		dto.Rating = &AlbumRatingDTO{Value: a.Rating.Value, Votes: a.Rating.Votes}
	}
	return dto
}

func albumTrackOf(row album.Row) AlbumTrackDTO {
	t := row.Track
	dto := AlbumTrackDTO{
		Title: t.Title, Artists: listOf(t.Artists), DurationSeconds: t.Length.WholeSeconds(), TrackNumber: t.Number, Explicit: t.Explicit,
		Sources: providerLinksOf([]core.ProviderLink{t.Source}),
	}
	if row.Owns {
		dto.Owned = &OwnedTrackDTO{TrackID: core.OwnedTrackID(row.Owned.Track.String()), Status: row.Owned.Status.Wire()}
	}
	return dto
}

func leadArtistOf(artists []string) []string {
	return artists[:min(len(artists), 1)]
}

func listOf(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func providerLinksOf(links []core.ProviderLink) []ProviderLink {
	out := make([]ProviderLink, len(links))
	for i, l := range links {
		out[i] = ProviderLink{Provider: l.Provider, ExternalID: l.ExternalID, URL: l.URL}
	}
	return out
}

func albumReleaseTypeOf(release album.Release) AlbumReleaseType {
	switch release {
	case album.ReleaseAlbum:
		return AlbumReleaseTypeAlbum
	case album.ReleaseEP:
		return AlbumReleaseTypeEP
	case album.ReleaseSingle:
		return AlbumReleaseTypeSingle
	case album.ReleaseLive:
		return AlbumReleaseTypeLive
	case album.ReleaseCompilation:
		return AlbumReleaseTypeCompilation
	case album.ReleaseUnknown:
		return ""
	}
	return ""
}
