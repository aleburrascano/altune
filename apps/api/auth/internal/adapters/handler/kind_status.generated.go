package handler

import (
	"altune/api/auth/internal/core"
	"net/http"
)

var statusByKind = map[core.Kind]int{
	core.KindInvalidCredentials:   http.StatusBadRequest,
	core.KindEmailNotConfirmed:    http.StatusBadRequest,
	core.KindUserAlreadyExists:    http.StatusUnprocessableEntity,
	core.KindWeakPassword:         http.StatusUnprocessableEntity,
	core.KindValidation:           http.StatusBadRequest,
	core.KindBadJSON:              http.StatusBadRequest,
	core.KindSignupDisabled:       http.StatusUnprocessableEntity,
	core.KindRefreshNotFound:      http.StatusBadRequest,
	core.KindRefreshAlreadyUsed:   http.StatusBadRequest,
	core.KindSessionExpired:       http.StatusBadRequest,
	core.KindSessionNotFound:      http.StatusBadRequest,
	core.KindFlowNotFound:         http.StatusNotFound,
	core.KindFlowExpired:          http.StatusUnprocessableEntity,
	core.KindBadCodeVerifier:      http.StatusBadRequest,
	core.KindOTPExpired:           http.StatusForbidden,
	core.KindUserNotFound:         http.StatusNotFound,
	core.KindBanned:               http.StatusBadRequest,
	core.KindRateLimited:          http.StatusTooManyRequests,
	core.KindEmailRateLimited:     http.StatusTooManyRequests,
	core.KindBadJWT:               http.StatusForbidden,
	core.KindNoAuthorization:      http.StatusUnauthorized,
	core.KindSamePassword:         http.StatusUnprocessableEntity,
	core.KindInsufficientAAL:      http.StatusUnauthorized,
	core.KindBadOAuthState:        http.StatusBadRequest,
	core.KindBadOAuthCallback:     http.StatusBadRequest,
	core.KindProviderUnsupported:  http.StatusBadRequest,
	core.KindEmailExists:          http.StatusUnprocessableEntity,
	core.KindUnexpected:           http.StatusInternalServerError,
	core.KindProviderEmailUnknown: http.StatusUnprocessableEntity,
}
