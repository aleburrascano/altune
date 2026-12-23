package matching

import (
	"altune/api/download/internal/core"
	"fmt"
	"math"
	"strings"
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

type IdentityStanding int

const (
	IdentityUnproven IdentityStanding = iota
	IdentityProven
	IdentityPlausible
	IdentityRefused
)

func (v AudioVerdict) Standing() IdentityStanding {
	switch v.Kind {
	case VerdictHard:
		return IdentityProven
	case VerdictSoft:
		return IdentityPlausible
	case VerdictContradicted:
		return IdentityRefused
	case VerdictOtherVersion, VerdictDifferentSong, VerdictUnknown:
		return IdentityUnproven
	default:
		panic(fmt.Sprintf("unknown stored verdict %q", v.Kind))
	}
}

func (v AudioVerdict) RefusalReason() string {
	return "contradicted: " + strings.Join(v.Judged.Reasons, "; ")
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
	default:
		panic(fmt.Sprintf("unknown ruling %q", kind))
	}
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
