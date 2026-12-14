package matchertrain

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
)

type Replay struct {
	Taps        int
	AtOne       int
	Found       int
	MRR         float64
	OracleTop10 int
	SplitPairs  int
}

func (r Replay) Duplicates() int { return r.OracleTop10 + r.SplitPairs }

func (r Replay) add(o Replay) Replay {
	total := r.Taps + o.Taps
	mrr := 0.0
	if total > 0 {
		mrr = (r.MRR*float64(r.Taps) + o.MRR*float64(o.Taps)) / float64(total)
	}
	return Replay{
		Taps:        total,
		AtOne:       r.AtOne + o.AtOne,
		Found:       r.Found + o.Found,
		MRR:         mrr,
		OracleTop10: r.OracleTop10 + o.OracleTop10,
		SplitPairs:  r.SplitPairs + o.SplitPairs,
	}
}

type Floors struct {
	AtOne int
	Found int
	MRR   float64
}

func (f Floors) met(r Replay) bool {
	return r.AtOne >= f.AtOne && r.Found >= f.Found && r.MRR >= f.MRR
}

type replayData struct {
	records [][]searchreplay.Record
	pages   [][]discographyreplay.Page
	of      folding
	tail    bool
}

func newReplayData(records []searchreplay.Record, pages []discographyreplay.Page, of folding, tailDemotion bool) replayData {
	replays := replayData{
		records: make([][]searchreplay.Record, of.k),
		pages:   make([][]discographyreplay.Page, of.k),
		of:      of,
		tail:    tailDemotion,
	}
	for _, rec := range records {
		rec.Providers = searchreplay.WithFacts(rec.Providers, rec.Facts)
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

func (d replayData) run(matcherOf func(fold int) search.Matcher) Replay {
	var total Replay
	for fold := range d.of.k {
		total = total.add(d.runFold(fold, matcherOf(fold)))
	}
	return total
}

func (d replayData) runFold(fold int, model search.Matcher) Replay {
	var out Replay
	if recs := d.records[fold]; len(recs) > 0 {
		served := searchreplay.Ranker{Name: "served", Rank: func(perProvider [][]search.SearchResult, queryNorm string) []search.SearchResult {
			return search.RankAsServed(perProvider, queryNorm, search.RankOptions{TailDemotion: d.tail, Matcher: model})
		}}
		c := searchreplay.Compare(recs, served, nil)
		s := c.Scores[0]
		out = Replay{Taps: s.Taps, AtOne: s.AtOne, Found: s.Found, MRR: s.MRR, OracleTop10: c.Oracle.InTop10}
	}
	if pages := d.pages[fold]; len(pages) > 0 {
		out.SplitPairs = discographyreplay.Evaluate(pages, model).SplitPairs
	}
	return out
}
