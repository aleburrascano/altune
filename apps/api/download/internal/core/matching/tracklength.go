package matching

import (
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"fmt"
)

type LengthPolicy struct {
	saved    music.TrackLength
	resolved music.TrackLength
}

func NewLengthPolicy(saved, resolved music.TrackLength) LengthPolicy {
	return LengthPolicy{saved: saved, resolved: resolved}
}

func DoubtedLengthPolicy(saved music.TrackLength) LengthPolicy {
	return LengthPolicy{saved: saved}
}

func (p LengthPolicy) Resolved() music.TrackLength {
	return p.resolved
}

func (p LengthPolicy) Expected() music.TrackLength {
	if p.saved.Known() {
		return p.saved
	}
	return p.resolved
}

func (p LengthPolicy) Corroborated() bool {
	return p.saved.SameRecording(p.resolved)
}

func (p LengthPolicy) Plausible(candidate core.AudioCandidate) bool {
	if !candidate.Duration.Known() {
		return true
	}
	if candidate.IsResolved() {
		return !p.Expected().Known() || p.accepts(candidate.Duration)
	}
	return !p.saved.Known() || p.accepts(candidate.Duration)
}

type FileJudge struct {
	policy    LengthPolicy
	candidate core.AudioCandidate
}

func (p LengthPolicy) FileJudge(candidate core.AudioCandidate) (FileJudge, bool) {
	if !ownLength(candidate) && !p.Expected().Known() {
		return FileJudge{}, false
	}
	return FileJudge{policy: p, candidate: candidate}, true
}

type FileLength struct {
	Probed      music.TrackLength
	HeldAgainst music.TrackLength
	Fits        bool
}

func (f FileLength) Reason() string {
	return fmt.Sprintf("duration %.0fs vs expected %.0fs", f.Probed.Seconds(), f.HeldAgainst.Seconds())
}

func (j FileJudge) Judge(actual music.TrackLength) FileLength {
	p, candidate := j.policy, j.candidate
	if !ownLength(candidate) {
		return FileLength{Probed: actual, HeldAgainst: p.Expected(), Fits: p.accepts(actual)}
	}
	if !candidate.Duration.SameRecording(actual) {
		return FileLength{Probed: actual, HeldAgainst: candidate.Duration}
	}
	return FileLength{Probed: actual, HeldAgainst: p.Expected(), Fits: !p.Expected().Known() || p.accepts(actual)}
}

func ownLength(candidate core.AudioCandidate) bool {
	return candidate.IsResolved() && candidate.Duration.Known()
}

func sameRecordingSeconds(expectedSeconds, actualSeconds float64) bool {
	return music.KnownTrackLength(expectedSeconds).SameRecording(music.KnownTrackLength(actualSeconds))
}

func (p LengthPolicy) accepts(actual music.TrackLength) bool {
	if p.Corroborated() {
		return p.saved.SameRecording(actual)
	}
	return (p.saved.Known() && core.LengthLoose.Agrees(p.saved.Seconds(), actual.Seconds())) ||
		(p.resolved.Known() && core.LengthLoose.Agrees(p.resolved.Seconds(), actual.Seconds()))
}
