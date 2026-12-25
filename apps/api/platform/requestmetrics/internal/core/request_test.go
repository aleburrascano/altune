package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"testing"
	"time"
)

func TestParseRequest_SettlesTheRawOutcomeOnce(t *testing.T) {
	got := core.ParseRequest(core.Seen{Method: "BREW", Route: "/r", Duration: -5 * time.Millisecond, Status: 200})

	if got.Method() != "_OTHER" || got.LatencyMs() != 0 {
		t.Errorf("ParseRequest of method BREW and -5 ms = %q %d ms, want \"_OTHER\" 0 ms", got.Method(), got.LatencyMs())
	}
}
