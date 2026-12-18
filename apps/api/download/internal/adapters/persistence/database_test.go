package persistence_test

import (
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/domain"
	"altune/api/shared/ids"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func unreachableDatabase(t *testing.T) *persistence.Database {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), "postgres://download@127.0.0.1:1/download?connect_timeout=1")
	if err != nil {
		t.Fatalf("configure an unreachable pool: %v", err)
	}
	t.Cleanup(pool.Close)
	db, ok := persistence.NewDatabase(pool).(*persistence.Database)
	if !ok {
		t.Fatal("NewDatabase did not return the Postgres database")
	}
	return db
}

func TestDatabase_AnUnreachableStoreIsUnavailableAndKeepsTheDriverErrorInside(t *testing.T) {
	_, _, _, err := unreachableDatabase(t).Cooldowns().Reserve(t.Context(), ids.NewTrackId(), domain.CooldownRetry, time.Minute)

	if !errors.Is(err, domain.ErrStoreUnavailable) {
		t.Errorf("Reserve on an unreachable store = %v, want ErrStoreUnavailable", err)
	}
	var connectErr *pgconn.ConnectError
	if errors.As(err, &connectErr) {
		t.Errorf("Reserve = %v, want no pgconn error in the chain", err)
	}
}

func TestDatabase_ACanceledCallStaysCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, _, _, err := unreachableDatabase(t).Cooldowns().Reserve(ctx, ids.NewTrackId(), domain.CooldownRetry, time.Minute)

	if !errors.Is(err, context.Canceled) || errors.Is(err, domain.ErrStoreUnavailable) {
		t.Errorf("Reserve with a canceled context = %v, want context.Canceled and not unavailable", err)
	}
}
