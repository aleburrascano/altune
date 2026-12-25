package observer

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/background"
	"altune/api/shared/httpserver"
	"net/http"
)

type Observer struct {
	record       func(core.Request)
	carriedToken func(rejectReason string) bool
}

func New(record func(core.Request), carriedToken func(rejectReason string) bool) Observer {
	if record == nil {
		panic("requestmetrics: an observer needs a record func")
	}
	if carriedToken == nil {
		panic("requestmetrics: an observer needs to know which rejected requests carried a token")
	}
	return Observer{record: record, carriedToken: carriedToken}
}

func (o Observer) Observe(r *http.Request) (*http.Request, func(httpserver.Outcome)) {
	return r, func(out httpserver.Outcome) {
		defer background.RecoverContext(r.Context(), "requestmetrics.record_panic")
		o.record(core.ParseRequest(core.Seen{
			Method:             out.Method,
			Route:              out.Route,
			Duration:           out.Duration,
			Status:             out.Status,
			RejectReason:       out.RejectReason,
			SignedIn:           out.UserID != "",
			RejectCarriedToken: o.carriedToken(out.RejectReason),
		}))
	}
}
