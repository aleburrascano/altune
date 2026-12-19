package core_test

import (
	"altune/api/library/internal/core"
	"testing"
)

func TestResolveEvidenceGrade(t *testing.T) {
	tests := []struct {
		name     string
		stored   string
		proposed string
		mayLower bool
		want     string
	}{
		{"a better grade replaces the stored one", "C", "B", false, "B"},
		{"the top user grade beats every other", "A", "A_user", false, "A_user"},
		{"an equal grade changes nothing", "B", "B", false, ""},
		{"a worse grade alone never lowers", "A", "B", false, ""},
		{"a worse grade lowers when the evidence may lower", "A", "B", true, "B"},
		{"a contradiction lowers to the floor", "C", "F", true, "F"},
		{"an ungraded track counts as D", "", "C", false, "C"},
		{"an ungraded track is not raised to D", "", "D", false, ""},
		{"an ungraded track is not lowered by F without leave", "", "F", false, ""},
		{"no proposed grade keeps the stored one", "C", "", true, ""},
		{"a stored D is raised", core.UngradedGrade, "A", false, "A"},
		{"best available stays against a raise", core.BestAvailableGrade, "A", false, ""},
		{"best available stays against a lowering", core.BestAvailableGrade, "F", true, ""},
		{"an unknown proposed grade needs leave to be written", "C", "Z", false, ""},
		{"an unknown proposed grade is written with leave", "C", "Z", true, "Z"},
		{"an unknown stored grade is replaced only with leave", "Z", "A", false, ""},
		{"an unknown stored grade is replaced with leave", "Z", "A", true, "A"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := core.ResolveEvidenceGrade(tt.stored, tt.proposed, tt.mayLower)

			if got != tt.want {
				t.Fatalf("ResolveEvidenceGrade(%q, %q, mayLower=%v) = %q, want %q", tt.stored, tt.proposed, tt.mayLower, got, tt.want)
			}
		})
	}
}
