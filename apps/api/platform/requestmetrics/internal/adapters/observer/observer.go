package observer

import (
	"altune/api/platform/requestmetrics/internal/service"
	"altune/api/shared/background"
	"altune/api/shared/httpserver"
	"net/http"
)

func New(record func(service.Request)) httpserver.Observer {
	return func(r *http.Request) (*http.Request, func(httpserver.Outcome)) {
		return r, func(o httpserver.Outcome) {
			defer background.RecoverContext(r.Context(), "reqmetrics.record_panic")
			record(service.Request{
				Method:        o.Method,
				Route:         o.Route,
				Duration:      o.Duration,
				Status:        o.Status,
				RejectReason:  o.RejectReason,
				Authenticated: o.UserID != "" || o.RejectReason != "",
			})
		}
	}
}
