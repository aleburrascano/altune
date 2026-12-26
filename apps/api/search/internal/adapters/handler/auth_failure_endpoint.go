package handler

import (
	shellevent "altune/api/search/internal/shell/event"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"fmt"
	"net/http"
	"regexp"
	"time"

	"github.com/go-chi/chi/v5"
)

type authFailureHandler struct {
	eventSvc *shellevent.Recorder
	now      clock.Func
}

const (
	maxAuthFailureBodyBytes = 512
)

var DefaultAuthFailureLimit = RequestLimit{Max: 10, Window: time.Minute}

var authFailureReasons = map[AuthFailureReason]struct{}{
	AuthFailureReasonInvalidCredentials: {},
	AuthFailureReasonEmailNotConfirmed:  {},
	AuthFailureReasonNetwork:            {},
	AuthFailureReasonTooManyAttempts:    {},
	AuthFailureReasonUnknown:            {},
}

var authFailureAppVersion = regexp.MustCompile(`^[0-9A-Za-z.+-]{1,32}$`)

func validAuthFailure(req authFailureRequest) bool {
	if req.Reason == nil || req.AppVersion == nil {
		return false
	}
	if _, known := authFailureReasons[AuthFailureReason(*req.Reason)]; !known {
		return false
	}
	return authFailureAppVersion.MatchString(*req.AppVersion)
}

func (h *authFailureHandler) handleAuthFailure(w http.ResponseWriter, r *http.Request) {
	var req authFailureRequest
	if !httpserver.DecodeJSONWithCode(w, r, &req, apierror.CodeAuthFailureInvalidBody) {
		return
	}
	if !validAuthFailure(req) {
		httpserver.HandleServiceError(w, r, apierror.NewError(apierror.CodeAuthFailureInvalidBody, "invalid request body"))
		return
	}
	reason, appVersion := *req.Reason, *req.AppVersion

	if err := h.eventSvc.RecordAnonymousAuthFailure(r.Context(), reason, appVersion); err != nil {
		httpserver.HandleServiceError(w, r, fmt.Errorf("record anonymous auth failure %q: %w", reason, err))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *authFailureHandler) mount(r chi.Router, limit RequestLimit) {
	apispec.Post(r.With(newClientRateLimiter(limit, h.now), httpserver.MaxBodySize(maxAuthFailureBodyBytes)),
		"/public/auth-failures", h.handleAuthFailure, apispec.Body[authFailureRequest](), apispec.Status(http.StatusNoContent),
		apispec.Auth(apispec.AuthPublic), apispec.Rate(rateAuthFailure), apispec.Write(apispec.WriteOnce),
		apispec.Errors(apierror.CodeInternal, apierror.CodeAuthFailureInvalidBody, apierror.CodeRequestTooLarge, apierror.CodeDiscoveryRateLimited))
}
