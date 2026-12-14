package learning_test

import (
	"altune/api/search"
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"errors"
	"reflect"
	"testing"
)

func trainedModel(t *testing.T) (learning.MatcherInputs, matchermodel.Document, domain.Matcher) {
	t.Helper()
	in := learning.MatcherInputs{Records: syntheticSearchKnownToMusicBrainz(t), Pages: syntheticPages(t), Hash: "h"}
	out, err := learning.FitMatcher(in, options())
	if err != nil {
		t.Fatalf("Train: %v", err)
	}
	encoded, err := matchermodel.Encode(out.Document)
	if err != nil {
		t.Fatal(err)
	}
	doc, model, err := matchermodel.Parse(encoded)
	if err != nil {
		t.Fatal(err)
	}
	return in, doc, model
}

func TestRemeasure_KeepsTheWeightsAndCutoffAndWritesWhatTheModelNowScoresLabeledInSample(t *testing.T) {
	in, live, model := trainedModel(t)
	live.HeldOut.SearchAtOne, live.HeldOut.SearchFound, live.HeldOut.SearchMRR = 0, 0, 0
	live.HeldOut.SearchDupTop10, live.HeldOut.SplitPairs, live.HeldOut.FalseMerges = 1000, 1000, 1000
	opt := options()
	opt.Live = learning.MatcherLive{Document: live, Matcher: model}

	out, err := learning.Remeasure(in, opt)
	if err != nil {
		t.Fatalf("Remeasure: %v", err)
	}

	got := out.Document
	if !reflect.DeepEqual(got.Weights, live.Weights) || !reflect.DeepEqual(got.Means, live.Means) || !reflect.DeepEqual(got.Scales, live.Scales) || got.Bias != live.Bias || got.Cutoff != live.Cutoff || got.TrainingDataHash != live.TrainingDataHash {
		t.Errorf("the model changed: got %+v, live %+v", got, live)
	}
	if got.HeldOut.Folds != live.HeldOut.Folds || got.HeldOut.AUC != live.HeldOut.AUC || got.HeldOut.LogLoss != live.HeldOut.LogLoss {
		t.Errorf("the pair-level held-out numbers changed: %+v", got.HeldOut)
	}
	r := out.Replay
	if r.Taps == 0 || got.HeldOut.SearchAtOne != r.AtOne || got.HeldOut.SearchFound != r.Found || got.HeldOut.SearchDupTop10 != r.OracleTop10 || got.HeldOut.SplitPairs != r.SplitPairs || got.HeldOut.FalseMerges != r.FalseMerges() {
		t.Errorf("held_out %+v does not hold the replay %+v", got.HeldOut, r)
	}
	if got.HeldOut.ReplaySource != matchermodel.InSample || got.HeldOut.PairSource != matchermodel.CrossValidated {
		t.Errorf("sources = %q and %q, want the replay in_sample beside cross_validated pair metrics", got.HeldOut.ReplaySource, got.HeldOut.PairSource)
	}
	if got.Gate.BootstrapDraws != learning.BootstrapDraws || got.Gate.IntervalLevel != learning.IntervalLevel {
		t.Errorf("gate = %+v, want the constants the gate runs with", got.Gate)
	}
}

func TestRemeasure_AQueryThatAppearsTwiceInTheCaptureCountsItsDuplicatesOnce(t *testing.T) {
	rec := capture.Record{
		Tap: capture.Tap{QueryNorm: "same title", Signature: "sig", Title: "Same Title"},
		Providers: [][]search.SearchResult{
			{result(t, search.ResultKindTrack, "Same Title", "deezer", "d1", isrc(1))},
			{result(t, search.ResultKindTrack, "Same Title", "applemusic", "a1", isrc(2))},
		},
	}
	opt := options()
	opt.Live = learning.MatcherLive{Document: matchermodel.Document{TrainingDataHash: "h"}}

	once, err := learning.Remeasure(learning.MatcherInputs{Records: []capture.Record{rec}, Hash: "h"}, opt)
	if err != nil {
		t.Fatal(err)
	}
	twice, err := learning.Remeasure(learning.MatcherInputs{Records: []capture.Record{rec, rec}, Hash: "h"}, opt)
	if err != nil {
		t.Fatal(err)
	}

	if once.Replay.OracleTop10 != 1 || twice.Replay.OracleTop10 != 1 || twice.Replay.Taps != 2 {
		t.Errorf("duplicates once %d, twice %d, taps %d, want 1, 1 and 2", once.Replay.OracleTop10, twice.Replay.OracleTop10, twice.Replay.Taps)
	}
}

func TestRemeasure_RefusesCapturesThatAreNotTheOnesTheModelWasTrainedOn(t *testing.T) {
	in, live, model := trainedModel(t)
	in.Hash = "another capture"
	opt := options()
	opt.Live = learning.MatcherLive{Document: live, Matcher: model}

	out, err := learning.Remeasure(in, opt)

	if !errors.Is(err, learning.ErrCapturesChanged) {
		t.Fatalf("err = %v, want ErrCapturesChanged", err)
	}
	if out.Document.Weights != nil {
		t.Errorf("a document came back with the refusal: %+v", out.Document)
	}
}
