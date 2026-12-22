package matching_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"testing"
)

func TestFindingOf_AnUnknownRulingIsNoAnswerWhateverTheComparison(t *testing.T) {
	for _, against := range []matching.Comparison{
		{Basis: matching.BasisFingerprint, Score: 0.97},
		{Basis: matching.BasisPreview, Score: 0.5, BitErrorRate: 0.06},
	} {
		finding := matching.FindingOf(matching.Verdict{Kind: matching.RulingUnknown, LowersStoredGrade: true}, against)

		if finding != (matching.Finding{}) || finding.Answered() {
			t.Errorf("FindingOf(unknown, %+v) = %+v, want no answer", against, finding)
		}
	}
}

func TestFindingOf_TheRulingDecidesTheVerdictAndTheFingerprintResult(t *testing.T) {
	cases := []struct {
		ruling      matching.Ruling
		verdict     string
		fingerprint core.FingerprintResult
	}{
		{matching.RulingProven, "hard", core.FingerprintMatches},
		{matching.RulingLikely, "soft", core.FingerprintApproximates},
		{matching.RulingContradicted, "contradicted", core.FingerprintContradicts},
	}
	for _, tc := range cases {
		t.Run(string(tc.ruling), func(t *testing.T) {
			finding := matching.FindingOf(matching.Verdict{Kind: tc.ruling}, matching.Comparison{Basis: matching.BasisFingerprint, Score: 0.93})

			want := matching.Finding{Verdict: tc.verdict, Fingerprint: tc.fingerprint, Basis: "acoustid", Score: 0.93}
			if finding != want || !finding.Answered() {
				t.Errorf("FindingOf = %+v, want %+v, answered", finding, want)
			}
		})
	}
}

func TestFindingOf_APreviewComparisonIsStoredAsAPreviewVerdictWithItsBitErrorRate(t *testing.T) {
	cases := map[matching.Ruling]core.FingerprintResult{
		matching.RulingProven: core.FingerprintMatches,
		matching.RulingLikely: core.FingerprintApproximates,
	}
	for ruling, fingerprint := range cases {
		t.Run(string(ruling), func(t *testing.T) {
			finding := matching.FindingOf(matching.Verdict{Kind: ruling}, matching.Comparison{Basis: matching.BasisPreview, Score: 0.4, BitErrorRate: 0.06})

			want := matching.Finding{Verdict: "preview", Fingerprint: fingerprint, Basis: "preview", Score: 0.4, BitErrorRate: 0.06}
			if finding != want {
				t.Errorf("FindingOf = %+v, want %+v", finding, want)
			}
		})
	}
}

func TestFindingOf_AVerdictThatLowersTheStoredGradeSaysSo(t *testing.T) {
	for _, lowers := range []bool{true, false} {
		finding := matching.FindingOf(matching.Verdict{Kind: matching.RulingProven, LowersStoredGrade: lowers}, matching.Comparison{Basis: matching.BasisFingerprint})

		if finding.Lowers != lowers {
			t.Errorf("Lowers = %v, want %v", finding.Lowers, lowers)
		}
	}
}
