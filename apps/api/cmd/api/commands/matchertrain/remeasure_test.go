package matchertrain_test

import (
	"altune/api/cmd/api/commands/floorgate"
	"altune/api/cmd/api/commands/matchertrain"
	"altune/api/search"
	"errors"
	"reflect"
	"testing"
)

func trainedModel(t *testing.T) (matchertrain.Inputs, search.MatcherDocument, search.Matcher) {
	t.Helper()
	in := matchertrain.Inputs{Records: syntheticSearchKnownToMusicBrainz(t), Pages: syntheticPages(t), Hash: "h"}
	out, err := matchertrain.Train(in, options())
	if err != nil {
		t.Fatalf("Train: %v", err)
	}
	encoded, err := search.EncodeMatcher(out.Document)
	if err != nil {
		t.Fatal(err)
	}
	doc, model, err := search.ParseMatcher(encoded)
	if err != nil {
		t.Fatal(err)
	}
	return in, doc, model
}

func TestRemeasure_KeepsTheWeightsAndCutoffAndWritesWhatTheModelNowScores(t *testing.T) {
	in, live, model := trainedModel(t)
	live.HeldOut.SearchAtOne, live.HeldOut.SearchFound, live.HeldOut.SearchMRR = 0, 0, 0
	live.HeldOut.SearchDupTop10, live.HeldOut.SplitPairs, live.HeldOut.FalseMerges = 1000, 1000, 1000

	out, err := matchertrain.Remeasure(in, live, model, options(), false)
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
	f := got.Floors
	if f.AtOne != r.AtOne || f.Found != r.Found || f.SearchDupTop10 != r.OracleTop10 || f.SplitPairs != r.SplitPairs || f.FalseMerges != r.FalseMerges() || len(f.AcceptedRegression) != 0 {
		t.Errorf("floors %+v are not the replay %+v", f, r)
	}
}

func TestRemeasure_AModelThatNowScoresBelowItsRecordedNumbersNeedsAcceptRegressionAndTheDocumentRecordsIt(t *testing.T) {
	in, live, model := trainedModel(t)
	live.HeldOut.SearchAtOne = 1_000_000

	if _, err := matchertrain.Remeasure(in, live, model, options(), false); !errors.Is(err, floorgate.ErrLoosened) {
		t.Fatalf("err = %v, want ErrLoosened", err)
	}

	out, err := matchertrain.Remeasure(in, live, model, options(), true)
	if err != nil {
		t.Fatalf("Remeasure with accept: %v", err)
	}
	if len(out.Document.Floors.AcceptedRegression) == 0 {
		t.Error("the document does not record the accepted regression")
	}
}
