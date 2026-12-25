package observer

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/background"
	"altune/api/shared/httpserver"
	"net/http"
)

func New(record func(core.Request), carriedToken func(rejectReason string) bool) httpserver.Observer {
	if record == nil {
		panic("requestmetrics: an observer needs a record func")
	}
	if carriedToken == nil {
		panic("requestmetrics: an observer needs to know which rejected requests carried a token")
	}
	return func(r *http.Request) (*http.Request, func(httpserver.Outcome)) {
		return r, func(o httpserver.Outcome) {
			defer background.RecoverContext(r.Context(), "requestmetrics.record_panic")
			record(core.ParseRequest(core.Seen{
				Method:        o.Method,
				Route:         o.Route,
				Duration:      o.Duration,
				Status:        o.Status,
				RejectReason:  o.RejectReason,
				Authenticated: o.UserID != "" || carriedToken(o.RejectReason),
			}))
		}
	}
}
