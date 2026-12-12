package domain

import "altune/api/shared/music"

const PipelineGeneration = 2

type Grade string

const (
	GradeA     Grade = "A"
	GradeAUser Grade = "A_user"
	GradeB     Grade = "B"
	GradeC     Grade = "C"
	GradeD     Grade = "D"
	GradeF     Grade = "F"

	BestAvailable Grade = "best_available"
)

func (g Grade) IsVerified() bool { return g == GradeA || g == GradeAUser || g == GradeB }

type FingerprintResult int

const (
	FingerprintSilent FingerprintResult = iota
	FingerprintApproximates
	FingerprintMatches
	FingerprintContradicts
	FingerprintUnsupported
)

func GradeOf(fingerprint FingerprintResult, provenance music.DownloadProvenance, kind SourceKind) Grade {
	switch fingerprint {
	case FingerprintContradicts:
		return GradeF
	case FingerprintMatches:
		if kind.IsOfficial() {
			return GradeA
		}
		return GradeB
	case FingerprintApproximates:
		return GradeB
	case FingerprintUnsupported:
		return GradeD
	case FingerprintSilent:
	}
	if provenance == music.ProvenanceVerified || provenance == music.ProvenanceCorroborated {
		return GradeC
	}
	return GradeD
}

func (g Grade) rank() int {
	for i, known := range worstToBest {
		if known == g {
			return i
		}
	}
	return -1
}

func (g Grade) IsKnown() bool { return g.rank() >= 0 }

func (g Grade) Beats(other Grade) bool {
	return g.IsKnown() && other.IsKnown() && g.rank() > other.rank()
}

func (g Grade) IsTop() bool { return g == GradeA || g == GradeAUser }

func (g Grade) IsBestAvailable() bool { return g == BestAvailable }
