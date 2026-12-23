package handler

import (
	"altune/api/download/internal/core"
	"altune/api/shared/ids"
	"context"
	"net/http"
)

type runningDownloads interface {
	List(ctx context.Context, userID ids.UserId) (core.RunningDownloads, error)
}

type RunningDownloadsHandler struct{ running runningDownloads }

func NewRunningDownloadsHandler(running runningDownloads) *RunningDownloadsHandler {
	return &RunningDownloadsHandler{running: running}
}

func (h *RunningDownloadsHandler) HandleList(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}
