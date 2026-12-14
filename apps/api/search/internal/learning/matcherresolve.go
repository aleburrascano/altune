package learning

import (
	"altune/api/search/internal/adapters/matchermodel"
	"fmt"
)

type MatcherAsked struct {
	AtOne            *int
	Found            *int
	MRR              *float64
	OracleDuplicates *int
	SplitPairs       *int
	FalseMerges      *int
	AcceptRegression bool
}

func ResolveMatcherFloors(live matchermodel.Document, asked MatcherAsked) (MatcherFloors, []string, error) {
	g := FloorGate{AcceptRegression: asked.AcceptRegression}
	h := live.HeldOut
	f := MatcherFloors{Ceilings: &MatcherCeilings{}}
	steps := []func() error{
		func() (e error) { f.AtOne, e = AtLeast(&g, "#1", h.SearchAtOne, asked.AtOne); return },
		func() (e error) { f.Found, e = AtLeast(&g, "found", h.SearchFound, asked.Found); return },
		func() (e error) { f.MRR, e = AtLeast(&g, "MRR", h.SearchMRR, asked.MRR); return },
		func() (e error) {
			f.Ceilings.OracleDuplicates, e = AtMost(&g, "title-oracle duplicates", h.SearchDupTop10, asked.OracleDuplicates)
			return
		},
		func() (e error) {
			f.Ceilings.SplitPairs, e = AtMost(&g, "split pairs", h.SplitPairs, asked.SplitPairs)
			return
		},
		func() (e error) {
			f.Ceilings.FalseMerges, e = AtMost(&g, "false merges", h.FalseMerges, asked.FalseMerges)
			return
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return MatcherFloors{}, nil, fmt.Errorf("resolve the floors: %w", err)
		}
	}
	return f, g.Loosened(), nil
}

func matcherFloorsDocument(f MatcherFloors, accepted []string) matchermodel.Floors {
	doc := matchermodel.Floors{AtOne: f.AtOne, Found: f.Found, MRR: f.MRR, AcceptedRegression: accepted}
	if f.Ceilings != nil {
		doc.SearchDupTop10, doc.SplitPairs, doc.FalseMerges = f.Ceilings.OracleDuplicates, f.Ceilings.SplitPairs, f.Ceilings.FalseMerges
	}
	return doc
}
