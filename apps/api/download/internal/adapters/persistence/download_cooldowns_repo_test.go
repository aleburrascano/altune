package persistence_test

import (
	"altune/api/download/internal/domain"
	"altune/api/shared/ids"
	"testing"
)

func failedTrack(_ *testing.T) *domain.TrackSnapshot {
	return &domain.TrackSnapshot{
		ID:     ids.NewTrackId(),
		UserId: ids.NewUserId(ids.Real()),
		Title:  "Blinding Lights",
		Artist: "The Weeknd",
		Album:  "After Hours",
		Status: domain.TrackFailed,
	}
}
