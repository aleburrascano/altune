package votesfit

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"slices"
)

type slate struct {
	rows    [][]float64
	targets []int
	dropped int
	kept    int
	lost    string
}

type tap struct {
	group  string
	slates []slate
}

func buildTaps(records []searchreplay.Record, matcher search.Matcher) []tap {
	taps := make([]tap, 0, len(records))
	for _, rec := range records {
		names := searchreplay.GroupNames(rec)
		slices.Sort(names)
		t := tap{group: rec.QueryNorm}
		for keep := 1; keep < 1<<len(names); keep++ {
			if s, ok := slateFor(rec, names, keep, matcher); ok {
				t.slates = append(t.slates, s)
			}
		}
		taps = append(taps, t)
	}
	return taps
}

func slateFor(rec searchreplay.Record, names []string, keep int, matcher search.Matcher) (slate, bool) {
	s := slate{}
	groups := rec.Providers
	for i, name := range names {
		if keep&(1<<i) != 0 {
			s.kept++
			continue
		}
		s.dropped++
		s.lost = name
		groups = searchreplay.Without(groups, name)
	}
	results, rows := search.VoteSlate(groups, rec.QueryNorm, matcher)
	s.targets = rec.TappedIn(results)
	s.rows = rows
	return s, len(s.targets) > 0
}
