package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/domain"
	"fmt"
)

type MatcherRefit struct {
	Gate     Gate
	Document matchermodel.Document
}

func RefitMatcher(records []capture.Record, pages []capture.Page, live MatcherLive, recordings domain.RecordingIndex, opt MatcherOptions, hash string) (MatcherRefit, error) {
	opt, err := opt.withServedVotes()
	if err != nil {
		return MatcherRefit{}, err
	}
	seen, fresh, err := requireWindow(records, live.Document.TrainedThrough)
	if err != nil {
		return MatcherRefit{}, err
	}
	selecting := opt
	selecting.Live = MatcherLive{}
	comparison, err := FitMatcher(MatcherInputs{Records: seen, Hash: hash, Recordings: recordings}, selecting)
	if err != nil {
		return MatcherRefit{}, fmt.Errorf("fit the comparison model on the taps the live model had: %w", err)
	}
	candidate, err := matcherOfDocument(comparison.Document)
	if err != nil {
		return MatcherRefit{}, err
	}
	index := recordingsOf(MatcherInputs{Records: records, Recordings: recordings})
	replays := newReplayData(fresh, nil, folding{of: map[string]int{}, k: 1}, opt, index)
	liveRun := replays.run(func(int) domain.Matcher { return live.Matcher })
	candidateRun := replays.run(func(int) domain.Matcher { return candidate })
	measures := append(searchMeasures(liveRun.queries, candidateRun.queries), foundMeasure(liveRun.queries, candidateRun.queries))
	measures = append(measures, pageMeasuresOf(pages, live.Matcher, candidate)...)
	gate, err := DecideWindow(measures, hash, len(fresh))
	if err != nil || !gate.Adopt {
		return MatcherRefit{Gate: gate}, err
	}
	all, err := FitMatcher(MatcherInputs{Records: records, Hash: hash, Recordings: recordings}, selecting)
	if err != nil {
		return MatcherRefit{Gate: gate}, fmt.Errorf("refit the same-item model on every tap: %w", err)
	}
	return MatcherRefit{Gate: gate, Document: all.Document}, nil
}

func pageMeasuresOf(pages []capture.Page, live, candidate domain.Matcher) []Measure {
	if len(pages) == 0 {
		return nil
	}
	return pageMeasures(pageOutcomes(pages, live), pageOutcomes(pages, candidate))
}

func matcherOfDocument(doc matchermodel.Document) (domain.Matcher, error) {
	encoded, err := matchermodel.Encode(doc)
	if err != nil {
		return domain.Matcher{}, fmt.Errorf("encode the comparison model: %w", err)
	}
	_, matcher, err := matchermodel.Parse(encoded)
	if err != nil {
		return domain.Matcher{}, fmt.Errorf("read the comparison model: %w", err)
	}
	return matcher, nil
}
