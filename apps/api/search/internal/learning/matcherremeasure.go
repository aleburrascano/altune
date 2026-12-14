package learning

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/domain"
	"fmt"
	"io"
)

type Remeasured struct {
	Document matchermodel.Document
	Replay   MatcherReplay
}

func Remeasure(in MatcherInputs, live matchermodel.Document, model domain.Matcher, opt MatcherOptions, acceptRegression bool) (Remeasured, error) {
	opt, err := opt.withServedVotes()
	if err != nil {
		return Remeasured{}, err
	}
	whole := folding{of: map[string]int{}, k: 1}
	replays := newReplayData(in.Records, in.Pages, whole, opt, recordingsOf(in))
	replay := replays.run(func(int) domain.Matcher { return model })

	atOne, found, mrr := replay.AtOne, replay.Found, round(replay.MRR)
	oracle, splits, falseMerges := replay.OracleTop10, replay.SplitPairs, replay.FalseMerges()
	floors, accepted, err := ResolveMatcherFloors(live, MatcherAsked{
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
	doc.Floors = matcherFloorsDocument(floors, accepted)
	return Remeasured{Document: doc, Replay: replay}, nil
}

func RemeasureMatcher(req MatcherRequest, live matchermodel.Document, model domain.Matcher, acceptRegression bool, report io.Writer) error {
	in, err := loadMatcherInputs(req)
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
