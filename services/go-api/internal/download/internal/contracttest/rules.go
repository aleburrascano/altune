package contracttest

import (
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/ports"
	"altune/go-api/internal/shared/music"
	"fmt"
)

type Rules struct{}

var _ ports.StatusRules = Rules{}

func (Rules) Next(from domain.TrackStatus, event domain.TrackEvent) (domain.TrackStatus, error) {
	next, err := music.Transition(from, event)
	if err != nil {
		return from, fmt.Errorf("next status: %w", err)
	}
	return next, nil
}

func (Rules) Claimable() []domain.TrackStatus { return music.ClaimableStatuses() }

func (Rules) Retryable() []domain.TrackStatus { return music.RetryableStatuses() }

func (Rules) Upgradable() []domain.TrackStatus { return music.UpgradableStatuses() }
