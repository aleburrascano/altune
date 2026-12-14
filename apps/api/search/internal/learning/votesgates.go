package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"errors"
)

var ErrVotesOptions = errors.New("votesfit: the options are invalid")

type VotesReplay struct {
	Taps              int
	AtOne             int
	Found             int
	MRR               float64
	OracleDuplicates  int
	FalseMergeQueries int
	Without           []Score
}

func summarizeVotes(outs []queryOutcome, names []string) VotesReplay {
	r := VotesReplay{
		Taps: len(outs), AtOne: sum(queryColumn(outs, atOne)), Found: sum(queryColumn(outs, found)), MRR: mean(queryColumn(outs, reciprocal)),
		OracleDuplicates: sum(queryColumn(outs, oracle)), FalseMergeQueries: sum(queryColumn(outs, falseMerge)),
	}
	for i, name := range names {
		pick := func(values func(queryOutcome) []float64) []float64 {
			return queryColumn(outs, func(o queryOutcome) float64 { return values(o)[i] })
		}
		r.Without = append(r.Without, Score{
			Name: "without " + name, Taps: len(outs),
			AtOne: sum(pick(func(o queryOutcome) []float64 { return o.withoutAtOne })),
			Found: sum(pick(func(o queryOutcome) []float64 { return o.withoutFound })),
			MRR:   mean(pick(func(o queryOutcome) []float64 { return o.withoutRR })),
		})
	}
	return r
}

func replayRecords(records []capture.Record, matcher domain.Matcher, votes domain.Votes, recordings domain.RecordingIndex, names []string) VotesReplay {
	return summarizeVotes(queryOutcomes(records, servedRanker(matcher, votes), names, recordings), names)
}
