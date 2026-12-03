package handler_test

import (
	"altune/go-api/internal/library/internal/adapters/handler"
	"altune/go-api/internal/library/internal/adapters/memory"
	"altune/go-api/internal/library/internal/domain"
	"altune/go-api/internal/library/internal/ports"
	"altune/go-api/internal/library/internal/service"
	"altune/go-api/internal/library/librarytest"
	sharedclock "altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/errtest"
	"altune/go-api/internal/shared/httpserver"
	"altune/go-api/internal/shared/ids"
	"altune/go-api/internal/shared/logging"
	"altune/go-api/internal/shared/timingtest"
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func streamOnlyRoute(repo *memory.TrackRepo, store ports.AudioStore, scheduler ports.AcquisitionScheduler) chi.Router {
	h := handler.MustNewStreamHandler(service.NewStreamTrackService(repo, store, scheduler, &librarytest.Metrics{}, service.AlwaysEnabled, sharedclock.Now), sharedclock.Now, handler.StreamSettings{})
	router := chi.NewRouter()
	router.Use(asBearer)
	router.Get("/tracks/{trackId}/stream", h.HandleStreamAudio)
	return router
}

func streamRoutes(store ports.AudioStore) (*memory.TrackRepo, chi.Router) {
	return streamRoutesAt(store, sharedclock.Now)
}

func streamRoutesAt(store ports.AudioStore, now func() time.Time) (*memory.TrackRepo, chi.Router) {
	repo := memory.NewTrackRepo()
	router := chi.NewRouter()
	router.Use(asBearer)
	handler.MustNewStreamHandler(service.NewStreamTrackService(repo, store, ports.NoopAcquisitionScheduler(), &librarytest.Metrics{}, service.AlwaysEnabled, sharedclock.Now), now, handler.StreamSettings{}).Routes(router)
	return repo, router
}

func seedReady(t *testing.T, repo *memory.TrackRepo, title, audioRef string) *domain.Track {
	t.Helper()
	return librarytest.SeedReadyTrack(t, repo, librarytest.UserId(), title, "Artist", "Album", audioRef)
}

func TestHandleStreamAudio(t *testing.T) {
	tests := []struct {
		name            string
		setup           func(*testing.T, *memory.TrackRepo, *memory.AudioStore) string
		wantStatus      int
		wantContentType string
		wantBodyLen     int
	}{
		{
			name: "mp3 track serves audio/mpeg",
			setup: func(t *testing.T, repo *memory.TrackRepo, store *memory.AudioStore) string {
				track := seedReady(t, repo, "Track", "audio/123.mp3")
				store.Seed("audio/123.mp3", []byte("fake-audio-data"))
				return track.ID().UUID().String()
			},
			wantStatus:      http.StatusOK,
			wantContentType: "audio/mpeg",
			wantBodyLen:     len("fake-audio-data"),
		},
		{
			name: "m4a track serves audio/mp4",
			setup: func(t *testing.T, repo *memory.TrackRepo, store *memory.AudioStore) string {
				track := seedReady(t, repo, "Track", "audio/456.m4a")
				store.Seed("audio/456.m4a", []byte("fake-audio-data"))
				return track.ID().UUID().String()
			},
			wantStatus:      http.StatusOK,
			wantContentType: "audio/mp4",
			wantBodyLen:     len("fake-audio-data"),
		},
		{
			name: "opus track serves audio/opus",
			setup: func(t *testing.T, repo *memory.TrackRepo, store *memory.AudioStore) string {
				track := seedReady(t, repo, "Track", "audio/789.opus")
				store.Seed("audio/789.opus", []byte("fake-audio-data"))
				return track.ID().UUID().String()
			},
			wantStatus:      http.StatusOK,
			wantContentType: "audio/opus",
			wantBodyLen:     len("fake-audio-data"),
		},
		{
			name: "invalid track ID returns 400",
			setup: func(t *testing.T, repo *memory.TrackRepo, store *memory.AudioStore) string {
				return "not-a-uuid"
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "track not found returns 404",
			setup: func(t *testing.T, repo *memory.TrackRepo, store *memory.AudioStore) string {
				return ids.Real().String()
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "pending track (not streamable) returns 404",
			setup: func(t *testing.T, repo *memory.TrackRepo, store *memory.AudioStore) string {
				track := librarytest.SeedTrack(t, repo, librarytest.UserId(), "Pending", "Artist", "Album")
				return track.ID().UUID().String()
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "ready track with missing audio file returns 404 and reconciles",
			setup: func(t *testing.T, repo *memory.TrackRepo, store *memory.AudioStore) string {
				track := seedReady(t, repo, "Gone", "audio/gone.opus")
				return track.ID().UUID().String()
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := memory.NewTrackRepo()
			store := memory.NewAudioStore()
			trackId := tt.setup(t, repo, store)
			router := streamOnlyRoute(repo, store, ports.NoopAcquisitionScheduler())

			rec := request(t, router, http.MethodGet, "/tracks/"+trackId+"/stream", nil)

			assertStatus(t, rec, tt.wantStatus)
			if tt.wantContentType != "" {
				if ct := rec.Header().Get("Content-Type"); ct != tt.wantContentType {
					t.Errorf("Content-Type = %q, want %q", ct, tt.wantContentType)
				}
			}
			if tt.wantBodyLen > 0 && rec.Body.Len() != tt.wantBodyLen {
				t.Errorf("body length = %d, want %d", rec.Body.Len(), tt.wantBodyLen)
			}
		})
	}
}

func TestHandleStreamAudio_MissingAudio_SchedulesReacquisition(t *testing.T) {
	repo := memory.NewTrackRepo()
	sched := &memory.Scheduler{}
	track := seedReady(t, repo, "Gone", "audio/gone.opus")
	router := streamOnlyRoute(repo, memory.NewAudioStore(), sched)

	rec := request(t, router, http.MethodGet, "/tracks/"+track.ID().UUID().String()+"/stream", nil)

	assertStatus(t, rec, http.StatusNotFound)
	if len(sched.TrackIds) != 1 {
		t.Fatalf("expected 1 scheduled reacquisition, got %d", len(sched.TrackIds))
	}
	if sched.TrackIds[0] != track.ID() {
		t.Errorf("scheduled track = %v, want %v", sched.TrackIds[0], track.ID())
	}
}

func TestHandleRecover(t *testing.T) {
	repo := memory.NewTrackRepo()
	sched := &memory.Scheduler{}
	foreign := librarytest.SeedReadyTrack(t, repo, librarytest.OtherUserId(), "Theirs", "Artist", "Album", "audio/theirs.opus")
	pending := librarytest.SeedTrack(t, repo, librarytest.UserId(), "Pending", "Artist", "Album")
	gone := seedReady(t, repo, "Gone", "audio/gone.opus")
	router := chi.NewRouter()
	router.Use(asBearer)
	svc := service.NewStreamTrackService(repo, memory.NewAudioStore(), sched, &librarytest.Metrics{}, service.AlwaysEnabled, sharedclock.Now)
	handler.MustNewStreamHandler(svc, sharedclock.Now, handler.StreamSettings{}).Routes(router)

	tests := []struct {
		name       string
		trackId    string
		wantStatus int
	}{
		{"nonexistent track returns 404", ids.Real().String(), http.StatusNotFound},
		{"foreign track returns 404", foreign.ID().UUID().String(), http.StatusNotFound},
		{"owned non-streamable track is an accepted no-op", pending.ID().UUID().String(), http.StatusAccepted},
		{"owned track with missing audio is accepted", gone.ID().UUID().String(), http.StatusAccepted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := request(t, router, http.MethodPost, "/tracks/"+tt.trackId+"/audio/recover", nil)
			assertStatus(t, rec, tt.wantStatus)
		})
	}
	if len(sched.TrackIds) != 1 || sched.TrackIds[0] != gone.ID() {
		t.Fatalf("scheduled = %v, want only the owned missing-audio track %v", sched.TrackIds, gone.ID())
	}
}

type probeCountingStore struct {
	*memory.AudioStore
	probes int
}

func (s *probeCountingStore) Exists(ctx context.Context, audioRef string) (bool, error) {
	s.probes++
	return errtest.SurfaceValue(s.AudioStore.Exists(ctx, audioRef))
}

func TestHandleRecover_FloodFromOnePrincipalIsThrottled(t *testing.T) {
	clock := newFakeClock()
	store := &probeCountingStore{AudioStore: memory.NewAudioStore()}
	repo, router := streamRoutesAt(store, clock.now)
	track := seedReady(t, repo, "Track", "audio/present.opus")
	store.Seed("audio/present.opus", []byte("fake-audio-data"))
	path := "/tracks/" + track.ID().UUID().String() + "/audio/recover"

	for i := range streamBurst {
		if rec := request(t, router, http.MethodPost, path, nil); rec.Code != http.StatusAccepted {
			t.Fatalf("recover %d inside the burst must be accepted, got %d", i, rec.Code)
		}
	}
	assertAudioThrottled(t, request(t, router, http.MethodPost, path, nil), "1")

	if store.probes != streamBurst {
		t.Fatalf("a throttled recover must not probe storage: %d HEADs, want %d", store.probes, streamBurst)
	}
	clock.advance(streamEvery)
	if rec := request(t, router, http.MethodPost, path, nil); rec.Code != http.StatusAccepted {
		t.Fatalf("a refilled token must admit the next recover, got %d", rec.Code)
	}
}

var errStorageReadFailed = errors.New("storage read failed")

type truncatingAudioStore struct {
	*memory.AudioStore
	failAfter int64
}

func (s *truncatingAudioStore) Stream(ctx context.Context, audioRef string) (ports.AudioStream, int64, error) {
	stream, size, err := s.AudioStore.Stream(ctx, audioRef)
	if err != nil {
		return nil, 0, errtest.Surface(err)
	}
	return &truncatingStream{AudioStream: stream, failAfter: s.failAfter}, size, nil
}

type truncatingStream struct {
	ports.AudioStream
	failAfter int64
	read      int64
}

func (s *truncatingStream) Read(p []byte) (int, error) {
	remaining := s.failAfter - s.read
	if remaining <= 0 {
		return 0, errStorageReadFailed
	}
	if int64(len(p)) > remaining {
		p = p[:remaining]
	}
	n, err := s.AudioStream.Read(p)
	s.read += int64(n)
	return n, err
}

func findLogRecord(t *testing.T, ring *logging.RingBuffer, message string) logging.CapturedRecord {
	t.Helper()
	for _, rec := range ring.Snapshot() {
		if rec.Message == message {
			return rec
		}
	}
	t.Fatalf("no %q log line was written", message)
	return logging.CapturedRecord{}
}

func TestHandleStreamAudio_MidBodyReadErrorIsLoggedAsTruncated(t *testing.T) {
	ring := logging.CaptureRing(t, "info")

	const deliverable = 4096
	store := &truncatingAudioStore{AudioStore: memory.NewAudioStore(), failAfter: deliverable}
	repo, router := streamRoutes(store)
	track := seedReady(t, repo, "Half", "audio/half.opus")
	store.Seed("audio/half.opus", bytes.Repeat([]byte{0x5a}, 4*deliverable))

	rec := request(t, router, http.MethodGet, "/tracks/"+track.ID().UUID().String()+"/audio", nil)

	if rec.Body.Len() != deliverable {
		t.Fatalf("body = %d bytes, want the %d delivered before the read failed", rec.Body.Len(), deliverable)
	}
	served := findLogRecord(t, ring, "stream.served")
	if served.Attrs["outcome"] != "error" {
		t.Errorf("outcome = %q, want error: a truncated stream must not log as a success", served.Attrs["outcome"])
	}
	if got, want := served.Attrs["bytes"], strconv.Itoa(deliverable); got != want {
		t.Errorf("bytes = %q, want %q", got, want)
	}
	if served.Level != slog.LevelWarn.String() {
		t.Errorf("level = %q, want %q: a server-side read error is not routine", served.Level, slog.LevelWarn)
	}
}

func TestHandleStreamAudio_WholeBodyIsLoggedAsServed(t *testing.T) {
	ring := logging.CaptureRing(t, "info")

	audio := []byte("fake-audio-data")
	store := memory.NewAudioStore()
	repo, router := streamRoutes(store)
	track := seedReady(t, repo, "Whole", "audio/whole.opus")
	store.Seed("audio/whole.opus", audio)

	request(t, router, http.MethodGet, "/tracks/"+track.ID().UUID().String()+"/audio", nil)

	served := findLogRecord(t, ring, "stream.served")
	if served.Attrs["outcome"] != "ok" {
		t.Errorf("outcome = %q, want ok", served.Attrs["outcome"])
	}
	if got, want := served.Attrs["bytes"], strconv.Itoa(len(audio)); got != want {
		t.Errorf("bytes = %q, want the whole body %q", got, want)
	}
	if served.Level != slog.LevelInfo.String() {
		t.Errorf("level = %q, want %q", served.Level, slog.LevelInfo)
	}
}

func TestHandleStreamAudio_ClientAbortIsNotAServerError(t *testing.T) {
	ring := logging.CaptureRing(t, "info")

	store := &truncatingAudioStore{AudioStore: memory.NewAudioStore(), failAfter: 1024}
	repo, router := streamRoutes(store)
	track := seedReady(t, repo, "Skipped", "audio/skipped.opus")
	store.Seed("audio/skipped.opus", bytes.Repeat([]byte{0x5a}, 4096))

	ctx, abort := context.WithCancel(t.Context())
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/tracks/"+track.ID().UUID().String()+"/audio", nil).WithContext(ctx)
	abort()
	sendAs(router, req, librarytest.UserId())

	served := findLogRecord(t, ring, "stream.served")
	if served.Attrs["outcome"] != "aborted" {
		t.Errorf("outcome = %q, want aborted", served.Attrs["outcome"])
	}
	if served.Level != slog.LevelInfo.String() {
		t.Errorf("level = %q, want %q: a client hanging up is not this server failing", served.Level, slog.LevelInfo)
	}
}

func TestHandleStreamAudio_FramesPrivateAudio(t *testing.T) {
	store := memory.NewAudioStore()
	repo, router := streamRoutes(store)
	track := seedReady(t, repo, "Track", "audio/framed.opus")
	store.Seed("audio/framed.opus", bytes.Repeat([]byte{0x5a}, 4096))
	path := "/tracks/" + track.ID().UUID().String() + "/audio"

	whole := request(t, router, http.MethodGet, path, nil)
	rangeReq := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	rangeReq.Header.Set("Range", "bytes=1024-2047")
	ranged := sendAs(router, rangeReq, librarytest.UserId())

	assertStatus(t, whole, http.StatusOK)
	assertAudioCacheControl(t, whole, "private")
	if ranged.Code != http.StatusPartialContent {
		t.Fatalf("range request status = %d, want 206: the caching headers must not block seeking", ranged.Code)
	}
	assertAudioCacheControl(t, ranged, "private")
	if ranged.Body.Len() != 1024 {
		t.Errorf("range body = %d bytes, want 1024", ranged.Body.Len())
	}
}

const (
	audioRouteDeadline = time.Millisecond
	audioSize          = 2 << 20
)

func serveAudioBehindRouteDeadline(t *testing.T, routeDeadline time.Duration, settings handler.StreamSettings) audioServer {
	t.Helper()
	repo := memory.NewTrackRepo()
	store := memory.NewAudioStore()
	track := seedReady(t, repo, "Long", "audio/long.opus")
	store.Seed("audio/long.opus", bytes.Repeat([]byte{0xAB}, audioSize))

	r := chi.NewRouter()
	var finished atomic.Int32
	var startedAt atomic.Int64
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			startedAt.CompareAndSwap(0, sharedclock.Now().UnixNano())
			defer finished.Add(1)
			next.ServeHTTP(w, req)
		})
	})
	r.Use(httpserver.WriteDeadline(sharedclock.Now, routeDeadline))
	r.Use(httpserver.RequestLogger(sharedclock.Now))
	r.Use(asBearer)
	handler.MustNewStreamHandler(service.NewStreamTrackService(repo, store, ports.NoopAcquisitionScheduler(), &librarytest.Metrics{}, service.AlwaysEnabled, sharedclock.Now), sharedclock.Now, settings).Routes(r)
	srv := timingtest.NewSmallBufferServer(t, r)

	path := "/tracks/" + track.ID().UUID().String() + "/audio"
	auth := http.Header{"Authorization": {"Bearer " + librarytest.UserId().String()}}
	get := func() *http.Response {
		conn, br := timingtest.SendGet(t, srv, path, auth)
		resp := timingtest.ReadResponse(t, conn, br)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		return resp
	}
	return audioServer{
		get:     get,
		handled: func() bool { return finished.Load() > 0 },
		runningPastDeadline: func() bool {
			began := startedAt.Load()
			return began != 0 && finished.Load() == 0 && sharedclock.Now().Sub(time.Unix(0, began)) > routeDeadline
		},
	}
}

type audioServer struct {
	get                 func() *http.Response
	handled             func() bool
	runningPastDeadline func() bool
}

func TestHandleStreamAudio_SlowNetworkIsNotCutOffByRouteDeadline(t *testing.T) {
	srv := serveAudioBehindRouteDeadline(t, audioRouteDeadline, handler.StreamSettings{WriteIdleTimeout: time.Second})
	resp := srv.get()
	defer func() { _ = resp.Body.Close() }()

	timingtest.Until(t, 10*time.Second, "the handler to still be streaming past the route deadline", srv.runningPastDeadline)

	got := 0
	buf := make([]byte, 32<<10)
	for {
		n, err := resp.Body.Read(buf)
		got += n
		if err != nil {
			break
		}
	}
	if got != audioSize {
		t.Fatalf("received %d of %d bytes: the download was cut off at the route deadline", got, audioSize)
	}
}

func TestHandleStreamAudio_StalledClientIsCutOff(t *testing.T) {
	const idle = 150 * time.Millisecond
	srv := serveAudioBehindRouteDeadline(t, audioRouteDeadline, handler.StreamSettings{WriteIdleTimeout: idle})
	resp := srv.get()
	defer func() { _ = resp.Body.Close() }()

	timingtest.Until(t, 10*time.Second, "the server to give up on the client that stopped reading", srv.handled)
	body, err := io.ReadAll(resp.Body)
	if err == nil && len(body) == audioSize {
		t.Fatalf("stalled client still received the whole %d-byte body: no idle write deadline", audioSize)
	}
}

func TestHandleStreamAudio_ANonPositiveIdleTimeoutKeepsTheDefault(t *testing.T) {
	for _, idle := range []time.Duration{0, -time.Second} {
		t.Run(idle.String(), func(t *testing.T) {
			srv := serveAudioBehindRouteDeadline(t, audioRouteDeadline, handler.StreamSettings{WriteIdleTimeout: idle})
			resp := srv.get()
			defer func() { _ = resp.Body.Close() }()

			body, err := io.ReadAll(resp.Body)
			if err != nil || len(body) != audioSize {
				t.Fatalf("received %d of %d bytes (err %v): the idle timeout was taken instead of ignored", len(body), audioSize, err)
			}
		})
	}
}
