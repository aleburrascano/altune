package learning

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/domain"
	"errors"
	"fmt"
	"io"
)

var ErrCapturesChanged = errors.New("matchertrain: the captures read do not hash to the model's training data hash, so its numbers would describe other data; refit instead of remeasuring")

type Remeasured struct {
	Document matchermodel.Document
	Replay   MatcherReplay
}

func Remeasure(in MatcherInputs, opt MatcherOptions) (Remeasured, error) {
	opt, err := opt.withServedVotes()
	if err != nil {
		return Remeasured{}, err
	}
	live := opt.Live.Document
	if in.Hash != live.TrainingDataHash {
		return Remeasured{}, ErrCapturesChanged
	}
	whole := folding{of: map[string]int{}, k: 1}
	replays := newReplayData(in.Records, in.Pages, whole, opt, recordingsOf(in))
	replay := replays.run(func(int) domain.Matcher { return opt.Live.Matcher }).replay()

	doc := live
	doc.HeldOut.ReplaySource = matchermodel.InSample
	doc.HeldOut.SearchAtOne = replay.AtOne
	doc.HeldOut.SearchFound = replay.Found
	doc.HeldOut.SearchMRR = round(replay.MRR)
	doc.HeldOut.SearchDupTop10 = replay.OracleTop10
	doc.HeldOut.SplitPairs = replay.SplitPairs
	doc.HeldOut.FalseMerges = replay.FalseMerges()
	doc.Gate = matchermodel.Gate{BootstrapDraws: BootstrapDraws, IntervalLevel: IntervalLevel}
	if doc.HeldOut.PairSource == "" {
		doc.HeldOut.PairSource = matchermodel.CrossValidated
	}
	return Remeasured{Document: doc, Replay: replay}, nil
}

func RemeasureMatcher(req MatcherRequest, report io.Writer) error {
	in, err := loadMatcherInputs(req)
	if err != nil {
		return err
	}
	out, err := Remeasure(in, req.Options)
	if err != nil {
		return err
	}
	r := out.Replay
	_, _ = fmt.Fprintf(report, "the committed model replayed as served, in sample: #1 %d  found %d  MRR %.6f  oracle duplicates top 10 %d  split pairs %d  false merges %d (queries %d, releases %d)\n",
		r.AtOne, r.Found, r.MRR, r.OracleTop10, r.SplitPairs, r.FalseMerges(), r.FalseMergeQueries, r.FalseMergeReleases)
	return writeModel(req.OutPath, out.Document, report)
}
