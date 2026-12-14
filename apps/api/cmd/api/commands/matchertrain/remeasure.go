package matchertrain

import (
	"altune/api/search"
	"fmt"
	"io"
)

type Remeasured struct {
	Document search.MatcherDocument
	Replay   Replay
}

func Remeasure(in Inputs, live search.MatcherDocument, model search.Matcher, opt Options, acceptRegression bool) (Remeasured, error) {
	opt, err := opt.withServedVotes()
	if err != nil {
		return Remeasured{}, err
	}
	whole := folding{of: map[string]int{}, k: 1}
	replays := newReplayData(in.Records, in.Pages, whole, opt, recordingsOf(in))
	replay := replays.run(func(int) search.Matcher { return model })

	atOne, found, mrr := replay.AtOne, replay.Found, round(replay.MRR)
	oracle, splits, falseMerges := replay.OracleTop10, replay.SplitPairs, replay.FalseMerges()
	floors, accepted, err := ResolveFloors(live, Asked{
		AtOne: &atOne, Found: &found, MRR: &mrr,
		OracleDuplicates: &oracle, SplitPairs: &splits, FalseMerges: &falseMerges,
		AcceptRegression: acceptRegression,
	})
	if err != nil {
		return Remeasured{Replay: replay}, err
	}
	doc := live
	doc.HeldOut.SearchAtOne = atOne
	doc.HeldOut.SearchFound = found
	doc.HeldOut.SearchMRR = mrr
	doc.HeldOut.SearchDupTop10 = oracle
	doc.HeldOut.SplitPairs = splits
	doc.HeldOut.FalseMerges = falseMerges
	doc.Floors = floorsDocument(floors, accepted)
	return Remeasured{Document: doc, Replay: replay}, nil
}

func RunRemeasure(req Request, live search.MatcherDocument, model search.Matcher, acceptRegression bool, report io.Writer) error {
	in, err := load(req)
	if err != nil {
		return err
	}
	out, err := Remeasure(in, live, model, req.Options, acceptRegression)
	r := out.Replay
	_, _ = fmt.Fprintf(report, "the committed model replayed as served: #1 %d  found %d  MRR %.6f  oracle duplicates top 10 %d  split pairs %d  false merges %d (queries %d, releases %d)\n",
		r.AtOne, r.Found, r.MRR, r.OracleTop10, r.SplitPairs, r.FalseMerges(), r.FalseMergeQueries, r.FalseMergeReleases)
	if err != nil {
		return err
	}
	return writeModel(req.OutPath, out.Document, report)
}
