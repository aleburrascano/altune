package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrVotesOptions = errors.New("votesfit: the options are invalid")
	ErrVotesGates   = errors.New("votesfit: a gate failed, so no votes file is written")
)

type VotesWithoutFloor struct {
	AtOne int
	MRR   float64
}

type VotesFloors struct {
	AtOne             int
	MRR               float64
	OracleDuplicates  int
	FalseMergeQueries int
	Without           map[string]VotesWithoutFloor
}

type VotesReplay struct {
	Taps              int
	AtOne             int
	Found             int
	MRR               float64
	OracleDuplicates  int
	FalseMergeQueries int
	Without           []Score
}

func replayRecords(records []capture.Record, matcher domain.Matcher, votes domain.Votes, recordings domain.RecordingIndex) VotesReplay {
	if len(records) == 0 {
		return VotesReplay{}
	}
	served := Ranker{Name: "served", Rank: func(perProvider [][]domain.SearchResult, queryNorm string) []domain.SearchResult {
		return service.RankAsServed(perProvider, queryNorm, service.RankOptions{Matcher: matcher, Votes: votes})
	}}
	c := CompareAgainst(records, served, nil, recordings)
	s := c.Scores[0]
	return VotesReplay{
		Taps: s.Taps, AtOne: s.AtOne, Found: s.Found, MRR: s.MRR,
		OracleDuplicates: c.Oracle.InTop10, FalseMergeQueries: c.FalseMerges.Queries,
		Without: ScoreWithout(records, served),
	}
}

func (r VotesReplay) add(o VotesReplay) VotesReplay {
	total := r.Taps + o.Taps
	out := VotesReplay{
		Taps:              total,
		AtOne:             r.AtOne + o.AtOne,
		Found:             r.Found + o.Found,
		MRR:               weightedMean(r.MRR, r.Taps, o.MRR, o.Taps),
		OracleDuplicates:  r.OracleDuplicates + o.OracleDuplicates,
		FalseMergeQueries: r.FalseMergeQueries + o.FalseMergeQueries,
	}
	out.Without = append(out.Without, r.Without...)
	for _, w := range o.Without {
		out.Without = mergeWithout(out.Without, w)
	}
	return out
}

func mergeWithout(rows []Score, add Score) []Score {
	for i, row := range rows {
		if row.Name == add.Name {
			rows[i] = Score{
				Name: row.Name, Taps: row.Taps + add.Taps, AtOne: row.AtOne + add.AtOne, Found: row.Found + add.Found,
				MRR: weightedMean(row.MRR, row.Taps, add.MRR, add.Taps),
			}
			return rows
		}
	}
	return append(rows, add)
}

func weightedMean(a float64, an int, b float64, bn int) float64 {
	if an+bn == 0 {
		return 0
	}
	return (a*float64(an) + b*float64(bn)) / float64(an+bn)
}

func (f VotesFloors) failures(label string, r VotesReplay) []string {
	var out []string
	if r.AtOne < f.AtOne {
		out = append(out, fmt.Sprintf("%s: #1 is %d, the floor is %d", label, r.AtOne, f.AtOne))
	}
	if r.MRR < f.MRR-MRRTolerance {
		out = append(out, fmt.Sprintf("%s: MRR is %.3f, the floor is %.3f", label, r.MRR, f.MRR))
	}
	if r.OracleDuplicates > f.OracleDuplicates {
		out = append(out, fmt.Sprintf("%s: %d title-oracle duplicate queries in the top 10, the ceiling is %d", label, r.OracleDuplicates, f.OracleDuplicates))
	}
	if r.FalseMergeQueries > f.FalseMergeQueries {
		out = append(out, fmt.Sprintf("%s: %d false-merge queries, the ceiling is %d", label, r.FalseMergeQueries, f.FalseMergeQueries))
	}
	for _, row := range r.Without {
		out = append(out, f.withoutFailures(label, row)...)
	}
	return out
}

func (f VotesFloors) withoutFailures(label string, row Score) []string {
	name := strings.TrimPrefix(row.Name, "without ")
	floor, ok := f.Without[name]
	if !ok {
		return []string{fmt.Sprintf("%s: no floor was given for the %s row", label, row.Name)}
	}
	var out []string
	if row.AtOne < floor.AtOne {
		out = append(out, fmt.Sprintf("%s: %s #1 is %d, the floor is %d", label, row.Name, row.AtOne, floor.AtOne))
	}
	if row.MRR < floor.MRR-MRRTolerance {
		out = append(out, fmt.Sprintf("%s: %s MRR is %.3f, the floor is %.3f", label, row.Name, row.MRR, floor.MRR))
	}
	return out
}
