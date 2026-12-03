package service

import (
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/shared/music"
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

func (p LengthPolicy) Plausible(candidate domain.AudioCandidate) bool {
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
	candidate domain.AudioCandidate
}

func (p LengthPolicy) FileJudge(candidate domain.AudioCandidate) (FileJudge, bool) {
	if !ownLength(candidate) && !p.Expected().Known() {
		return FileJudge{}, false
	}
	return FileJudge{policy: p, candidate: candidate}, true
}

func (j FileJudge) Judge(actual music.TrackLength) (acceptable bool, heldAgainst music.TrackLength) {
	p, candidate := j.policy, j.candidate
	if !ownLength(candidate) {
		return p.accepts(actual), p.Expected()
	}
	if !candidate.Duration.SameRecording(actual) {
		return false, candidate.Duration
	}
	return !p.Expected().Known() || p.accepts(actual), p.Expected()
}

func ownLength(candidate domain.AudioCandidate) bool {
	return candidate.IsResolved() && candidate.Duration.Known()
}

func sameRecordingSeconds(expectedSeconds, actualSeconds float64) bool {
	return music.KnownTrackLength(expectedSeconds).SameRecording(music.KnownTrackLength(actualSeconds))
}

func (p LengthPolicy) accepts(actual music.TrackLength) bool {
	if p.Corroborated() {
		return p.saved.SameRecording(actual)
	}
	return (p.saved.Known() && domain.LengthLoose.Agrees(p.saved.Seconds(), actual.Seconds())) ||
		(p.resolved.Known() && domain.LengthLoose.Agrees(p.resolved.Seconds(), actual.Seconds()))
}
