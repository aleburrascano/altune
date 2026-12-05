package retry

import (
	"altune/api/shared/resilience"
	"net/http"
)

func mayRetry(req *http.Request) bool {
	switch req.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace, http.MethodPut, http.MethodDelete:
		return true
	}
	return resilience.IsRetrySafe(req.Context())
}
