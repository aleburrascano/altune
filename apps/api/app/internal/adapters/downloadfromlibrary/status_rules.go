package downloadfromlibrary

import (
	"altune/api/download"
	"altune/api/library"
	"fmt"
)

var _ download.StatusRules = Rules{}

type Rules struct{}

func (Rules) Next(from download.TrackStatus, event download.TrackEvent) (download.TrackStatus, error) {
	next, err := library.Transition(from, event)
	if err != nil {
		return from, fmt.Errorf("next status: %w", err)
	}
	return next, nil
}

func (Rules) Claimable() []download.TrackStatus { return library.ClaimableStatuses() }

func (Rules) Retryable() []download.TrackStatus { return library.RetryableStatuses() }

func (Rules) Upgradable() []download.TrackStatus { return library.UpgradableStatuses() }
