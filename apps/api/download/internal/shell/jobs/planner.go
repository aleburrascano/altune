package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/ids"
	"altune/api/shared/logging"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

type UpgradeScheduler interface {
	ScheduleUpgrade(ctx context.Context, userId ids.UserId, trackId ids.TrackId) (core.ScheduleOutcome, error)
}

type ReplacementPlanner struct {
	store      ports.UpgradeStore
	scheduler  UpgradeScheduler
	settings   PlannerSettings
	upgradable []core.TrackStatus
}

type PlannerSettings struct {
	MaxQueued           int
	RetryAfter          time.Duration
	CheckUploads        bool
	LowBitrateFloorKbps int
}

var (
	ErrMaxQueuedBelowOne     = errors.New("an upgrade planner needs room for at least one queued job")
	ErrRetryAfterNotPositive = errors.New("an upgrade planner needs a positive wait before it tries a track again")
)

func (s PlannerSettings) validate() error {
	if s.MaxQueued < 1 {
		return fmt.Errorf("%w: got %d", ErrMaxQueuedBelowOne, s.MaxQueued)
	}
	if s.RetryAfter <= 0 {
		return fmt.Errorf("%w: got %s", ErrRetryAfterNotPositive, s.RetryAfter)
	}
	return nil
}

func NewReplacementPlanner(store ports.UpgradeStore, scheduler UpgradeScheduler, settings PlannerSettings) (*ReplacementPlanner, error) {
	if err := settings.validate(); err != nil {
		return nil, fmt.Errorf("NewReplacementPlanner: %w", err)
	}
	return &ReplacementPlanner{store: store, scheduler: scheduler, settings: settings}, nil
}

func (p *ReplacementPlanner) UpgradingFrom(rules ports.StatusRules) *ReplacementPlanner {
	p.upgradable = rules.Upgradable()
	return p
}

func (p *ReplacementPlanner) PlanNext(ctx context.Context) error {
	candidates, err := p.store.Candidates(ctx, core.UpgradeSelection{
		Limit:        1,
		Generation:   core.PipelineGeneration,
		RetryAfter:   p.settings.RetryAfter,
		MaxQueued:    p.settings.MaxQueued,
		CheckInPlace: p.settings.CheckUploads,

		LowBitrateFloorKbps: p.settings.LowBitrateFloorKbps,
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
	case core.ScheduleTrackMissing:
		slog.InfoContext(ctx, "acquisition.upgrade_skipped_track_missing", logging.KeyTrackID, candidate.TrackID.String())
		return nil
	case core.ScheduleShuttingDown:
	}
	return fmt.Errorf("schedule upgrade of track %s: %s", candidate.TrackID, outcome)
}

func PlanInterval(perHour int) time.Duration {
	return time.Hour / time.Duration(max(perHour, 1))
}
