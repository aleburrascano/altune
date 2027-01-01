package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/favorite"
	"altune/api/search/internal/core/find"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"altune/api/shared/requestuser"
	"context"
	"errors"
	"net/http"
	"strings"

	apierror "altune/api/shared/apierror"

	"github.com/go-chi/chi/v5"
)

var (
	ErrFinderRequired    = errors.New("find handler: a finder is required")
	ErrFindLimitRequired = errors.New("find handler: a complete request limit is required")
)

type Finder interface {
	Find(ctx context.Context, user ids.UserId, query find.Query) (find.Slate, error)
}

type FindHandler struct {
	finder  Finder
	limiter func(http.Handler) http.Handler
}

func NewFindHandler(finder Finder, limit RequestLimit, now clock.Func) (*FindHandler, error) {
	if finder == nil {
		return nil, ErrFinderRequired
	}
	if now == nil {
		return nil, core.ErrHandlerClockRequired
	}
	if !limit.complete() {
		return nil, ErrFindLimitRequired
	}
	return &FindHandler{finder: finder, limiter: newUserRateLimiter(limit, now)}, nil
}

func (h *FindHandler) Mount(r chi.Router) {
	apispec.Get(r.With(h.limiter), "/search", h.handleFind, apispec.Query[FindQuery](),
		asUser(), apispec.Rate(rateSearch),
		apispec.Returns[FindResponse](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryQueryRequired, apierror.CodeDiscoveryInvalidParam,
			apierror.CodeDiscoveryProviderTimeout, apierror.CodeDiscoveryProviderRateLimited, apierror.CodeDiscoveryProviderError))
}

func (h *FindHandler) handleFind(w http.ResponseWriter, r *http.Request) {
	query, err := find.NewQuery(httpserver.QueryString(r, "q"))
	if err != nil {
		httpserver.HandleServiceError(w, r, findProblem(err))
		return
	}
	slate, err := h.finder.Find(r.Context(), requestuser.UserID(r), query)
	if err != nil {
		httpserver.HandleServiceError(w, r, findProblem(err))
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, findResponseOf(slate))
}

func findResponseOf(slate find.Slate) FindResponse {
	response := FindResponse{SearchID: slate.ID, Query: slate.Query.Text(), Sections: make([]FindSectionDTO, len(slate.Sections))}
	if slate.Top != nil {
		top := foundItemOf(*slate.Top)
		response.TopResult = &top
	}
	for i, section := range slate.Sections {
		items := make([]FoundItemDTO, len(section.Results))
		for j, result := range section.Results {
			items[j] = foundItemOf(result)
		}
		response.Sections[i] = FindSectionDTO{Kind: foundKindOf(section.Kind), Items: items, HasMore: section.HasMore}
	}
	return response
}

func foundItemOf(result find.Result) FoundItemDTO {
	sources := make([]ProviderLink, len(result.Sources))
	for i, source := range result.Sources {
		sources[i] = ProviderLink{Provider: source.Provider, ExternalID: source.ExternalID, URL: source.URL}
	}
	artists := result.Artists
	if artists == nil {
		artists = []string{}
	}
	named := foundNameOf(result.Kind, result.Title, artists)
	dto := FoundItemDTO{
		Kind:            foundKindOf(result.Kind),
		Title:           result.Title,
		Artists:         artists,
		Album:           result.Album,
		DurationSeconds: result.Length.WholeSeconds(),
		Year:            result.Year,
		Explicit:        result.Explicit,
		ImageURL:        result.Image,
		Sources:         sources,
		IdentityKey:     named.identityKey(),
		FavoriteKey:     named.favoriteKey(),
	}
	if result.Owns {
		dto.Owned = ownedTrackOf(result.Owned)
	}
	return dto
}

func ownedTrackOf(o find.Owned) *OwnedTrackDTO {
	return &OwnedTrackDTO{TrackID: core.OwnedTrackID(o.Track.String()), Status: o.Status.Wire()}
}

type foundName struct {
	kind     core.ResultKind
	title    string
	subtitle string
}

func foundNameOf(kind find.Kind, title string, artists []string) foundName {
	return foundName{kind: foundResultKindOf(kind), title: title, subtitle: strings.Join(artists, ", ")}
}

func (n foundName) identityKey() string {
	switch n.kind {
	case core.ResultKindTrack:
		return music.TrackIdentityKey(n.title, n.subtitle)
	case core.ResultKindAlbum:
		return music.AlbumIdentityKey(n.title, n.subtitle)
	case core.ResultKindArtist:
		return music.ArtistIdentityKey(n.title)
	case core.ResultKindUnknown, core.ResultKindPlaylist:
		return ""
	}
	return ""
}

func (n foundName) favoriteKey() string {
	return favorite.FavoriteKey(n.kind, n.title, n.subtitle)
}

func foundResultKindOf(kind find.Kind) core.ResultKind {
	switch kind {
	case find.KindArtist:
		return core.ResultKindArtist
	case find.KindTrack:
		return core.ResultKindTrack
	case find.KindAlbum:
		return core.ResultKindAlbum
	}
	return core.ResultKindUnknown
}

func foundKindOf(kind find.Kind) ResultKindName {
	switch kind {
	case find.KindArtist:
		return ResultKindNameArtist
	case find.KindTrack:
		return ResultKindNameTrack
	case find.KindAlbum:
		return ResultKindNameAlbum
	}
	return ResultKindNameUnknown
}
