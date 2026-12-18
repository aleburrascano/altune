package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/contracttest"
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type committingOutbox struct {
	*persistence.PostgresEventOutbox
	pool *pgxpool.Pool
}

func (o committingOutbox) Commit(t *testing.T, work database.Step) {
	t.Helper()
	err := database.InTx(t.Context(), o.pool, func(tx pgx.Tx) error { return work.Run(t.Context(), tx) })
	if err != nil {
		t.Fatalf("commit: %v", err)
	}
}

func TestPostgresEventOutbox_KeepsTheEventOutboxContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	contracttest.EventOutboxContract(t, func(*testing.T) contracttest.EventOutboxUnderTest {
		return committingOutbox{persistence.NewPostgresEventOutbox(pool), pool}
	})
}
