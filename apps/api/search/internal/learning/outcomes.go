package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
	"math"
)

type queryOutcome struct {
	atOne        float64
	found        float64
	rr           float64
	oracle       float64
	falseMerge   float64
	withoutAtOne []float64
	withoutFound []float64
	withoutRR    []float64
}

func servedRanker(matcher domain.Matcher, votes domain.Votes) Ranker {
	return Ranker{Name: "served", Rank: func(perProvider [][]domain.SearchResult, queryNorm string) []domain.SearchResult {
		return service.RankAsServed(perProvider, queryNorm, service.RankOptions{Matcher: matcher, Votes: votes})
	}, Stored: func(perProvider [][]domain.SearchResult, relevance domain.Relevance) []domain.SearchResult {
		return service.RankAsServed(perProvider, "", service.RankOptions{Matcher: matcher, Votes: votes, Relevance: relevance})
	}}
}

type pageOutcome struct {
	splits        float64
	falseReleases float64
	falsePages    float64
}

func queryOutcomes(records []capture.Record, served Ranker, names []string, recordings domain.RecordingIndex) []queryOutcome {
	out := make([]queryOutcome, 0, len(records))
	counted := map[string]bool{}
	for _, rec := range records {
		c := CompareAgainst([]capture.Record{rec}, served, nil, recordings)
		s := c.Scores[0]
		o := queryOutcome{atOne: float64(s.AtOne), found: float64(s.Found), rr: s.MRR, falseMerge: float64(c.FalseMerges.Queries)}
		if !counted[rec.QueryNorm] {
			counted[rec.QueryNorm] = true
			o.oracle = float64(c.Oracle.InTop10)
		}
		tap := resolveTap(rec)
		for _, name := range names {
			one := Score{Taps: 1}
			one.add(tap.positionIn(served.rankRecord(rec, Without(rec.Providers, name))))
			o.withoutAtOne = append(o.withoutAtOne, float64(one.AtOne))
			o.withoutFound = append(o.withoutFound, float64(one.Found))
			o.withoutRR = append(o.withoutRR, one.MRR)
		}
		out = append(out, o)
	}
	return out
}

func pageOutcomes(pages []capture.Page, model domain.Matcher) []pageOutcome {
	out := make([]pageOutcome, 0, len(pages))
	for _, page := range pages {
		r := evaluateDiscography([]capture.Page{page}, model)
		out = append(out, pageOutcome{splits: float64(r.SplitPairs), falseReleases: float64(r.FalseMerges), falsePages: float64(r.FalseMergePages)})
	}
	return out
}

func queryColumn(outs []queryOutcome, pick func(queryOutcome) float64) []float64 {
	col := make([]float64, len(outs))
	for i, o := range outs {
		col[i] = pick(o)
	}
	return col
}

func pageColumn(outs []pageOutcome, pick func(pageOutcome) float64) []float64 {
	col := make([]float64, len(outs))
	for i, o := range outs {
		col[i] = pick(o)
	}
	return col
}

func sum(values []float64) int {
	total := 0.0
	for _, v := range values {
		total += v
	}
	return int(math.Round(total))
}

func mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, v := range values {
		total += v
	}
	return total / float64(len(values))
}

func searchMeasures(live, cand []queryOutcome) []Measure {
	return []Measure{
		{Name: "#1", Live: queryColumn(live, atOne), Candidate: queryColumn(cand, atOne)},
		{Name: "MRR", Mean: true, Live: queryColumn(live, reciprocal), Candidate: queryColumn(cand, reciprocal)},
		{Name: "title-oracle duplicate queries", Lower: true, Live: queryColumn(live, oracle), Candidate: queryColumn(cand, oracle)},
		{Name: "false-merge queries", Lower: true, Live: queryColumn(live, falseMerge), Candidate: queryColumn(cand, falseMerge)},
	}
}

func foundMeasure(live, cand []queryOutcome) Measure {
	return Measure{Name: "found", Live: queryColumn(live, found), Candidate: queryColumn(cand, found)}
}

func atOne(o queryOutcome) float64      { return o.atOne }
func found(o queryOutcome) float64      { return o.found }
func reciprocal(o queryOutcome) float64 { return o.rr }
func oracle(o queryOutcome) float64     { return o.oracle }
func falseMerge(o queryOutcome) float64 { return o.falseMerge }

func withoutMeasures(live, cand []queryOutcome, names []string) []Measure {
	var measures []Measure
	for i, name := range names {
		atOne := func(o queryOutcome) float64 { return o.withoutAtOne[i] }
		rr := func(o queryOutcome) float64 { return o.withoutRR[i] }
		measures = append(measures,
			Measure{Name: "without " + name + " #1", Live: queryColumn(live, atOne), Candidate: queryColumn(cand, atOne)},
			Measure{Name: "without " + name + " MRR", Mean: true, Live: queryColumn(live, rr), Candidate: queryColumn(cand, rr)},
		)
	}
	return measures
}

func pageMeasures(live, cand []pageOutcome) []Measure {
	splits := func(o pageOutcome) float64 { return o.splits }
	releases := func(o pageOutcome) float64 { return o.falseReleases }
	return []Measure{
		{Name: "split pairs", Lower: true, Live: pageColumn(live, splits), Candidate: pageColumn(cand, splits)},
		{Name: "false-merge releases", Lower: true, Live: pageColumn(live, releases), Candidate: pageColumn(cand, releases)},
	}
}
