package domain

import (
	"errors"
)

const (
	statusUnauthorized       = 401
	statusForbidden          = 403
	statusTooManyRequests    = 429
	statusServiceUnavailable = 503
)

func IsSourceDown(err error) bool {
	var sd *SourceDownError
	return errors.As(err, &sd)
}

const (
	ReasonAuth      = "auth"
	ReasonThrottled = "throttled"
	ReasonDegraded  = "degraded"
	ReasonDown      = "down"
)

func Classify(err error) string {
	if err == nil {
		return ""
	}
	var tokenErr *TokenError
	if errors.As(err, &tokenErr) {
		return ReasonAuth
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return classifyStatus(apiErr.StatusCode)
	}
	if IsSourceDown(err) {
		return ReasonDown
	}
	return ""
}

func classifyStatus(code int) string {
	switch {
	case code == statusUnauthorized, code == statusForbidden:
		return ReasonAuth
	case code == statusTooManyRequests:
		return ReasonThrottled
	case code == statusServiceUnavailable:
		return ReasonDegraded
	case code >= serverErrorFloor:
		return ReasonDown
	}
	return ""
}

type healthSource interface {
	Health() (Status, error)
}

func StreamStatus(src healthSource) (Status, string) {
	status, err := src.Health()
	return status, Classify(err)
}

const serverErrorFloor = 500
