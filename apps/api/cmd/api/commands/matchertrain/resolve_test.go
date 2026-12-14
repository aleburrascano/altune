package matchertrain_test

import (
	"altune/api/cmd/api/commands/floorgate"
	"altune/api/cmd/api/commands/matchertrain"
	"altune/api/search"
	"errors"
	"slices"
	"testing"
)

func liveMatcher() search.MatcherDocument {
	return search.MatcherDocument{HeldOut: search.MatcherHeldOut{
		SearchAtOne: 141, SearchFound: 198, SearchMRR: 0.714207, SearchDupTop10: 13, SplitPairs: 173, FalseMerges: 53,
	}}
}

func ptr[T any](v T) *T { return &v }

func TestResolveFloors_DefaultsToTheLiveModelsHeldOutAndOnlyTightens(t *testing.T) {
	floors, accepted, err := matchertrain.ResolveFloors(liveMatcher(), matchertrain.Asked{})
	want := matchertrain.Ceilings{OracleDuplicates: 13, SplitPairs: 173, FalseMerges: 53}
	if err != nil || len(accepted) != 0 || floors.AtOne != 141 || floors.Found != 198 || floors.MRR != 0.714207 || floors.Ceilings == nil || *floors.Ceilings != want {
		t.Fatalf("default: got %+v, %v, %v", floors, accepted, err)
	}

	floors, _, err = matchertrain.ResolveFloors(liveMatcher(), matchertrain.Asked{AtOne: ptr(150), MRR: ptr(0.72), FalseMerges: ptr(0)})
	if err != nil || floors.AtOne != 150 || floors.Found != 198 || floors.MRR != 0.72 || floors.Ceilings.FalseMerges != 0 {
		t.Fatalf("tightened: got %+v, %v", floors, err)
	}
}

func TestResolveFloors_ALooserFlagIsRefusedUnlessRegressionIsAcceptedAndThenItIsRecorded(t *testing.T) {
	asked := matchertrain.Asked{AtOne: ptr(138), Found: ptr(190), FalseMerges: ptr(60)}
	if _, _, err := matchertrain.ResolveFloors(liveMatcher(), asked); !errors.Is(err, floorgate.ErrLoosened) {
		t.Fatalf("err = %v, want ErrLoosened", err)
	}

	asked.AcceptRegression = true
	floors, accepted, err := matchertrain.ResolveFloors(liveMatcher(), asked)

	if err != nil || floors.AtOne != 138 || floors.Found != 190 || floors.Ceilings.FalseMerges != 60 || !slices.Equal(accepted, []string{"#1", "found", "false merges"}) {
		t.Fatalf("got %+v, accepted %v, err %v, want the asked floors and all three recorded", floors, accepted, err)
	}
}

func TestTrain_WritesTheFloorsItUsedAndWhatItAcceptedIntoTheDocument(t *testing.T) {
	in := matchertrain.Inputs{Records: syntheticSearchKnownToMusicBrainz(t), Pages: syntheticPages(t)}
	first, err := matchertrain.Train(in, options())
	if err != nil {
		t.Fatalf("Train: %v", err)
	}
	reached := first.Table[first.Chosen].Replay
	opt := options()
	opt.Floors = matchertrain.Floors{
		AtOne: reached.AtOne, Found: reached.Found, MRR: reached.MRR,
		Ceilings: &matchertrain.Ceilings{OracleDuplicates: reached.OracleTop10, SplitPairs: reached.SplitPairs, FalseMerges: reached.FalseMerges()},
	}
	opt.Accepted = []string{"found"}

	out, err := matchertrain.Train(in, opt)
	if err != nil {
		t.Fatalf("Train with the floors the first run reached: %v", err)
	}

	f := out.Document.Floors
	if f.AtOne != reached.AtOne || f.Found != reached.Found || f.MRR != reached.MRR || f.FalseMerges != reached.FalseMerges() || !slices.Equal(f.AcceptedRegression, []string{"found"}) {
		t.Fatalf("floors = %+v, want the options' floors %+v and the accepted regression", f, opt.Floors)
	}
}

func TestTrain_ACeilingNoCutoffKeepsRefusesToProduceAModelWhateverTheFloorsSay(t *testing.T) {
	in := matchertrain.Inputs{Records: syntheticSearchKnownToMusicBrainz(t), Pages: syntheticPages(t)}
	ceilings := map[string]matchertrain.Ceilings{
		"oracle duplicates": {OracleDuplicates: -1, SplitPairs: 1_000_000, FalseMerges: 1_000_000},
		"split pairs":       {OracleDuplicates: 1_000_000, SplitPairs: -1, FalseMerges: 1_000_000},
		"false merges":      {OracleDuplicates: 1_000_000, SplitPairs: 1_000_000, FalseMerges: -1},
	}
	for name, c := range ceilings {
		opt := options()
		opt.Floors = matchertrain.Floors{Ceilings: &c}

		if _, err := matchertrain.Train(in, opt); !errors.Is(err, matchertrain.ErrNoCutoff) {
			t.Errorf("%s: err = %v, want ErrNoCutoff when every cutoff is above the ceiling", name, err)
		}
	}
}
