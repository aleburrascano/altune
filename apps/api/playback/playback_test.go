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
	"github.com/jackc/pgx/v5/pgxpool"
)

type titledTracks struct{ title string }

func (s titledTracks) NowPlayingTrack(_ context.Context, _ ids.UserId, id ids.TrackId) (*playback.NowPlayingTrack, error) {
	return &playback.NowPlayingTrack{Id: id.String(), Title: s.title, Artist: "The Stub", AcquisitionStatus: "ready"}, nil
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

func depsOver(pool *pgxpool.Pool, tracks playback.TrackSource) playback.Deps {
	return playback.Deps{
		DB:                      pool,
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

func TestModule_ASavedQueueResumesWithItsCurrentTrack(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	module, err := playback.New(depsOver(pool, titledTracks{title: "Roygbiv"}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	router := chi.NewRouter()
	module.Routes().Bounded(router)
	user := ids.NewUserId(ids.Real())
	dropQueueStateOnCleanup(t, pool, user)
	queue := []string{ids.NewTrackId().String(), ids.NewTrackId().String(), ids.NewTrackId().String()}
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

	resumed := httptest.NewRecorder()
	router.ServeHTTP(resumed, asUser(httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/playback/queue-state", nil), user))

	if resumed.Code != http.StatusOK {
		t.Fatalf("GET /playback/queue-state = %d, want 200; body=%s", resumed.Code, resumed.Body.String())
	}
	var got savedQueue
	if err := json.Unmarshal(resumed.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode the resumed queue: %v", err)
	}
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
