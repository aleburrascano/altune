package nearmiss

import (
	"altune/api/shared/httpserver"
	"net/http"
)

func Inbound(r *http.Request) string {
	return r.Header.Get(httpserver.CorrelationIDHeader)
}

func Other(r *http.Request) string {
	return r.Header.Get("X-Request-ID")
}
