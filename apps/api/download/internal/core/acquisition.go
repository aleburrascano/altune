package core

import (
	"altune/api/shared/ids"
	"context"
	"errors"
	"math"
	"slices"
	"time"
)

type ProofSource string

const (
	ProofCatalog         ProofSource = "catalog"
	ProofPinnedRecording ProofSource = "pinned_recording"
	ProofFingerprint     ProofSource = "fingerprint"
	ProofUnproven        ProofSource = "unproven"
)

type AcquisitionEvidence struct {
	Verdict              string
	FingerprintScore     float64
	DurationDeltaSeconds *float64
	Channel              string
	Qualifiers           []string
	Resolved             bool
	SourceTitle          string
	ISRCSource           ProofSource
	SourceKind           SourceKind
	PipelineGeneration   int
	Grade                Grade
	SourceFormatID       SourceFormatID
	SourceKbps           int
	CompletedAt          time.Time
}

func (e AcquisitionEvidence) Storable() bool {
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	return finite(e.FingerprintScore) && (e.DurationDeltaSeconds == nil || finite(*e.DurationDeltaSeconds))
}

func (e AcquisitionEvidence) Clone() AcquisitionEvidence {
	e.Qualifiers = slices.Clone(e.Qualifiers)
	if e.DurationDeltaSeconds != nil {
		delta := *e.DurationDeltaSeconds
		e.DurationDeltaSeconds = &delta
	}
	return e
}

type StoredEvidence struct {
	Acquisition AcquisitionEvidence
	Upgrade     UpgradeProgress
}

func (e StoredEvidence) InPlace() InPlaceEvidence {
	return InPlaceEvidence{
		Grade:             e.Acquisition.Grade,
		SourceKind:        e.Acquisition.SourceKind,
		InPlaceGeneration: e.Upgrade.InPlaceGeneration,
		SourceFormatID:    e.Acquisition.SourceFormatID,
		SourceKbps:        e.Acquisition.SourceKbps,
	}
}

type InPlaceEvidence struct {
	Grade             Grade
	SourceKind        SourceKind
	InPlaceGeneration int
	SourceFormatID    SourceFormatID
	SourceKbps        int
}

func (e InPlaceEvidence) Format() SourceFormat {
	return SourceFormat{ID: e.SourceFormatID, Kbps: e.SourceKbps}
}

type JobReporter interface {
	Meta(title, artist, album string)
	Stage(ctx context.Context, name string)
	Source(url string)
	Provenance(value string)
	Timing(stage string, d time.Duration)
	Fetched(format SourceFormat)
	Stored(file StoredFile)
	Decided(decision SourceDecision)
}

type SourceDecision struct {
	Confidence      float64
	SourceKey       SourceKey
	TargetSeconds   float64
	MeasuredSeconds float64
}

type AcquisitionJob struct {
	UserID  ids.UserId
	TrackID ids.TrackId

	Attempt        int
	Claim          ClaimNumber
	SchedulerOwned bool

	Reporter    JobReporter
	CommitCheck func(ctx context.Context) error
}

type quietReporter struct{}

func (quietReporter) Meta(_, _, _ string) {}

func (quietReporter) Stage(_ context.Context, _ string) {}

func (quietReporter) Source(_ string) {}

func (quietReporter) Provenance(_ string) {}

func (quietReporter) Timing(_ string, _ time.Duration) {}

func (quietReporter) Fetched(_ SourceFormat) {}

func (quietReporter) Stored(_ StoredFile) {}

func (quietReporter) Decided(SourceDecision) {}

func (j AcquisitionJob) Progress() JobReporter {
	if j.Reporter == nil {
		return quietReporter{}
	}
	return j.Reporter
}

func (j AcquisitionJob) VerifyCommit(ctx context.Context) error {
	if j.CommitCheck == nil {
		return nil
	}
	return j.CommitCheck(ctx)
}

func (j AcquisitionJob) TrackClaim() TrackClaim {
	claim := TrackClaim{TrackID: j.TrackID, UserID: j.UserID, Number: j.Claim}
	if claim.Number == 0 && !j.SchedulerOwned {
		claim.Number = NoClaim
	}
	return claim
}

func (j AcquisitionJob) CancelledByScheduler(ctx context.Context) bool {
	return j.SchedulerOwned && ctx.Err() != nil
}

func (j AcquisitionJob) HandedOverByScheduler(ctx context.Context) bool {
	return j.SchedulerOwned && errors.Is(ctx.Err(), context.Canceled)
}

type AcquisitionOutcome struct {
	TrackID         ids.TrackId
	Outcome         JobState
	Reason          string
	ElapsedMs       int64
	StageMs         map[string]int64
	SourceHost      string
	Source          SourceFormat
	Stored          StoredFile
	Kind            JobKind
	Run             int
	Provenance      string
	Confidence      float64
	SourceKey       SourceKey
	TargetSeconds   float64
	MeasuredSeconds float64
}
