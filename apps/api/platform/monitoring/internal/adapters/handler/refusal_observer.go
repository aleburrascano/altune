package handler

import (
	"altune/api/platform/monitoring/internal/core"
	"altune/api/platform/monitoring/internal/shell"
	"altune/api/shared/background"
	"altune/api/shared/httpserver"
	"altune/api/shared/telemetry"
	"net/http"
)

func refusalChannelOf(method, path string) (core.RefusalChannel, bool) {
	if method != http.MethodPost {
		return "", false
	}
	switch path {
	case "/v1/discovery/events", "/v1/search/events":
		return core.RefusalChannelSearch, true
	case "/v1/telemetry/events":
		return core.RefusalChannelClient, true
	case "/v1/public/telemetry/events":
		return core.RefusalChannelOpen, true
	default:
		return "", false
	}
}

func NewRefusalObserver(counter *shell.RefusalCounter) httpserver.Observer {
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
