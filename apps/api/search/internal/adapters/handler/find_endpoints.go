package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"context"
	"errors"
	"fmt"
	"net/http"

	apierror "altune/api/shared/apierror"

	"github.com/go-chi/chi/v5"
)

var (
	ErrFinderRequired    = errors.New("find handler: a finder is required")
	ErrFindLimitRequired = errors.New("find handler: a complete request limit is required")
)

type Finder interface {
	Find(ctx context.Context, typed string) (find.Slate, error)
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
	slate, err := h.finder.Find(r.Context(), httpserver.QueryString(r, "q"))
	if err != nil {
		httpserver.HandleServiceError(w, r, findProblem(err))
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, findResponseOf(slate))
}

func findProblem(err error) error {
	coded := findCode(err)
	if coded == nil {
		return err
	}
	return &mappedError{coded: coded, cause: err}
}

func findCode(err error) *apierror.CodedError {
	switch {
	case errors.Is(err, find.ErrEmptyQuery):
		return apierror.NewError(apierror.CodeDiscoveryQueryRequired, "q parameter is required")
	case errors.Is(err, find.ErrQueryTooLong):
		return apierror.NewError(apierror.CodeDiscoveryInvalidParam, fmt.Sprintf("q must be at most %d characters and %d words", core.MaxSearchQueryRunes, core.MaxSearchQueryTokens))
	}
	var source *find.SourceError
	if !errors.As(err, &source) {
		return nil
	}
	switch source.Reason {
	case find.SourceTimedOut:
		return apierror.NewError(apierror.CodeDiscoveryProviderTimeout, "the music source did not answer in time")
	case find.SourceRefused:
		return apierror.NewError(apierror.CodeDiscoveryProviderRateLimited, "the music source refused for now, try again later")
	case find.SourceFailed:
		return apierror.NewError(apierror.CodeDiscoveryProviderError, "the music source failed")
	}
	return nil
}

func findResponseOf(slate find.Slate) FindResponse {
	response := FindResponse{Query: slate.Query.Text(), Sections: make([]FindSectionDTO, len(slate.Sections))}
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
	return FoundItemDTO{
		Kind:            foundKindOf(result.Kind),
		Title:           result.Title,
		Artists:         artists,
		Album:           result.Album,
		DurationSeconds: result.Length.WholeSeconds(),
		Year:            result.Year,
		RecordType:      result.Release,
		Explicit:        result.Explicit,
		ImageURL:        result.Image,
		Sources:         sources,
	}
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
