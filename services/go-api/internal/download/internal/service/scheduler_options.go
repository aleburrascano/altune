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

func (s *BackgroundAcquisitionScheduler) applySettings(settings SchedulerSettings) {
	s.gate.paused.Store(settings.Paused)
	if settings.DrainBudget > 0 {
		s.drainBudget = settings.DrainBudget
	}
	if settings.LeaseDuration > 0 {
		s.leaseDuration = settings.LeaseDuration
	}
	if settings.HeartbeatInterval > 0 {
		s.heartbeatInterval = settings.HeartbeatInterval
	}
	if settings.PollInterval > 0 {
		s.pollInterval = settings.PollInterval
	}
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
