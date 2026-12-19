package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/core"
)

func GateMatcherCandidate(in MatcherInputs, opt MatcherOptions, candidate core.Matcher) (Gate, error) {
	opt, err := opt.withServedVotes()
	if err != nil {
		return Gate{}, err
	}
	whole := folding{of: map[string]int{}, k: 1}
	replays := newReplayData(in.Records, in.Pages, whole, opt, recordingsOf(in))
	live := replays.run(func(int) core.Matcher { return opt.Live.Matcher })
	cand := replays.run(func(int) core.Matcher { return candidate })
	return Decide(cand.measures(live), in.Hash, 1, 1)
}

func ChosenRefusalWeight(records, refusals []capture.Record, matcher core.Matcher, opt VotesOptions) (float64, error) {
	taps := append(buildTaps(records, matcher), buildRefusals(refusals, matcher)...)
	c, err := choose(taps, opt, opt.Folds, len(core.VoteFeatureNames()))
	return c.Refusal, err
}

func GateVotesCandidate(records []capture.Record, live VotesLive, candidate core.Votes, theta []float64, recordings core.RecordingIndex, hash string) (Gate, error) {
	names := providerNames(records)
	out := outcome{
		taps:      len(records),
		names:     names,
		ordered:   records,
		theta:     theta,
		candidate: queryOutcomes(records, servedRanker(live.Matcher, candidate), names, recordings),
	}
	return gateVotes(out, live, recordings, hash)
}
