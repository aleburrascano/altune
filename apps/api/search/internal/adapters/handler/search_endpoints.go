package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/shell"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

type searchHandler struct {
	searchSvc       *shell.SearchService
	suggestSvc      *shell.SuggestService
	historySvc      *shell.ListSearchHistoryService
	recordHistory   *shell.RecordSearchHistoryService
	clearHistorySvc *shell.ClearSearchHistoryService
	unreleasedSvc   UnreleasedReader
	ownership       *ownershipStamp
	searchLimiter   func(http.Handler) http.Handler
	suggestLimiter  func(http.Handler) http.Handler
	historyLimiter  func(http.Handler) http.Handler
}

func (h *searchHandler) handleSuggest(w http.ResponseWriter, r *http.Request) {
	q, ok := textParam(w, r, "q")
	if !ok {
		return
	}
	if q == "" {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryQueryRequired, "q parameter is required"))
		return
	}

	limit, ok := parseLimit(w, r, "limit", suggestDefaultLimit, suggestMaxLimit)
	if !ok {
		return
	}

	entries, err := h.suggestSvc.Execute(r.Context(), q, limit)
	if err != nil {
		handleError(w, r, err)
		return
	}

	dtos := make([]SuggestionDTO, len(entries))
	for i, e := range entries {
		dtos[i] = SuggestionDTO{
			Text:       e.Term,
			Kind:       e.Kind,
			Popularity: e.Popularity,
		}
	}
	httpserver.WriteJSON(w, http.StatusOK, SuggestResponse{Suggestions: dtos})
}

func (h *searchHandler) handleSearch(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	q := httpserver.QueryString(r, "q")
	if strings.TrimSpace(q) == "" {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryQueryRequired, "q parameter is required"))
		return
	}

	limit, ok := limitOrDefault(w, r, "limit", searchDefaultLimit)
	if !ok {
		return
	}

	offset, ok := httpserver.QueryInt(w, r, "offset", 0, 0, core.MaxSearchOffset, apierror.CodeDiscoveryInvalidParam)
	if !ok {
		return
	}

	kinds, err := parseKinds(httpserver.QueryString(r, "kinds"))
	if err != nil {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeDiscoveryInvalidKind, err.Error()))
		return
	}

	execute := h.searchSvc.ExecutePageRecorded
	if httpserver.QueryString(r, "save_history") == "false" {
		execute = h.searchSvc.ExecutePage
	}

	continues, ok := parseContinuedSearchId(w, r)
	if !ok {
		return
	}

	query, err := core.NewPagedSearchQuery(q, kinds, limit, offset)
	if err != nil {
		httpserver.HandleServiceError(w, r, invalidParam(err.Error()))
		return
	}

	result, err := execute(r.Context(), userId, query, continues)
	if err != nil {
		handleError(w, r, err)
		return
	}

	results := searchResultsToDTOs(result.Results)
	topResult, sections := blendedSlateToDTOs(result.Slate)
	h.ownership.stampOwnership(r.Context(), userId, ownershipTargets(results, topResult, sections))

	if !anyProviderAnswered(result.ProviderStatuses) {
		httpserver.HandleServiceError(w, r, errAllProvidersFailed)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, DiscoverySearchResponse{
		Query:     q,
		QueryNorm: result.QueryNorm,
		SearchID:  core.SearchID(result.SearchId),
		Results:   results,
		TopResult: topResult,
		Sections:  sections,
		Providers: providerStatusesToDTOs(result.ProviderStatuses),
		Partial:   result.Partial,
		Cache:     CacheDTO{Hit: result.Cached, FetchedAt: nil},
		Related:   relatedGroupsToDTOs(result.Related),
		Total:     result.Total,
		Offset:    result.Offset,
		HasMore:   result.HasMore,
	})
	h.warmUnreleased(r.Context(), result.Results)
}

const (
	warmArtistLimit = 3

	suggestDefaultLimit = 5
	suggestMaxLimit     = 10
	searchDefaultLimit  = 20
	historyDefaultLimit = 10
	historyMaxLimit     = 100
)

func (h *searchHandler) warmUnreleased(ctx context.Context, results []core.SearchResult) {
	var artists []shell.ArtistToRefresh
	for _, res := range results {
		if res.Kind != core.ResultKindArtist || len(res.Sources) == 0 {
			continue
		}
		known := make(map[core.Provider]string, len(res.Sources))
		for _, src := range res.Sources {
			known[src.Provider] = string(src.ExternalID)
		}
		first := res.Sources[0]
		artists = append(artists, shell.ArtistToRefresh{Provider: first.Provider, ExternalID: string(first.ExternalID), Name: res.Title, Known: known})
		if len(artists) == warmArtistLimit {
			break
		}
	}
	h.unreleasedSvc.Warm(ctx, artists)
}

func (h *searchHandler) handleSearchHistory(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	limit, ok := parseLimit(w, r, "limit", historyDefaultLimit, historyMaxLimit)
	if !ok {
		return
	}

	entries, err := h.historySvc.Execute(r.Context(), userId, limit)
	if err != nil {
		handleError(w, r, err)
		return
	}

	items := httpserver.MapSlice(entries, func(e *core.SearchHistoryEntry) SearchHistoryItemDTO {
		return SearchHistoryItemDTO{
			Query:      e.Query,
			QueryNorm:  e.QueryNorm,
			ExecutedAt: e.ExecutedAt.UTC().Format("2006-01-02T15:04:05.000Z"),
		}
	})

	httpserver.WriteJSON(w, http.StatusOK, SearchHistoryResponse(httpserver.NewList(items)))
}

func (h *searchHandler) handleRecordSearchHistory(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	var req RecordSearchHistoryRequest
	if !httpserver.DecodeJSONWithCode(w, r, &req, apierror.CodeDiscoveryInvalidBody) {
		return
	}
	if err := h.recordHistory.RecordSubmitted(r.Context(), userId, req.Query); err != nil {
		httpserver.HandleServiceError(w, r, invalidParam(err.Error()))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *searchHandler) handleClearSearchHistory(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	if err := h.clearHistorySvc.Execute(r.Context(), userId); err != nil {
		slog.WarnContext(r.Context(), "clear search history failed",
			"action", shell.ClearSearchHistoryAction)
		httpserver.HandleServiceError(w, r, fmt.Errorf("%s: %w", shell.ClearSearchHistoryAction, err))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func anyProviderAnswered(statuses []core.ProviderSearchResponse) bool {
	if len(statuses) == 0 {
		return true
	}
	for _, ps := range statuses {
		if ps.Status == core.ProviderStatusOK {
			return true
		}
	}
	return false
}

func parseContinuedSearchId(w http.ResponseWriter, r *http.Request) (ids.EntityId, bool) {
	raw := strings.TrimSpace(httpserver.QueryString(r, "search_id"))
	if raw == "" {
		return ids.EntityId{}, true
	}
	id, err := ids.ParseEntityId(raw)
	if err != nil {
		httpserver.HandleServiceError(w, r, invalidParam("search_id must be a uuid"))
		return ids.EntityId{}, false
	}
	return id, true
}

func parseKinds(csv string) (core.ResultKindSet, error) {
	if csv == "" {
		return core.AllKinds(), nil
	}
	kinds, invalid := parseKindTokens(csv)
	if len(invalid) > 0 {
		return nil, fmt.Errorf("invalid kinds: %s", strings.Join(invalid, ", "))
	}
	if len(kinds) == 0 {
		return core.AllKinds(), nil
	}
	return kinds, nil
}

func parseKindTokens(csv string) (core.ResultKindSet, []string) {
	kinds := make(core.ResultKindSet)
	var invalid []string
	for _, s := range strings.Split(csv, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		k, err := core.ParseResultKind(s)
		if err != nil {
			invalid = append(invalid, s)
			continue
		}
		kinds[k] = true
	}
	return kinds, invalid
}

func (h *searchHandler) mount(r chi.Router) {
	apispec.Get(r.With(h.searchLimiter), "/search", h.handleSearch, apispec.Query[searchQuery](),
		asUser(), apispec.Rate(rateSearch),
		apispec.Returns[DiscoverySearchResponse](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryQueryRequired, apierror.CodeDiscoveryInvalidParam, apierror.CodeDiscoveryInvalidKind,
			apierror.CodeDiscoveryAllProvidersFailed))
	apispec.Get(r.With(h.suggestLimiter), "/suggest", h.handleSuggest, apispec.Query[suggestQuery](),
		asUser(), apispec.Rate(rateSuggest),
		apispec.Returns[SuggestResponse](http.StatusOK),
		discoveryErrors(apierror.CodeDiscoveryQueryRequired, apierror.CodeDiscoveryInvalidParam))
	h.mountHistory(r, "/search-history")
}

func (h *searchHandler) mountHistory(r chi.Router, path string) {
	apispec.Get(r.With(h.historyLimiter), path, h.handleSearchHistory, apispec.Query[searchHistoryQuery](),
		asUser(), apispec.Rate(rateSearchHistory),
		apispec.Returns[SearchHistoryResponse](http.StatusOK), discoveryErrors(apierror.CodeDiscoveryInvalidParam))
	apispec.Post(r.With(h.historyLimiter, httpserver.MaxBodySize(maxHistoryBodyBytes)), path, h.handleRecordSearchHistory,
		asUser(), apispec.Rate(rateSearchHistory), apispec.Write(apispec.WriteNatural),
		apispec.Body[RecordSearchHistoryRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(apierror.CodeDiscoveryInvalidParam))
	apispec.Delete(r.With(h.historyLimiter), path, h.handleClearSearchHistory,
		asUser(), apispec.Rate(rateSearchHistory), apispec.Write(apispec.WriteNatural),
		apispec.Status(http.StatusNoContent), discoveryErrors())
}
