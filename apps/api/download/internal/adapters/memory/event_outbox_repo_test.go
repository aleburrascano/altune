package memory_test

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/database"
	"altune/api/shared/errtest"
	"testing"
)

type committingOutbox struct{ *memory.EventOutbox }

func (o committingOutbox) Commit(t *testing.T, work database.Step) error {
	t.Helper()
	return errtest.Surface(work.Run(t.Context(), nil))
}

func TestEventOutbox_KeepsTheEventOutboxContract(t *testing.T) {
	contracttest.EventOutboxContract(t, func(*testing.T) contracttest.EventOutboxUnderTest {
		return committingOutbox{memory.NewEventOutbox()}
	})
}
