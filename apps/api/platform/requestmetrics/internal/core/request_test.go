package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"testing"
	"time"
)

func TestParseRequest_KeepsARejectReasonOnlyOnARejectedStatus(t *testing.T) {
	cases := map[string]struct {
		status int
		reason string
		want   string
	}{
		"a 401 keeps its reason":                {status: 401, reason: "expired", want: "expired"},
		"a 503 keeps its reason":                {status: 503, reason: "expired", want: "expired"},
		"a 429 with no reason has none":         {status: 429, reason: "", want: ""},
		"a 200 cannot have been rejected":       {status: 200, reason: "expired", want: ""},
		"a 302 cannot have been rejected":       {status: 302, reason: "revoked", want: ""},
		"a status of no class drops the reason": {status: 600, reason: "malformed", want: ""},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := core.ParseRequest(core.Seen{Method: "GET", Route: "/r", Status: c.status, RejectReason: c.reason})

			if got.RejectReason() != c.want {
				t.Errorf("ParseRequest(Seen{Status: %d, RejectReason: %q}).RejectReason() = %q, want %q", c.status, c.reason, got.RejectReason(), c.want)
			}
		})
	}
}

func TestParseRequest_SettlesTheRawOutcomeOnce(t *testing.T) {
	got := core.ParseRequest(core.Seen{Method: "BREW", Route: "", Duration: -5 * time.Millisecond, Status: 200})

	if got.Method() != core.OtherMethod || got.Route() != core.UnmatchedRoute || got.LatencyMs() != 0 {
		t.Errorf("ParseRequest of method BREW, an empty route and -5 ms = %q %q %d ms, want %q %q 0 ms",
			got.Method(), got.Route(), got.LatencyMs(), core.OtherMethod, core.UnmatchedRoute)
	}
}
