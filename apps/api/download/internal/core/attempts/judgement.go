package attempts

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"altune/api/shared/music"
	"fmt"
)

const (
	OtherVersionLengthUnknown = "other version, length unknown"
	OtherVersionOffLengthFmt  = "other version %.0fs off the expected length"
)

type Status int

const (
	Refused Status = iota
	Held
	Accepted
)

type FetchedFile struct {
	Evidence core.AcquisitionEvidence
	Expected music.TrackLength
	Probed   music.TrackLength
}

type Standing struct {
	Confidence   float64
	OtherVersion bool
}

type Judgement struct {
	Status   Status
	Standing Standing
	Refusal  string
}

func Judge(file FetchedFile) Judgement {
	standing := Standing{
		Confidence:   matching.ScoreConfidence(file.Evidence, file.Expected.Seconds()),
		OtherVersion: len(file.Evidence.Qualifiers) > 0,
	}
	switch {
	case standing.OtherVersion && !file.Expected.SameRecording(file.Probed):
		return Judgement{Status: Refused, Standing: standing, Refusal: otherVersionLengthReason(file.Evidence)}
	case standing.OtherVersion || matching.StoredVerdict(file.Evidence.Verdict) == matching.VerdictUnknown:
		return Judgement{Status: Held, Standing: standing}
	default:
		return Judgement{Status: Accepted, Standing: standing}
	}
}

func (s Standing) Beats(other Standing) bool {
	if s.OtherVersion != other.OtherVersion {
		return !s.OtherVersion
	}
	return s.Confidence > other.Confidence
}

func (s Standing) Clears(floor float64) bool {
	return !(s.Confidence < floor)
}

func otherVersionLengthReason(evidence core.AcquisitionEvidence) string {
	if evidence.DurationDeltaSeconds == nil {
		return OtherVersionLengthUnknown
	}
	return fmt.Sprintf(OtherVersionOffLengthFmt, *evidence.DurationDeltaSeconds)
}
