package core_test

import (
	"altune/api/platform/monitoring/internal/core"
	"testing"
	"time"
)

func TestRefusalReasonOf_MapsEveryStatusToOneClosedReason(t *testing.T) {
	cases := []struct {
		status int
		want   core.RefusalReason
	}{
		{400, core.RefusalInvalid},
		{422, core.RefusalInvalid},
		{401, core.RefusalUnauthorized},
		{403, core.RefusalUnauthorized},
		{413, core.RefusalTooLarge},
		{429, core.RefusalRateLimited},
		{500, core.RefusalUnavailable},
		{503, core.RefusalUnavailable},
		{404, core.RefusalRejected},
		{409, core.RefusalRejected},
	}
	for _, c := range cases {
		got, refused := core.RefusalReasonOf(c.status)
		if !refused || got != c.want {
			t.Errorf("status %d = %q (refused %t), want %q", c.status, got, refused, c.want)
		}
	}
}

func TestRefusalReasonOf_ASuccessIsNotARefusal(t *testing.T) {
	for _, status := range []int{200, 201, 204, 302, 399} {
		if reason, refused := core.RefusalReasonOf(status); refused {
			t.Errorf("status %d counted as %q, want no refusal", status, reason)
		}
	}
}

func TestRefusalPlatformOf_KeepsTheThreeKnownPlatformsAndFoldsEverythingElseToOther(t *testing.T) {
	for raw, want := range map[string]core.RefusalPlatform{
		"web": "web", "ios": "ios", "synthetic": "synthetic",
		"": "other", "android": "other", "WEB": "other", "web ": "other", "other": "other",
		"'; drop table telemetry_refusals;--": "other",
	} {
		if got := core.RefusalPlatformOf(raw); got != want {
			t.Errorf("platform %q = %q, want %q", raw, got, want)
		}
	}
}

func TestPlatformOf_ServerCountsAsAPlatformOfCoverageButNeverOfARefusal(t *testing.T) {
	if got := core.CoveragePlatformOf("server"); got != core.CoveragePlatformServer {
		t.Errorf("coverage platform of server = %q, want server", got)
	}
	if got := core.CoveragePlatformOf("android"); got != core.RefusalPlatformOther {
		t.Errorf("coverage platform of android = %q, want other", got)
	}
	if got := core.RefusalPlatformOf("server"); got != core.RefusalPlatformOther {
		t.Errorf("refusal platform of a client claiming server = %q, want other", got)
	}
}

func TestRefusalHourOf_TruncatesToTheUTCHour(t *testing.T) {
	at := time.Date(2026, 12, 12, 9, 41, 7, 5, time.FixedZone("UTC-5", -5*3600))
	want := time.Date(2026, 12, 12, 14, 0, 0, 0, time.UTC)
	if got := core.RefusalHourOf(at); !got.Equal(want) || got.Location() != time.UTC {
		t.Errorf("hour = %v, want %v in UTC", got, want)
	}
}

func TestEmptyCoverage_HoldsEveryPlatformChannelAndReasonAtZero(t *testing.T) {
	report := core.EmptyCoverage(time.Time{}, time.Time{})
	if len(report.Platforms) != 5 {
		t.Fatalf("platforms = %d, want 5", len(report.Platforms))
	}
	for _, p := range report.Platforms {
		if len(p.Channels) != 3 || len(p.Refusals) != 6 {
			t.Errorf("%s holds %d channels and %d reasons, want 3 and 6", p.Platform, len(p.Channels), len(p.Refusals))
		}
	}
}

func TestCoverageReport_AddsOnlyToTheNamedPlatformAndChannel(t *testing.T) {
	report := core.EmptyCoverage(time.Time{}, time.Time{})
	report.AddEvents(core.RefusalPlatformWeb, core.RefusalChannelOpen, 5, 2)
	report.AddRefusals(core.RefusalPlatformWeb, core.RefusalInvalid, 4)
	report.AddRefusals(core.RefusalPlatformWeb, core.RefusalTooLarge, 1)

	web := report.Platforms[0]
	if web.EventsTotal != 5 || web.RefusalsTotal != 5 || web.Channels[2].Events != 5 || web.Channels[0].Events != 0 {
		t.Errorf("web = %+v, want 5 events on the open channel only and 5 refusals", web)
	}
	for _, other := range report.Platforms[1:] {
		if other.EventsTotal != 0 || other.RefusalsTotal != 0 {
			t.Errorf("%s counted %d events and %d refusals, want none", other.Platform, other.EventsTotal, other.RefusalsTotal)
		}
	}
}
