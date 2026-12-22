package attempts

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"altune/api/shared/music"
)

type MeasuredFile struct {
	TrackTitle  string
	TrackArtist string
	Candidate   core.AudioCandidate
	Verdict     matching.AudioVerdict
	Expected    music.TrackLength
	Probed      music.TrackLength
}

func EvidenceOf(file MeasuredFile) core.AcquisitionEvidence {
	_, qualifiers := matching.UnrequestedQualifiers(file.TrackTitle, file.TrackArtist, file.Candidate.Title)
	return core.AcquisitionEvidence{
		Verdict:              string(file.Verdict.Kind),
		FingerprintScore:     file.Verdict.Score,
		DurationDeltaSeconds: lengthDelta(file.Expected, file.Probed),
		Channel:              matching.ChannelClassOf(file.TrackArtist, file.Candidate),
		Qualifiers:           qualifiers,
		Resolved:             file.Candidate.IsResolved(),
		SourceTitle:          file.Candidate.Title,
	}
}

func lengthDelta(expected, probed music.TrackLength) *float64 {
	if !probed.Known() || !expected.Known() {
		return nil
	}
	delta := probed.Seconds() - expected.Seconds()
	return &delta
}
