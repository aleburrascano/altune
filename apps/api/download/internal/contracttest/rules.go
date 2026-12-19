package contracttest

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/music"
	"fmt"
)

type Rules struct{}

var _ ports.StatusRules = Rules{}

func (Rules) Next(from core.TrackStatus, event core.TrackEvent) (core.TrackStatus, error) {
	next, err := music.Transition(from, event)
	if err != nil {
		return from, fmt.Errorf("next status: %w", err)
	}
	return next, nil
}

func (Rules) Claimable() []core.TrackStatus { return music.ClaimableStatuses() }

func (Rules) Retryable() []core.TrackStatus { return music.RetryableStatuses() }

func (Rules) Upgradable() []core.TrackStatus { return music.UpgradableStatuses() }
