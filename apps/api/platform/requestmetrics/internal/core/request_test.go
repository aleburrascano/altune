package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"testing"
)

func TestParseRequest_SettlesTheRawOutcomeOnce(t *testing.T) {
	got := core.ParseRequest(core.Seen{Method: "BREW", Route: "", Duration: -5, Status: 200})

	if got.Method() != core.OtherMethod || got.Route() != core.UnmatchedRoute || got.LatencyMs() != 0 {
		t.Errorf("ParseRequest of method BREW, an empty route and -5ns = %q %q %d ms, want %q %q 0 ms",
			got.Method(), got.Route(), got.LatencyMs(), core.OtherMethod, core.UnmatchedRoute)
	}
}
