package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"context"
	"math"
	"slices"
	"time"
)

const (
	maxElapsedMs  = 86400000
	maxBetterMs   = 100000000
	maxAttempts   = 1000
	maxSecondsVal = 100000
	maxSourceKbps = 10000
)

type UpgradeFacts struct {
	History           core.UpgradeHistory
	ReplacedBelow     bool
	ReplacedWrittenAt time.Time
}

type pipelineFacts struct {
	now       clock.Func
	floorKbps int
}

func (f pipelineFacts) writtenAt() time.Time {
	return f.now().UTC()
}

func (f pipelineFacts) eventsFor(ctx context.Context, ac *AcquisitionContext, evidence core.AcquisitionEvidence) []core.PipelineEvent {
	base := core.PipelineEvent{
		UserID:      ac.Job.UserID,
		TrackID:     ac.Job.TrackID,
		Subject:     string(ac.AudioRef),
		Correlation: logging.CorrelationIDFromContext(ctx),
		OccurredAt:  f.writtenAt(),
	}
	elapsed := clampMs(f.now().Sub(ac.StartedAt).Milliseconds(), maxElapsedMs)
	events := []core.PipelineEvent{
		with(base, core.PipelineGradeWritten, gradeFields(ac, evidence, elapsed)),
		with(base, core.PipelineLengthMeasured, lengthFields(ac, elapsed)),
		with(base, core.PipelineSourceFormatWritten, formatFields(ac.SourceFormat, elapsed)),
	}
	if ac.Selected != nil {
		events = append(events, with(base, core.PipelineVersionChecked, versionFields(ac, elapsed)))
	}
	journey := base
	journey.Correlation = core.UpgradeJourney(ac.Job.TrackID)
	if ac.Kind == core.JobKindAcquire && ac.SourceFormat.IsLowBitrate(f.floorKbps) {
		events = append(events, with(journey, core.PipelineTrackBelowFloor, core.PipelineFields{}))
	}
	if ac.Kind == core.JobKindUpgrade && ac.Upgrade != nil && !ac.SourceFormat.IsLowBitrate(f.floorKbps) {
		events = append(events, with(journey, core.PipelineUpgradeStored, f.upgradeFields(ac, elapsed)))
	}
	return events
}

func with(base core.PipelineEvent, name core.PipelineEventName, fields core.PipelineFields) core.PipelineEvent {
	base.Name = name
	base.Fields = fields
	return base
}

func clampMs(value, limit int64) int64 {
	return min(max(value, 0), limit)
}

func wholeSeconds(seconds float64) int64 {
	return min(int64(math.Round(seconds)), maxSecondsVal)
}

func gradeFields(ac *AcquisitionContext, evidence core.AcquisitionEvidence, elapsed int64) core.PipelineFields {
	fields := core.PipelineFields{}
	fields.Int("elapsed_ms", elapsed)
	if grade, ok := core.GradeWire(evidence.Grade); ok {
		fields.Word("grade", grade)
	}
	fingerprint := matching.FingerprintOf(ac.Verdict.Kind)
	fields.Word("fingerprint_result", fingerprintWire(fingerprint))
	fields.Word("source_kind", core.SourceKindWire(evidence.SourceKind))
	if stored := ac.StoredLength(); stored.Known() {
		fields.Int("measured_seconds", wholeSeconds(stored.Seconds()))
	}
	if target := ac.ExpectedLength(); target.Known() {
		fields.Int("target_seconds", wholeSeconds(target.Seconds()))
	}
	fields.Bool("verified", evidence.Grade.IsVerified())
	fields.Bool("contradicted", fingerprint == core.FingerprintContradicts)
	return fields
}

func fingerprintWire(result core.FingerprintResult) string {
	switch result {
	case core.FingerprintMatches, core.FingerprintApproximates:
		return "match"
	case core.FingerprintContradicts:
		return "mismatch"
	case core.FingerprintSilent, core.FingerprintUnsupported:
		return "unknown"
	}
	return "unknown"
}

func versionFields(ac *AcquisitionContext, elapsed int64) core.PipelineFields {
	veto, _ := matching.UnrequestedQualifiers(ac.Track.Title, ac.Track.Artist, ac.Selected.Title)
	fields := core.PipelineFields{}
	fields.Int("elapsed_ms", elapsed)
	fields.Word("title_label", core.TitleLabelWire(veto))
	versionOK := len(veto) == 0
	if matches, known := mbidMatchesFixedID(ac); known {
		fields.Bool("mbid_matches_fixed_id", matches)
		versionOK = versionOK && matches
	}
	fields.Bool("version_ok", versionOK)
	if stored, target := ac.StoredLength(), ac.ExpectedLength(); stored.Known() && target.Known() {
		fields.Int("measured_seconds_vs_target", wholeSeconds(math.Abs(stored.Seconds()-target.Seconds())))
	}
	return fields
}

func mbidMatchesFixedID(ac *AcquisitionContext) (matches, known bool) {
	if ac.Track.CatalogMBID == "" || len(ac.Verdict.Surviving) == 0 {
		return false, false
	}
	return slices.ContainsFunc(ac.Verdict.Surviving, func(r core.LinkedRecording) bool {
		return r.MBID == ac.Track.CatalogMBID
	}), true
}

func lengthFields(ac *AcquisitionContext, elapsed int64) core.PipelineFields {
	stored, target := ac.StoredLength(), ac.ExpectedLength()
	fields := core.PipelineFields{}
	fields.Int("elapsed_ms", elapsed)
	fields.Bool("target_known", target.Known())
	fields.Bool("length_agrees", core.LengthLoose.Agrees(target.Seconds(), stored.Seconds()))
	if target.Known() {
		fields.Int("target_seconds", wholeSeconds(target.Seconds()))
	}
	if stored.Known() {
		fields.Int("measured_seconds", wholeSeconds(stored.Seconds()))
	}
	if stored.Known() && target.Known() {
		slack := core.LengthLoose.Allowance(target.Seconds()) - math.Abs(stored.Seconds()-target.Seconds())
		fields.Int("margin_seconds", min(int64(math.Floor(math.Max(slack, 0))), maxSecondsVal))
	}
	return fields
}

func formatFields(format core.SourceFormat, elapsed int64) core.PipelineFields {
	fields := core.PipelineFields{}
	fields.Int("elapsed_ms", elapsed)
	if format.Kbps > 0 {
		fields.Int("source_kbps", min(int64(format.Kbps), maxSourceKbps))
	}
	if format.Codec != "" {
		fields.Word("source_codec", core.CodecWire(format.Codec))
	}
	fields.Bool("muxed_fallback", format.IsMuxedFallback())
	return fields
}

func (f pipelineFacts) upgradeFields(ac *AcquisitionContext, elapsed int64) core.PipelineFields {
	fields := core.PipelineFields{}
	fields.Int("elapsed_ms", elapsed)
	if ac.Upgrade.ReplacedBelow && !ac.Upgrade.ReplacedWrittenAt.IsZero() {
		fields.Int("better_ms", clampMs(f.now().Sub(ac.Upgrade.ReplacedWrittenAt).Milliseconds(), maxBetterMs))
	}
	fields.Int("upgrade_attempts", min(int64(ac.Upgrade.History.Tries)+1, maxAttempts))
	fields.Word("cooldown_reason", ac.Upgrade.History.CooldownReason())
	return fields
}
