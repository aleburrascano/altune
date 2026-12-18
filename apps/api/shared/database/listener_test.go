package database_test

import (
	"altune/api/shared/database"
	"altune/api/shared/dbtest"
	"testing"
)

func TestOpenListener_OpensAConnectionOutsideThePool(t *testing.T) {
	dbtest.RequireIntegration(t)
	ctx, pool := probePool(t)
	held, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("take the pool's one connection: %v", err)
	}
	defer held.Release()

	conn, err := database.OpenListener(ctx, pool)
	if err != nil {
		t.Fatalf("OpenListener with the pool full = %v, want a connection of its own", err)
	}
	defer func() {
		if err := conn.Close(ctx); err != nil {
			t.Errorf("close the listener: %v", err)
		}
	}()
	if _, err := conn.Exec(ctx, "LISTEN open_listener_probe"); err != nil {
		t.Fatalf("LISTEN = %v", err)
	}
	if got := pool.Stat().TotalConns(); got != 1 {
		t.Errorf("pool connections = %d with the listener open, want 1: the listener is not the pool's", got)
	}
}
