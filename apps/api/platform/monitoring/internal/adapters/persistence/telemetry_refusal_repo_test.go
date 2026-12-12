package persistence_test

import (
	"altune/api/platform/monitoring/internal/adapters/persistence"
	"altune/api/platform/monitoring/internal/contracttest"
	"altune/api/platform/monitoring/internal/domain"
	"altune/api/shared/dbtest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var refusalHour = time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)

type postgresRefusals struct {
	*persistence.PostgresRefusalStore
	pool *pgxpool.Pool
}

func (p postgresRefusals) Totals(t *testing.T) (rows, total int64) {
	t.Helper()
	if err := p.pool.QueryRow(t.Context(), `SELECT count(*), COALESCE(sum(count), 0) FROM telemetry_refusals`).Scan(&rows, &total); err != nil {
		t.Fatalf("read telemetry_refusals: %v", err)
	}
	return rows, total
}

func TestPostgresRefusalRepo_KeepsTheRepoContract(t *testing.T) {
	contracttest.RefusalRepoContract(t, func(t *testing.T) contracttest.RefusalRepoUnderTest {
		pool := dbtest.Pool(t)
		if _, err := pool.Exec(t.Context(), `DELETE FROM telemetry_refusals`); err != nil {
			t.Fatalf("clear: %v", err)
		}
		return postgresRefusals{PostgresRefusalStore: persistence.NewPostgresRefusalStore(pool), pool: pool}
	})
}

func TestRefusalStore_ARowOutsideTheClosedSetsIsRefusedByTheTable(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	if _, err := pool.Exec(t.Context(), `DELETE FROM telemetry_refusals`); err != nil {
		t.Fatalf("clear: %v", err)
	}
	store := persistence.NewPostgresRefusalStore(pool)
	key := domain.RefusalKey{Hour: refusalHour, Channel: domain.RefusalChannelClient, Platform: domain.RefusalPlatformWeb, Reason: domain.RefusalInvalid}
	hostile := map[string]domain.RefusalKey{
		"an unknown platform": {Hour: key.Hour, Channel: key.Channel, Platform: "android", Reason: key.Reason},
		"free text as reason": {Hour: key.Hour, Channel: key.Channel, Platform: key.Platform, Reason: "boom: connection string"},
		"an unknown channel":  {Hour: key.Hour, Channel: "payments", Platform: key.Platform, Reason: key.Reason},
		"a half past hour":    {Hour: key.Hour.Add(30 * time.Minute), Channel: key.Channel, Platform: key.Platform, Reason: key.Reason},
	}

	for name, bad := range hostile {
		if err := store.Add(t.Context(), []domain.RefusalDelta{{Key: bad, Count: 1}}); err == nil {
			t.Errorf("%s was stored, want the check constraint to refuse it", name)
		}
	}
	if rows, _ := (postgresRefusals{store, pool}).Totals(t); rows != 0 {
		t.Errorf("rows = %d, want none stored", rows)
	}
}

func TestTelemetryRefusalsMigration_EnablesRowLevelSecurityAndGrantsTheWebRolesNothing(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	var enabled bool
	if err := pool.QueryRow(t.Context(), `SELECT relrowsecurity FROM pg_class WHERE oid = 'telemetry_refusals'::regclass`).Scan(&enabled); err != nil {
		t.Fatalf("read: %v", err)
	}
	if !enabled {
		t.Error("row level security is off on telemetry_refusals")
	}
	var webGrants int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM information_schema.role_table_grants
		WHERE table_name = 'telemetry_refusals' AND table_schema = current_schema() AND grantee IN ('anon', 'authenticated', 'PUBLIC')`).Scan(&webGrants); err != nil {
		t.Fatalf("read grants: %v", err)
	}
	if webGrants != 0 {
		t.Errorf("web roles hold %d grants on telemetry_refusals, want none", webGrants)
	}
}
