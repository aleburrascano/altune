package handler

import (
	"altune/api/auth/internal/core"
	"altune/api/shared/database"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

func wireKind(kind core.Kind) Kind { return Kind(kind.String()) }

type responseBody interface {
	errorBody | tokenBody | userBody
}

func writeJSON[T responseBody](w http.ResponseWriter, status int, body T) {
	encoded, err := json.Marshal(body)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(append(encoded, '\n'))
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var rejection *core.RejectionError
	if !errors.As(err, &rejection) && database.IsTransient(err) {
		slog.ErrorContext(r.Context(), "auth request failed: dependency unavailable", logging.KeyPath, r.URL.Path, logging.KeyError, err)
		writeJSON(w, http.StatusServiceUnavailable, errorBody{
			Code: http.StatusServiceUnavailable, ErrorCode: wireKind(core.KindUnexpected), Message: "Service Unavailable",
		})
		return
	}
	if !errors.As(err, &rejection) {
		slog.ErrorContext(r.Context(), "auth request failed", logging.KeyPath, r.URL.Path, logging.KeyError, err)
		writeJSON(w, http.StatusInternalServerError, errorBody{
			Code: http.StatusInternalServerError, ErrorCode: wireKind(core.KindUnexpected), Message: "Internal Server Error",
		})
		return
	}
	status, known := statusByKind[rejection.Kind]
	if !known {
		status = http.StatusInternalServerError
	}
	body := errorBody{Code: status, ErrorCode: wireKind(rejection.Kind), Message: rejection.Message}
	if len(rejection.Reasons) > 0 {
		body.WeakPassword = &weakPassword{Reasons: rejection.Reasons}
	}
	writeJSON(w, status, body)
}

func writeRateLimited(w http.ResponseWriter, kind core.Kind, wait time.Duration) {
	w.Header().Set("Retry-After", httpserver.RetryAfterSeconds(wait))
	message := "Request rate limit reached"
	if kind == core.KindEmailRateLimited {
		message = "Email rate limit exceeded"
	}
	writeJSON(w, http.StatusTooManyRequests, errorBody{Code: http.StatusTooManyRequests, ErrorCode: wireKind(kind), Message: message})
}

func rejectBody(message string) error { return core.Reject(core.KindValidation, message) }

func badJSON() error {
	return core.Reject(core.KindBadJSON, "Could not parse request body as JSON")
}
