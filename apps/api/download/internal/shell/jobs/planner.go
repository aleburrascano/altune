package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"fmt"
	"log/slog"
	"time"
)

type UpgradeScheduler interface {
	ScheduleUpgrade(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error)
}

type ReplacementPlanner struct {
	store        ports.UpgradeStore
	scheduler    UpgradeScheduler
	maxQueued    int
	retryAfter   time.Duration
	checkUploads bool
	lowBitrate   int
	upgradable   []core.TrackStatus
}

func NewReplacementPlanner(store ports.UpgradeStore, scheduler UpgradeScheduler, maxQueued int, retryAfter time.Duration) *ReplacementPlanner {
	return &ReplacementPlanner{store: store, scheduler: scheduler, maxQueued: maxQueued, retryAfter: retryAfter}
}

func (p *ReplacementPlanner) CheckingUploads() *ReplacementPlanner {
	p.checkUploads = true
	return p
}

func (p *ReplacementPlanner) UpgradingFrom(rules ports.StatusRules) *ReplacementPlanner {
	p.upgradable = rules.Upgradable()
	return p
}

func (p *ReplacementPlanner) RescuingLowBitrate(floorKbps int) *ReplacementPlanner {
	p.lowBitrate = floorKbps
	return p
}

func (p *ReplacementPlanner) PlanNext(ctx context.Context) error {
	candidates, err := p.store.Candidates(ctx, core.UpgradeSelection{
		Limit:        1,
		Generation:   core.PipelineGeneration,
		RetryAfter:   p.retryAfter,
		MaxQueued:    p.maxQueued,
		CheckInPlace: p.checkUploads,

		LowBitrateFloorKbps: p.lowBitrate,
		Upgradable:          p.upgradable,
	})
	if err != nil {
		return fmt.Errorf("pick tracks to upgrade: %w", err)
	}
	for _, candidate := range candidates {
		if err := p.schedule(ctx, candidate); err != nil {
			return err
		}
	}
	return nil
}

func (p *ReplacementPlanner) schedule(ctx context.Context, candidate core.UpgradeCandidate) error {
	outcome, err := p.scheduler.ScheduleUpgrade(ctx, candidate.UserID, candidate.TrackID)
	if err != nil {
		return fmt.Errorf("schedule upgrade of track %s: %w", candidate.TrackID, err)
	}
	switch outcome {
	case core.ScheduleAccepted:
		slog.InfoContext(ctx, "acquisition.upgrade_scheduled",
			logging.KeyTrackID, candidate.TrackID.String(), "grade", candidate.Grade)
		return nil
	case core.SchedulePaused:
		slog.InfoContext(ctx, "acquisition.upgrade_planning_paused")
		return nil
	case core.ScheduleJobInFlight:
		slog.InfoContext(ctx, "acquisition.upgrade_skipped_job_in_flight", logging.KeyTrackID, candidate.TrackID.String())
		return nil
	case core.ScheduleShuttingDown:
	}
	return fmt.Errorf("schedule upgrade of track %s: %s", candidate.TrackID, outcome)
}

func PlanInterval(perHour int) time.Duration {
	return time.Hour / time.Duration(max(perHour, 1))
}
