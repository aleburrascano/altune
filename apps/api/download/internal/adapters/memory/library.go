package memory

import (
	"altune/api/download/internal/domain"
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

func (*Library) EvidenceAccepted(c domain.Completion) bool {
	return c.Evidence != nil && json.Valid(c.Evidence) && c.Confidence >= 0 && c.Confidence <= 1
}
