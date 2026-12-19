package matching

import (
	"altune/api/download/internal/core"
	"math"
)

const (
	DefaultConfidenceFloor = 0.5
	confidenceScale        = 100

	hardConfidence      = 0.95
	softConfidence      = 0.85
	lowScoreCutoff      = 0.92
	lowScorePenalty     = 0.10
	unknownBase         = 0.2
	unknownCap          = 0.8
	trustedChannelBonus = 0.3
	tightDurationBonus  = 0.2
	looseDurationBonus  = 0.1
	resolvedBonus       = 0.1
	qualifierPenalty    = 0.2
)

func ScoreConfidence(e core.AcquisitionEvidence, trackSeconds float64) float64 {
	switch StoredVerdict(e.Verdict) {
	case VerdictHard:
		return fingerprintConfidence(hardConfidence, e.FingerprintScore)
	case VerdictSoft:
		return fingerprintConfidence(softConfidence, e.FingerprintScore)
	case VerdictOtherVersion, VerdictDifferentSong, VerdictUnknown, VerdictContradicted:
		return unknownConfidence(e, trackSeconds)
	}
	return unknownConfidence(e, trackSeconds)
}

func fingerprintConfidence(base, score float64) float64 {
	if score > 0 && score < lowScoreCutoff {
		return math.Max(base-lowScorePenalty, unknownCap)
	}
	return base
}

func unknownConfidence(e core.AcquisitionEvidence, trackSeconds float64) float64 {
	total := unknownBase + channelBonus(e.Channel) + durationBonus(e.DurationDeltaSeconds, trackSeconds)
	if e.Resolved {
		total += resolvedBonus
	}
	if len(e.Qualifiers) > 0 {
		total -= qualifierPenalty
	}
	return math.Round(total*confidenceScale) / confidenceScale
}

func channelBonus(class string) float64 {
	if class == ChannelOfficial || class == ChannelArtist {
		return trustedChannelBonus
	}
	return 0
}

func durationBonus(delta *float64, trackSeconds float64) float64 {
	if delta == nil {
		return 0
	}
	off := math.Abs(*delta)
	switch {
	case off <= core.LengthTight.Allowance(trackSeconds):
		return tightDurationBonus
	case off <= core.LengthLoose.Allowance(trackSeconds):
		return looseDurationBonus
	default:
		return 0
	}
}

func SourceKindOf(c core.AudioCandidate, channelClass string) core.SourceKind {
	switch c.Kind {
	case core.KindOfficialAudio:
		return core.OfficialAudio
	case core.KindPinnedVideo:
		return officialVideoKind(c)
	case core.KindUpload:
		return uploadSourceKind(channelClass)
	case core.KindCatalogPin:
		return core.FanUpload
	}
	return core.FanUpload
}

func officialVideoKind(c core.AudioCandidate) core.SourceKind {
	if c.ObservedOfficialVideo {
		return core.OfficialVideo
	}
	return core.FanUpload
}

func uploadSourceKind(channelClass string) core.SourceKind {
	if channelClass == ChannelOfficial || channelClass == ChannelArtist {
		return core.LabelUpload
	}
	return core.FanUpload
}

func FingerprintOf(verdict StoredVerdict) core.FingerprintResult {
	switch verdict {
	case VerdictHard:
		return core.FingerprintMatches
	case VerdictSoft:
		return core.FingerprintApproximates
	case VerdictOtherVersion, VerdictContradicted:
		return core.FingerprintContradicts
	case VerdictDifferentSong:
		return core.FingerprintUnsupported
	case VerdictUnknown:
		return core.FingerprintSilent
	}
	return core.FingerprintSilent
}
