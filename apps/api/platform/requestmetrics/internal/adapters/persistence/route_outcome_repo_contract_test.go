package persistence_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/persistence"
	"altune/api/platform/requestmetrics/internal/contracttest"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/dbtest"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const readRouteOutcomeSQL = `SELECT count_2xx, count_4xx, count_5xx, sum_ms, latency_buckets, reject_reasons
	FROM route_outcomes WHERE route = $1 AND hour = $2`

type readableStore struct {
	*persistence.PostgresOutcomeStore
	pool *pgxpool.Pool
}

func (s readableStore) Stored(ctx context.Context, route core.RowName, hour time.Time) (core.OutcomeDelta, error) {
	row := core.OutcomeDelta{Hour: core.HourOf(hour), Row: route}
	err := s.pool.QueryRow(ctx, readRouteOutcomeSQL, string(route), row.Hour).
		Scan(&row.Count2xx, &row.Count4xx, &row.Count5xx, &row.SumMs, &row.Buckets, &row.Reasons)
	if errors.Is(err, pgx.ErrNoRows) {
		return row, nil
	}
	if err != nil {
		return row, fmt.Errorf("read the route_outcomes row of %q at %s: %w", route, row.Hour.Format(time.RFC3339), err)
	}
	return row, nil
}

func TestPostgresOutcomeStore_KeepsTheStoreContract(t *testing.T) {
	contracttest.OutcomeStoreContract(t, func(t *testing.T) contracttest.ReadableOutcomeStore {
		dbtest.RequireIntegration(t)
		pool := dbtest.Pool(t)
		deleteContractRows := func() {
			if _, err := pool.Exec(timingtest.CleanupContext(t), `DELETE FROM route_outcomes WHERE route LIKE $1`, string(contracttest.ContractRoutePrefix)+"%"); err != nil {
				t.Errorf("delete the contract rows of route_outcomes: %v", err)
			}
		}
		deleteContractRows()
		t.Cleanup(deleteContractRows)
		return readableStore{PostgresOutcomeStore: persistence.NewPostgresOutcomeStore(pool), pool: pool}
	})
}
