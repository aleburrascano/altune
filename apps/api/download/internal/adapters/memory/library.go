package memory

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/shared/database"
	"context"
	"fmt"
)

type Library struct {
	*Ledger
}

var _ ports.TrackLibrary = (*Library)(nil)

func NewLibrary(tracks ...LedgerTrack) *Library {
	return &Library{Ledger: NewLedger(tracks...)}
}

func (*Library) EvidenceAccepted(c core.Completion) bool {
	return acceptsEvidence(c)
}

func (l *Library) Complete(ctx context.Context, claim core.TrackClaim, c core.Completion, alongside database.Step) error {
	if err := l.Ledger.Complete(ctx, claim, c); err != nil {
		return err
	}
	if err := alongside.Run(ctx, nil); err != nil {
		return fmt.Errorf("write alongside the track: %w", err)
	}
	return nil
}
