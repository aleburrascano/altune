package matching_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"math"
	"testing"
)

func acoustIDResult(id string, score float64) core.FingerprintHit {
	return core.FingerprintHit{ID: core.FingerprintID(id), Score: score}
}

func TestAudioVerdictOf_ScoreIsTheTopResultScore(t *testing.T) {
	results := []core.FingerprintHit{acoustIDResult("low", 0.6), acoustIDResult("top", 0.93), acoustIDResult("mid", 0.7)}

	verdict := matching.AudioVerdictOf(matching.Verdict{}, results)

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

	verdict := matching.AudioVerdictOf(matching.Verdict{}, results)

	if verdict.Score != 0.93 {
		t.Errorf("Score = %v, want 0.93 (a NaN score must not poison the top score)", verdict.Score)
	}
}
