package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
)

type MatcherReplay struct {
	Taps        int
	AtOne       int
	Found       int
	MRR         float64
	OracleTop10 int
	SplitPairs  int

	FalseMergeQueries  int
	FalseMergePages    int
	FalseMergeReleases int
}

func (r MatcherReplay) Duplicates() int { return r.OracleTop10 + r.SplitPairs }

func (r MatcherReplay) FalseMerges() int { return r.FalseMergeQueries + r.FalseMergeReleases }

func (r MatcherReplay) Cost() int { return r.Duplicates() + r.FalseMerges() }

type matcherRun struct {
	queries []queryOutcome
	pages   []pageOutcome
}

func (m matcherRun) replay() MatcherReplay {
	return MatcherReplay{
		Taps:        len(m.queries),
		AtOne:       sum(queryColumn(m.queries, atOne)),
		Found:       sum(queryColumn(m.queries, found)),
		MRR:         mean(queryColumn(m.queries, reciprocal)),
		OracleTop10: sum(queryColumn(m.queries, oracle)),
		SplitPairs:  sum(pageColumn(m.pages, func(p pageOutcome) float64 { return p.splits })),

		FalseMergeQueries: sum(queryColumn(m.queries, falseMerge)),
		FalseMergePages:   sum(pageColumn(m.pages, func(p pageOutcome) float64 { return p.falsePages })),

		FalseMergeReleases: sum(pageColumn(m.pages, func(p pageOutcome) float64 { return p.falseReleases })),
	}
}

func (m matcherRun) measures(live matcherRun) []Measure {
	measures := searchMeasures(live.queries, m.queries)
	measures = append(measures, foundMeasure(live.queries, m.queries))
	return append(measures, pageMeasures(live.pages, m.pages)...)
}

type replayData struct {
	records [][]capture.Record
	pages   [][]capture.Page
	of      folding
	votes   domain.Votes

	recordings domain.RecordingIndex
}

func newReplayData(records []capture.Record, pages []capture.Page, of folding, opt MatcherOptions, recordings domain.RecordingIndex) replayData {
	replays := replayData{
		records:    make([][]capture.Record, of.k),
		pages:      make([][]capture.Page, of.k),
		of:         of,
		votes:      opt.Votes,
		recordings: recordings,
	}
	for _, rec := range records {
		rec.Providers = WithFacts(rec.Providers, rec.Facts)
		rec.Facts = nil
		fold := of.of[sourceSearch+"\x00"+rec.QueryNorm]
		replays.records[fold] = append(replays.records[fold], rec)
	}
	for _, page := range pages {
		fold := of.of[sourceDiscography+"\x00"+page.Seed]
		replays.pages[fold] = append(replays.pages[fold], page)
	}
	return replays
}

func (d replayData) run(matcherOf func(fold int) domain.Matcher) matcherRun {
	var total matcherRun
	for fold := range d.of.k {
		model := matcherOf(fold)
		total.queries = append(total.queries, queryOutcomes(d.records[fold], servedRanker(model, d.votes), nil, d.recordings)...)
		total.pages = append(total.pages, pageOutcomes(d.pages[fold], model)...)
	}
	return total
}
