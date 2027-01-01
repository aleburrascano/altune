package handler

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/history"
	shellhistory "altune/api/search/internal/shell/history"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

const (
	historyDefaultLimit = 10
	historyMaxLimit     = 100
)

var (
	ErrHistoryServicesRequired = errors.New("history handler: the list, record and clear services are required")
	ErrHistoryLimitRequired    = errors.New("history handler: a complete request limit is required")
)

type HistoryServices struct {
	List   *shellhistory.Lister
	Record *shellhistory.Recorder
	Clear  *shellhistory.Clearer
}

type HistoryHandler struct {
	svcs    HistoryServices
	limiter func(http.Handler) http.Handler
}

func NewHistoryHandler(svcs HistoryServices, limit RequestLimit, now clock.Func) (*HistoryHandler, error) {
	if svcs.List == nil || svcs.Record == nil || svcs.Clear == nil {
		return nil, ErrHistoryServicesRequired
	}
	if !limit.complete() {
		return nil, ErrHistoryLimitRequired
	}
	if now == nil {
		return nil, core.ErrHandlerClockRequired
	}
	return &HistoryHandler{svcs: svcs, limiter: newUserRateLimiter(limit, now)}, nil
}

func (h *HistoryHandler) Mount(r chi.Router) {
	h.mount(r, "/search/history")
}

func (h *HistoryHandler) handleList(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	limit, ok := parseLimit(w, r, "limit", historyDefaultLimit, historyMaxLimit)
	if !ok {
		return
	}

	entries, err := h.svcs.List.List(r.Context(), userId, limit)
	if err != nil {
		handleError(w, r, err)
		return
	}

	items := httpserver.MapSlice(entries, func(e *history.SearchHistoryEntry) SearchHistoryItemDTO {
		return SearchHistoryItemDTO{
			Query:      e.Query,
			QueryNorm:  e.QueryNorm,
			ExecutedAt: e.ExecutedAt.UTC().Format("2006-01-02T15:04:05.000Z"),
		}
	})

	httpserver.WriteJSON(w, http.StatusOK, SearchHistoryResponse(httpserver.NewList(items)))
}

func (h *HistoryHandler) handleRecord(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	var req RecordSearchHistoryRequest
	if !httpserver.DecodeJSONWithCode(w, r, &req, apierror.CodeDiscoveryInvalidBody) {
		return
	}
	if err := h.svcs.Record.RecordSubmitted(r.Context(), userId, req.Query); err != nil {
		httpserver.HandleServiceError(w, r, invalidParam(err.Error()))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *HistoryHandler) handleClear(w http.ResponseWriter, r *http.Request) {
	userId := requestuser.UserID(r)

	if err := h.svcs.Clear.Clear(r.Context(), userId); err != nil {
		slog.WarnContext(r.Context(), "clear search history failed",
			"action", shellhistory.ClearAction)
		httpserver.HandleServiceError(w, r, fmt.Errorf("%s: %w", shellhistory.ClearAction, err))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *HistoryHandler) mount(r chi.Router, path string) {
	apispec.Get(r.With(h.limiter), path, h.handleList, apispec.Query[searchHistoryQuery](),
		asUser(), apispec.Rate(rateSearchHistory),
		apispec.Returns[SearchHistoryResponse](http.StatusOK), discoveryErrors(apierror.CodeDiscoveryInvalidParam))
	apispec.Post(r.With(h.limiter, httpserver.MaxBodySize(maxHistoryBodyBytes)), path, h.handleRecord,
		asUser(), apispec.Rate(rateSearchHistory), apispec.Write(apispec.WriteNatural),
		apispec.Body[RecordSearchHistoryRequest](), apispec.Status(http.StatusNoContent),
		bodyErrors(apierror.CodeDiscoveryInvalidParam))
	apispec.Delete(r.With(h.limiter), path, h.handleClear,
		asUser(), apispec.Rate(rateSearchHistory), apispec.Write(apispec.WriteNatural),
		apispec.Status(http.StatusNoContent), discoveryErrors())
}
