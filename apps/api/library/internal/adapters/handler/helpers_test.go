package handler_test

import (
	"altune/api/library/internal/adapters/handler"
	"altune/api/library/internal/adapters/memory"
	"altune/api/library/internal/adapters/persistence"
	"altune/api/library/internal/core"
	"altune/api/library/internal/ports"
	"altune/api/library/internal/shell"
	"altune/api/library/librarytest"
	"altune/api/shared/clock"
	"altune/api/shared/events"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"altune/api/shared/timingtest"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func asBearer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		id, err := uuid.Parse(token)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r.WithContext(requestuser.ContextWithUserID(r.Context(), ids.NewUserId(id))))
	})
}

type trackDeps struct {
	scheduler *memory.Scheduler
	backfill  *shell.FillFeaturedArtistsService
	facts     *memory.TrackFacts
	attempts  *memory.DownloadAttempts
}

func (d trackDeps) attemptReader() *memory.DownloadAttempts {
	if d.attempts == nil {
		return memory.NewDownloadAttempts()
	}
	return d.attempts
}

func (d trackDeps) factsReader() *memory.TrackFacts {
	if d.facts == nil {
		return memory.NewTrackFacts()
	}
	return d.facts
}

func (d trackDeps) addScheduler() ports.AcquisitionScheduler {
	if d.scheduler == nil {
		return &memory.Scheduler{}
	}
	return d.scheduler
}

func (d trackDeps) backfillFor(repo *memory.TrackRepo) *shell.FillFeaturedArtistsService {
	if d.backfill != nil {
		return d.backfill
	}
	return shell.MustNewBackfillFeaturedService(repo, repo, memory.FeaturedResolver{}, clock.Now, shell.BackfillSettings{})
}

func newRouter() chi.Router {
	router := chi.NewRouter()
	router.Use(asBearer)
	return router
}

func trackRoutes(repo *memory.TrackRepo) chi.Router {
	return trackRoutesWith(repo, trackDeps{})
}

func trackRoutesWith(repo *memory.TrackRepo, deps trackDeps) chi.Router {
	router := newRouter()
	mountTracks(router, repo, deps, clock.Now)
	return router
}

func mountTracks(router chi.Router, repo *memory.TrackRepo, deps trackDeps, now func() time.Time) {
	tracks := handler.MustNewTrackHandler(
		shell.MustNewAddTrackService(repo, handler.NewWireEvents(events.NoopPublisher()), deps.addScheduler(), clock.Now, ids.Real),
		shell.NewListTracksService(repo),
		shell.NewGetTrackStatusService(repo, deps.factsReader(), deps.attemptReader()),
		shell.NewDeleteTrackService(repo, memory.NewAudioStore(), events.NoopPublisher(), &memory.Metrics{}, memory.NewOrphanedAudioQueue(memory.NewTrackRepo(), clock.Now)),
		shell.NewSetTrackNumberService(repo),
		handler.NewFeaturedArtistHandler(deps.backfillFor(repo), shell.NewListFeaturingService(repo)), now)
	router.Route("/tracks", func(r chi.Router) { r.Mount("/", tracks.Routes()) })
}

func playlistRoutes(playlists *memory.PlaylistRepo, tracks *memory.TrackRepo) chi.Router {
	router := newRouter()
	mountPlaylists(router, playlists, tracks, clock.Now)
	return router
}

func mountPlaylists(router chi.Router, playlists *memory.PlaylistRepo, tracks *memory.TrackRepo, now func() time.Time) {
	h := handler.MustNewPlaylistHandler(
		shell.MustNewPlaylistLifecycleService(playlists, events.NoopPublisher(), clock.Now, ids.Real),
		shell.MustNewPlaylistMembershipService(playlists, tracks, events.NoopPublisher(), clock.Now), now)
	router.Mount("/playlists", h.Routes())
}

func request(t *testing.T, router http.Handler, method, path string, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	return requestAs(t, router, librarytest.UserId(), method, path, body)
}

func requestAs(t *testing.T, router http.Handler, user ids.UserId, method, path string, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, body)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return sendAs(router, req, user)
}

func newWriteRig(now func() time.Time) *writeRig {
	tracks := memory.NewTrackRepo()
	playlists := memory.NewPlaylistRepo()
	router := newRouter()
	mountTracks(router, tracks, trackDeps{}, now)
	mountPlaylists(router, playlists, tracks, now)
	return &writeRig{router: router, tracks: tracks, playlists: playlists}
}

func sendAs(router http.Handler, req *http.Request, user ids.UserId) *httptest.ResponseRecorder {
	req.Header.Set("Authorization", "Bearer "+user.String())
	return sendAnonymous(router, req)
}

func sendAnonymous(router http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func assertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Errorf("status = %d, want %d (body: %s)", rec.Code, want, rec.Body.String())
	}
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(dst); err != nil {
		t.Fatalf("decodeJSON: %v (body: %s)", err, rec.Body.String())
	}
}

func assertErrorCode(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	var body struct {
		Code string `json:"code"`
	}
	decodeJSON(t, rec, &body)
	if body.Code != want {
		t.Errorf("code = %q, want %q", body.Code, want)
	}
}

func assertProblem(t *testing.T, rec *httptest.ResponseRecorder, wantCode, wantDetail string) {
	t.Helper()
	var body struct {
		Code   string `json:"code"`
		Detail string `json:"detail"`
	}
	decodeJSON(t, rec, &body)
	if body.Code != wantCode || body.Detail != wantDetail {
		t.Errorf("problem = {%q, %q}, want {%q, %q}", body.Code, body.Detail, wantCode, wantDetail)
	}
}

func assertAudioCacheControl(t *testing.T, rec *httptest.ResponseRecorder, wantCacheControl string) {
	t.Helper()
	if got := rec.Header().Get("Cache-Control"); got != wantCacheControl {
		t.Errorf("Cache-Control = %q, want %q", got, wantCacheControl)
	}
}

type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock() *fakeClock { return &fakeClock{t: time.Unix(1_700_000_000, 0)} }

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func assertThrottled(t *testing.T, rec *httptest.ResponseRecorder, wantCode, wantRetryAfter string) {
	t.Helper()
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429 (body: %s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"`+wantCode+`"`) {
		t.Fatalf("throttled body must carry the %s code, got %q", wantCode, rec.Body.String())
	}
	if got := rec.Header().Get("Retry-After"); got != wantRetryAfter {
		t.Fatalf("Retry-After = %q, want %q", got, wantRetryAfter)
	}
}

func assertWriteThrottled(t *testing.T, rec *httptest.ResponseRecorder, wantRetryAfter string) {
	t.Helper()
	assertThrottled(t, rec, "catalog.write_rate_limited", wantRetryAfter)
}

func assertJSON(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	ct := rec.Header().Get("Content-Type")
	if ct != "application/json" && ct != "application/json; charset=utf-8" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
}

func jsonBody(t *testing.T, v any) *bytes.Buffer {
	t.Helper()
	buf := &bytes.Buffer{}
	if err := json.NewEncoder(buf).Encode(v); err != nil {
		t.Fatalf("jsonBody: %v", err)
	}
	return buf
}

type writeRig struct {
	router    chi.Router
	tracks    *memory.TrackRepo
	playlists *memory.PlaylistRepo
}

func newThrottledWriteRig(now func() time.Time) *writeRig {
	return newWriteRig(now)
}

func (rig *writeRig) post(t *testing.T, user ids.UserId, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	return requestAs(t, rig.router, user, http.MethodPost, path, jsonBody(t, body))
}

func (rig *writeRig) createTrack(t *testing.T, user ids.UserId, title string) *httptest.ResponseRecorder {
	t.Helper()
	return rig.post(t, user, "/tracks/", map[string]string{"title": title, "artist": "Artist", "album": "Album"})
}

func (rig *writeRig) createPlaylist(t *testing.T, user ids.UserId, name string) *httptest.ResponseRecorder {
	t.Helper()
	return rig.post(t, user, "/playlists/", map[string]string{"name": name})
}

func (rig *writeRig) addTrackToPlaylist(t *testing.T, user ids.UserId, playlistId core.PlaylistId, trackId core.TrackId) *httptest.ResponseRecorder {
	t.Helper()
	return rig.post(t, user, "/playlists/"+playlistId.String()+"/tracks", map[string]string{"track_id": trackId.String()})
}

func (rig *writeRig) addTracksToPlaylist(t *testing.T, user ids.UserId, playlistId core.PlaylistId, trackId core.TrackId) *httptest.ResponseRecorder {
	t.Helper()
	return rig.post(t, user, "/playlists/"+playlistId.String()+"/tracks/batch", map[string][]string{"track_ids": {trackId.String()}})
}

func (rig *writeRig) seedPlaylistAndTrack(t *testing.T, user ids.UserId) (core.PlaylistId, core.TrackId) {
	t.Helper()
	playlist := librarytest.SeedPlaylist(t, rig.playlists, user, "Seeded")
	track := librarytest.SeedTrack(t, rig.tracks, user, "Seeded Track", "Artist", "Album")
	return playlist.ID, track.ID()
}

func postgresTrackRoutes(pool *pgxpool.Pool) chi.Router {
	repo := persistence.NewPostgresCatalogTrackRepository(pool, librarytest.DiscardDBCallMetrics())
	tracks := handler.MustNewTrackHandler(
		shell.MustNewAddTrackService(repo, handler.NewWireEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real),
		shell.NewListTracksService(repo),
		shell.NewGetTrackStatusService(repo, memory.NewTrackFacts(), memory.NewDownloadAttempts()),
		shell.NewDeleteTrackService(repo, memory.NewAudioStore(), events.NoopPublisher(), &memory.Metrics{}, memory.NewOrphanedAudioQueue(memory.NewTrackRepo(), clock.Now)),
		shell.NewSetTrackNumberService(repo),
		handler.NewFeaturedArtistHandler(
			shell.MustNewBackfillFeaturedService(repo, repo, memory.FeaturedResolver{}, clock.Now, shell.BackfillSettings{}),
			shell.NewListFeaturingService(repo),
		), clock.Now)
	router := newRouter()
	router.Route("/tracks", func(r chi.Router) { r.Mount("/", tracks.Routes()) })
	return router
}

func refusedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ln := timingtest.Listen(t)
	addr := ln.Addr().String()
	_ = ln.Close()
	return poolAt(t, "postgres://altune:secret@"+addr+"/altune?sslmode=disable")
}

func poolAt(t *testing.T, dbURL string) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), dbURL)
	if err != nil {
		t.Fatalf("pgxpool.New: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func assertCatalogTemporarilyUnavailable(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	assertStatus(t, rec, http.StatusServiceUnavailable)
	assertErrorCode(t, rec, "catalog.temporarily_unavailable")
}

type failingTrackRepo struct {
	*memory.TrackRepo
	err error
}

func (r *failingTrackRepo) Add(context.Context, *core.Track) (*core.Track, bool, error) {
	return nil, false, r.err
}

func (r *failingTrackRepo) ListFilteredForUser(context.Context, ids.UserId, core.LibraryQuery) ([]*core.Track, int, error) {
	return nil, 0, r.err
}

func (r *failingTrackRepo) ListByIDs(context.Context, ids.UserId, []core.TrackId) ([]*core.Track, error) {
	return nil, r.err
}

func (r *failingTrackRepo) GetByID(context.Context, core.TrackId, ids.UserId) (*core.Track, error) {
	return nil, r.err
}

func (r *failingTrackRepo) Delete(context.Context, core.TrackId, ids.UserId) (bool, *string, error) {
	return false, nil, r.err
}

func failingRepoRoutes(err error) chi.Router {
	repo := &failingTrackRepo{TrackRepo: memory.NewTrackRepo(), err: err}
	tracks := handler.MustNewTrackHandler(
		shell.MustNewAddTrackService(repo, handler.NewWireEvents(events.NoopPublisher()), &memory.Scheduler{}, clock.Now, ids.Real),
		shell.NewListTracksService(repo),
		shell.NewGetTrackStatusService(repo, memory.NewTrackFacts(), memory.NewDownloadAttempts()),
		shell.NewDeleteTrackService(repo, memory.NewAudioStore(), events.NoopPublisher(), &memory.Metrics{}, memory.NewOrphanedAudioQueue(memory.NewTrackRepo(), clock.Now)),
		shell.NewSetTrackNumberService(repo),
		handler.NewFeaturedArtistHandler(
			shell.MustNewBackfillFeaturedService(repo, repo, memory.FeaturedResolver{}, clock.Now, shell.BackfillSettings{}),
			shell.NewListFeaturingService(repo),
		), clock.Now)
	router := newRouter()
	router.Route("/tracks", func(r chi.Router) { r.Mount("/", tracks.Routes()) })
	signer := &countingAudioStore{AudioStore: memory.NewAudioStore()}
	handler.MustNewAudioURLHandler(shell.MustNewAudioURLService(repo, signer, clock.Now, &librarytest.Metrics{}), clock.Now, handler.AudioURLSettings{}).Routes(router)
	return router
}
