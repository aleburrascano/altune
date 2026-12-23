package handler

import (
	"altune/api/download/internal/core"
	"altune/api/shared/events"
	"altune/api/shared/httpserver"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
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

func (h *RunningDownloadsHandler) HandleList(w http.ResponseWriter, r *http.Request) {
	running, err := h.running.List(r.Context(), requestuser.UserID(r))
	if err != nil {
		httpserver.HandleServiceError(w, r, MapError(err))
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, runningDownloadsToDTO(running))
}

func runningDownloadsToDTO(running core.RunningDownloads) RunningDownloadsResponse {
	items := make([]RunningDownloadResponse, len(running.Items))
	for i, song := range running.Items {
		items[i] = RunningDownloadResponse{
			TrackID: song.TrackID.UUID(),
			Title:   song.Title,
			Artist:  song.Artist,
			Stage:   events.AcquisitionStage(song.Stage),
		}
	}
	return RunningDownloadsResponse{Items: items, HasMore: running.HasMore, Total: running.Total}
}
