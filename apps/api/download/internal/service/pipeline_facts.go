package service

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"log/slog"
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
	History           domain.UpgradeHistory
	ReplacedBelow     bool
	ReplacedWrittenAt time.Time
}

type pipelineFacts struct {
	recorder  ports.PipelineEventRecorder
	now       clock.Func
	floorKbps int
}

type discardPipelineEvents struct{}

func (discardPipelineEvents) Record(context.Context, domain.PipelineEvent) error { return nil }

func discardingFacts() pipelineFacts {
	return pipelineFacts{recorder: discardPipelineEvents{}, now: clock.Now}
}

func (f pipelineFacts) writtenAt() time.Time {
	return f.now().UTC()
}

func (f pipelineFacts) recordSaved(ctx context.Context, ac *AcquisitionContext, evidence domain.AcquisitionEvidence) {
	events := f.eventsFor(ctx, ac, evidence)
	recordCtx, cancel := settleContext(ctx)
	defer cancel()
	for _, event := range events {
		if err := f.recorder.Record(recordCtx, event); err != nil {
			slog.WarnContext(ctx, "acquisition.pipeline_event_unrecorded",
				logging.KeyTrackID, event.TrackID.String(), "event", string(event.Name), logging.KeyError, redact.LogError(err))
		}
	}
}

func (f pipelineFacts) eventsFor(ctx context.Context, ac *AcquisitionContext, evidence domain.AcquisitionEvidence) []domain.PipelineEvent {
	base := domain.PipelineEvent{
		UserID:      ac.Job.UserID,
		TrackID:     ac.Job.TrackID,
		Subject:     ac.AudioRef,
		Correlation: logging.CorrelationIDFromContext(ctx),
	}
	elapsed := clampMs(f.now().Sub(ac.StartedAt).Milliseconds(), maxElapsedMs)
	events := []domain.PipelineEvent{
		with(base, domain.PipelineGradeWritten, gradeFields(ac, evidence, elapsed)),
		with(base, domain.PipelineLengthMeasured, lengthFields(ac, elapsed)),
		with(base, domain.PipelineSourceFormatWritten, formatFields(ac.SourceFormat, elapsed)),
	}
	if ac.Selected != nil {
		events = append(events, with(base, domain.PipelineVersionChecked, versionFields(ac, elapsed)))
	}
	journey := base
	journey.Correlation = domain.UpgradeJourney(ac.Job.TrackID)
	if ac.Kind == domain.JobKindAcquire && ac.SourceFormat.IsLowBitrate(f.floorKbps) {
		events = append(events, with(journey, domain.PipelineTrackBelowFloor, domain.PipelineFields{}))
	}
	if ac.Kind == domain.JobKindUpgrade && ac.Upgrade != nil && !ac.SourceFormat.IsLowBitrate(f.floorKbps) {
		events = append(events, with(journey, domain.PipelineUpgradeStored, f.upgradeFields(ac, elapsed)))
	}
	return events
}

func with(base domain.PipelineEvent, name domain.PipelineEventName, fields domain.PipelineFields) domain.PipelineEvent {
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

func gradeFields(ac *AcquisitionContext, evidence domain.AcquisitionEvidence, elapsed int64) domain.PipelineFields {
	fields := domain.PipelineFields{}
	fields.Int("elapsed_ms", elapsed)
	if grade, ok := domain.GradeWire(evidence.Grade); ok {
		fields.Word("grade", grade)
	}
	fingerprint := FingerprintOf(ac.Verdict.Kind)
	fields.Word("fingerprint_result", fingerprintWire(fingerprint))
	fields.Word("source_kind", domain.SourceKindWire(evidence.SourceKind))
	if stored := ac.StoredLength(); stored.Known() {
		fields.Int("measured_seconds", wholeSeconds(stored.Seconds()))
	}
	if target := ac.ExpectedLength(); target.Known() {
		fields.Int("target_seconds", wholeSeconds(target.Seconds()))
	}
	fields.Bool("verified", evidence.Grade.IsVerified())
	fields.Bool("contradicted", fingerprint == domain.FingerprintContradicts)
	return fields
}

func fingerprintWire(result domain.FingerprintResult) string {
	switch result {
	case domain.FingerprintMatches, domain.FingerprintApproximates:
		return "match"
	case domain.FingerprintContradicts:
		return "mismatch"
	case domain.FingerprintSilent, domain.FingerprintUnsupported:
		return "unknown"
	}
	return "unknown"
}

func versionFields(ac *AcquisitionContext, elapsed int64) domain.PipelineFields {
	veto, _ := UnrequestedQualifiers(ac.Track.Title, ac.Track.Artist, ac.Selected.Title)
	fields := domain.PipelineFields{}
	fields.Int("elapsed_ms", elapsed)
	fields.Word("title_label", domain.TitleLabelWire(veto))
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
	return slices.ContainsFunc(ac.Verdict.Surviving, func(r domain.LinkedRecording) bool {
		return r.MBID == ac.Track.CatalogMBID
	}), true
}

func lengthFields(ac *AcquisitionContext, elapsed int64) domain.PipelineFields {
	stored, target := ac.StoredLength(), ac.ExpectedLength()
	fields := domain.PipelineFields{}
	fields.Int("elapsed_ms", elapsed)
	fields.Bool("target_known", target.Known())
	fields.Bool("length_agrees", domain.LengthLoose.Agrees(target.Seconds(), stored.Seconds()))
	if target.Known() {
		fields.Int("target_seconds", wholeSeconds(target.Seconds()))
	}
	if stored.Known() {
		fields.Int("measured_seconds", wholeSeconds(stored.Seconds()))
	}
	if stored.Known() && target.Known() {
		slack := domain.LengthLoose.Allowance(target.Seconds()) - math.Abs(stored.Seconds()-target.Seconds())
		fields.Int("margin_seconds", min(int64(math.Floor(math.Max(slack, 0))), maxSecondsVal))
	}
	return fields
}

func formatFields(format domain.SourceFormat, elapsed int64) domain.PipelineFields {
	fields := domain.PipelineFields{}
	fields.Int("elapsed_ms", elapsed)
	if format.Kbps > 0 {
		fields.Int("source_kbps", min(int64(format.Kbps), maxSourceKbps))
	}
	if format.Codec != "" {
		fields.Word("source_codec", domain.CodecWire(format.Codec))
	}
	fields.Bool("muxed_fallback", format.IsMuxedFallback())
	return fields
}

func (f pipelineFacts) upgradeFields(ac *AcquisitionContext, elapsed int64) domain.PipelineFields {
	fields := domain.PipelineFields{}
	fields.Int("elapsed_ms", elapsed)
	if ac.Upgrade.ReplacedBelow && !ac.Upgrade.ReplacedWrittenAt.IsZero() {
		fields.Int("better_ms", clampMs(f.now().Sub(ac.Upgrade.ReplacedWrittenAt).Milliseconds(), maxBetterMs))
	}
	fields.Int("upgrade_attempts", min(int64(ac.Upgrade.History.Tries)+1, maxAttempts))
	fields.Word("cooldown_reason", ac.Upgrade.History.CooldownReason())
	return fields
}
