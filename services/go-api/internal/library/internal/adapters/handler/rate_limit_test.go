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
	sharedids "altune/go-api/internal/shared/ids"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	streamBurst        = 120
	streamEvery        = time.Second
	audioURLBurst      = 300
	audioURLEvery      = 250 * time.Millisecond
	trackWriteBurst    = 200
	trackWriteEvery    = 500 * time.Millisecond
	playlistWriteBurst = 60
	playlistWriteEvery = time.Second
)

type countingAudioStore struct {
	*memory.AudioStore
	mu       sync.Mutex
	streams  int
	presigns int
}

func (s *countingAudioStore) Stream(ctx context.Context, ref string) (ports.AudioStream, int64, error) {
	s.mu.Lock()
	s.streams++
	s.mu.Unlock()
	stream, size, err := s.AudioStore.Stream(ctx, ref)
	return stream, size, errtest.Surface(err)
}

func (s *countingAudioStore) SignsLinks() bool { return true }

func (s *countingAudioStore) PresignGet(_ context.Context, ref string, _ time.Duration) (string, error) {
	s.mu.Lock()
	s.presigns++
	s.mu.Unlock()
	return "https://storage.test/" + ref + "?sig=x", nil
}

const audioTestBytes = 64 * 1024

type audioRig struct {
	router chi.Router
	store  *countingAudioStore
	repo   *memory.TrackRepo
}

func TestHandlers_RefuseANilClock(t *testing.T) {
	constructors := map[string]func() error{
		"NewStreamHandler": func() error {
			_, err := handler.NewStreamHandler(nil, nil, handler.StreamSettings{})
			return errtest.Surface(err)
		},
		"NewAudioURLHandler": func() error {
			_, err := handler.NewAudioURLHandler(nil, nil, handler.AudioURLSettings{})
			return errtest.Surface(err)
		},
		"NewPlaylistHandler": func() error {
			_, err := handler.NewPlaylistHandler(nil, nil, nil)
			return errtest.Surface(err)
		},
		"NewTrackHandler": func() error {
			_, err := handler.NewTrackHandler(nil, nil, nil, nil, nil, nil, nil)
			return errtest.Surface(err)
		},
	}
	for name, construct := range constructors {
		t.Run(name, func(t *testing.T) {
			err := construct()
			if !errors.Is(err, domain.ErrHandlerClockRequired) || !strings.Contains(err.Error(), name) {
				t.Fatalf("constructing with a nil clock = %v, want ErrHandlerClockRequired naming %s", err, name)
			}
		})
	}
}

func firstClock(clocks []func() time.Time) func() time.Time {
	if len(clocks) == 0 {
		return sharedclock.Now
	}
	return clocks[0]
}

func newAudioRig(now func() time.Time) *audioRig {
	repo := memory.NewTrackRepo()
	store := &countingAudioStore{AudioStore: memory.NewAudioStore()}
	r := chi.NewRouter()
	r.Use(asBearer)
	handler.MustNewStreamHandler(service.NewStreamTrackService(repo, store, ports.NoopAcquisitionScheduler(), &librarytest.Metrics{}, service.AlwaysEnabled, sharedclock.Now), now, handler.StreamSettings{}).Routes(r)
	handler.MustNewAudioURLHandler(service.MustNewAudioURLService(repo, store, now, &librarytest.Metrics{}), now, handler.AudioURLSettings{}).Routes(r)
	return &audioRig{router: r, store: store, repo: repo}
}

func (rig *audioRig) seedTracks(t *testing.T, user sharedids.UserId, n int) []*domain.Track {
	t.Helper()
	tracks := make([]*domain.Track, 0, n)
	for i := range n {
		ref := fmt.Sprintf("audio/%s-%d.opus", user.String(), i)
		tracks = append(tracks, librarytest.SeedReadyTrack(t, rig.repo, user, fmt.Sprintf("Track %d", i), "Artist", "Album", ref))
		rig.store.Seed(ref, bytes.Repeat([]byte{0x5a}, audioTestBytes))
	}
	return tracks
}

func (rig *audioRig) stream(t *testing.T, user sharedids.UserId, track *domain.Track, rangeHdr string) *httptest.ResponseRecorder {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/tracks/"+track.ID().UUID().String()+"/audio", nil)
	if rangeHdr != "" {
		req.Header.Set("Range", rangeHdr)
	}
	return sendAs(rig.router, req, user)
}

func (rig *audioRig) resolve(t *testing.T, user sharedids.UserId, tracks ...*domain.Track) *httptest.ResponseRecorder {
	ids := make([]string, 0, len(tracks))
	for _, t := range tracks {
		ids = append(ids, `"`+t.ID().UUID().String()+`"`)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/audio-urls", strings.NewReader(`{"track_ids":[`+strings.Join(ids, ",")+`]}`))
	req.Header.Set("Content-Type", "application/json")
	return sendAs(rig.router, req, user)
}

func assertAudioThrottled(t *testing.T, rec *httptest.ResponseRecorder, wantRetryAfter string) {
	t.Helper()
	assertThrottled(t, rec, "catalog.audio_rate_limited", wantRetryAfter)
}

func TestAudioRateLimit_IsPerPrincipalAndPerEndpoint(t *testing.T) {
	clock := newFakeClock()
	rig := newAudioRig(clock.now)
	noisy, quiet := sharedids.NewUserId(sharedids.Real()), sharedids.NewUserId(sharedids.Real())
	noisyTrack := rig.seedTracks(t, noisy, 1)[0]
	quietTrack := rig.seedTracks(t, quiet, 1)[0]

	for range streamBurst {
		rig.stream(t, noisy, noisyTrack, "bytes=0-1")
	}
	assertAudioThrottled(t, rig.stream(t, noisy, noisyTrack, ""), "1")

	if rec := rig.resolve(t, noisy, noisyTrack); rec.Code != http.StatusOK {
		t.Fatalf("a spent stream budget must not throttle audio-urls, got %d", rec.Code)
	}
	if rec := rig.stream(t, quiet, quietTrack, ""); rec.Code != http.StatusOK {
		t.Fatalf("another user's stream budget must be untouched, got %d", rec.Code)
	}
}

type audioListener struct {
	t    *testing.T
	rig  *audioRig
	user sharedids.UserId
}

func (l audioListener) mustResolve(what string, batch ...*domain.Track) {
	l.t.Helper()
	if rec := l.rig.resolve(l.t, l.user, batch...); rec.Code != http.StatusOK {
		l.t.Fatalf("%s throttled: %d %q", what, rec.Code, rec.Body.String())
	}
}

func (l audioListener) mustStream(what string, track *domain.Track, rangeHdr string) {
	l.t.Helper()
	rec := l.rig.stream(l.t, l.user, track, rangeHdr)
	if rec.Code != http.StatusOK && rec.Code != http.StatusPartialContent {
		l.t.Fatalf("%s throttled: %d %q", what, rec.Code, rec.Body.String())
	}
}

func TestAudioRateLimit_DefaultsAdmitRealClientTraffic(t *testing.T) {
	clock := newFakeClock()
	rig := newAudioRig(clock.now)
	user := sharedids.NewUserId(sharedids.Real())
	tracks := rig.seedTracks(t, user, 200)

	listener := audioListener{t: t, rig: rig, user: user}
	mustResolve := listener.mustResolve
	mustStream := listener.mustStream

	mustResolve("queue-start presign window", tracks[:25]...)
	for i, track := range tracks {
		mustResolve(fmt.Sprintf("pin download %d", i), track)
		if i == 100 {
			mustResolve("prefetch during pin drain", tracks[1])
		}
	}

	for i := range 20 {
		track := tracks[i]
		mustStream("skip probe", track, "bytes=0-1")
		mustStream("skip read", track, "bytes=0-16383")
		mustStream("skip read", track, "bytes=16384-")
		mustResolve("skip prefetch", tracks[i+1])
		clock.advance(500 * time.Millisecond)
	}

	const trackLen = 3 * time.Minute
	for i := range 40 {
		track := tracks[20+i]
		mustStream("track start probe", track, "bytes=0-1")
		mustResolve("prefetch next", tracks[21+i])
		if i%20 == 0 {
			mustResolve("presign window slide", tracks[21+i:46+i]...)
		}
		for r := range 6 {
			mustStream("buffer refill", track, fmt.Sprintf("bytes=%d-", r*8192))
		}
		for s := range 10 {
			mustStream("seek", track, fmt.Sprintf("bytes=%d-", (s+1)*4096))
		}
		clock.advance(trackLen)
	}
}

func TestWriteRateLimits_DefaultsAdmitRealClientTraffic(t *testing.T) {
	clock := newFakeClock()
	rig := newWriteRig(clock.now)
	user := sharedids.NewUserId(sharedids.Real())
	playlist := librarytest.SeedPlaylist(t, rig.playlists, user, "Seeded")
	track := librarytest.SeedTrack(t, rig.tracks, user, "Seeded Track", "Artist", "Album")

	for i := range 150 {
		if rec := rig.createTrack(t, user, fmt.Sprintf("Compilation Track %d", i)); rec.Code != http.StatusCreated {
			t.Fatalf("save-all track %d throttled: %d (%s)", i, rec.Code, rec.Body.String())
		}
	}
	batch := map[string][]string{"track_ids": {track.ID().String()}}
	for i := range 40 {
		if rec := rig.post(t, user, "/playlists/"+playlist.ID.String()+"/tracks/batch", batch); rec.Code != http.StatusOK {
			t.Fatalf("add-to-playlist %d throttled: %d (%s)", i, rec.Code, rec.Body.String())
		}
	}
}

type limitedEndpoint struct {
	name       string
	burst      int
	every      time.Duration
	code       string
	retryAfter string
	open       func(t *testing.T, clocks ...func() time.Time) endpointProbe
}

type endpointProbe struct {
	hit     func(i int) *httptest.ResponseRecorder
	reached func() int
}

func openStream(t *testing.T, clocks ...func() time.Time) endpointProbe {
	rig := newAudioRig(firstClock(clocks))
	track := rig.seedTracks(t, librarytest.UserId(), 1)[0]
	return endpointProbe{
		hit:     func(int) *httptest.ResponseRecorder { return rig.stream(t, librarytest.UserId(), track, "bytes=0-1") },
		reached: func() int { return rig.store.streams },
	}
}

func openAudioURLs(t *testing.T, clocks ...func() time.Time) endpointProbe {
	rig := newAudioRig(firstClock(clocks))
	track := rig.seedTracks(t, librarytest.UserId(), 1)[0]
	return endpointProbe{
		hit:     func(int) *httptest.ResponseRecorder { return rig.resolve(t, librarytest.UserId(), track) },
		reached: func() int { return rig.store.presigns },
	}
}

func openTrackWrites(t *testing.T, clocks ...func() time.Time) endpointProbe {
	rig := newWriteRig(firstClock(clocks))
	return endpointProbe{
		hit: func(i int) *httptest.ResponseRecorder {
			return rig.createTrack(t, librarytest.UserId(), fmt.Sprintf("Track %d", i))
		},
		reached: func() int { return countHeld(t, rig.tracks.CountForUser) },
	}
}

func openPlaylistWrites(t *testing.T, clocks ...func() time.Time) endpointProbe {
	rig := newWriteRig(firstClock(clocks))
	return endpointProbe{
		hit: func(i int) *httptest.ResponseRecorder {
			return rig.createPlaylist(t, librarytest.UserId(), fmt.Sprintf("Playlist %d", i))
		},
		reached: func() int { return countHeld(t, rig.playlists.CountForUser) },
	}
}

func countHeld(t *testing.T, count func(context.Context, sharedids.UserId, int) (int, error)) int {
	t.Helper()
	held, err := count(t.Context(), librarytest.UserId(), 1<<20)
	if err != nil {
		t.Fatalf("count stored rows: %v", err)
	}
	return held
}

var limitedEndpoints = []limitedEndpoint{
	{"stream", streamBurst, streamEvery, "catalog.audio_rate_limited", "1", openStream},
	{"audio-urls", audioURLBurst, audioURLEvery, "catalog.audio_rate_limited", "1", openAudioURLs},
	{"track writes", trackWriteBurst, trackWriteEvery, "catalog.write_rate_limited", "1", openTrackWrites},
	{"playlist writes", playlistWriteBurst, playlistWriteEvery, "catalog.write_rate_limited", "1", openPlaylistWrites},
}

func assertReached(t *testing.T, probe endpointProbe, want int, why string) {
	t.Helper()
	if got := probe.reached(); got != want {
		t.Fatalf("%s: storage reached %d times, want %d", why, got, want)
	}
}

func assertDefaultBoundary(t *testing.T, ep limitedEndpoint, clock *fakeClock, probe endpointProbe) {
	t.Helper()
	for i := range ep.burst {
		if rec := probe.hit(i); rec.Code == http.StatusTooManyRequests {
			t.Fatalf("request %d of the default burst of %d was throttled", i+1, ep.burst)
		}
	}
	assertThrottled(t, probe.hit(ep.burst), ep.code, ep.retryAfter)
	clock.advance(ep.every - time.Millisecond)
	assertThrottled(t, probe.hit(ep.burst+1), ep.code, ep.retryAfter)
	assertReached(t, probe, ep.burst, "a throttled request must never reach storage")
	clock.advance(time.Millisecond)
	if rec := probe.hit(ep.burst + 2); rec.Code == http.StatusTooManyRequests {
		t.Fatalf("one default interval of %s must refill a token, still throttled", ep.every)
	}
	assertReached(t, probe, ep.burst+1, "a refilled token must reach storage")
}

func TestRateLimits_DefaultsHoldAtTheirBoundary(t *testing.T) {
	for _, ep := range limitedEndpoints {
		t.Run(ep.name, func(t *testing.T) {
			clock := newFakeClock()
			assertDefaultBoundary(t, ep, clock, ep.open(t, clock.now))
		})
	}
}

func TestRateLimits_ANilClockKeepsTheClockAlreadySet(t *testing.T) {
	for _, ep := range limitedEndpoints {
		t.Run(ep.name, func(t *testing.T) {
			clock := newFakeClock()
			assertDefaultBoundary(t, ep, clock, ep.open(t, clock.now, nil))
		})
	}
}
