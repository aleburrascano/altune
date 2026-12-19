package persistence_test

import (
	"altune/api/download/internal/adapters/handler"
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/persistence"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"altune/api/download/internal/shell/jobs"
	"altune/api/shared/clock"
	"altune/api/shared/dbtest"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"altune/api/shared/timingtest"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type deletingOnceReserved struct {
	*persistence.PostgresCooldownStore
	deleteTrack func(id ids.TrackId)
}

func (s deletingOnceReserved) Reserve(ctx context.Context, id ids.TrackId, kind core.CooldownKind, cooldown time.Duration) (time.Time, bool, time.Duration, error) {
	at, ok, wait, err := s.PostgresCooldownStore.Reserve(ctx, id, kind, cooldown)
	s.deleteTrack(id)
	return at, ok, wait, errtest.Surface(err)
}

func postFor(t *testing.T, serve http.HandlerFunc, track *core.TrackSnapshot) *httptest.ResponseRecorder {
	t.Helper()
	router := chi.NewRouter()
	router.Post("/tracks/{trackId}", serve)
	req := httptest.NewRequestWithContext(requestuser.ContextWithUserID(t.Context(), track.UserId), http.MethodPost, "/tracks/"+track.ID.String(), nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func actionsOn(ledger *memory.Ledger, scheduler *jobs.BackgroundAcquisitionScheduler, cooldowns ports.CooldownStore) map[string]http.HandlerFunc {
	return map[string]http.HandlerFunc{
		"retry":     handler.NewRetryHandler(ledger, scheduler, jobs.NewRetryAdmission(cooldowns, clock.NewTimeout)).HandleRetryAcquisition,
		"reacquire": handler.NewReacquireHandler(ledger, scheduler, jobs.NewReacquireAdmission(cooldowns, clock.NewTimeout)).HandleReacquire,
	}
}

func schedulerOn(t *testing.T, pool *pgxpool.Pool) *jobs.BackgroundAcquisitionScheduler {
	t.Helper()
	queue := persistence.MustNewPostgresJobQueue(pool, tracksRequeuer{pool: pool})
	scheduler := jobs.MustNewBackgroundAcquisitionScheduler(t.Context(), &panickingAcquirer{}, integrationSchedulerPorts(queue), jobs.SchedulerSettings{Workers: 1})
	t.Cleanup(func() { scheduler.Shutdown(timingtest.CleanupContext(t)) })
	return scheduler
}

func TestPostgres_ATrackDeletedMidwayThroughARetryOrReacquireAnswersNotFound(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	dbtest.ExclusiveAcquisitionQueue(t, pool)
	scheduler := schedulerOn(t, pool)
	store := persistence.NewPostgresCooldownStore(pool)
	onceReserved := deletingOnceReserved{PostgresCooldownStore: store, deleteTrack: func(id ids.TrackId) { deleteTrack(t, pool, id) }}

	for window, race := range map[string]struct {
		cooldowns ports.CooldownStore
		before    func(id ids.TrackId)
	}{
		"before the cooldown is written": {store, func(id ids.TrackId) { deleteTrack(t, pool, id) }},
		"before the job is written":      {onceReserved, func(ids.TrackId) {}},
	} {
		for _, action := range []string{"retry", "reacquire"} {
			t.Run(action+" "+window, func(t *testing.T) {
				track := insertFailedTrack(t, pool)
				if action == "reacquire" {
					track.Status, track.Streamable = core.TrackReady, true
				}
				ledger := memory.NewLedger(memory.LedgerTrack{TrackSnapshot: *track})
				race.before(track.ID)

				rec := postFor(t, actionsOn(ledger, scheduler, race.cooldowns)[action], track)

				if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "catalog.track_not_found") {
					t.Errorf("answer = %d %s, want 404 catalog.track_not_found", rec.Code, rec.Body)
				}
			})
		}
	}
}
