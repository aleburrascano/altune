package service_test

import (
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/platform/monitoring/internal/service"
	"altune/api/shared/clock/clocktest"
	"testing"
	"time"
)

func countOf(deltas []domain.RefusalDelta, channel domain.RefusalChannel, platform domain.RefusalPlatform, reason domain.RefusalReason) uint64 {
	var total uint64
	for _, d := range deltas {
		if d.Key.Channel == channel && d.Key.Platform == platform && d.Key.Reason == reason {
			total += d.Count
		}
	}
	return total
}

func TestRefusalCounter_ACloudOfRefusalsIsOneCellPerHourPlatformAndReason(t *testing.T) {
	counter := service.NewRefusalCounter(clocktest.NewManual(time.Date(2026, 12, 12, 9, 41, 0, 0, time.UTC)).Now)
	for range 1000 {
		counter.Record(domain.RefusalChannelOpen, "web", 429)
	}

	deltas := counter.Drain()

	if len(deltas) != 1 || deltas[0].Count != 1000 {
		t.Fatalf("deltas = %+v, want one cell of 1000", deltas)
	}
	if want := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC); !deltas[0].Key.Hour.Equal(want) {
		t.Errorf("hour = %v, want %v", deltas[0].Key.Hour, want)
	}
}

func TestRefusalCounter_ASuccessAddsNothing(t *testing.T) {
	counter := service.NewRefusalCounter(clocktest.NewManual(testNow).Now)
	counter.Record(domain.RefusalChannelClient, "ios", 204)
	counter.Record(domain.RefusalChannelClient, "ios", 200)

	if deltas := counter.Drain(); len(deltas) != 0 {
		t.Fatalf("deltas = %+v, want none", deltas)
	}
}

func TestRefusalCounter_AHostilePlatformHeaderBecomesOtherAndNeverAKey(t *testing.T) {
	counter := service.NewRefusalCounter(clocktest.NewManual(testNow).Now)
	for i := range 500 {
		counter.Record(domain.RefusalChannelSearch, string(rune('a'+i%26))+"-client", 401)
	}

	deltas := counter.Drain()

	if len(deltas) != 1 || countOf(deltas, domain.RefusalChannelSearch, domain.RefusalPlatformOther, domain.RefusalUnauthorized) != 500 {
		t.Fatalf("deltas = %+v, want one other/unauthorized cell of 500", deltas)
	}
}

func TestRefusalCounter_DrainEmptiesItAndRestoreGivesTheCountsBack(t *testing.T) {
	counter := service.NewRefusalCounter(clocktest.NewManual(testNow).Now)
	counter.Record(domain.RefusalChannelClient, "web", 400)
	counter.Record(domain.RefusalChannelClient, "web", 400)

	taken := counter.Drain()
	if again := counter.Drain(); len(again) != 0 {
		t.Fatalf("a second drain returned %+v, want none", again)
	}
	counter.Record(domain.RefusalChannelClient, "web", 400)
	counter.Restore(taken)

	if got := countOf(counter.Drain(), domain.RefusalChannelClient, domain.RefusalPlatformWeb, domain.RefusalInvalid); got != 3 {
		t.Errorf("count after restore = %d, want 3", got)
	}
}
