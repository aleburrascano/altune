package handler

import (
	"altune/api/auth/internal/domain"
	"altune/api/shared/database"
	"altune/api/shared/httpserver"
	"altune/api/shared/logging"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

var statusByKind = map[domain.Kind]int{
	domain.KindInvalidCredentials:   http.StatusBadRequest,
	domain.KindEmailNotConfirmed:    http.StatusBadRequest,
	domain.KindUserAlreadyExists:    http.StatusUnprocessableEntity,
	domain.KindWeakPassword:         http.StatusUnprocessableEntity,
	domain.KindValidation:           http.StatusBadRequest,
	domain.KindBadJSON:              http.StatusBadRequest,
	domain.KindSignupDisabled:       http.StatusUnprocessableEntity,
	domain.KindRefreshNotFound:      http.StatusBadRequest,
	domain.KindRefreshAlreadyUsed:   http.StatusBadRequest,
	domain.KindSessionExpired:       http.StatusBadRequest,
	domain.KindSessionNotFound:      http.StatusBadRequest,
	domain.KindFlowNotFound:         http.StatusNotFound,
	domain.KindFlowExpired:          http.StatusUnprocessableEntity,
	domain.KindBadCodeVerifier:      http.StatusBadRequest,
	domain.KindOTPExpired:           http.StatusForbidden,
	domain.KindUserNotFound:         http.StatusNotFound,
	domain.KindBanned:               http.StatusBadRequest,
	domain.KindRateLimited:          http.StatusTooManyRequests,
	domain.KindEmailRateLimited:     http.StatusTooManyRequests,
	domain.KindBadJWT:               http.StatusForbidden,
	domain.KindNoAuthorization:      http.StatusUnauthorized,
	domain.KindSamePassword:         http.StatusUnprocessableEntity,
	domain.KindInsufficientAAL:      http.StatusUnauthorized,
	domain.KindBadOAuthState:        http.StatusBadRequest,
	domain.KindBadOAuthCallback:     http.StatusBadRequest,
	domain.KindProviderUnsupported:  http.StatusBadRequest,
	domain.KindEmailExists:          http.StatusUnprocessableEntity,
	domain.KindProviderEmailUnknown: http.StatusUnprocessableEntity,
}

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
	var rejection *domain.RejectionError
	if !errors.As(err, &rejection) && database.IsTransient(err) {
		slog.ErrorContext(r.Context(), "auth request failed: dependency unavailable", logging.KeyPath, r.URL.Path, logging.KeyError, err)
		writeJSON(w, http.StatusServiceUnavailable, errorBody{
			Code: http.StatusServiceUnavailable, ErrorCode: domain.KindUnexpected, Message: "Service Unavailable",
		})
		return
	}
	if !errors.As(err, &rejection) {
		slog.ErrorContext(r.Context(), "auth request failed", logging.KeyPath, r.URL.Path, logging.KeyError, err)
		writeJSON(w, http.StatusInternalServerError, errorBody{
			Code: http.StatusInternalServerError, ErrorCode: domain.KindUnexpected, Message: "Internal Server Error",
		})
		return
	}
	status, known := statusByKind[rejection.Kind]
	if !known {
		status = http.StatusInternalServerError
	}
	body := errorBody{Code: status, ErrorCode: rejection.Kind, Message: rejection.Message}
	if len(rejection.Reasons) > 0 {
		body.WeakPassword = &weakPassword{Reasons: rejection.Reasons}
	}
	writeJSON(w, status, body)
}

func writeRateLimited(w http.ResponseWriter, kind domain.Kind, wait time.Duration) {
	w.Header().Set("Retry-After", httpserver.RetryAfterSeconds(wait))
	message := "Request rate limit reached"
	if kind == domain.KindEmailRateLimited {
		message = "Email rate limit exceeded"
	}
	writeJSON(w, http.StatusTooManyRequests, errorBody{Code: http.StatusTooManyRequests, ErrorCode: kind, Message: message})
}

func rejectBody(message string) error { return domain.Reject(domain.KindValidation, message) }

func badJSON() error {
	return domain.Reject(domain.KindBadJSON, "Could not parse request body as JSON")
}
