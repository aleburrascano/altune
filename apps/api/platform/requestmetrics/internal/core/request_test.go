package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"testing"
	"time"
)

func TestParseRequest_SettlesTheRawOutcomeOnce(t *testing.T) {
	got := core.ParseRequest(core.Seen{Method: "GET", Route: "/r", Duration: -5 * time.Millisecond, Status: 200})

	if got.LatencyMs() != 0 {
		t.Errorf("ParseRequest of -5 ms = %d ms, want 0 ms", got.LatencyMs())
	}
}
