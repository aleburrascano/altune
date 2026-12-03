package handler

import (
	"altune/go-api/internal/shared/apierror"
	"altune/go-api/internal/shared/httpserver"
	"context"
	"net/http"
	"time"
)

const (
	maxClientSLISpan    = 24 * time.Hour
	clientSLITimeout    = 5 * time.Second
	maxUnixMilliseconds = 1 << 53
)

type clientSLIResponse struct {
	SinceMs     int64  `json:"since_ms"`
	UntilMs     int64  `json:"until_ms"`
	PlayAttempt uint64 `json:"play_attempt"`
	PlayOK      uint64 `json:"play_ok"`
	SignInOK    uint64 `json:"signin_ok"`
	AuthFailed  uint64 `json:"auth_failed"`
}

func (h *Handler) serveClientSLI(w http.ResponseWriter, r *http.Request) {
	if h.deps.ClientSLI == nil {
		httpserver.WriteJSON(w, http.StatusOK, clientSLIResponse{})
		return
	}
	now := h.now().UTC()
	sinceMs, err := httpserver.ParseQueryInt(r, "since_ms", 0, 1, maxUnixMilliseconds, apierror.CodeDiscoveryInvalidParam)
	if err == nil && sinceMs == 0 {
		err = apierror.NewError(apierror.CodeDiscoveryInvalidParam, "since_ms is required")
	}
	untilMs, untilErr := httpserver.ParseQueryInt(r, "until_ms", int(now.UnixMilli()), 1, maxUnixMilliseconds, apierror.CodeDiscoveryInvalidParam)
	if err == nil {
		err = untilErr
	}
	since, until := time.UnixMilli(int64(sinceMs)).UTC(), time.UnixMilli(int64(untilMs)).UTC()
	if err == nil && (!until.After(since) || until.Sub(since) > maxClientSLISpan) {
		err = apierror.NewError(apierror.CodeDiscoveryInvalidParam, "until_ms must be after since_ms by at most 24 hours")
	}
	if err != nil {
		httpserver.HandleServiceError(w, r, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), clientSLITimeout)
	defer cancel()
	counts, err := h.deps.ClientSLI.ClientSLI(ctx, since, until)
	if err != nil {
		httpserver.HandleServiceError(w, r, err)
		return
	}
	httpserver.WriteJSON(w, http.StatusOK, clientSLIResponse{
		SinceMs: since.UnixMilli(), UntilMs: until.UnixMilli(),
		PlayAttempt: counts.PlayAttempt, PlayOK: counts.PlayOK, SignInOK: counts.SignInOK, AuthFailed: counts.AuthFailed,
	})
}
