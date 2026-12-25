package shell_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/platform/requestmetrics/internal/shell"
	"altune/api/shared/telemetry"
	"fmt"
	"testing"
)

func TestStoreTelemetry_ReadsTheStoreCallsTheirDurationsAndTheCarriedRowsBackOutOfTheRegistry(t *testing.T) {
	metrics := telemetry.NewRegistry()
	bounds := core.BucketBoundsMs()
	metrics.LabeledCounter(shell.StoreCallsVar).Add("add.ok", 1)
	metrics.LabeledCounter(shell.StoreCallsVar).Add("add.unavailable", 1)
	metrics.LabeledCounter(shell.StoreCallsVar).Add("counts.ok", 1)
	metrics.Histogram(shell.StoreAddMsVar, bounds[:]).Observe(3)
	metrics.Histogram(shell.StoreAddMsVar, bounds[:]).Observe(40)
	metrics.Histogram(shell.StoreCountsMsVar, bounds[:]).Observe(700)
	metrics.Gauge(shell.CarriedRowsVar).Set(4)

	got := shell.NewStoreTelemetry(metrics).StoreHealth()

	wantCalls := map[string]int64{"add.ok": 1, "add.unavailable": 1, "counts.ok": 1}
	if fmt.Sprint(got.StoreCalls) != fmt.Sprint(wantCalls) || got.CarriedRows != 4 {
		t.Errorf("StoreHealth = calls %v and %d carried rows, want calls %v and 4", got.StoreCalls, got.CarriedRows, wantCalls)
	}
	if adds := filledBuckets(got.StoreAdd); got.StoreAdd.Count != 2 || got.StoreAdd.SumMs != 43 || adds != "5:1 50:1" {
		t.Errorf("StoreHealth adds = %d taking %d ms in buckets %q, want 2 taking 43 ms in \"5:1 50:1\"", got.StoreAdd.Count, got.StoreAdd.SumMs, adds)
	}
	if counts := filledBuckets(got.StoreCounts); got.StoreCounts.Count != 1 || got.StoreCounts.SumMs != 700 || counts != "1000:1" {
		t.Errorf("StoreHealth counts = %d taking %d ms in buckets %q, want 1 taking 700 ms in \"1000:1\"", got.StoreCounts.Count, got.StoreCounts.SumMs, counts)
	}
	if n := len(got.StoreAdd.Buckets); n != len(bounds)+1 || got.StoreAdd.Buckets[n-1].LeMs != "+Inf" {
		t.Errorf("StoreHealth adds have %d buckets, the last %v; want %d, the last +Inf", n, got.StoreAdd.Buckets[n-1], len(bounds)+1)
	}
}

func filledBuckets(times shell.StoreCallTimes) string {
	filled := ""
	for _, b := range times.Buckets {
		if b.Count > 0 {
			filled += fmt.Sprintf(" %s:%d", b.LeMs, b.Count)
		}
	}
	if filled == "" {
		return ""
	}
	return filled[1:]
}
