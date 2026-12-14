package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/service"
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

func (r MatcherReplay) add(o MatcherReplay) MatcherReplay {
	total := r.Taps + o.Taps
	mrr := 0.0
	if total > 0 {
		mrr = (r.MRR*float64(r.Taps) + o.MRR*float64(o.Taps)) / float64(total)
	}
	return MatcherReplay{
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

type MatcherCeilings struct {
	OracleDuplicates int
	SplitPairs       int
	FalseMerges      int
}

type MatcherFloors struct {
	AtOne    int
	Found    int
	MRR      float64
	Ceilings *MatcherCeilings
}

func (f MatcherFloors) met(r MatcherReplay) bool {
	if f.Ceilings != nil && (r.OracleTop10 > f.Ceilings.OracleDuplicates || r.SplitPairs > f.Ceilings.SplitPairs || r.FalseMerges() > f.Ceilings.FalseMerges) {
		return false
	}
	return r.AtOne >= f.AtOne && r.Found >= f.Found && r.MRR >= f.MRR-MRRTolerance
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

func (d replayData) run(matcherOf func(fold int) domain.Matcher) MatcherReplay {
	var total MatcherReplay
	for fold := range d.of.k {
		total = total.add(d.runFold(fold, matcherOf(fold)))
	}
	return total
}

func (d replayData) runFold(fold int, model domain.Matcher) MatcherReplay {
	var out MatcherReplay
	if recs := d.records[fold]; len(recs) > 0 {
		served := Ranker{Name: "served", Rank: func(perProvider [][]domain.SearchResult, queryNorm string) []domain.SearchResult {
			return service.RankAsServed(perProvider, queryNorm, service.RankOptions{Matcher: model, Votes: d.votes})
		}}
		c := CompareAgainst(recs, served, nil, d.recordings)
		s := c.Scores[0]
		out = MatcherReplay{Taps: s.Taps, AtOne: s.AtOne, Found: s.Found, MRR: s.MRR, OracleTop10: c.Oracle.InTop10, FalseMergeQueries: c.FalseMerges.Queries}
	}
	if pages := d.pages[fold]; len(pages) > 0 {
		scored := evaluateDiscography(pages, model)
		out.SplitPairs = scored.SplitPairs
		out.FalseMergePages = scored.FalseMergePages
		out.FalseMergeReleases = scored.FalseMerges
	}
	return out
}
