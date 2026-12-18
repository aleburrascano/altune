package playback_test

import (
	"altune/api/playback"
	"altune/api/shared/dbtest"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"altune/api/shared/telemetry"
	"altune/api/shared/timingtest"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type titledTracks struct{ title string }

func (s titledTracks) NowPlayingTrack(_ context.Context, _ ids.UserId, id ids.TrackId) (*playback.NowPlayingTrack, error) {
	return &playback.NowPlayingTrack{Id: id, Title: s.title, Artist: "The Stub", AcquisitionStatus: "ready"}, nil
}

func unreachablePool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), "postgres://playback@127.0.0.1:1/playback?connect_timeout=1")
	if err != nil {
		t.Fatalf("configure an unreachable pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

type queueDB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func depsOver(db queueDB, tracks playback.TrackSource) playback.Deps {
	return playback.Deps{
		DB:                      db,
		Metrics:                 telemetry.NewRegistry(),
		Tracks:                  tracks,
		NowPlayingLookupTimeout: time.Second,
		ErasureScanTimeout:      time.Second,
		QueueSaveLimit:          playback.QueueSaveLimit{Every: time.Second, Burst: 10},
	}
}

func TestNew_BuildsTheModuleFromCompleteDeps(t *testing.T) {
	deps := depsOver(unreachablePool(t), titledTracks{})

	module, err := playback.New(deps)
	if err != nil {
		t.Fatalf("New(complete deps) = %v, want nil", err)
	}
	if module == nil {
		t.Fatal("New(complete deps) returned no module")
	}
}

func TestNew_RefusesDepsMissingARequiredPart(t *testing.T) {
	cases := map[string]func(*playback.Deps){
		"no database":            func(d *playback.Deps) { d.DB = nil },
		"no metrics registry":    func(d *playback.Deps) { d.Metrics = nil },
		"no track source":        func(d *playback.Deps) { d.Tracks = nil },
		"a zero lookup timeout":  func(d *playback.Deps) { d.NowPlayingLookupTimeout = 0 },
		"a zero erasure timeout": func(d *playback.Deps) { d.ErasureScanTimeout = 0 },
		"no queue save limit":    func(d *playback.Deps) { d.QueueSaveLimit = playback.QueueSaveLimit{} },
	}
	for name, strip := range cases {
		t.Run(name, func(t *testing.T) {
			deps := depsOver(unreachablePool(t), titledTracks{})
			strip(&deps)

			module, err := playback.New(deps)

			if err == nil {
				t.Fatal("New accepted incomplete deps, want an error")
			}
			if module != nil {
				t.Errorf("New returned a module with its error: %+v", module)
			}
		})
	}
}

type savedQueue struct {
	TrackIds     []string `json:"track_ids"`
	CurrentIdx   int      `json:"current_index"`
	PositionMs   int64    `json:"position_ms"`
	Shuffled     bool     `json:"shuffled"`
	RepeatMode   string   `json:"repeat_mode"`
	NaturalOrder []string `json:"natural_order"`
	CurrentTrack *struct {
		Id    string `json:"id"`
		Title string `json:"title"`
	} `json:"current_track"`
}

func asUser(req *http.Request, user ids.UserId) *http.Request {
	return req.WithContext(requestuser.ContextWithUserID(req.Context(), user))
}

func dropQueueStateOnCleanup(t *testing.T, pool *pgxpool.Pool, user ids.UserId) {
	t.Helper()
	t.Cleanup(func() {
		_, _ = pool.Exec(timingtest.CleanupContext(t), `DELETE FROM playback_queue_state WHERE user_id = $1`, user.UUID())
	})
}

func mountedRoutes(t *testing.T, module *playback.Module) chi.Router {
	t.Helper()
	router := chi.NewRouter()
	module.Routes().Bounded(router)
	return router
}

func threeTracks() []string {
	return []string{ids.NewTrackId().String(), ids.NewTrackId().String(), ids.NewTrackId().String()}
}

func putQueue(t *testing.T, router chi.Router, user ids.UserId, queue []string) {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"track_ids": queue, "natural_order": queue, "current_index": 1, "position_ms": 4500,
		"shuffled": false, "repeat_mode": "all",
	})
	if err != nil {
		t.Fatalf("encode the queue: %v", err)
	}
	put := asUser(httptest.NewRequestWithContext(t.Context(), http.MethodPut, "/playback/queue-state", strings.NewReader(string(body))), user)
	put.Header.Set("Content-Type", "application/json")
	saved := httptest.NewRecorder()
	router.ServeHTTP(saved, put)
	if saved.Code != http.StatusNoContent {
		t.Fatalf("PUT /playback/queue-state = %d, want 204; body=%s", saved.Code, saved.Body.String())
	}
}

func resumeQueue(t *testing.T, router chi.Router, user ids.UserId) savedQueue {
	t.Helper()
	resumed := httptest.NewRecorder()
	router.ServeHTTP(resumed, asUser(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/playback/queue-state", nil), user))
	if resumed.Code != http.StatusOK {
		t.Fatalf("GET /playback/queue-state = %d, want 200; body=%s", resumed.Code, resumed.Body.String())
	}
	var got savedQueue
	if err := json.Unmarshal(resumed.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode the resumed queue: %v", err)
	}
	return got
}

func TestModule_ASavedQueueResumesWithItsCurrentTrack(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	module, err := playback.New(depsOver(pool, titledTracks{title: "Roygbiv"}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	router := mountedRoutes(t, module)
	user := ids.NewUserId(ids.Real())
	dropQueueStateOnCleanup(t, pool, user)
	queue := threeTracks()
	putQueue(t, router, user, queue)

	got := resumeQueue(t, router, user)

	if !slices.Equal(got.TrackIds, queue) || !slices.Equal(got.NaturalOrder, queue) {
		t.Errorf("resumed tracks = %v natural %v, want %v", got.TrackIds, got.NaturalOrder, queue)
	}
	if got.CurrentIdx != 1 || got.PositionMs != 4500 || got.RepeatMode != "all" || got.Shuffled {
		t.Errorf("resumed at index %d, %d ms, repeat %q, shuffled %v; want index 1, 4500 ms, repeat all, not shuffled",
			got.CurrentIdx, got.PositionMs, got.RepeatMode, got.Shuffled)
	}
	if got.CurrentTrack == nil || got.CurrentTrack.Id != queue[1] || got.CurrentTrack.Title != "Roygbiv" {
		t.Errorf("current track = %+v, want %s titled Roygbiv", got.CurrentTrack, queue[1])
	}
}

func identityStoreTx(t *testing.T) pgx.Tx {
	t.Helper()
	tx := dbtest.Tx(t)
	var existing *string
	if err := tx.QueryRow(t.Context(), `SELECT to_regclass('auth.users')::text`).Scan(&existing); err != nil {
		t.Fatalf("look up the identity store: %v", err)
	}
	if existing != nil {
		t.Skip("auth.users is the real identity store here; this test will not write to it")
	}
	if _, err := tx.Exec(t.Context(), `CREATE SCHEMA auth; CREATE TABLE auth.users (id UUID PRIMARY KEY);
		CREATE VIEW public.auth_user_ids AS SELECT id FROM auth.users`); err != nil {
		t.Fatalf("create the identity store: %v", err)
	}
	return tx
}

func TestModule_ErasesTheQueueOfADeletedAccountAndKeepsALiveOne(t *testing.T) {
	dbtest.RequireIntegration(t)
	tx := identityStoreTx(t)
	deps := depsOver(tx, titledTracks{title: "Roygbiv"})
	module, err := playback.New(deps)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	router := mountedRoutes(t, module)
	live, deleted := ids.NewUserId(ids.Real()), ids.NewUserId(ids.Real())
	if _, err := tx.Exec(t.Context(), `INSERT INTO auth.users (id) VALUES ($1)`, live.UUID()); err != nil {
		t.Fatalf("register the live account: %v", err)
	}
	putQueue(t, router, live, threeTracks())
	putQueue(t, router, deleted, threeTracks())

	if err := module.EraseDeletedUserData(t.Context()); err != nil {
		t.Fatalf("EraseDeletedUserData: %v", err)
	}
	if erased := playback.ReadSnapshot(deps.Metrics).QueueStateErased; erased != 1 {
		t.Errorf("erased %d accounts, want only the deleted one", erased)
	}
	if got := resumeQueue(t, router, deleted); len(got.TrackIds) != 0 {
		t.Errorf("the deleted account still resumes %v, want its queue erased", got.TrackIds)
	}
	if got := resumeQueue(t, router, live); len(got.TrackIds) != 3 {
		t.Errorf("the live account resumes %v, want its three tracks kept", got.TrackIds)
	}
}
