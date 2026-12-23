package core

import "fmt"

func DedupeCandidatesBySourceKey(merged, results []AudioCandidate, positionByKey map[SourceKey]int) []AudioCandidate {
	for _, c := range results {
		if !c.HasSourceKey() {
			continue
		}
		merged = mergeCandidate(merged, c, positionByKey)
	}
	return merged
}

func mergeCandidate(merged []AudioCandidate, c AudioCandidate, positionByKey map[SourceKey]int) []AudioCandidate {
	position, isDuplicate := positionByKey[c.SourceKey]
	if !isDuplicate {
		positionByKey[c.SourceKey] = len(merged)
		return append(merged, c)
	}
	if c.IsResolved() && !merged[position].IsResolved() {
		merged[position] = c
	}
	return merged
}

type CandidateSearches struct {
	Count     int
	Run       func(i int) ([]AudioCandidate, error)
	OnSuccess func(i int, candidates []AudioCandidate)
	OnError   func(i int, err error)
	AllFailed func(firstErr error) error
}

func CollectCandidates(searches CandidateSearches) ([]AudioCandidate, error) {
	merged, _, err := CollectCandidatesReportingOutage(searches)
	return merged, err
}

func CollectCandidatesReportingOutage(searches CandidateSearches) (merged []AudioCandidate, outage, err error) {
	positionByKey := make(map[SourceKey]int)
	var failed searchErrors

	for i := 0; i < searches.Count; i++ {
		candidates, err := searches.Run(i)
		if err != nil {
			failed.note(err)
			searches.OnError(i, err)
			continue
		}
		searches.OnSuccess(i, candidates)
		merged = DedupeCandidatesBySourceKey(merged, candidates, positionByKey)
	}

	if failed.count == searches.Count && failed.first != nil {
		return nil, failed.firstUnavailable, searches.AllFailed(failed.first)
	}
	if len(merged) == 0 && failed.firstUnavailable != nil {
		return nil, failed.firstUnavailable, fmt.Errorf("no candidates and a source was unavailable: %w", failed.firstUnavailable)
	}
	if len(merged) == 0 && failed.first != nil {
		return nil, nil, degraded(failed.first)
	}
	return merged, failed.firstUnavailable, nil
}

type searchErrors struct {
	count            int
	first            error
	firstUnavailable error
}

func (f *searchErrors) note(err error) {
	f.count++
	if f.first == nil {
		f.first = err
	}
	if f.firstUnavailable == nil && IsSourceUnavailable(err) {
		f.firstUnavailable = err
	}
}

func degraded(err error) error {
	return fmt.Errorf("%w: %w", ErrSearchDegraded, err)
}

func StampSource(name SourceName, candidates []AudioCandidate) []AudioCandidate {
	out := make([]AudioCandidate, 0, len(candidates))
	for _, c := range candidates {
		c.Source = name
		out = append(out, c)
	}
	return out
}

func SkipsFallback(firstTier [][]AudioCandidate) bool {
	for _, found := range firstTier {
		for _, c := range found {
			if c.IsResolved() {
				return true
			}
		}
	}
	return false
}
