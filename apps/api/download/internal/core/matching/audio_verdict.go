package matching

import (
	"altune/api/download/internal/core"
	"math"
)

type StoredVerdict string

const (
	VerdictHard          StoredVerdict = "hard"
	VerdictSoft          StoredVerdict = "soft"
	VerdictOtherVersion  StoredVerdict = "other_version"
	VerdictDifferentSong StoredVerdict = "different_song"
	VerdictUnknown       StoredVerdict = "unknown"
	VerdictContradicted  StoredVerdict = "contradicted"
)

type AudioVerdict struct {
	Kind      StoredVerdict
	Score     float64
	Surviving []core.LinkedRecording
	Judged    Verdict
}

func AudioVerdictOf(judged Verdict, results []core.FingerprintHit) AudioVerdict {
	return AudioVerdict{Kind: StoredVerdictOf(judged.Kind), Score: TopScore(results), Surviving: judged.Linked, Judged: judged}
}

func StoredVerdictOf(kind Ruling) StoredVerdict {
	switch kind {
	case RulingProven:
		return VerdictHard
	case RulingLikely:
		return VerdictSoft
	case RulingContradicted:
		return VerdictContradicted
	case RulingUnknown:
		return VerdictUnknown
	}
	return VerdictUnknown
}

func TopScore(results []core.FingerprintHit) float64 {
	var best float64
	seen := false
	for _, result := range results {
		if math.IsNaN(result.Score) {
			continue
		}
		if !seen || result.Score > best {
			best = result.Score
			seen = true
		}
	}
	return best
}
