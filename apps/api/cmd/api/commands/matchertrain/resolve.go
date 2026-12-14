package matchertrain

import (
	"altune/api/cmd/api/commands/floorgate"
	"altune/api/search"
	"fmt"
)

type Asked struct {
	AtOne            *int
	Found            *int
	MRR              *float64
	OracleDuplicates *int
	SplitPairs       *int
	FalseMerges      *int
	AcceptRegression bool
}

func ResolveFloors(live search.MatcherDocument, asked Asked) (Floors, []string, error) {
	g := floorgate.Gate{AcceptRegression: asked.AcceptRegression}
	h := live.HeldOut
	f := Floors{Ceilings: &Ceilings{}}
	steps := []func() error{
		func() (e error) { f.AtOne, e = floorgate.AtLeast(&g, "#1", h.SearchAtOne, asked.AtOne); return },
		func() (e error) { f.Found, e = floorgate.AtLeast(&g, "found", h.SearchFound, asked.Found); return },
		func() (e error) { f.MRR, e = floorgate.AtLeast(&g, "MRR", h.SearchMRR, asked.MRR); return },
		func() (e error) {
			f.Ceilings.OracleDuplicates, e = floorgate.AtMost(&g, "title-oracle duplicates", h.SearchDupTop10, asked.OracleDuplicates)
			return
		},
		func() (e error) {
			f.Ceilings.SplitPairs, e = floorgate.AtMost(&g, "split pairs", h.SplitPairs, asked.SplitPairs)
			return
		},
		func() (e error) {
			f.Ceilings.FalseMerges, e = floorgate.AtMost(&g, "false merges", h.FalseMerges, asked.FalseMerges)
			return
		},
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return Floors{}, nil, fmt.Errorf("resolve the floors: %w", err)
		}
	}
	return f, g.Loosened(), nil
}

func floorsDocument(f Floors, accepted []string) search.MatcherFloors {
	doc := search.MatcherFloors{AtOne: f.AtOne, Found: f.Found, MRR: f.MRR, AcceptedRegression: accepted}
	if f.Ceilings != nil {
		doc.SearchDupTop10, doc.SplitPairs, doc.FalseMerges = f.Ceilings.OracleDuplicates, f.Ceilings.SplitPairs, f.Ceilings.FalseMerges
	}
	return doc
}
