package votesfit

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"errors"
	"fmt"
	"math"
	"strings"
)

var (
	ErrOptions = errors.New("votesfit: the options are invalid")
	ErrGates   = errors.New("votesfit: a gate failed, so no votes file is written")
)

const mrrDigits = 1000

type WithoutFloor struct {
	AtOne int
	MRR   float64
}

type Floors struct {
	AtOne             int
	MRR               float64
	OracleDuplicates  int
	FalseMergeQueries int
	Without           map[string]WithoutFloor
}

type Replay struct {
	Taps              int
	AtOne             int
	Found             int
	MRR               float64
	OracleDuplicates  int
	FalseMergeQueries int
	Without           []searchreplay.Score
}

func replayRecords(records []searchreplay.Record, matcher search.Matcher, votes search.Votes, recordings search.RecordingIndex) Replay {
	if len(records) == 0 {
		return Replay{}
	}
	served := searchreplay.Ranker{Name: "served", Rank: func(perProvider [][]search.SearchResult, queryNorm string) []search.SearchResult {
		return search.RankAsServed(perProvider, queryNorm, search.RankOptions{Matcher: matcher, Votes: votes})
	}}
	c := searchreplay.CompareAgainst(records, served, nil, recordings)
	s := c.Scores[0]
	return Replay{
		Taps: s.Taps, AtOne: s.AtOne, Found: s.Found, MRR: s.MRR,
		OracleDuplicates: c.Oracle.InTop10, FalseMergeQueries: c.FalseMerges.Queries,
		Without: searchreplay.ScoreWithout(records, served),
	}
}

func (r Replay) add(o Replay) Replay {
	total := r.Taps + o.Taps
	out := Replay{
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

func mergeWithout(rows []searchreplay.Score, add searchreplay.Score) []searchreplay.Score {
	for i, row := range rows {
		if row.Name == add.Name {
			rows[i] = searchreplay.Score{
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

func rounded(mrr float64) float64 { return math.Round(mrr*mrrDigits) / mrrDigits }

func (f Floors) failures(label string, r Replay) []string {
	var out []string
	if r.AtOne < f.AtOne {
		out = append(out, fmt.Sprintf("%s: #1 is %d, the floor is %d", label, r.AtOne, f.AtOne))
	}
	if rounded(r.MRR) < f.MRR {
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

func (f Floors) withoutFailures(label string, row searchreplay.Score) []string {
	name := strings.TrimPrefix(row.Name, "without ")
	floor, ok := f.Without[name]
	if !ok {
		return []string{fmt.Sprintf("%s: no floor was given for the %s row", label, row.Name)}
	}
	var out []string
	if row.AtOne < floor.AtOne {
		out = append(out, fmt.Sprintf("%s: %s #1 is %d, the floor is %d", label, row.Name, row.AtOne, floor.AtOne))
	}
	if rounded(row.MRR) < floor.MRR {
		out = append(out, fmt.Sprintf("%s: %s MRR is %.3f, the floor is %.3f", label, row.Name, row.MRR, floor.MRR))
	}
	return out
}
