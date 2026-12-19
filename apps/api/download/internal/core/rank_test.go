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
