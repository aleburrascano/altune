package matchertrain

import (
	"altune/api/cmd/api/commands/discographyreplay"
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

var (
	ErrNoPositives = errors.New("matchertrain: the captures hold no pair that shares an ISRC or UPC, so there is nothing to learn from")
	ErrNoNegatives = errors.New("matchertrain: the captures hold no pair that MusicBrainz facts confirm different, so there is no negative to learn from; the pairs with different ids that it does not know are left out (run with unconfirmed negatives to train on them as unlabeled)")
	ErrNoCutoff    = errors.New("matchertrain: no cutoff keeps the search and discography replays at their floors, so no model is written")
	ErrOptions     = errors.New("matchertrain: the options are invalid")
)

const musicBrainzPrefix = "musicbrainz:"

type Options struct {
	Floors               Floors
	Accepted             []string
	Folds                int
	InnerFolds           int
	Lambdas              []float64
	Quantiles            []float64
	UnconfirmedNegatives bool
	Votes                search.Votes
}

type Inputs struct {
	Records []searchreplay.Record
	Pages   []discographyreplay.Page
	Hash    string

	Recordings search.RecordingIndex
}

type CutoffRow struct {
	Quantile float64
	Cutoff   float64
	Replay   Replay
	Passes   bool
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

type Outcome struct {
	Document search.MatcherDocument
	Stats    map[string]SourceStats
	Samples  int
	Positive int
	Lambda   float64
	Baseline Replay
	Table    []CutoffRow
	Chosen   int
	Held     search.MatcherHeldOut
}

func (o Options) validate() error {
	if o.Folds < 2 || o.InnerFolds < 2 || len(o.Lambdas) == 0 || len(o.Quantiles) == 0 {
		return fmt.Errorf("%w: folds and inner folds need at least 2, and lambdas and quantiles at least one value", ErrOptions)
	}
	return nil
}

func (o Options) withServedVotes() (Options, error) {
	if err := o.validate(); err != nil {
		return o, err
	}
	if o.Votes.Ready() {
		return o, nil
	}
	votes, err := search.EmbeddedVotes()
	if err != nil {
		return o, fmt.Errorf("matchertrain: %w", err)
	}
	o.Votes = votes
	return o, nil
}

func Train(in Inputs, opt Options) (Outcome, error) {
	opt, err := opt.withServedVotes()
	if err != nil {
		return Outcome{}, err
	}
	recordings := recordingsOf(in)
	b := newBuilder(recordings, opt.UnconfirmedNegatives)
	for _, rec := range in.Records {
		b.addSearch(rec)
	}
	for _, page := range in.Pages {
		b.addPage(page)
	}
	out := Outcome{Stats: map[string]SourceStats{}, Samples: len(b.samples)}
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
	return train(in, opt, recordings, b.samples, out)
}

func recordingsOf(in Inputs) search.RecordingIndex {
	index := search.RecordingIndex{}
	for isrc, mbids := range in.Recordings {
		for _, mbid := range mbids {
			index.Add(isrc, mbid)
		}
	}
	add := func(facts map[string]searchreplay.Fact) {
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

func train(in Inputs, opt Options, recordings search.RecordingIndex, rows []sample, out Outcome) (Outcome, error) {
	of := foldGroups(append(groupsOf(rows), replayGroups(in)...), opt.Folds)
	foldModels, scores, labels, err := outerFolds(rows, of, opt)
	if err != nil {
		return out, err
	}
	replays := newReplayData(in.Records, in.Pages, of, opt, recordings)
	out.Baseline = replays.run(func(int) search.Matcher { return search.Matcher{} })
	out.Held = heldOut{labels: labels, scores: scores}.metrics(opt.Folds)
	positives := positiveScores(labels, scores)
	out.Table, out.Chosen, err = cutoffTable(replays, foldModels.models, positives, heldOut{labels: labels, scores: scores}, opt)
	if err != nil {
		return out, err
	}
	final, lambda, err := finalModel(rows, opt)
	if err != nil {
		return out, err
	}
	row := out.Table[out.Chosen]
	out.Lambda = lambda
	out.Document = document(final, row, in.Hash, out.Held, lambda)
	out.Document.Floors = floorsDocument(opt.Floors, opt.Accepted)
	return out, nil
}

func replayGroups(in Inputs) []string {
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

func outerFolds(rows []sample, of folding, opt Options) (foldFits, []float64, []float64, error) {
	fits := foldFits{models: make([]fitted, of.k)}
	var scores, labels []float64
	for held := range of.k {
		train, test := of.split(rows, held)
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

func finalModel(rows []sample, opt Options) (fitted, float64, error) {
	lambda, err := chooseLambda(rows, opt.Lambdas, opt.InnerFolds)
	if err != nil {
		return fitted{}, 0, err
	}
	m, err := fit(rows, lambda)
	return m, lambda, err
}

func cutoffTable(replays replayData, models []fitted, positives []float64, held heldOut, opt Options) ([]CutoffRow, int, error) {
	var table []CutoffRow
	seen := map[float64]bool{}
	for _, q := range opt.Quantiles {
		cutoff := quantile(positives, q)
		if seen[cutoff] {
			continue
		}
		seen[cutoff] = true
		replay := replays.run(func(fold int) search.Matcher { return matcherOf(models[fold], cutoff) })
		table = append(table, CutoffRow{Quantile: q, Cutoff: cutoff, Replay: replay, Passes: opt.Floors.met(replay), Merged: countPairs(held.labels, held.scores, cutoff)})
	}
	chosen := -1
	for i, row := range table {
		if !row.Passes {
			continue
		}
		if chosen < 0 || row.Replay.Cost() < table[chosen].Replay.Cost() ||
			(row.Replay.Cost() == table[chosen].Replay.Cost() && row.Cutoff > table[chosen].Cutoff) {
			chosen = i
		}
	}
	if chosen < 0 {
		return table, chosen, ErrNoCutoff
	}
	return table, chosen, nil
}

func matcherOf(m fitted, cutoff float64) search.Matcher {
	matcher, err := search.NewMatcher(search.MatcherParams{
		Features: search.PairFeatureNames(),
		Weights:  m.weights[:],
		Means:    m.mean[:],
		Scales:   m.scale[:],
		Bias:     m.bias,
		Cutoff:   cutoff,
	})
	if err != nil {
		return search.Matcher{}
	}
	return matcher
}

type heldOut struct {
	labels []float64
	scores []float64
}

func (h heldOut) metrics(folds int) search.MatcherHeldOut {
	positives := 0
	for _, y := range h.labels {
		positives += int(y)
	}
	return search.MatcherHeldOut{
		Folds:     folds,
		Positives: positives,
		Negatives: len(h.labels) - positives,
		LogLoss:   round(logLoss(h.labels, h.scores)),
		AUC:       round(auc(h.labels, h.scores)),
	}
}

func document(m fitted, row CutoffRow, hash string, held search.MatcherHeldOut, lambda float64) search.MatcherDocument {
	held.Lambda = lambda
	held.SearchAtOne = row.Replay.AtOne
	held.SearchFound = row.Replay.Found
	held.SearchMRR = round(row.Replay.MRR)
	held.SearchDupTop10 = row.Replay.OracleTop10
	held.SplitPairs = row.Replay.SplitPairs
	held.FalseMerges = row.Replay.FalseMerges()
	return search.MatcherDocument{
		Weights:          slices.Clone(m.weights[:]),
		Means:            slices.Clone(m.mean[:]),
		Scales:           slices.Clone(m.scale[:]),
		Bias:             m.bias,
		Cutoff:           row.Cutoff,
		TrainingDataHash: hash,
		HeldOut:          held,
	}
}

const roundTo = 1e6

func round(v float64) float64 { return math.Round(v*roundTo) / roundTo }
