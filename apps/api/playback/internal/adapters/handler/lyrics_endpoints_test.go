package handler_test

import (
	"altune/api/playback/internal/adapters/handler"
	"altune/api/playback/internal/adapters/memory"
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/ports"
	"altune/api/playback/internal/shell"
	"altune/api/shared/apierror"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/requestuser"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	lyricsPath    = "/v1/playback/lyrics?kind=track&title=N.Y.+State+of+Mind&subtitle=Nas"
	oldLyricsPath = "/v1/discovery/lyrics?kind=track&title=N.Y.+State+of+Mind&subtitle=Nas"
)

type countingLyricsMetrics struct{ refused atomic.Int32 }

func (m *countingLyricsMetrics) LyricsRateLimited() { m.refused.Add(1) }

type noopLyricsMetrics struct{}

func (noopLyricsMetrics) LyricsRateLimited() {}

func frozenClock() clock.Func {
	at := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	return func() time.Time { return at }
}

func newLyricsHandler(t *testing.T, source ports.LyricsSource, cache ports.LyricsCache) *handler.LyricsHandler {
	t.Helper()
	return newLyricsHandlerWith(t, source, cache, noopLyricsMetrics{})
}

func newLyricsHandlerWith(t *testing.T, source ports.LyricsSource, cache ports.LyricsCache, metrics ports.LyricsMetrics) *handler.LyricsHandler {
	t.Helper()
	reader, err := shell.NewLyricsReader(source, cache, &memory.LyricsCacheCounts{})
	if err != nil {
		t.Fatalf("NewLyricsReader: %v", err)
	}
	h, err := handler.NewLyricsHandler(handler.LyricsHandlerDeps{Reader: reader, Clock: frozenClock(), Metrics: metrics})
	if err != nil {
		t.Fatalf("NewLyricsHandler: %v", err)
	}
	return h
}

func lyricsRouter(t *testing.T, lyrics *handler.LyricsHandler) chi.Router {
	t.Helper()
	r := chi.NewRouter()
	r.Route("/v1", handler.NewRoutes(newHandler(t, &recordingRepo{}), lyrics).Bounded)
	return r
}

func getLyrics(t *testing.T, router chi.Router, path string, user ids.UserId) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req = req.WithContext(requestuser.ContextWithUserID(req.Context(), user))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func problemCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var problem struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &problem); err != nil {
		t.Fatalf("decode problem %q: %v", rec.Body.String(), err)
	}
	return problem.Code
}

func nasSource() *memory.LyricsSource {
	l := core.EmptyLyrics()
	l.Plain = "I never sleep, cause sleep is the cousin of death"
	l.SyncedLines = []core.SyncedLine{{Timecode: "[00:12.30]", Line: "I never sleep", Milliseconds: 12300, Duration: 2100}}
	l.Writers = []string{"Nasir Jones"}
	l.Copyright = "© 1994 Columbia"
	return &memory.LyricsSource{TrackID: "t-1", Lyrics: l}
}

func TestLyrics_ThePlaybackPathAnswersTheTracksLyrics(t *testing.T) {
	router := lyricsRouter(t, newLyricsHandler(t, nasSource(), memory.NewLyricsCache()))

	rec := getLyrics(t, router, lyricsPath, ids.NewUserId(ids.Real()))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body %s, want 200", rec.Code, rec.Body.String())
	}
	var got handler.LyricsResponseDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	want := handler.SyncedLineDTO{Timecode: "[00:12.30]", Line: "I never sleep", Milliseconds: 12300, Duration: 2100}
	if got.Plain == "" || got.Copyright != "© 1994 Columbia" || got.Degraded {
		t.Errorf("plain, copyright, degraded = %q, %q, %v", got.Plain, got.Copyright, got.Degraded)
	}
	if len(got.SyncedLines) != 1 || got.SyncedLines[0] != want {
		t.Errorf("synced_lines = %+v, want [%+v]", got.SyncedLines, want)
	}
	if len(got.Writers) != 1 || got.Writers[0] != "Nasir Jones" {
		t.Errorf("writers = %v, want [Nasir Jones]", got.Writers)
	}
}

func TestLyrics_ATrackWithoutLyricsIsEmptyListsNotNull(t *testing.T) {
	router := lyricsRouter(t, newLyricsHandler(t, &memory.LyricsSource{}, memory.NewLyricsCache()))

	rec := getLyrics(t, router, lyricsPath, ids.NewUserId(ids.Real()))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body %s, want 200", rec.Code, rec.Body.String())
	}
	for _, field := range []string{`"synced_lines":[]`, `"writers":[]`, `"degraded":false`} {
		if !strings.Contains(rec.Body.String(), field) {
			t.Errorf("body %s lacks %s", rec.Body.String(), field)
		}
	}
}

func TestLyrics_AFailedSourceAnswersEmptyAndDegraded(t *testing.T) {
	failing := &memory.LyricsSource{TrackID: "t-1", LookupErr: errors.New("deezer answered 503")}
	router := lyricsRouter(t, newLyricsHandler(t, failing, memory.NewLyricsCache()))

	rec := getLyrics(t, router, lyricsPath, ids.NewUserId(ids.Real()))

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"degraded":true`) || !strings.Contains(rec.Body.String(), `"synced_lines":[]`) {
		t.Errorf("status %d body %s, want 200 with empty lists marked degraded", rec.Code, rec.Body.String())
	}
}

func TestLyrics_ARefusedQueryIsAnInvalidLyricsQuery(t *testing.T) {
	for name, path := range map[string]string{
		"no title":         "/v1/playback/lyrics?kind=track&subtitle=Nas",
		"a blank title":    "/v1/playback/lyrics?kind=track&title=++&subtitle=Nas",
		"an album":         "/v1/playback/lyrics?kind=album&title=Illmatic",
		"no kind":          "/v1/playback/lyrics?title=Illmatic",
		"a title too long": "/v1/playback/lyrics?kind=track&title=" + strings.Repeat("a", 201),
	} {
		t.Run(name, func(t *testing.T) {
			router := lyricsRouter(t, newLyricsHandler(t, nasSource(), memory.NewLyricsCache()))

			rec := getLyrics(t, router, path, ids.NewUserId(ids.Real()))

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d body %s, want 400", rec.Code, rec.Body.String())
			}
			if got := problemCode(t, rec); got != apierror.CodePlaybackInvalidLyricsQuery.String() {
				t.Errorf("code = %q, want %q", got, apierror.CodePlaybackInvalidLyricsQuery.String())
			}
		})
	}
}

func TestLyrics_TheOldDiscoveryPathStillAnswersWithItsOldCodes(t *testing.T) {
	router := lyricsRouter(t, newLyricsHandler(t, nasSource(), memory.NewLyricsCache()))

	found := getLyrics(t, router, oldLyricsPath, ids.NewUserId(ids.Real()))
	untitled := getLyrics(t, router, "/v1/discovery/lyrics?kind=track&subtitle=Nas", ids.NewUserId(ids.Real()))

	if found.Code != http.StatusOK || !strings.Contains(found.Body.String(), "Nasir Jones") {
		t.Errorf("old path status %d body %s, want 200 with the lyrics", found.Code, found.Body.String())
	}
	if untitled.Code != http.StatusBadRequest || problemCode(t, untitled) != apierror.CodeDiscoveryInvalidParam.String() {
		t.Errorf("old path without a title = %d %s, want 400 %s", untitled.Code, untitled.Body.String(), apierror.CodeDiscoveryInvalidParam.String())
	}
}

func TestLyrics_OnePersonPastOneHundredEightyRequestsIsRefused(t *testing.T) {
	cases := map[string]struct {
		path string
		code apierror.Code
	}{
		"playback path": {lyricsPath, apierror.CodePlaybackLyricsRateLimited},
		"old path":      {oldLyricsPath, apierror.CodeDiscoveryRateLimited},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) { requireRefusedPastTheBudget(t, c.path, c.code) })
	}
}

func requireRefusedPastTheBudget(t *testing.T, path string, code apierror.Code) {
	t.Helper()
	metrics := &countingLyricsMetrics{}
	router := lyricsRouter(t, newLyricsHandlerWith(t, nasSource(), memory.NewLyricsCache(), metrics))
	user, other := ids.NewUserId(ids.Real()), ids.NewUserId(ids.Real())

	for i := range 180 {
		if rec := getLyrics(t, router, path, user); rec.Code != http.StatusOK {
			t.Fatalf("request %d = %d, want 200 inside the budget", i+1, rec.Code)
		}
	}
	refused := getLyrics(t, router, path, user)
	someoneElse := getLyrics(t, router, path, other)

	if refused.Code != http.StatusTooManyRequests || problemCode(t, refused) != code.String() {
		t.Errorf("request 181 = %d %s, want 429 %s", refused.Code, refused.Body.String(), code.String())
	}
	if someoneElse.Code != http.StatusOK {
		t.Errorf("another person's first request = %d, want 200", someoneElse.Code)
	}
	if got := metrics.refused.Load(); got != 1 {
		t.Errorf("refusals counted = %d, want 1", got)
	}
}

func TestNewLyricsHandler_RefusesAMissingReaderClockOrMetrics(t *testing.T) {
	reader, err := shell.NewLyricsReader(&memory.LyricsSource{}, memory.NewLyricsCache(), &memory.LyricsCacheCounts{})
	if err != nil {
		t.Fatalf("NewLyricsReader: %v", err)
	}
	for name, deps := range map[string]handler.LyricsHandlerDeps{
		"reader":  {Clock: clock.Now, Metrics: noopLyricsMetrics{}},
		"clock":   {Reader: reader, Metrics: noopLyricsMetrics{}},
		"metrics": {Reader: reader, Clock: clock.Now},
	} {
		if h, err := handler.NewLyricsHandler(deps); !errors.Is(err, core.ErrCollaboratorRequired) || h != nil {
			t.Errorf("no %s = (%v, %v), want ErrCollaboratorRequired and no handler", name, h, err)
		}
	}
}
