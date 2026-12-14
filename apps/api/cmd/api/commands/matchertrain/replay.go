package matchertrain

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"altune/api/cmd/api/commands/floorgate"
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

	FalseMergeQueries  int
	FalseMergePages    int
	FalseMergeReleases int
}

func (r Replay) Duplicates() int { return r.OracleTop10 + r.SplitPairs }

func (r Replay) FalseMerges() int { return r.FalseMergeQueries + r.FalseMergeReleases }

func (r Replay) Cost() int { return r.Duplicates() + r.FalseMerges() }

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

		FalseMergeQueries: r.FalseMergeQueries + o.FalseMergeQueries,
		FalseMergePages:   r.FalseMergePages + o.FalseMergePages,

		FalseMergeReleases: r.FalseMergeReleases + o.FalseMergeReleases,
	}
}

type Ceilings struct {
	OracleDuplicates int
	SplitPairs       int
	FalseMerges      int
}

type Floors struct {
	AtOne    int
	Found    int
	MRR      float64
	Ceilings *Ceilings
}

func (f Floors) met(r Replay) bool {
	if f.Ceilings != nil && (r.OracleTop10 > f.Ceilings.OracleDuplicates || r.SplitPairs > f.Ceilings.SplitPairs || r.FalseMerges() > f.Ceilings.FalseMerges) {
		return false
	}
	return r.AtOne >= f.AtOne && r.Found >= f.Found && r.MRR >= f.MRR-floorgate.MRRTolerance
}

type replayData struct {
	records [][]searchreplay.Record
	pages   [][]discographyreplay.Page
	of      folding
	votes   search.Votes

	recordings search.RecordingIndex
}

func newReplayData(records []searchreplay.Record, pages []discographyreplay.Page, of folding, opt Options, recordings search.RecordingIndex) replayData {
	replays := replayData{
		records:    make([][]searchreplay.Record, of.k),
		pages:      make([][]discographyreplay.Page, of.k),
		of:         of,
		votes:      opt.Votes,
		recordings: recordings,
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
			return search.RankAsServed(perProvider, queryNorm, search.RankOptions{Matcher: model, Votes: d.votes})
		}}
		c := searchreplay.CompareAgainst(recs, served, nil, d.recordings)
		s := c.Scores[0]
		out = Replay{Taps: s.Taps, AtOne: s.AtOne, Found: s.Found, MRR: s.MRR, OracleTop10: c.Oracle.InTop10, FalseMergeQueries: c.FalseMerges.Queries}
	}
	if pages := d.pages[fold]; len(pages) > 0 {
		scored := discographyreplay.Evaluate(pages, model)
		out.SplitPairs = scored.SplitPairs
		out.FalseMergePages = scored.FalseMergePages
		out.FalseMergeReleases = scored.FalseMerges
	}
	return out
}
