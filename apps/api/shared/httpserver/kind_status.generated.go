package httpserver

import (
	"altune/api/shared/apierror"
	"net/http"
)

var kindStatus = map[apierror.Kind]int{
	apierror.KindInternal:        http.StatusInternalServerError,
	apierror.KindInvalid:         http.StatusBadRequest,
	apierror.KindUnauthenticated: http.StatusUnauthorized,
	apierror.KindForbidden:       http.StatusForbidden,
	apierror.KindNotFound:        http.StatusNotFound,
	apierror.KindConflict:        http.StatusConflict,
	apierror.KindTooLarge:        http.StatusRequestEntityTooLarge,
	apierror.KindRateLimited:     http.StatusTooManyRequests,
	apierror.KindUpstreamFailed:  http.StatusBadGateway,
	apierror.KindUnavailable:     http.StatusServiceUnavailable,
	apierror.KindTimeout:         http.StatusGatewayTimeout,
	apierror.KindUnprocessable:   http.StatusUnprocessableEntity,
}
