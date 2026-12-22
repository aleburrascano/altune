package matching

import (
	"altune/api/download/internal/core"
	"slices"
)

type ProofFacts struct {
	CatalogISRC core.ISRC
	CatalogMBID core.MBID
	Identity    core.ResolvedRecording
	HardVerdict bool
	Surviving   []core.LinkedRecording
}

func ProveISRC(f ProofFacts) (core.ISRC, core.ProofSource) {
	switch {
	case f.CatalogISRC != "":
		return f.CatalogISRC, core.ProofCatalog
	case f.Identity.ISRC == "":
		return "", core.ProofUnproven
	case f.identityIsCatalogPin():
		return f.Identity.ISRC, core.ProofPinnedRecording
	case f.fingerprintProvesIdentity():
		return f.Identity.ISRC, core.ProofFingerprint
	}
	return "", core.ProofUnproven
}

func (f ProofFacts) identityIsCatalogPin() bool {
	return f.CatalogMBID != "" && f.Identity.MBID == f.CatalogMBID
}

func (f ProofFacts) fingerprintProvesIdentity() bool {
	if !f.HardVerdict || f.Identity.ReferenceDoubted {
		return false
	}
	return slices.ContainsFunc(f.Surviving, func(recording core.LinkedRecording) bool {
		return recording.MBID != "" && slices.Contains(f.Identity.MBIDs, recording.MBID)
	})
}
