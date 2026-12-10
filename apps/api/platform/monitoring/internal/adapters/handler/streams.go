package handler

import (
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/logging"
	"altune/api/shared/requestuser"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
)

func auditStreamOpen(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.InfoContext(r.Context(), "observe.read",
			slog.String("actor", streamActor(r.Context())),
			slog.String(logging.KeyMethod, r.Method),
			slog.String(logging.KeyPath, r.URL.Path),
			logging.CorrelationAttr(r.Context()),
		)
		next.ServeHTTP(w, r)
	})
}

func streamActor(ctx context.Context) string {
	if id, known := requestuser.UserIDFromContext(ctx); known {
		return id.String()
	}
	return "unknown"
}

func projectTapEvent(ev service.TapEvent) tapEventDTO {
	return tapEventDTO{
		Type:      ev.Type,
		Timestamp: ev.Timestamp,
		User:      userDigest(ev.User),
		Subject:   ev.Subject,
		CorrID:    tapCorrelationID(ev.CorrID),
	}
}

const userDigestBytes = 4

func userDigest(user string) string {
	if user == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(user))
	return hex.EncodeToString(sum[:userDigestBytes])
}
