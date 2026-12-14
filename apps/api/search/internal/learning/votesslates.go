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
	dropped int
	kept    int
	lost    string
}

type tap struct {
	group  string
	slates []slate
}

func buildTaps(records []capture.Record, matcher domain.Matcher) []tap {
	taps := make([]tap, 0, len(records))
	for _, rec := range records {
		names := GroupNames(rec)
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

func slateFor(rec capture.Record, names []string, keep int, matcher domain.Matcher) (slate, bool) {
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
	results, rows := service.VoteSlate(groups, rec.QueryNorm, matcher)
	s.targets = TappedIn(rec, results)
	s.rows = rows
	return s, len(s.targets) > 0
}
