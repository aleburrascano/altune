package persistence_test

import (
	"altune/api/platform/monitoring/internal/adapters/persistence"
	"altune/api/platform/monitoring/internal/contracttest"
	"altune/api/shared/dbtest"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

type postgresOpenClientEvents struct {
	*persistence.PostgresOpenClientEventStore
	pool *pgxpool.Pool
}

func (p postgresOpenClientEvents) Count(t *testing.T) int {
	t.Helper()
	var n int
	if err := p.pool.QueryRow(t.Context(), `SELECT COUNT(*) FROM open_client_events`).Scan(&n); err != nil {
		t.Fatalf("count open client events: %v", err)
	}
	return n
}

func TestPostgresOpenClientEventRepo_KeepsTheRepoContract(t *testing.T) {
	contracttest.OpenClientEventRepoContract(t, func(t *testing.T) contracttest.OpenClientEventRepoUnderTest {
		pool := dbtest.Pool(t)
		if _, err := pool.Exec(t.Context(), `DELETE FROM open_client_events`); err != nil {
			t.Fatalf("clear: %v", err)
		}
		return postgresOpenClientEvents{PostgresOpenClientEventStore: persistence.NewPostgresOpenClientEventStore(pool), pool: pool}
	})
}

func TestOpenClientEventsTable_HoldsNoUserNoSessionAndNoAddress(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	rows, err := pool.Query(t.Context(), `SELECT column_name FROM information_schema.columns WHERE table_name = 'open_client_events' AND table_schema = current_schema()`)
	if err != nil {
		t.Fatalf("read columns: %v", err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan: %v", err)
		}
		got = append(got, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read columns: %v", err)
	}
	want := []string{"app_version", "client_occurred_at", "correlation_id", "event_id", "event_type", "id", "occurred_at", "payload", "platform"}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("columns = %v, want exactly %v", got, want)
	}
}

func TestOpenClientEventsMigration_EnablesRowLevelSecurity(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	var enabled bool
	if err := pool.QueryRow(t.Context(),
		`SELECT relrowsecurity FROM pg_class WHERE oid = 'open_client_events'::regclass`).Scan(&enabled); err != nil {
		t.Fatalf("read: %v", err)
	}
	if !enabled {
		t.Error("row level security is off on open_client_events")
	}
}
