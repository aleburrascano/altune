package attempts

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"fmt"
)

const MaxDownloads = 8

const sourceDeadReason = "source reported itself unavailable earlier in this job"

type SkipCause int

const (
	SourceDead SkipCause = iota + 1
	ImplausibleLength
)

type Skip struct {
	Candidate core.AudioCandidate
	Cause     SkipCause
	Expected  float64
}

type WindowRules struct {
	Width       int
	Lengths     matching.LengthPolicy
	DeadSources map[core.SourceName]bool
}

type Window struct {
	Tried   []core.AudioCandidate
	Skipped []Skip
	Untried []core.AudioCandidate
	Rest    []core.AudioCandidate
}

func NextWindow(pending []core.AudioCandidate, used int, rules WindowRules) Window {
	limit := min(rules.Width, MaxDownloads-used)
	var window Window
	for i, candidate := range pending {
		if len(window.Tried) == limit {
			window.leave(pending[i:], used+len(window.Tried))
			return window
		}
		if cause, skipped := rules.skipCause(candidate); skipped {
			window.Skipped = append(window.Skipped, Skip{Candidate: candidate, Cause: cause, Expected: rules.Lengths.Expected().Seconds()})
			continue
		}
		window.Tried = append(window.Tried, candidate)
	}
	return window
}

func (w *Window) leave(rest []core.AudioCandidate, started int) {
	if started < MaxDownloads {
		w.Rest = rest
		return
	}
	w.Untried = rest
}

func (r WindowRules) skipCause(candidate core.AudioCandidate) (SkipCause, bool) {
	switch {
	case r.DeadSources[candidate.Source]:
		return SourceDead, true
	case !r.Lengths.Plausible(candidate):
		return ImplausibleLength, true
	default:
		return 0, false
	}
}

func (s Skip) Reason() string {
	switch s.Cause {
	case SourceDead:
		return sourceDeadReason
	case ImplausibleLength:
		return fmt.Sprintf("search duration %.0fs vs expected %.0fs", s.Candidate.Duration.Seconds(), s.Expected)
	default:
		panic(fmt.Sprintf("unknown skip cause %d", s.Cause))
	}
}

func UntriedReason() string {
	return fmt.Sprintf("skipped after %d download attempts", MaxDownloads)
}
