package persistence_test

import (
	"altune/api/platform/requestmetrics/internal/adapters/persistence"
	"altune/api/platform/requestmetrics/internal/core"
	"altune/api/shared/dbtest"
	"altune/api/shared/timingtest"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testRoutePrefix = "repo-test-route"

var testHour = time.Date(2001, 3, 1, 10, 0, 0, 0, time.UTC)

func unreachableStore(t *testing.T) *persistence.PostgresOutcomeStore {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), "postgres://requestmetrics@127.0.0.1:1/requestmetrics?connect_timeout=1")
	if err != nil {
		t.Fatalf("configure an unreachable pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return persistence.NewPostgresOutcomeStore(pool)
}

func storeOnTheTestDatabase(t *testing.T) (*persistence.PostgresOutcomeStore, *pgxpool.Pool) {
	t.Helper()
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	deleteTestRows := func() {
		if _, err := pool.Exec(timingtest.CleanupContext(t), `DELETE FROM route_outcomes WHERE route LIKE $1`, testRoutePrefix+"%"); err != nil {
			t.Errorf("delete the test rows of route_outcomes: %v", err)
		}
	}
	deleteTestRows()
	t.Cleanup(deleteTestRows)
	return persistence.NewPostgresOutcomeStore(pool), pool
}

func holdsADriverError(err error) bool {
	var pgErr *pgconn.PgError
	var connectErr *pgconn.ConnectError
	return errors.As(err, &pgErr) || errors.As(err, &connectErr)
}

func TestPostgresOutcomeStore_AnUnreachableStoreIsUnavailableAndKeepsTheDriverErrorInside(t *testing.T) {
	store := unreachableStore(t)

	addErr := store.Add(t.Context(), []core.OutcomeDelta{{Hour: testHour, Route: testRoutePrefix + "-down", Count2xx: 1}})
	_, countsErr := store.Counts(t.Context(), core.OutcomeQuery{Route: testRoutePrefix + "-down", NotStatus: 500, Since: testHour, Until: testHour.Add(time.Hour)})

	for call, err := range map[string]error{"Add": addErr, "Counts": countsErr} {
		if !errors.Is(err, core.ErrOutcomeStoreUnavailable) || holdsADriverError(err) {
			t.Errorf("%s on an unreachable store = %v, want ErrOutcomeStoreUnavailable and no pgconn error in the chain", call, err)
		}
	}
}

const (
	shortCallTimeout = 200 * time.Millisecond
	callerPatience   = 5 * time.Second
)

func TestPostgresOutcomeStore_ACallThatGetsNoAnswerInItsTimeLimitIsUnavailable(t *testing.T) {
	_, pool := storeOnTheTestDatabase(t)
	store := persistence.NewPostgresOutcomeStore(pool, persistence.WithCallTimeout(shortCallTimeout))
	route := testRoutePrefix + "-locked"
	if err := store.Add(t.Context(), []core.OutcomeDelta{{Hour: testHour, Route: route, Count2xx: 1}}); err != nil {
		t.Fatalf("seed the row: %v", err)
	}
	holder := dbtest.TxOn(t.Context(), t, pool)
	if _, err := holder.Exec(t.Context(), `LOCK TABLE route_outcomes IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatalf("lock route_outcomes: %v", err)
	}
	caller, cancel := context.WithTimeout(t.Context(), callerPatience)
	defer cancel()

	addErr := store.Add(caller, []core.OutcomeDelta{{Hour: testHour, Route: route, Count2xx: 1}})
	_, countsErr := store.Counts(caller, core.OutcomeQuery{Route: route, NotStatus: 500, Since: testHour, Until: testHour.Add(time.Hour)})

	for call, err := range map[string]error{"Add": addErr, "Counts": countsErr} {
		if !errors.Is(err, core.ErrOutcomeStoreUnavailable) || holdsADriverError(err) {
			t.Errorf("%s on a locked table = %v, want ErrOutcomeStoreUnavailable once its %s limit passed, before the caller's %s", call, err, shortCallTimeout, callerPatience)
		}
	}
	if caller.Err() != nil {
		t.Errorf("the caller's %s passed before the store gave up, want the store's own %s limit to end each call", callerPatience, shortCallTimeout)
	}
}

func TestPostgresOutcomeStore_ARefusedRowIsRefusedWithItsRouteAndHourAndKeepsTheDriverErrorInside(t *testing.T) {
	store, _ := storeOnTheTestDatabase(t)
	tooLong := testRoutePrefix + "-" + strings.Repeat("r", 200)

	err := store.Add(t.Context(), []core.OutcomeDelta{{Hour: testHour, Route: tooLong, Count2xx: 1}})

	if !errors.Is(err, core.ErrOutcomeRefused) || holdsADriverError(err) {
		t.Errorf("Add of a route of %d characters = %v, want ErrOutcomeRefused and no pgconn error in the chain", len(tooLong), err)
	}
	if err == nil || !strings.Contains(err.Error(), "2001-03-01T10:00:00Z") || !strings.Contains(err.Error(), tooLong) {
		t.Errorf("Add of a refused row = %v, want the error to name the hour 2001-03-01T10:00:00Z and the route", err)
	}
}
