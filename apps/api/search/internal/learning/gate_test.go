package learning_test

import (
	"altune/api/search/internal/learning"
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

func repeated(n int, v float64) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = v
	}
	return out
}

func outcomeOf(t *testing.T, g learning.Gate, name string) learning.Verdict {
	t.Helper()
	i := slices.IndexFunc(g.Verdicts, func(v learning.Verdict) bool { return v.Name == name })
	if i < 0 {
		t.Fatalf("no verdict for %q in %+v", name, g.Verdicts)
	}
	return g.Verdicts[i]
}

func TestDecide_AMeasureWorseOnEveryQueryRefusesTheCandidateWhateverItsOtherMeasuresDo(t *testing.T) {
	measures := []learning.Measure{
		{Name: "#1", Live: repeated(40, 1), Candidate: repeated(40, 0)},
		{Name: "duplicates", Lower: true, Live: repeated(40, 1), Candidate: repeated(40, 0)},
	}

	g, err := learning.Decide(measures, "hash", 10, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if g.Adopt || outcomeOf(t, g, "#1").Outcome != learning.Worse || outcomeOf(t, g, "duplicates").Outcome != learning.Better {
		t.Errorf("gate = %+v, want refused with #1 worse and duplicates better", g)
	}
	if !strings.Contains(g.Reason, "#1") {
		t.Errorf("reason %q does not name the measure that is worse", g.Reason)
	}
}

func TestDecide_ALowerIsBetterMeasureThatRisesIsWorse(t *testing.T) {
	measures := []learning.Measure{{Name: "false merges", Lower: true, Live: repeated(40, 0), Candidate: repeated(40, 1)}}

	g, err := learning.Decide(measures, "hash", 10, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if g.Adopt || outcomeOf(t, g, "false merges").Outcome != learning.Worse {
		t.Errorf("gate = %+v, want false merges worse and no adoption", g)
	}
}

func TestDecide_AChangeInsideTheNoiseIsNotWorseAndNotBetter(t *testing.T) {
	live, cand := repeated(40, 0), repeated(40, 0)
	live[0], cand[1] = 1, 1

	g, err := learning.Decide([]learning.Measure{{Name: "#1", Live: live, Candidate: cand}}, "hash", 10, 10)
	if err != nil {
		t.Fatal(err)
	}
	v := outcomeOf(t, g, "#1")
	if v.Outcome != learning.Noise || v.Low >= 0 || v.High <= 0 {
		t.Errorf("verdict = %+v, want an interval that straddles zero", v)
	}
	if g.Adopt {
		t.Errorf("adopted with nothing better and no larger training set: %+v", g)
	}
}

func TestDecide_NothingWorseAndNothingBetterAdoptsOnlyWithAStrictlyLargerTrainingSet(t *testing.T) {
	same := []learning.Measure{{Name: "#1", Live: repeated(40, 1), Candidate: repeated(40, 1)}}

	equal, err := learning.Decide(same, "hash", 100, 100)
	if err != nil {
		t.Fatal(err)
	}
	larger, err := learning.Decide(same, "hash", 100, 101)
	if err != nil {
		t.Fatal(err)
	}

	if equal.Adopt {
		t.Errorf("adopted a candidate that is no better on an equal training set: %+v", equal)
	}
	if !larger.Adopt {
		t.Errorf("refused a candidate that is worse on nothing and trained on more: %+v", larger)
	}
}

func TestDecide_AMeasureBetterBeyondTheNoiseAdoptsWithoutALargerTrainingSet(t *testing.T) {
	measures := []learning.Measure{{Name: "#1", Live: repeated(40, 0), Candidate: repeated(40, 1)}}

	g, err := learning.Decide(measures, "hash", 100, 100)
	if err != nil {
		t.Fatal(err)
	}
	if !g.Adopt || outcomeOf(t, g, "#1").Outcome != learning.Better {
		t.Errorf("gate = %+v, want adopted on a measure that is better", g)
	}
}

func TestDecide_TheSameHashGivesTheSameIntervalsAndAnotherHashMayNot(t *testing.T) {
	live, cand := repeated(60, 0), repeated(60, 0)
	for i := range 20 {
		cand[i] = 1
	}
	for i := 20; i < 30; i++ {
		live[i] = 1
	}
	measures := []learning.Measure{{Name: "#1", Live: live, Candidate: cand}}

	a, _ := learning.Decide(measures, "hash-a", 1, 1)
	b, _ := learning.Decide(measures, "hash-a", 1, 1)
	c, _ := learning.Decide(measures, "hash-b", 1, 1)

	if a.Verdicts[0] != b.Verdicts[0] {
		t.Errorf("the same hash gave %+v then %+v", a.Verdicts[0], b.Verdicts[0])
	}
	if a.Verdicts[0].Low == c.Verdicts[0].Low && a.Verdicts[0].High == c.Verdicts[0].High {
		t.Errorf("another hash gave the very same interval %+v, so the seed is not used", c.Verdicts[0])
	}
}

func TestDecide_AMeanMeasureIsReportedAsAMeanAndACountMeasureAsACount(t *testing.T) {
	measures := []learning.Measure{
		{Name: "MRR", Mean: true, Live: repeated(10, 0.5), Candidate: repeated(10, 1)},
		{Name: "#1", Live: repeated(10, 0), Candidate: repeated(10, 1)},
	}

	g, err := learning.Decide(measures, "hash", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if v := outcomeOf(t, g, "MRR"); v.Live != 0.5 || v.Candidate != 1 || v.Low != 0.5 || v.High != 0.5 {
		t.Errorf("MRR verdict = %+v, want means 0.5 and 1 and an interval of 0.5", v)
	}
	if v := outcomeOf(t, g, "#1"); v.Live != 0 || v.Candidate != 10 {
		t.Errorf("#1 verdict = %+v, want counts 0 and 10", v)
	}
}

func TestDecide_RefusesMeasuresThatAreNotPairedOneToOne(t *testing.T) {
	_, err := learning.Decide([]learning.Measure{{Name: "#1", Live: repeated(3, 1), Candidate: repeated(4, 1)}}, "hash", 1, 1)

	if !errors.Is(err, learning.ErrUnpaired) {
		t.Fatalf("err = %v, want ErrUnpaired", err)
	}
}

func TestGateWrite_PrintsEveryMeasureWithLiveCandidateIntervalAndVerdictAndNothingElse(t *testing.T) {
	measures := []learning.Measure{{Name: "#1", Live: repeated(40, 1), Candidate: repeated(40, 0)}}
	g, err := learning.Decide(measures, "hash", 10, 20)
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	g.Write(&out)

	for _, want := range []string{"#1", "worse", "live", "candidate", "interval", "not adopted", "10000 draws", "95%"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the report lacks %q:\n%s", want, out.String())
		}
	}
}

func TestDecideWindow_AdoptsWhenNothingIsWorseBecauseTheWindowIsNewData(t *testing.T) {
	measures := []learning.Measure{{Name: "#1", Live: repeated(40, 1), Candidate: repeated(40, 1)}}

	g, err := learning.DecideWindow(measures, "hash", 40)
	if err != nil {
		t.Fatal(err)
	}

	if !g.Adopt || !strings.Contains(g.Reason, "40 taps newer than the live model's training") {
		t.Errorf("gate = %+v, want adopted on a window of 40 new taps", g)
	}
}

func TestDecideWindow_RefusesAMeasureWorseBeyondTheNoiseWhateverTheWindowSize(t *testing.T) {
	measures := []learning.Measure{
		{Name: "#1", Live: repeated(40, 1), Candidate: repeated(40, 0)},
		{Name: "duplicates", Lower: true, Live: repeated(40, 1), Candidate: repeated(40, 0)},
	}

	g, err := learning.DecideWindow(measures, "hash", 40)
	if err != nil {
		t.Fatal(err)
	}

	if g.Adopt || !strings.Contains(g.Reason, "#1") {
		t.Errorf("gate = %+v, want refused naming #1", g)
	}
}

func TestDecideWindow_ReportsTheWindowInPlaceOfTheTrainingSets(t *testing.T) {
	g, err := learning.DecideWindow([]learning.Measure{{Name: "#1", Live: repeated(5, 1), Candidate: repeated(5, 1)}}, "hash", 5)
	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	g.Write(&out)

	if !strings.Contains(out.String(), "window") || strings.Contains(out.String(), "training set") {
		t.Errorf("the report does not describe the window:\n%s", out.String())
	}
}

func TestNoChange_IsNotAdoptedAndSaysSo(t *testing.T) {
	g := learning.NoChange()

	var out bytes.Buffer
	g.Write(&out)

	if g.Adopt || !strings.Contains(out.String(), "no change") {
		t.Errorf("gate = %+v, report %q", g, out.String())
	}
}
