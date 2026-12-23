package handler

import (
	"altune/api/shared/events"

	"github.com/google/uuid"
)

type RunningDownloadResponse struct {
	TrackID uuid.UUID               `json:"track_id"`
	Title   string                  `json:"title"`
	Artist  string                  `json:"artist"`
	Stage   events.AcquisitionStage `json:"stage,omitempty"`
}

type RunningDownloadsResponse struct {
	Items   []RunningDownloadResponse `json:"items"`
	HasMore bool                      `json:"has_more"`
	Total   int                       `json:"total"`
}
