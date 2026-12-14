package learning

import (
	"altune/api/search/internal/adapters/votesmodel"
	"fmt"
	"sort"
)

type VotesAsked struct {
	AtOne             *int
	MRR               *float64
	OracleDuplicates  *int
	FalseMergeQueries *int
	Without           map[string]VotesWithoutFloor
	AcceptRegression  bool
}

func ResolveVotesFloors(live votesmodel.Document, asked VotesAsked) (VotesFloors, []string, error) {
	g := FloorGate{AcceptRegression: asked.AcceptRegression}
	h := live.HeldOut
	var f VotesFloors
	var err error
	steps := []func() error{
		func() (e error) { f.AtOne, e = AtLeast(&g, "#1", h.AtOne, asked.AtOne); return },
		func() (e error) { f.MRR, e = AtLeast(&g, "MRR", h.MRR, asked.MRR); return },
		func() (e error) {
			f.OracleDuplicates, e = AtMost(&g, "title-oracle duplicates", h.OracleDuplicates, asked.OracleDuplicates)
			return
		},
		func() (e error) {
			f.FalseMergeQueries, e = AtMost(&g, "false-merge queries", h.FalseMergeQueries, asked.FalseMergeQueries)
			return
		},
		func() (e error) { f.Without, e = resolveWithout(&g, h.WithoutProvider, asked.Without); return },
	}
	for _, step := range steps {
		if err = step(); err != nil {
			return VotesFloors{}, nil, fmt.Errorf("resolve the floors: %w", err)
		}
	}
	return f, g.Loosened(), nil
}

func resolveWithout(g *FloorGate, live []votesmodel.Row, asked map[string]VotesWithoutFloor) (map[string]VotesWithoutFloor, error) {
	out := make(map[string]VotesWithoutFloor, len(live)+len(asked))
	for _, row := range live {
		var atOne *int
		var mrr *float64
		if a, ok := asked[row.Name]; ok {
			atOne, mrr = &a.AtOne, &a.MRR
		}
		n, err := AtLeast(g, "without "+row.Name+" #1", row.AtOne, atOne)
		if err != nil {
			return nil, fmt.Errorf("resolve the without-provider floors: %w", err)
		}
		m, err := AtLeast(g, "without "+row.Name+" MRR", row.MRR, mrr)
		if err != nil {
			return nil, fmt.Errorf("resolve the without-provider floors: %w", err)
		}
		out[row.Name] = VotesWithoutFloor{AtOne: n, MRR: m}
	}
	for name, floor := range asked {
		if _, ok := out[name]; !ok {
			out[name] = floor
		}
	}
	return out, nil
}

func votesFloorsDocument(f VotesFloors, accepted []string) votesmodel.Floors {
	doc := votesmodel.Floors{AtOne: f.AtOne, MRR: f.MRR, OracleDuplicates: f.OracleDuplicates, FalseMergeQueries: f.FalseMergeQueries, AcceptedRegression: accepted}
	names := make([]string, 0, len(f.Without))
	for name := range f.Without {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		doc.WithoutProvider = append(doc.WithoutProvider, votesmodel.FloorRow{Name: name, AtOne: f.Without[name].AtOne, MRR: f.Without[name].MRR})
	}
	return doc
}
