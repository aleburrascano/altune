package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	"slices"
)

type slate struct {
	rows    [][]float64
	targets []int
	refused []int
	dropped int
	kept    int
	lost    string
}

type tap struct {
	group   string
	slates  []slate
	refusal bool
}

func buildTaps(records []capture.Record, matcher domain.Matcher) []tap {
	taps := make([]tap, 0, len(records))
	for _, rec := range records {
		var found []slate
		for _, s := range providerSubsets(rec, matcher) {
			if len(s.targets) > 0 {
				found = append(found, s)
			}
		}
		taps = append(taps, tap{group: rec.QueryNorm, slates: found})
	}
	return taps
}

func buildRefusals(records []capture.Record, matcher domain.Matcher) []tap {
	refusals := make([]tap, 0, len(records))
	for _, rec := range records {
		var found []slate
		for _, s := range providerSubsets(rec, matcher) {
			if s.dropped == 0 && len(s.targets) > 0 && len(s.targets) < len(s.rows) {
				s.refused, s.targets = s.targets, nil
				found = append(found, s)
			}
		}
		if len(found) > 0 {
			refusals = append(refusals, tap{group: rec.QueryNorm, slates: found, refusal: true})
		}
	}
	return refusals
}

func providerSubsets(rec capture.Record, matcher domain.Matcher) []slate {
	names := GroupNames(rec)
	slices.Sort(names)
	subsets := make([]slate, 0, 1<<len(names))
	for keep := 1; keep < 1<<len(names); keep++ {
		subsets = append(subsets, slateFor(rec, names, keep, matcher))
	}
	return subsets
}

func voteSlateOf(rec capture.Record, groups [][]domain.SearchResult, matcher domain.Matcher) ([]domain.SearchResult, [][]float64) {
	if rec.Relevance != nil {
		return service.VoteSlateStored(groups, rec.Relevance, matcher)
	}
	return service.VoteSlate(groups, rec.QueryNorm, matcher)
}

func slateFor(rec capture.Record, names []string, keep int, matcher domain.Matcher) slate {
	s := slate{}
	groups := rec.Providers
	for i, name := range names {
		if keep&(1<<i) != 0 {
			s.kept++
			continue
		}
		s.dropped++
		s.lost = name
		groups = Without(groups, name)
	}
	results, rows := voteSlateOf(rec, groups, matcher)
	s.targets = TappedIn(rec, results)
	s.rows = rows
	return s
}
