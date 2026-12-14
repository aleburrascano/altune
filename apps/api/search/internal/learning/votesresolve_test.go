package learning_test

import (
	"altune/api/search/internal/adapters/votesmodel"
	"altune/api/search/internal/learning"
	"bytes"
	"errors"
	"os"
	"slices"
	"testing"
)

func liveVotes() votesmodel.Document {
	return votesmodel.Document{HeldOut: votesmodel.HeldOut{
		AtOne: 142, MRR: 0.7123662820566222, OracleDuplicates: 15, FalseMergeQueries: 26,
		WithoutProvider: []votesmodel.Row{
			{Name: "deezer", AtOne: 84, MRR: 0.43},
			{Name: "spotify", AtOne: 109, MRR: 0.59},
		},
	}}
}


func TestResolveFloors_DefaultsEveryFloorToTheLiveModelsHeldOutMetrics(t *testing.T) {
	floors, accepted, err := learning.ResolveVotesFloors(liveVotes(), learning.VotesAsked{})

	want := learning.VotesFloors{
		AtOne: 142, MRR: 0.7123662820566222, OracleDuplicates: 15, FalseMergeQueries: 26,
		Without: map[string]learning.VotesWithoutFloor{"deezer": {AtOne: 84, MRR: 0.43}, "spotify": {AtOne: 109, MRR: 0.59}},
	}
	if err != nil || len(accepted) != 0 || floors.AtOne != want.AtOne || floors.MRR != want.MRR ||
		floors.OracleDuplicates != want.OracleDuplicates || floors.FalseMergeQueries != want.FalseMergeQueries ||
		floors.Without["deezer"] != want.Without["deezer"] || floors.Without["spotify"] != want.Without["spotify"] {
		t.Fatalf("got %+v, accepted %v, err %v, want %+v", floors, accepted, err, want)
	}
}

func TestResolveFloors_AFlagMayTightenAndMayAskForAnOracleCeilingOfZero(t *testing.T) {
	asked := learning.VotesAsked{
		AtOne: ptr(143), OracleDuplicates: ptr(0), FalseMergeQueries: ptr(20),
		Without: map[string]learning.VotesWithoutFloor{"deezer": {AtOne: 90, MRR: 0.5}, "youtube": {AtOne: 1, MRR: 0.1}},
	}

	floors, accepted, err := learning.ResolveVotesFloors(liveVotes(), asked)

	if err != nil || len(accepted) != 0 {
		t.Fatalf("err %v, accepted %v, want none", err, accepted)
	}
	if floors.AtOne != 143 || floors.OracleDuplicates != 0 || floors.FalseMergeQueries != 20 {
		t.Errorf("floors = %+v, want the tighter flags", floors)
	}
	if floors.Without["deezer"] != (learning.VotesWithoutFloor{AtOne: 90, MRR: 0.5}) || floors.Without["spotify"].AtOne != 109 {
		t.Errorf("without = %v, want deezer tightened and spotify left at the live row", floors.Without)
	}
	if floors.Without["youtube"] != (learning.VotesWithoutFloor{AtOne: 1, MRR: 0.1}) {
		t.Errorf("a provider the live model has no row for keeps the flag: %v", floors.Without)
	}
}

func TestResolveVotesFloors_ALooserFlagIsRefusedUnlessRegressionIsAcceptedAndThenItIsRecorded(t *testing.T) {
	loosen := map[string]learning.VotesAsked{
		"#1":                  {AtOne: ptr(100)},
		"mrr":                 {MRR: ptr(0.5)},
		"oracle duplicates":   {OracleDuplicates: ptr(16)},
		"false merges":        {FalseMergeQueries: ptr(27)},
		"a without row #1":    {Without: map[string]learning.VotesWithoutFloor{"spotify": {AtOne: 100, MRR: 0.59}}},
		"a without row's MRR": {Without: map[string]learning.VotesWithoutFloor{"spotify": {AtOne: 109, MRR: 0.2}}},
	}
	for name, asked := range loosen {
		if _, _, err := learning.ResolveVotesFloors(liveVotes(), asked); !errors.Is(err, learning.ErrLoosened) {
			t.Errorf("%s: err = %v, want ErrLoosened", name, err)
		}
		asked.AcceptRegression = true
		floors, accepted, err := learning.ResolveVotesFloors(liveVotes(), asked)
		if err != nil || len(accepted) != 1 {
			t.Errorf("%s: with -accept-regression got %+v, accepted %v, err %v, want one recorded regression", name, floors, accepted, err)
		}
	}
}

func TestRun_WritesTheFloorsItUsedAndWhatItAcceptedIntoTheDocument(t *testing.T) {
	req := request(t, 10)
	req.Options.Accepted = []string{"MRR"}
	var report bytes.Buffer

	if err := fitVotes(t, req, &report); err != nil {
		t.Fatalf("Run: %v\n%s", err, report.String())
	}

	raw, err := os.ReadFile(req.OutPath)
	if err != nil {
		t.Fatal(err)
	}
	doc, _, err := votesmodel.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	f := doc.Floors
	if f.AtOne != 10 || f.MRR != 1 || f.OracleDuplicates != 10 || f.FalseMergeQueries != 10 || !slices.Equal(f.AcceptedRegression, []string{"MRR"}) {
		t.Errorf("floors = %+v, want the options' floors and the accepted regression", f)
	}
	if len(f.WithoutProvider) != 2 || f.WithoutProvider[0].Name != "deezer" || f.WithoutProvider[1].Name != "spotify" {
		t.Errorf("without floors = %+v, want deezer and spotify in name order", f.WithoutProvider)
	}
}
