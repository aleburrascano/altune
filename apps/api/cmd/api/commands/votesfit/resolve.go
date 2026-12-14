package votesfit

import (
	"altune/api/cmd/api/commands/floorgate"
	"altune/api/search"
	"fmt"
	"sort"
)

type Asked struct {
	AtOne             *int
	MRR               *float64
	OracleDuplicates  *int
	FalseMergeQueries *int
	Without           map[string]WithoutFloor
	AcceptRegression  bool
}

func ResolveFloors(live search.VotesDocument, asked Asked) (Floors, []string, error) {
	g := floorgate.Gate{AcceptRegression: asked.AcceptRegression}
	h := live.HeldOut
	var f Floors
	var err error
	steps := []func() error{
		func() (e error) { f.AtOne, e = floorgate.AtLeast(&g, "#1", h.AtOne, asked.AtOne); return },
		func() (e error) { f.MRR, e = floorgate.AtLeast(&g, "MRR", h.MRR, asked.MRR); return },
		func() (e error) {
			f.OracleDuplicates, e = floorgate.AtMost(&g, "title-oracle duplicates", h.OracleDuplicates, asked.OracleDuplicates)
			return
		},
		func() (e error) {
			f.FalseMergeQueries, e = floorgate.AtMost(&g, "false-merge queries", h.FalseMergeQueries, asked.FalseMergeQueries)
			return
		},
		func() (e error) { f.Without, e = resolveWithout(&g, h.WithoutProvider, asked.Without); return },
	}
	for _, step := range steps {
		if err = step(); err != nil {
			return Floors{}, nil, fmt.Errorf("resolve the floors: %w", err)
		}
	}
	return f, g.Loosened(), nil
}

func resolveWithout(g *floorgate.Gate, live []search.VotesRow, asked map[string]WithoutFloor) (map[string]WithoutFloor, error) {
	out := make(map[string]WithoutFloor, len(live)+len(asked))
	for _, row := range live {
		var atOne *int
		var mrr *float64
		if a, ok := asked[row.Name]; ok {
			atOne, mrr = &a.AtOne, &a.MRR
		}
		n, err := floorgate.AtLeast(g, "without "+row.Name+" #1", row.AtOne, atOne)
		if err != nil {
			return nil, fmt.Errorf("resolve the without-provider floors: %w", err)
		}
		m, err := floorgate.AtLeast(g, "without "+row.Name+" MRR", row.MRR, mrr)
		if err != nil {
			return nil, fmt.Errorf("resolve the without-provider floors: %w", err)
		}
		out[row.Name] = WithoutFloor{AtOne: n, MRR: m}
	}
	for name, floor := range asked {
		if _, ok := out[name]; !ok {
			out[name] = floor
		}
	}
	return out, nil
}

func floorsDocument(f Floors, accepted []string) search.VotesFloors {
	doc := search.VotesFloors{AtOne: f.AtOne, MRR: f.MRR, OracleDuplicates: f.OracleDuplicates, FalseMergeQueries: f.FalseMergeQueries, AcceptedRegression: accepted}
	names := make([]string, 0, len(f.Without))
	for name := range f.Without {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		doc.WithoutProvider = append(doc.WithoutProvider, search.VotesFloorRow{Name: name, AtOne: f.Without[name].AtOne, MRR: f.Without[name].MRR})
	}
	return doc
}
