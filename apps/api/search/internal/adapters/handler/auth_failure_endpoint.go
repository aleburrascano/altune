package handler

import (
	"altune/api/search/internal/core"
	shellevent "altune/api/search/internal/shell/event"
	apierror "altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"fmt"
	"net/http"
	"regexp"

	"github.com/go-chi/chi/v5"
)

type AuthFailureHandler struct {
	eventSvc *shellevent.Recorder
	limit    RequestLimit
	now      clock.Func
}

func NewAuthFailureHandler(recorder *shellevent.Recorder, limit RequestLimit, now clock.Func) (*AuthFailureHandler, error) {
	if recorder == nil {
		return nil, fmt.Errorf("%w: event recorder", core.ErrHandlerServiceRequired)
	}
	if now == nil {
		return nil, core.ErrHandlerClockRequired
	}
	if !limit.complete() {
		return nil, fmt.Errorf("%w: auth failure rate limit", core.ErrHandlerServiceRequired)
	}
	return &AuthFailureHandler{eventSvc: recorder, limit: limit, now: now}, nil
}

const (
	maxAuthFailureBodyBytes = 512
)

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

func (h *AuthFailureHandler) handleAuthFailure(w http.ResponseWriter, r *http.Request) {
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

func (h *AuthFailureHandler) Mount(r chi.Router) {
	apispec.Post(r.With(newClientRateLimiter(h.limit, h.now), httpserver.MaxBodySize(maxAuthFailureBodyBytes)),
		"/public/auth-failures", h.handleAuthFailure, apispec.Body[authFailureRequest](), apispec.Status(http.StatusNoContent),
		apispec.Auth(apispec.AuthPublic), apispec.Rate(rateAuthFailure), apispec.Write(apispec.WriteOnce),
		apispec.Errors(apierror.CodeInternal, apierror.CodeAuthFailureInvalidBody, apierror.CodeRequestTooLarge, apierror.CodeDiscoveryRateLimited))
}
