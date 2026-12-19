package core

import (
	"altune/api/shared/correlation"
	"altune/api/shared/ids"
	"time"
)

type JobKind string

const (
	JobKindAcquire JobKind = "acquire"
	JobKindReplace JobKind = "replace"
	JobKindUpgrade JobKind = "upgrade"
)

type Job struct {
	TrackID     ids.TrackId
	UserID      ids.UserId
	Kind        JobKind
	Run         int
	ClaimNumber ClaimNumber
	Waited      time.Duration

	CorrelationID correlation.ID
}

type JobRecord struct {
	TrackID        ids.TrackId
	Title          string
	Artist         string
	Album          string
	SourceURL      string
	ResolvedSource string
	State          JobState
	Stage          string
	ScheduledAt    time.Time
	ElapsedMs      int64
	Reason         string
	Provenance     string
	Kind           JobKind
	Run            int
	StageMs        map[string]int64
	Source         SourceFormat
	Stored         StoredFile

	Confidence      float64
	SourceKey       SourceKey
	TargetSeconds   float64
	MeasuredSeconds float64
}

type JobState string

const (
	JobQueued    JobState = "queued"
	JobRunning   JobState = "running"
	JobSucceeded JobState = "succeeded"
	JobFailed    JobState = "failed"
	JobCancelled JobState = "cancelled"
	JobRetrying  JobState = "retrying"
	JobKept      JobState = "kept"
)
