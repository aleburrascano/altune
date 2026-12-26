package handler

import (
	shellhistory "altune/api/search/internal/shell/history"
	"altune/api/shared/clock"
	"net/http"

	"github.com/go-chi/chi/v5"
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
	return &HistoryHandler{svcs: svcs, limiter: newUserRateLimiter(limit, now)}, nil
}

func (h *HistoryHandler) Mount(chi.Router) {}
