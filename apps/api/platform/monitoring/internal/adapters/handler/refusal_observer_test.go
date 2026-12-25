package handler_test

import (
	"altune/api/platform/monitoring/internal/adapters/handler"
	"altune/api/platform/monitoring/internal/core"
	"altune/api/platform/monitoring/internal/shell"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func refusalRig(t *testing.T, status int) (http.Handler, *shell.RefusalCounter) {
	t.Helper()
	counter := shell.NewRefusalCounter(clock.Now)
	handle := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) })
	chain := httpserver.ObserveRequests(clock.Now)(httpserver.ObserveRoutes(handler.NewRefusalObserver(counter))(handle))
	return chain, counter
}

func send(t *testing.T, h http.Handler, method, path, platform string) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader("{}"))
	if platform != "" {
		req.Header.Set("X-Altune-Platform", platform)
	}
	h.ServeHTTP(httptest.NewRecorder(), req)
}

func cell(deltas []core.RefusalDelta, channel core.RefusalChannel, platform core.RefusalPlatform, reason core.RefusalReason) uint64 {
	for _, d := range deltas {
		if d.Key.Channel == channel && d.Key.Platform == platform && d.Key.Reason == reason {
			return d.Count
		}
	}
	return 0
}

func TestRefusalObserver_CountsEachEventRouteUnderItsChannelAndThePlatformHeader(t *testing.T) {
	cases := []struct {
		path    string
		channel core.RefusalChannel
	}{
		{"/v1/discovery/events", core.RefusalChannelSearch},
		{"/v1/search/events", core.RefusalChannelSearch},
		{"/v1/telemetry/events", core.RefusalChannelClient},
		{"/v1/public/telemetry/events", core.RefusalChannelOpen},
	}
	for _, status := range []struct {
		code int
		want core.RefusalReason
	}{
		{401, core.RefusalUnauthorized}, {413, core.RefusalTooLarge}, {429, core.RefusalRateLimited}, {503, core.RefusalUnavailable}, {400, core.RefusalInvalid},
	} {
		for _, c := range cases {
			h, counter := refusalRig(t, status.code)
			send(t, h, http.MethodPost, c.path, "ios")
			if got := cell(counter.Drain(), c.channel, core.RefusalPlatformIOS, status.want); got != 1 {
				t.Errorf("%d on %s counted %d under %s/ios/%s, want 1", status.code, c.path, got, c.channel, status.want)
			}
		}
	}
}

func TestRefusalObserver_ASuccessIsNotCounted(t *testing.T) {
	h, counter := refusalRig(t, http.StatusNoContent)
	send(t, h, http.MethodPost, "/v1/telemetry/events", "web")

	if deltas := counter.Drain(); len(deltas) != 0 {
		t.Fatalf("deltas = %+v, want none for a 204", deltas)
	}
}

func TestRefusalObserver_APathOrMethodOutsideTheThreeRoutesIsNotCounted(t *testing.T) {
	h, counter := refusalRig(t, http.StatusTooManyRequests)
	send(t, h, http.MethodPost, "/v1/search", "web")
	send(t, h, http.MethodPost, "/v1/telemetry/events/extra", "web")
	send(t, h, http.MethodGet, "/v1/telemetry/events", "web")
	send(t, h, http.MethodPost, "/observe/telemetry/coverage", "web")

	if deltas := counter.Drain(); len(deltas) != 0 {
		t.Fatalf("deltas = %+v, want none outside the three routes", deltas)
	}
}

func TestRefusalObserver_AHostileOrMissingPlatformHeaderIsCountedAsOther(t *testing.T) {
	h, counter := refusalRig(t, http.StatusBadRequest)
	send(t, h, http.MethodPost, "/v1/public/telemetry/events", "")
	send(t, h, http.MethodPost, "/v1/public/telemetry/events", "<script>alert(1)</script>")
	send(t, h, http.MethodPost, "/v1/public/telemetry/events", "android")

	deltas := counter.Drain()

	if len(deltas) != 1 || cell(deltas, core.RefusalChannelOpen, core.RefusalPlatformOther, core.RefusalInvalid) != 3 {
		t.Fatalf("deltas = %+v, want one other/invalid cell of 3", deltas)
	}
}
