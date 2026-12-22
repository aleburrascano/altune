package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/core"
	"math"
	"testing"
)

func TestLibrary_EvidenceAcceptedNeedsWritableEvidenceAndAConfidenceInRange(t *testing.T) {
	cases := []struct {
		name string
		c    core.Completion
		want bool
	}{
		{"valid evidence", core.Completion{Confidence: 0.5, Evidence: &core.AcquisitionEvidence{Grade: core.GradeA}}, true},
		{"no evidence", core.Completion{Confidence: 0.5}, false},
		{"confidence out of range", core.Completion{Confidence: 1.5, Evidence: &core.AcquisitionEvidence{Grade: core.GradeA}}, false},
		{"evidence that cannot be written", core.Completion{Confidence: 0.5, Evidence: &core.AcquisitionEvidence{FingerprintScore: math.NaN()}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := memory.NewLibrary().EvidenceAccepted(tc.c); got != tc.want {
				t.Errorf("EvidenceAccepted = %v, want %v", got, tc.want)
			}
		})
	}
}
