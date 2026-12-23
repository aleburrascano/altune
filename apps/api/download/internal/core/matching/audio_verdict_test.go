package matching_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"altune/api/shared/timingtest"
	"math"
	"testing"
)

func acoustIDResult(id string, score float64) core.FingerprintHit {
	return core.FingerprintHit{ID: core.FingerprintID(id), Score: score}
}

func TestAudioVerdictOf_ScoreIsTheTopResultScore(t *testing.T) {
	results := []core.FingerprintHit{acoustIDResult("low", 0.6), acoustIDResult("top", 0.93), acoustIDResult("mid", 0.7)}

	verdict := matching.AudioVerdictOf(matching.Verdict{Kind: matching.RulingUnknown}, results)

	if verdict.Score != 0.93 {
		t.Errorf("Score = %v, want 0.93", verdict.Score)
	}
}

func TestAudioVerdictOf_ScoreIgnoresANaNResultScore(t *testing.T) {
	results := []core.FingerprintHit{
		acoustIDResult("malformed", math.NaN()),
		acoustIDResult("top", 0.93),
		acoustIDResult("mid", 0.7),
	}

	verdict := matching.AudioVerdictOf(matching.Verdict{Kind: matching.RulingUnknown}, results)

	if verdict.Score != 0.93 {
		t.Errorf("Score = %v, want 0.93 (a NaN score must not poison the top score)", verdict.Score)
	}
}

func TestAudioVerdict_TheStoredVerdictDecidesWhetherTheFingerprintProvesPassesOrRefusesTheFile(t *testing.T) {
	cases := map[matching.StoredVerdict]matching.IdentityStanding{
		matching.VerdictHard:          matching.IdentityProven,
		matching.VerdictSoft:          matching.IdentityPlausible,
		matching.VerdictContradicted:  matching.IdentityRefused,
		matching.VerdictOtherVersion:  matching.IdentityUnproven,
		matching.VerdictDifferentSong: matching.IdentityUnproven,
		matching.VerdictUnknown:       matching.IdentityUnproven,
	}
	for kind, want := range cases {
		if got := (matching.AudioVerdict{Kind: kind}).Standing(); got != want {
			t.Errorf("AudioVerdict{Kind: %q}.Standing() = %v, want %v", kind, got, want)
		}
	}
}

func TestAudioVerdict_AVerdictOfNoKnownKindHasNoStanding(t *testing.T) {
	timingtest.ExpectPanicContaining(t, `unknown stored verdict "mixed"`, func() {
		_ = matching.AudioVerdict{Kind: "mixed"}.Standing()
	})
}

func TestStoredVerdictOf_ARulingOfNoKnownKindHasNoStoredVerdict(t *testing.T) {
	timingtest.ExpectPanicContaining(t, `unknown ruling "maybe"`, func() {
		_ = matching.StoredVerdictOf("maybe")
	})
}

func TestAudioVerdict_ARefusalNamesEveryReasonTheJudgeGave(t *testing.T) {
	verdict := matching.AudioVerdict{Kind: matching.VerdictContradicted, Judged: matching.Verdict{Reasons: []string{"links another recording", "the title names a live take"}}}

	if got, want := verdict.RefusalReason(), "contradicted: links another recording; the title names a live take"; got != want {
		t.Errorf("RefusalReason() = %q, want %q", got, want)
	}
}
