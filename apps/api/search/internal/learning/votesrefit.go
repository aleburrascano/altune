package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/domain"
	"fmt"
)

type VotesRefit struct {
	Gate     Gate
	Document votesmodel.Document
}

func RefitVotes(records, refusals []capture.Record, live VotesLive, recordings domain.RecordingIndex, opt VotesOptions, hash string) (VotesRefit, error) {
	if err := opt.validate(); err != nil {
		return VotesRefit{}, err
	}
	seen, fresh, err := requireWindow(records, live.Document.TrainedThrough)
	if err != nil {
		return VotesRefit{}, err
	}
	names := providerNames(records)
	seenRefusals, _ := splitByTime(refusals, live.Document.TrainedThrough)
	comparison, err := trainVotes(append(buildTaps(seen, live.Matcher), buildRefusals(seenRefusals, live.Matcher)...), opt, opt.Folds)
	if err != nil {
		return VotesRefit{}, err
	}
	liveOuts := queryOutcomes(fresh, servedRanker(live.Matcher, live.Votes), names, recordings)
	candidateOuts := queryOutcomes(fresh, servedRanker(live.Matcher, comparison.votes), names, recordings)
	measures := append(searchMeasures(liveOuts, candidateOuts), withoutMeasures(liveOuts, candidateOuts, names)...)
	gate, err := DecideWindow(measures, hash, len(fresh))
	if err != nil || !gate.Adopt {
		return VotesRefit{Gate: gate}, err
	}
	all, err := fitAll(records, refusals, live.Matcher, recordings, opt)
	if err != nil {
		return VotesRefit{Gate: gate}, fmt.Errorf("refit the votes on every tap: %w", err)
	}
	return VotesRefit{Gate: gate, Document: votesDocument(all, opt, hash)}, nil
}
