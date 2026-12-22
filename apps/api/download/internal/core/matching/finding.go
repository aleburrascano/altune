package matching

import "altune/api/download/internal/core"

const (
	BasisFingerprint = "acoustid"
	BasisPreview     = "preview"

	verdictPreview = "preview"
)

type Finding struct {
	Verdict     string
	Fingerprint core.FingerprintResult
	Basis       string
	Score       float64
	Lowers      bool

	BitErrorRate float64
}

func (f Finding) Answered() bool { return f.Fingerprint != core.FingerprintSilent }

type Comparison struct {
	Basis        string
	Score        float64
	BitErrorRate float64
}

func FindingOf(verdict Verdict, against Comparison) Finding {
	if verdict.Kind == RulingUnknown {
		return Finding{}
	}
	kind := StoredVerdictOf(verdict.Kind)
	finding := Finding{
		Verdict:      string(kind),
		Fingerprint:  FingerprintOf(kind),
		Basis:        against.Basis,
		Score:        against.Score,
		Lowers:       verdict.LowersStoredGrade,
		BitErrorRate: against.BitErrorRate,
	}
	if against.Basis == BasisPreview {
		finding.Verdict = verdictPreview
	}
	return finding
}
