package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/domain"
	"testing"
)

type seededLedger struct{ *memory.Ledger }

func (l seededLedger) AddTrack(_ *testing.T, track domain.TrackSnapshot) {
	l.Seed(memory.LedgerTrack{TrackSnapshot: track})
}

func TestLedger_KeepsTheLedgerContract(t *testing.T) {
	contracttest.LedgerContract(t, func(*testing.T) contracttest.LedgerUnderTest {
		return seededLedger{memory.NewLedger()}
	})
}
