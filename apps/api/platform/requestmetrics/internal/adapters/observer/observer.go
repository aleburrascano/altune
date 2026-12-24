package observer

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/background"
	"altune/api/shared/httpserver"
	"net/http"
)

const noBearerToken = "missing"

func New(record func(core.Request)) httpserver.Observer {
	if record == nil {
		panic("requestmetrics: an observer needs a record func")
	}
	return func(r *http.Request) (*http.Request, func(httpserver.Outcome)) {
		return r, func(o httpserver.Outcome) {
			defer background.RecoverContext(r.Context(), "requestmetrics.record_panic")
			record(core.Request{
				Method:        o.Method,
				Route:         o.Route,
				Duration:      o.Duration,
				Status:        o.Status,
				RejectReason:  o.RejectReason,
				Authenticated: o.UserID != "" || (o.RejectReason != "" && o.RejectReason != noBearerToken),
			})
		}
	}
}
