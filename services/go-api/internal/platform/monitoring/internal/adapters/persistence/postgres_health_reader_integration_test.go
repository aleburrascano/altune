package persistence_test

import (
	"altune/go-api/internal/platform/monitoring/internal/adapters/persistence"
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"altune/go-api/internal/shared/dbtest"
	"context"
	"errors"
	"testing"
)

func TestPostgresHealthStore_ReadsTheWALDirectoryAndTheArchiver(t *testing.T) {
	store := persistence.NewPostgresHealthStore(dbtest.Pool(t))

	got, err := store.PostgresHealth(context.Background())
	if err != nil {
		t.Fatalf("PostgresHealth: %v", err)
	}

	if got.WALBytes <= 0 {
		t.Errorf("WALBytes = %d, want the size of the live WAL segments", got.WALBytes)
	}
	if got.ArchiveReady != 0 {
		t.Errorf("ArchiveReady = %d, want 0 with archiving off", got.ArchiveReady)
	}
	if got.ArchiverFailing {
		t.Error("ArchiverFailing = true, want false when nothing was ever archived or failed")
	}
}

func TestPostgresHealthStore_ReportsAnUnreadableSourceAsUnavailable(t *testing.T) {
	store := persistence.NewPostgresHealthStore(dbtest.Pool(t))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := store.PostgresHealth(ctx)

	if !errors.Is(err, domain.ErrPostgresHealthUnavailable) {
		t.Errorf("err = %v, want ErrPostgresHealthUnavailable", err)
	}
}
