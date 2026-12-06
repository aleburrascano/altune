package handler

import (
	apierror "altune/api/shared/apierror"
	"altune/api/shared/httpserver"
	"fmt"
	"net/http"
	"regexp"
	"time"
)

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

func (h *DiscoveryHandler) handleAuthFailure(w http.ResponseWriter, r *http.Request) {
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
