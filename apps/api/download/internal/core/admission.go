package core

import (
	"altune/api/shared/ids"
	"time"
)

type ScheduleOutcome int

const (
	ScheduleAccepted ScheduleOutcome = iota + 1
	ScheduleJobInFlight
	ScheduleShuttingDown
	SchedulePaused
	ScheduleTrackMissing
)

func (o ScheduleOutcome) String() string {
	switch o {
	case ScheduleAccepted:
		return "acquisition is scheduled"
	case ScheduleJobInFlight:
		return "another acquisition for this track is already running, try again later"
	case ScheduleShuttingDown:
		return "acquisition is shutting down, try again later"
	case SchedulePaused:
		return "acquisition is paused, try again later"
	case ScheduleTrackMissing:
		return "the track was deleted, so there is nothing to acquire"
	}
	return "unknown schedule outcome"
}

type BatchSchedule struct {
	Outcome ScheduleOutcome
	Refused map[ids.TrackId]ScheduleOutcome
	Failed  map[ids.TrackId]error
}

type AdmissionOutcome int

const (
	AdmissionGranted AdmissionOutcome = iota + 1
	AdmissionTrackNotFailed
	AdmissionTrackHasNoAudio
	AdmissionCoolingDown
	AdmissionJobInFlight
	AdmissionShuttingDown
	AdmissionPaused
	AdmissionTrackMissing
)

type Admission struct {
	Outcome    AdmissionOutcome
	RetryAfter time.Duration
}
