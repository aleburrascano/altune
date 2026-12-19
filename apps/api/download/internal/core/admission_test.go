package core_test

import (
	"altune/api/download/internal/core"
	"testing"
)

func TestScheduleOutcome_SaysWhatHappenedToTheRequest(t *testing.T) {
	for outcome, want := range map[core.ScheduleOutcome]string{
		core.ScheduleAccepted:     "acquisition is scheduled",
		core.ScheduleJobInFlight:  "another acquisition for this track is already running, try again later",
		core.ScheduleShuttingDown: "acquisition is shutting down, try again later",
		core.SchedulePaused:       "acquisition is paused, try again later",
		core.ScheduleTrackMissing: "the track was deleted, so there is nothing to acquire",
		0:                         "unknown schedule outcome",
	} {
		if got := outcome.String(); got != want {
			t.Errorf("outcome %d reads %q, want %q", int(outcome), got, want)
		}
	}
}
