package service

import (
	"altune/go-api/internal/download/internal/domain"
	"context"
	"log/slog"
	"sync/atomic"
	"time"
)

type SchedulerSettings struct {
	Paused            bool
	DrainBudget       time.Duration
	LeaseDuration     time.Duration
	HeartbeatInterval time.Duration
	PollInterval      time.Duration
}

type schedulerTimings struct {
	drainBudget       time.Duration
	leaseDuration     time.Duration
	heartbeatInterval time.Duration
	pollInterval      time.Duration
}

func schedulerTimingsOf(settings SchedulerSettings) schedulerTimings {
	return schedulerTimings{
		drainBudget:       positiveOr(settings.DrainBudget, defaultDrainBudget),
		leaseDuration:     positiveOr(settings.LeaseDuration, defaultLeaseDuration),
		heartbeatInterval: positiveOr(settings.HeartbeatInterval, defaultHeartbeatInterval),
		pollInterval:      positiveOr(settings.PollInterval, defaultPollInterval),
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
	ExecuteUpgrade(ctx context.Context, job domain.AcquisitionJob) error
}

type VerifySkipCounter struct{ n atomic.Uint64 }

func (c *VerifySkipCounter) RecordVerifySkip(string) { c.n.Add(1) }

func (c *VerifySkipCounter) Count() uint64 { return c.n.Load() }

func logVerification(ctx context.Context, v domain.Verification) {
	if !v.ToolsPresent() {
		slog.WarnContext(ctx, "acquisition.verification_degraded",
			"ffprobe", v.Ffprobe, "ffmpeg", v.Ffmpeg, "fpcalc", v.Fpcalc, "yt_dlp", v.YtDlp,
			"fingerprint_lookup", fingerprintLookupUnverified)
		return
	}
	slog.InfoContext(ctx, "acquisition.verification_armed",
		"fpcalc", v.Fpcalc, "fingerprint_lookup", fingerprintLookupUnverified)
}
