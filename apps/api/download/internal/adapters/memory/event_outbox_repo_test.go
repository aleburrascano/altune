package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/database"
	"testing"
)

type committingOutbox struct{ *memory.EventOutbox }

func (o committingOutbox) Commit(t *testing.T, work database.Step) {
	t.Helper()
	if err := work.Run(t.Context(), nil); err != nil {
		t.Fatalf("commit: %v", err)
	}
}

func TestEventOutbox_KeepsTheEventOutboxContract(t *testing.T) {
	contracttest.EventOutboxContract(t, func(*testing.T) contracttest.EventOutboxUnderTest {
		return committingOutbox{memory.NewEventOutbox()}
	})
}
