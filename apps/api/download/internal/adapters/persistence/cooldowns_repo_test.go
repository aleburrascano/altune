package persistence_test

import (
	"altune/api/download/internal/core"
	"altune/api/shared/ids"
	"testing"
)

func failedTrack(_ *testing.T) *core.TrackSnapshot {
	return &core.TrackSnapshot{
		ID:     ids.NewTrackId(),
		UserId: ids.NewUserId(ids.Real()),
		Title:  "Blinding Lights",
		Artist: "The Weeknd",
		Album:  "After Hours",
		Status: core.TrackFailed,
	}
}
