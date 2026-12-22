package matching

import "altune/api/download/internal/core"

type Finding struct {
	Verdict     string
	Fingerprint core.FingerprintResult
	Basis       string
	Score       float64
	Lowers      bool

	BitErrorRate float64
}

func (f Finding) Answered() bool { return f.Fingerprint != core.FingerprintSilent }
