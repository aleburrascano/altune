package core_test

import (
	"altune/api/download/internal/core"
	"testing"
)

func TestBeats_AUserIsTheTopOfTheScale(t *testing.T) {
	if !core.GradeAUser.Beats(core.GradeA) || core.GradeA.Beats(core.GradeAUser) || core.GradeAUser.Beats(core.GradeAUser) {
		t.Error("A_user must beat A, and nothing beats A_user")
	}
	if !core.GradeAUser.IsKnown() || !core.GradeAUser.IsTop() || !core.GradeA.IsTop() || core.GradeB.IsTop() {
		t.Error("only A and A_user are top grades")
	}
}

func TestGradeAfterInPlace_OnlyAPermittedVerdictLowersTheGrade(t *testing.T) {
	cases := []struct {
		name   string
		stored core.Grade
		record core.InPlaceRecord
		want   core.Grade
	}{
		{"a best-available track stays best available when lowering is allowed", core.BestAvailable, core.InPlaceRecord{Grade: "F", MayLower: true}, core.BestAvailable},
		{"a best-available track stays best available without lowering", core.BestAvailable, core.InPlaceRecord{Grade: "B"}, core.BestAvailable},
		{"a lowering verdict lowers a graded track", core.GradeB, core.InPlaceRecord{Grade: "F", MayLower: true}, core.GradeF},
		{"a weaker verdict without permission keeps the grade", core.GradeB, core.InPlaceRecord{Grade: "C"}, core.GradeB},
		{"no recorded grade keeps the grade", core.GradeB, core.InPlaceRecord{}, core.GradeB},
		{"an ungraded track takes a grade above D, as the store writes it", "", core.InPlaceRecord{Grade: "C"}, core.GradeC},
		{"an ungraded track keeps no grade when the verdict only says D", "", core.InPlaceRecord{Grade: "D"}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := core.GradeAfterInPlace(tc.stored, tc.record); got != tc.want {
				t.Errorf("GradeAfterInPlace(%q, %+v) = %q, want %q", tc.stored, tc.record, got, tc.want)
			}
		})
	}
}

func TestBeats_OnlyAStrictlyHigherKnownGradeWins(t *testing.T) {
	cases := []struct {
		name      string
		candidate core.Grade
		current   core.Grade
		want      bool
	}{
		{"A beats B", core.GradeA, core.GradeB, true},
		{"B beats C", core.GradeB, core.GradeC, true},
		{"C beats D", core.GradeC, core.GradeD, true},
		{"D beats F", core.GradeD, core.GradeF, true},
		{"A beats F", core.GradeA, core.GradeF, true},
		{"an equal grade does not beat itself", core.GradeC, core.GradeC, false},
		{"B does not beat A", core.GradeB, core.GradeA, false},
		{"F does not beat D", core.GradeF, core.GradeD, false},
		{"an unknown candidate beats nothing", core.Grade("Z"), core.GradeF, false},
		{"nothing is beaten by an unknown current grade", core.GradeA, core.Grade(""), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.candidate.Beats(tc.current); got != tc.want {
				t.Errorf("%q.Beats(%q) = %v, want %v", tc.candidate, tc.current, got, tc.want)
			}
		})
	}
}

func TestGradeWrittenInPlace_WritesAGradeOnlyWhenTheVerdictMayChangeIt(t *testing.T) {
	cases := []struct {
		name     string
		stored   core.Grade
		proposed string
		mayLower bool
		want     core.Grade
		written  bool
	}{
		{"a better grade replaces the stored one", core.GradeC, "B", false, core.GradeB, true},
		{"the top user grade beats every other", core.GradeA, "A_user", false, core.GradeAUser, true},
		{"an equal grade changes nothing", core.GradeB, "B", false, "", false},
		{"a worse grade alone never lowers", core.GradeA, "B", false, "", false},
		{"a worse grade lowers when the evidence may lower", core.GradeA, "B", true, core.GradeB, true},
		{"a contradiction lowers to the floor", core.GradeC, "F", true, core.GradeF, true},
		{"an ungraded track counts as D", "", "C", false, core.GradeC, true},
		{"an ungraded track is not raised to D", "", "D", false, "", false},
		{"an ungraded track is given D when the evidence may lower", "", "D", true, core.GradeD, true},
		{"an ungraded track is not lowered by F without leave", "", "F", false, "", false},
		{"no proposed grade keeps the stored one", core.GradeC, "", true, "", false},
		{"a stored D is raised", core.GradeD, "A", false, core.GradeA, true},
		{"best available stays against a raise", core.BestAvailable, "A", false, "", false},
		{"best available stays against a lowering", core.BestAvailable, "F", true, "", false},
		{"an unknown proposed grade needs leave to be written", core.GradeC, "Z", false, "", false},
		{"an unknown proposed grade is written with leave", core.GradeC, "Z", true, "Z", true},
		{"an unknown stored grade is replaced only with leave", "Z", "A", false, "", false},
		{"an unknown stored grade is replaced with leave", "Z", "A", true, core.GradeA, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, written := core.GradeWrittenInPlace(tc.stored, core.InPlaceRecord{Grade: tc.proposed, MayLower: tc.mayLower})
			if got != tc.want || written != tc.written {
				t.Errorf("GradeWrittenInPlace(%q, %q, mayLower %v) = %q, %v, want %q, %v", tc.stored, tc.proposed, tc.mayLower, got, written, tc.want, tc.written)
			}
		})
	}
}
