package jobs

import (
	"altune/api/download/internal/core"
	"context"
	"log/slog"
	"sync/atomic"
	"time"
)

type SchedulerSettings struct {
	Workers           int
	Paused            bool
	DrainBudget       time.Duration
	LeaseDuration     time.Duration
	HeartbeatInterval time.Duration
	PollInterval      time.Duration
}

func (s SchedulerSettings) withDefaults() SchedulerSettings {
	return SchedulerSettings{
		Workers:           max(s.Workers, 1),
		Paused:            s.Paused,
		DrainBudget:       positiveOr(s.DrainBudget, defaultDrainBudget),
		LeaseDuration:     positiveOr(s.LeaseDuration, defaultLeaseDuration),
		HeartbeatInterval: positiveOr(s.HeartbeatInterval, defaultHeartbeatInterval),
		PollInterval:      positiveOr(s.PollInterval, defaultPollInterval),
	}
}

func positiveOr(value, fallback time.Duration) time.Duration {
	if value > 0 {
		return value
	}
	return fallback
}

const fingerprintLookupUnverified = "unverified until the first successful lookup"

type upgradeRunner interface {
	ExecuteUpgrade(ctx context.Context, job core.AcquisitionJob) error
}

type VerifySkipCounter struct{ n atomic.Uint64 }

func (c *VerifySkipCounter) RecordVerifySkip(string) { c.n.Add(1) }

func (c *VerifySkipCounter) Count() uint64 { return c.n.Load() }

func logVerification(ctx context.Context, v core.Verification) {
	if !v.ToolsPresent() {
		slog.WarnContext(ctx, "acquisition.verification_degraded",
			"ffprobe", v.Ffprobe, "ffmpeg", v.Ffmpeg, "fpcalc", v.Fpcalc, "yt_dlp", v.YtDlp,
			"fingerprint_lookup", fingerprintLookupUnverified)
		return
	}
	slog.InfoContext(ctx, "acquisition.verification_armed",
		"fpcalc", v.Fpcalc, "fingerprint_lookup", fingerprintLookupUnverified)
}
