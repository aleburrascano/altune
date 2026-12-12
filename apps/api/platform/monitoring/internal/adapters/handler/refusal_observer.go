package handler

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/background"
	"altune/api/shared/httpserver"
	"altune/api/shared/telemetry"
	"net/http"
)

func refusalChannelOf(method, path string) (domain.RefusalChannel, bool) {
	if method != http.MethodPost {
		return "", false
	}
	switch path {
	case "/v1/discovery/events":
		return domain.RefusalChannelSearch, true
	case "/v1/telemetry/events":
		return domain.RefusalChannelClient, true
	case "/v1/public/telemetry/events":
		return domain.RefusalChannelOpen, true
	default:
		return "", false
	}
}

func NewRefusalObserver(counter *service.RefusalCounter) httpserver.Observer {
	if counter == nil {
		panic("handler.NewRefusalObserver: a counter is required")
	}
	return func(r *http.Request) (*http.Request, func(httpserver.Outcome)) {
		channel, watched := refusalChannelOf(r.Method, r.URL.Path)
		if !watched {
			return r, nil
		}
		platform := telemetry.ClientOf(r).Platform
		return r, func(o httpserver.Outcome) {
			defer background.RecoverContext(r.Context(), "monitoring.refusal_record_panic")
			counter.Record(channel, platform, o.Status)
		}
	}
}
