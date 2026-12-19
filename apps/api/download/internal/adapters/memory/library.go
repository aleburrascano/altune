package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"encoding/json"
)

type Library struct {
	*Ledger
}

var _ ports.TrackLibrary = (*Library)(nil)

func NewLibrary(tracks ...LedgerTrack) *Library {
	return &Library{Ledger: NewLedger(tracks...)}
}

func (*Library) EvidenceAccepted(c core.Completion) bool {
	return c.Evidence != nil && json.Valid(c.Evidence) && c.Confidence >= 0 && c.Confidence <= 1
}
