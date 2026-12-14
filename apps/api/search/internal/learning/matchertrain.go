package learning

import (
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/domain"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

var (
	ErrNoPositives    = errors.New("matchertrain: the captures hold no pair that shares an ISRC or UPC, so there is nothing to learn from")
	ErrNoNegatives    = errors.New("matchertrain: the captures hold no pair that MusicBrainz facts confirm different, so there is no negative to learn from; the pairs with different ids that it does not know are left out (run with unconfirmed negatives to train on them as unlabeled)")
	ErrMatcherOptions = errors.New("matchertrain: the options are invalid")
	errNoServedVotes  = errors.New("matchertrain: the options carry no votes model to replay the search with")
)

const musicBrainzPrefix = "musicbrainz:"

type MatcherLive struct {
	Document matchermodel.Document
	Matcher  domain.Matcher
	Served   Served
}

type MatcherOptions struct {
	Live                 MatcherLive
	Folds                int
	InnerFolds           int
	Lambdas              []float64
	Quantiles            []float64
	UnconfirmedNegatives bool
	Votes                domain.Votes
}

type MatcherInputs struct {
	Records []capture.Record
	Pages   []capture.Page
	Hash    string

	Recordings domain.RecordingIndex
}

type CutoffRow struct {
	Quantile float64
	Cutoff   float64
	Replay   MatcherReplay
	Passes   bool
	Gate     Gate
	Merged   PairCounts
}

type PairCounts struct {
	PositivesKept   int
	Positives       int
	NegativesMerged int
	Negatives       int
}

func countPairs(labels, scores []float64, cutoff float64) PairCounts {
	var c PairCounts
	for i, y := range labels {
		kept := keptCount[scores[i] >= cutoff]
		if y == 1 {
			c.Positives++
			c.PositivesKept += kept
			continue
		}
		c.Negatives++
		c.NegativesMerged += kept
	}
	return c
}

var keptCount = map[bool]int{false: 0, true: 1}

type MatcherOutcome struct {
	Document matchermodel.Document
	Stats    map[string]SourceStats
	Samples  int
	Positive int
	Lambda   float64
	Baseline MatcherReplay
	Live     MatcherReplay
	Table    []CutoffRow
	Chosen   int
	Held     matchermodel.HeldOut
	Gate     Gate
}

func (o MatcherOptions) validate() error {
	if o.Folds < 2 || o.InnerFolds < 2 || len(o.Lambdas) == 0 || len(o.Quantiles) == 0 {
		return fmt.Errorf("%w: folds and inner folds need at least 2, and lambdas and quantiles at least one value", ErrMatcherOptions)
	}
	return nil
}

func (o MatcherOptions) withServedVotes() (MatcherOptions, error) {
	if err := o.validate(); err != nil {
		return o, err
	}
	if !o.Votes.Ready() {
		return o, errNoServedVotes
	}
	return o, nil
}

func FitMatcher(in MatcherInputs, opt MatcherOptions) (MatcherOutcome, error) {
	opt, err := opt.withServedVotes()
	if err != nil {
		return MatcherOutcome{}, err
	}
	recordings := recordingsOf(in)
	b := newBuilder(recordings, opt.UnconfirmedNegatives)
	for _, rec := range in.Records {
		b.addSearch(rec)
	}
	for _, page := range in.Pages {
		b.addPage(page)
	}
	out := MatcherOutcome{Stats: map[string]SourceStats{}, Samples: len(b.samples)}
	for name, st := range b.stats {
		out.Stats[name] = *st
	}
	for _, s := range b.samples {
		out.Positive += int(s.y)
	}
	if out.Positive == 0 {
		return out, ErrNoPositives
	}
	if out.Positive == len(b.samples) {
		return out, ErrNoNegatives
	}
	return trainMatcher(in, opt, recordings, b.samples, out)
}

func recordingsOf(in MatcherInputs) domain.RecordingIndex {
	index := domain.RecordingIndex{}
	for isrc, mbids := range in.Recordings {
		for _, mbid := range mbids {
			index.Add(isrc, mbid)
		}
	}
	add := func(facts map[string]capture.Fact) {
		for key, fact := range facts {
			mbid, ok := strings.CutPrefix(key, musicBrainzPrefix)
			if !ok {
				continue
			}
			for _, isrc := range append([]string{fact.ISRC}, fact.ISRCs...) {
				index.Add(isrc, mbid)
			}
		}
	}
	for _, rec := range in.Records {
		add(rec.Facts)
	}
	for _, page := range in.Pages {
		add(page.Facts)
	}
	return index
}

func trainMatcher(in MatcherInputs, opt MatcherOptions, recordings domain.RecordingIndex, rows []sample, out MatcherOutcome) (MatcherOutcome, error) {
	of := foldGroups(append(groupsOf(rows), replayGroups(in)...), opt.Folds)
	foldModels, scores, labels, err := outerFolds(rows, of, opt)
	if err != nil {
		return out, err
	}
	replays := newReplayData(in.Records, in.Pages, of, opt, recordings)
	out.Baseline = replays.run(func(int) domain.Matcher { return domain.Matcher{} }).replay()
	live := replays.run(func(int) domain.Matcher { return opt.Live.Matcher })
	out.Live = live.replay()
	out.Held = heldOut{labels: labels, scores: scores}.metrics(opt.Folds)
	positives := positiveScores(labels, scores)
	sizes := trainingSizes{live: opt.Live.Document.HeldOut.Positives + opt.Live.Document.HeldOut.Negatives, candidate: len(rows)}
	out.Table, out.Chosen, err = cutoffTable(replays, foldModels.models, positives, heldOut{labels: labels, scores: scores}, opt, cutoffGate{live: live, hash: in.Hash, sizes: sizes})
	if err != nil {
		return out, err
	}
	final, lambda, err := finalModel(rows, opt)
	if err != nil {
		return out, err
	}
	row := out.Table[out.Chosen]
	out.Lambda = lambda
	out.Document = matcherDocument(final, row, in.Hash, out.Held, lambda)
	out.Document.TrainedThrough = newestTap(in.Records)
	out.Gate = row.Gate
	if sameMatcher(out.Document, opt.Live.Document) {
		out.Gate = NoChange()
	}
	return out, nil
}

func sameMatcher(a, b matchermodel.Document) bool {
	return slices.Equal(a.Weights, b.Weights) && slices.Equal(a.Means, b.Means) && slices.Equal(a.Scales, b.Scales) && a.Bias == b.Bias && a.Cutoff == b.Cutoff
}

func replayGroups(in MatcherInputs) []string {
	var groups []string
	for _, rec := range in.Records {
		groups = append(groups, sourceSearch+"\x00"+rec.QueryNorm)
	}
	for _, page := range in.Pages {
		groups = append(groups, sourceDiscography+"\x00"+page.Seed)
	}
	return groups
}

type foldFits struct {
	models []fitted
}

func outerFolds(rows []sample, of folding, opt MatcherOptions) (foldFits, []float64, []float64, error) {
	fits := foldFits{models: make([]fitted, of.k)}
	var scores, labels []float64
	for held := range of.k {
		train, test := splitSamples(of, rows, held)
		lambda, err := chooseLambda(train, opt.Lambdas, opt.InnerFolds)
		if err != nil {
			return fits, nil, nil, err
		}
		m, err := fit(train, lambda)
		if err != nil {
			return fits, nil, nil, err
		}
		fits.models[held] = m
		ys, ps := labelsAndScores(test, m)
		labels, scores = append(labels, ys...), append(scores, ps...)
	}
	return fits, scores, labels, nil
}

func positiveScores(labels, scores []float64) []float64 {
	var positives []float64
	for i, y := range labels {
		if y == 1 {
			positives = append(positives, scores[i])
		}
	}
	return sortedCopy(positives)
}

func finalModel(rows []sample, opt MatcherOptions) (fitted, float64, error) {
	lambda, err := chooseLambda(rows, opt.Lambdas, opt.InnerFolds)
	if err != nil {
		return fitted{}, 0, err
	}
	m, err := fit(rows, lambda)
	return m, lambda, err
}

type trainingSizes struct {
	live      int
	candidate int
}

type cutoffGate struct {
	live  matcherRun
	hash  string
	sizes trainingSizes
}

func cutoffTable(replays replayData, models []fitted, positives []float64, held heldOut, opt MatcherOptions, g cutoffGate) ([]CutoffRow, int, error) {
	var table []CutoffRow
	seen := map[float64]bool{}
	for _, q := range opt.Quantiles {
		cutoff := quantile(positives, q)
		if seen[cutoff] {
			continue
		}
		seen[cutoff] = true
		run := replays.run(func(fold int) domain.Matcher { return matcherOf(models[fold], cutoff) })
		gate, err := Decide(run.measures(g.live), g.hash, g.sizes.live, g.sizes.candidate)
		if err != nil {
			return nil, 0, err
		}
		table = append(table, CutoffRow{Quantile: q, Cutoff: cutoff, Replay: run.replay(), Passes: gate.NotWorse(), Gate: gate, Merged: countPairs(held.labels, held.scores, cutoff)})
	}
	return table, cheapest(table), nil
}

func cheapest(table []CutoffRow) int {
	notWorse := slices.ContainsFunc(table, func(r CutoffRow) bool { return r.Passes })
	chosen := -1
	for i, row := range table {
		if notWorse && !row.Passes {
			continue
		}
		if chosen < 0 || row.Replay.Cost() < table[chosen].Replay.Cost() ||
			(row.Replay.Cost() == table[chosen].Replay.Cost() && row.Cutoff > table[chosen].Cutoff) {
			chosen = i
		}
	}
	return chosen
}

func matcherOf(m fitted, cutoff float64) domain.Matcher {
	matcher, err := domain.NewMatcher(domain.MatcherParams{
		Features: domain.PairFeatureNames(),
		Weights:  m.weights[:],
		Means:    m.mean[:],
		Scales:   m.scale[:],
		Bias:     m.bias,
		Cutoff:   cutoff,
	})
	if err != nil {
		return domain.Matcher{}
	}
	return matcher
}

type heldOut struct {
	labels []float64
	scores []float64
}

func (h heldOut) metrics(folds int) matchermodel.HeldOut {
	positives := 0
	for _, y := range h.labels {
		positives += int(y)
	}
	return matchermodel.HeldOut{
		Folds:     folds,
		Positives: positives,
		Negatives: len(h.labels) - positives,
		LogLoss:   round(logLoss(h.labels, h.scores)),
		AUC:       round(auc(h.labels, h.scores)),
	}
}

func matcherDocument(m fitted, row CutoffRow, hash string, held matchermodel.HeldOut, lambda float64) matchermodel.Document {
	held.Lambda = lambda
	held.PairSource, held.ReplaySource = matchermodel.CrossValidated, matchermodel.CrossValidated
	held.SearchAtOne = row.Replay.AtOne
	held.SearchFound = row.Replay.Found
	held.SearchMRR = round(row.Replay.MRR)
	held.SearchDupTop10 = row.Replay.OracleTop10
	held.SplitPairs = row.Replay.SplitPairs
	held.FalseMerges = row.Replay.FalseMerges()
	return matchermodel.Document{
		Weights:          slices.Clone(m.weights[:]),
		Means:            slices.Clone(m.mean[:]),
		Scales:           slices.Clone(m.scale[:]),
		Bias:             m.bias,
		Cutoff:           row.Cutoff,
		TrainingDataHash: hash,
		HeldOut:          held,
		Gate:             matchermodel.Gate{BootstrapDraws: BootstrapDraws, IntervalLevel: IntervalLevel},
	}
}

const roundTo = 1e6

func round(v float64) float64 { return math.Round(v*roundTo) / roundTo }
