package downloadfromlibrary

import (
	"altune/go-api/internal/download"
	"altune/go-api/internal/library"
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

func (l *LibraryTracks) Next(from download.TrackStatus, event download.TrackEvent) (download.TrackStatus, error) {
	return Rules{}.Next(from, event)
}

func (l *LibraryTracks) Claimable() []download.TrackStatus { return Rules{}.Claimable() }

func (l *LibraryTracks) Retryable() []download.TrackStatus { return Rules{}.Retryable() }

func (l *LibraryTracks) Upgradable() []download.TrackStatus { return Rules{}.Upgradable() }
