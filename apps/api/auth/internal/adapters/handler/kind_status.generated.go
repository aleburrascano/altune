package handler

import (
	"altune/api/auth/internal/domain"
	"net/http"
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
	domain.KindUnexpected:           http.StatusInternalServerError,
	domain.KindProviderEmailUnknown: http.StatusUnprocessableEntity,
}
