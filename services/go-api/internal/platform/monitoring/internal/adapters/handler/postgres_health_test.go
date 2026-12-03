package handler_test

import (
	"altune/go-api/internal/platform/monitoring/internal/adapters/handler"
	"altune/go-api/internal/platform/monitoring/internal/domain"
	"altune/go-api/internal/shared/clock"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

type fakePostgresHealth struct {
	health domain.PostgresHealth
	err    error
}

func (f fakePostgresHealth) PostgresHealth(context.Context) (domain.PostgresHealth, error) {
	return f.health, f.err
}

func servePostgres(t *testing.T, deps handler.Deps) *httptest.ResponseRecorder {
	t.Helper()
	deps.Now = func() time.Time { return time.UnixMilli(1796205600000) }
	deps.NewTicker = clock.NewTicker
	r := chi.NewRouter()
	handler.NewObserveHandler(deps).Register(r)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/postgres", nil))
	return rec
}

func TestContract_PostgresHealthMatchesFixture(t *testing.T) {
	reader := fakePostgresHealth{health: domain.PostgresHealth{WALBytes: 637534208, ArchiveReady: 5, ArchiverFailing: true}}

	rec := servePostgres(t, handler.Deps{Postgres: reader})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	assertMatchesFixture(t, "observe_postgres.json", rec.Body.Bytes())
}

func TestPostgresHealth_ReportsAHealthyClusterWithNoBreaches(t *testing.T) {
	reader := fakePostgresHealth{health: domain.PostgresHealth{WALBytes: 16 << 20}}

	rec := servePostgres(t, handler.Deps{Postgres: reader})

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"breaches":[]`) {
		t.Errorf("status = %d body = %s, want 200 with an empty breaches list", rec.Code, rec.Body.String())
	}
}

func TestPostgresHealth_ReportsAnUnreadableSourceAsAServerError(t *testing.T) {
	reader := fakePostgresHealth{err: errors.New("permission denied for function pg_ls_waldir")}

	rec := servePostgres(t, handler.Deps{Postgres: reader})

	if rec.Code < http.StatusInternalServerError {
		t.Errorf("status = %d, want a 5xx (body %s)", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "pg_ls_waldir") {
		t.Errorf("body %s leaks the database error", rec.Body.String())
	}
}

func TestPostgresHealth_ReportsAServerErrorWhenTheMonitorIsOff(t *testing.T) {
	rec := servePostgres(t, handler.Deps{})

	if rec.Code < http.StatusInternalServerError {
		t.Errorf("status = %d, want a 5xx when the monitor is off", rec.Code)
	}
}
