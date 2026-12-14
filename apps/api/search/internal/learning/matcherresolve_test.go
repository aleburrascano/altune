package learning_test

import (
	"altune/api/search/internal/adapters/matchermodel"
	"altune/api/search/internal/learning"
	"errors"
	"slices"
	"testing"
)

func liveMatcher() matchermodel.Document {
	return matchermodel.Document{HeldOut: matchermodel.HeldOut{
		SearchAtOne: 141, SearchFound: 198, SearchMRR: 0.714207, SearchDupTop10: 13, SplitPairs: 173, FalseMerges: 53,
	}}
}

func TestResolveFloors_DefaultsToTheLiveModelsHeldOutAndOnlyTightens(t *testing.T) {
	floors, accepted, err := learning.ResolveMatcherFloors(liveMatcher(), learning.MatcherAsked{})
	want := learning.MatcherCeilings{OracleDuplicates: 13, SplitPairs: 173, FalseMerges: 53}
	if err != nil || len(accepted) != 0 || floors.AtOne != 141 || floors.Found != 198 || floors.MRR != 0.714207 || floors.Ceilings == nil || *floors.Ceilings != want {
		t.Fatalf("default: got %+v, %v, %v", floors, accepted, err)
	}

	floors, _, err = learning.ResolveMatcherFloors(liveMatcher(), learning.MatcherAsked{AtOne: ptr(150), MRR: ptr(0.72), FalseMerges: ptr(0)})
	if err != nil || floors.AtOne != 150 || floors.Found != 198 || floors.MRR != 0.72 || floors.Ceilings.FalseMerges != 0 {
		t.Fatalf("tightened: got %+v, %v", floors, err)
	}
}

func TestResolveFloors_ALooserFlagIsRefusedUnlessRegressionIsAcceptedAndThenItIsRecorded(t *testing.T) {
	asked := learning.MatcherAsked{AtOne: ptr(138), Found: ptr(190), FalseMerges: ptr(60)}
	if _, _, err := learning.ResolveMatcherFloors(liveMatcher(), asked); !errors.Is(err, learning.ErrLoosened) {
		t.Fatalf("err = %v, want ErrLoosened", err)
	}

	asked.AcceptRegression = true
	floors, accepted, err := learning.ResolveMatcherFloors(liveMatcher(), asked)

	if err != nil || floors.AtOne != 138 || floors.Found != 190 || floors.Ceilings.FalseMerges != 60 || !slices.Equal(accepted, []string{"#1", "found", "false merges"}) {
		t.Fatalf("got %+v, accepted %v, err %v, want the asked floors and all three recorded", floors, accepted, err)
	}
}

func TestTrain_WritesTheFloorsItUsedAndWhatItAcceptedIntoTheDocument(t *testing.T) {
	in := learning.MatcherInputs{Records: syntheticSearchKnownToMusicBrainz(t), Pages: syntheticPages(t)}
	first, err := learning.FitMatcher(in, options())
	if err != nil {
		t.Fatalf("Train: %v", err)
	}
	reached := first.Table[first.Chosen].Replay
	opt := options()
	opt.Floors = learning.MatcherFloors{
		AtOne: reached.AtOne, Found: reached.Found, MRR: reached.MRR,
		Ceilings: &learning.MatcherCeilings{OracleDuplicates: reached.OracleTop10, SplitPairs: reached.SplitPairs, FalseMerges: reached.FalseMerges()},
	}
	opt.Accepted = []string{"found"}

	out, err := learning.FitMatcher(in, opt)
	if err != nil {
		t.Fatalf("Train with the floors the first run reached: %v", err)
	}

	f := out.Document.Floors
	if f.AtOne != reached.AtOne || f.Found != reached.Found || f.MRR != reached.MRR || f.FalseMerges != reached.FalseMerges() || !slices.Equal(f.AcceptedRegression, []string{"found"}) {
		t.Fatalf("floors = %+v, want the options' floors %+v and the accepted regression", f, opt.Floors)
	}
}

func TestTrain_ACeilingNoCutoffKeepsRefusesToProduceAModelWhateverTheFloorsSay(t *testing.T) {
	in := learning.MatcherInputs{Records: syntheticSearchKnownToMusicBrainz(t), Pages: syntheticPages(t)}
	ceilings := map[string]learning.MatcherCeilings{
		"oracle duplicates": {OracleDuplicates: -1, SplitPairs: 1_000_000, FalseMerges: 1_000_000},
		"split pairs":       {OracleDuplicates: 1_000_000, SplitPairs: -1, FalseMerges: 1_000_000},
		"false merges":      {OracleDuplicates: 1_000_000, SplitPairs: 1_000_000, FalseMerges: -1},
	}
	for name, c := range ceilings {
		opt := options()
		opt.Floors = learning.MatcherFloors{Ceilings: &c}

		if _, err := learning.FitMatcher(in, opt); !errors.Is(err, learning.ErrNoCutoff) {
			t.Errorf("%s: err = %v, want ErrNoCutoff when every cutoff is above the ceiling", name, err)
		}
	}
}
