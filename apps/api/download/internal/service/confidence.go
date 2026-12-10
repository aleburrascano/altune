package service

import (
	"altune/api/download/internal/domain"
	"math"
)

const (
	defaultConfidenceFloor = 0.5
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

func ScoreConfidence(e domain.AcquisitionEvidence, trackSeconds float64) float64 {
	switch VerdictKind(e.Verdict) {
	case VerdictHard:
		return fingerprintConfidence(hardConfidence, e.AcoustIDScore)
	case VerdictSoft:
		return fingerprintConfidence(softConfidence, e.AcoustIDScore)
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

func unknownConfidence(e domain.AcquisitionEvidence, trackSeconds float64) float64 {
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
	if class == ChannelTopic || class == ChannelArtist {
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
	case off <= domain.LengthTight.Allowance(trackSeconds):
		return tightDurationBonus
	case off <= domain.LengthLoose.Allowance(trackSeconds):
		return looseDurationBonus
	default:
		return 0
	}
}

func SourceKindOf(c domain.AudioCandidate, channelClass string) domain.SourceKind {
	switch c.Kind {
	case domain.KindArtTrack:
		return domain.ArtTrack
	case domain.KindPinnedVideo:
		return officialVideoKind(c)
	case domain.KindUpload:
		return uploadSourceKind(channelClass)
	case domain.KindCatalogPin:
		return domain.FanUpload
	}
	return domain.FanUpload
}

func officialVideoKind(c domain.AudioCandidate) domain.SourceKind {
	if c.ObservedOMV {
		return domain.OfficialVideo
	}
	return domain.FanUpload
}

func UploaderSourceKind(trackArtist, channel string) domain.SourceKind {
	return uploadSourceKind(UploaderOf(trackArtist, domain.AudioCandidate{Channel: channel, Kind: domain.KindUpload}))
}

func uploadSourceKind(channelClass string) domain.SourceKind {
	if channelClass == ChannelTopic || channelClass == ChannelArtist {
		return domain.LabelUpload
	}
	return domain.FanUpload
}

func FingerprintOf(verdict VerdictKind) domain.FingerprintResult {
	switch verdict {
	case VerdictHard:
		return domain.FingerprintMatches
	case VerdictSoft:
		return domain.FingerprintApproximates
	case VerdictOtherVersion, VerdictContradicted:
		return domain.FingerprintContradicts
	case VerdictDifferentSong:
		return domain.FingerprintUnsupported
	case VerdictUnknown:
		return domain.FingerprintSilent
	}
	return domain.FingerprintSilent
}
