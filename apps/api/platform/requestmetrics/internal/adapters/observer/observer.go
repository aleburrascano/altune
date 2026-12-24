package observer

import (
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/background"
	"altune/api/shared/httpserver"
	"net/http"
)

const noBearerToken = "missing"

func New(record func(shell.Request)) httpserver.Observer {
	return func(r *http.Request) (*http.Request, func(httpserver.Outcome)) {
		return r, func(o httpserver.Outcome) {
			defer background.RecoverContext(r.Context(), "reqmetrics.record_panic")
			record(shell.Request{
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
