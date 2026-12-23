package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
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
	channel, err := artist.NewChannel(httpserver.URLParam(r, "channel"))
	if err != nil {
		httpserver.HandleServiceError(w, r, artistProblem(err))
		return
	}
	view, err := h.viewer.View(r.Context(), channel)
	if err != nil {
		httpserver.HandleServiceError(w, r, artistProblem(err))
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, artistResponseOf(view))
}

func artistResponseOf(view artist.View) ArtistPageResponse {
	sections := make([]ArtistSectionDTO, len(view.Sections))
	for i, s := range view.Sections {
		items := make([]FoundItemDTO, len(s.Results))
		for j, result := range s.Results {
			items[j] = foundItemOf(result)
		}
		sections[i] = ArtistSectionDTO{Kind: artistSectionKindOf(s.Kind), Items: items, HasMore: s.HasMore}
	}
	partial := make([]ArtistSectionKind, len(view.Partial))
	for i, kind := range view.Partial {
		partial[i] = artistSectionKindOf(kind)
	}
	return ArtistPageResponse{Artist: artistAboutOf(view.Artist), Sections: sections, Partial: partial}
}

func artistAboutOf(a artist.About) ArtistAboutDTO {
	genres := a.Genres
	if genres == nil {
		genres = []string{}
	}
	about := ArtistAboutDTO{
		Name: a.Name, ImageURL: a.Image, Description: a.Description, Audience: a.Audience, Views: a.Views,
		Sources:       []ProviderLink{{Provider: a.Source.Provider, ExternalID: a.Source.ExternalID, URL: a.Source.URL}},
		MusicBrainzID: a.MusicBrainz, Area: a.Area, Genres: genres,
	}
	if a.Rating.Known {
		about.Rating = &ArtistRatingDTO{Value: a.Rating.Value, Votes: a.Rating.Votes}
	}
	return about
}

func artistSectionKindOf(kind artist.SectionKind) ArtistSectionKind {
	switch kind {
	case artist.SectionTopSongs:
		return ArtistSectionKindTopSongs
	case artist.SectionAlbums:
		return ArtistSectionKindAlbums
	case artist.SectionEPs:
		return ArtistSectionKindEPs
	case artist.SectionSingles:
		return ArtistSectionKindSingles
	case artist.SectionLive:
		return ArtistSectionKindLive
	case artist.SectionCompilations:
		return ArtistSectionKindCompilations
	case artist.SectionFansAlsoLike:
		return ArtistSectionKindFansAlsoLike
	}
	return ""
}
