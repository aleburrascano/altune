package handler

import (
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"altune/go-api/internal/shared/httpserver"
	"context"
	"net/http"
	"time"
)

const postgresHealthTimeout = 5 * time.Second

func (h *Handler) servePostgresHealth(w http.ResponseWriter, r *http.Request) {
	if h.deps.Postgres == nil {
		httpserver.WriteJSON(w, http.StatusOK, postgresHealthResponse{Breaches: []string{}})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), postgresHealthTimeout)
	defer cancel()
	health, err := h.deps.Postgres.PostgresHealth(ctx)
	if err != nil {
		httpserver.HandleServiceError(w, r, err)
		return
	}
	breaches := []string{}
	for _, b := range health.Breaches() {
		breaches = append(breaches, string(b))
	}
	httpserver.WriteJSON(w, http.StatusOK, postgresHealthResponse{
		Enabled:         true,
		CheckedAtMs:     h.now().UTC().UnixMilli(),
		WALBytes:        health.WALBytes,
		ArchiveReady:    health.ArchiveReady,
		ArchiverFailing: health.ArchiverFailing,
		Limits: postgresLimitsDTO{
			WALBytes:     domain.MaxPostgresWALBytes,
			ArchiveReady: domain.MaxPostgresArchiveReady,
		},
		Breaches: breaches,
	})
}
