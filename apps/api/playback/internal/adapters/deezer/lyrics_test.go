package deezer_test

import (
	"altune/api/platform/outbound"
	"altune/api/playback/internal/adapters/deezer"
	"altune/api/playback/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/resilience"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

type redirect struct {
	target *url.URL
	mu     sync.Mutex
	posts  int
	marked int
}

func (r *redirect) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Method == http.MethodPost {
		r.countPost(req)
	}
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host = r.target.Scheme, r.target.Host
	return outbound.DefaultTransport().RoundTrip(req)
}

func (r *redirect) countPost(req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.posts++
	if resilience.IsRetrySafe(req.Context()) {
		r.marked++
	}
}

func clientFor(t *testing.T, server *httptest.Server) (*http.Client, *redirect) {
	t.Helper()
	target, err := url.Parse(server.URL)
	if err != nil {
		t.Fatalf("parse %s: %v", server.URL, err)
	}
	rt := &redirect{target: target}
	return &http.Client{Transport: rt}, rt
}

func newSource(t *testing.T, client *http.Client) *deezer.LyricsSource {
	t.Helper()
	s, err := deezer.NewLyricsSource(client, clock.Now)
	if err != nil {
		t.Fatalf("NewLyricsSource: %v", err)
	}
	return s
}

const adeleLyrics = `{"data":{"track":{"id":"3135556","lyrics":{"id":"2","copyright":"Universal","text":"Hello, it's me\nI was wondering","writers":"Adele Laurie Blue Adkins, Gregory Allen Kurstin","synchronizedLines":[{"lrcTimestamp":"[00:12.34]","line":"Hello, it's me","milliseconds":12340,"duration":2000},{"lrcTimestamp":"[00:15.00]","line":"I was wondering","milliseconds":15000,"duration":2500},{"lrcTimestamp":"","line":"","milliseconds":0,"duration":0}]}}}}`

func deezerServer(jwtHits, pipeHits *int32, lastQuery *atomic.Value) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasPrefix(r.URL.Path, "/search/track"):
			lastQuery.Store(r.URL.Query().Get("q"))
			_, _ = w.Write([]byte(`{"data":[{"id":3135556,"title":"Hello","artist":{"id":75491,"name":"Adele"}}]}`))
		case r.URL.Path == "/login/anonymous":
			atomic.AddInt32(jwtHits, 1)
			_, _ = w.Write([]byte(`{"jwt":"anon-test-jwt"}`))
		case r.URL.Path == "/api":
			atomic.AddInt32(pipeHits, 1)
			if r.Header.Get("Authorization") != "Bearer anon-test-jwt" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(adeleLyrics))
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestLyricsSource_ResolvesTheTrackByArtistAndTitleThenReadsItsLyrics(t *testing.T) {
	var jwtHits, pipeHits int32
	var lastQuery atomic.Value
	server := deezerServer(&jwtHits, &pipeHits, &lastQuery)
	defer server.Close()
	client, _ := clientFor(t, server)
	source := newSource(t, client)

	id, err := source.ResolveTrackID(t.Context(), `Ad"ele`, "Hello")
	if err != nil || id != "3135556" {
		t.Fatalf("ResolveTrackID = (%q, %v), want 3135556", id, err)
	}
	if got := lastQuery.Load(); got != `artist:"Adele" track:"Hello"` {
		t.Errorf("search query = %v, want artist and track quoted with the quote marks dropped", got)
	}

	lyrics, err := source.Lookup(t.Context(), id)
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	if !strings.HasPrefix(lyrics.Plain, "Hello, it's me") || lyrics.Copyright != "Universal" {
		t.Errorf("plain and copyright = %q, %q", lyrics.Plain, lyrics.Copyright)
	}
	if len(lyrics.Writers) != 2 || lyrics.Writers[0] != "Adele Laurie Blue Adkins" {
		t.Errorf("writers = %v, want the two names split on the comma", lyrics.Writers)
	}
	want := core.SyncedLine{Timecode: "[00:12.34]", Line: "Hello, it's me", Milliseconds: 12340, Duration: 2000}
	if len(lyrics.SyncedLines) != 2 || lyrics.SyncedLines[0] != want {
		t.Errorf("synced lines = %+v, want two with the blank one dropped, first %+v", lyrics.SyncedLines, want)
	}
}

func TestLyricsSource_ATrackSearchWithNoHitIsNoTrack(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()
	client, _ := clientFor(t, server)

	id, err := newSource(t, client).ResolveTrackID(t.Context(), "Nobody", "Nothing")

	if err != nil || id != "" {
		t.Errorf("ResolveTrackID = (%q, %v), want no track and no error", id, err)
	}
}

func TestLyricsSource_ADeezerErrorOnTheSearchIsAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"error":{"type":"Exception","message":"Quota limit exceeded","code":4}}`))
	}))
	defer server.Close()
	client, _ := clientFor(t, server)

	if _, err := newSource(t, client).ResolveTrackID(t.Context(), "Adele", "Hello"); err == nil {
		t.Error("ResolveTrackID took a quota error as no track, want an error")
	}
}

func TestLyricsSource_MarksTheLyricsPostRetrySafe(t *testing.T) {
	var jwtHits, pipeHits int32
	var lastQuery atomic.Value
	server := deezerServer(&jwtHits, &pipeHits, &lastQuery)
	defer server.Close()
	client, rt := clientFor(t, server)

	if _, err := newSource(t, client).Lookup(t.Context(), "3135556"); err != nil {
		t.Fatalf("Lookup: %v", err)
	}

	if rt.posts != 1 || rt.marked != 1 {
		t.Errorf("posts %d, marked retry-safe %d, want 1 and 1", rt.posts, rt.marked)
	}
}

func TestLyricsSource_TheAnonymousTokenIsFetchedOnceAcrossLookups(t *testing.T) {
	var jwtHits, pipeHits int32
	var lastQuery atomic.Value
	server := deezerServer(&jwtHits, &pipeHits, &lastQuery)
	defer server.Close()
	client, _ := clientFor(t, server)
	source := newSource(t, client)

	for range 3 {
		if _, err := source.Lookup(t.Context(), "3135556"); err != nil {
			t.Fatalf("Lookup: %v", err)
		}
	}

	if jwtHits != 1 || pipeHits != 3 {
		t.Errorf("token fetches %d, lyrics calls %d, want 1 and 3", jwtHits, pipeHits)
	}
}

func TestLyricsSource_ARefusedTokenIsFetchedAgainOnce(t *testing.T) {
	tokens := []string{"stale-jwt", "fresh-jwt"}
	var tokenIdx, pipeHits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login/anonymous":
			i := atomic.AddInt32(&tokenIdx, 1) - 1
			_, _ = w.Write([]byte(`{"jwt":"` + tokens[i] + `"}`))
		case "/api":
			atomic.AddInt32(&pipeHits, 1)
			if r.Header.Get("Authorization") != "Bearer fresh-jwt" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"data":{"track":{"id":"1","lyrics":{"text":"ok","writers":"","synchronizedLines":[]}}}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	client, _ := clientFor(t, server)

	lyrics, err := newSource(t, client).Lookup(t.Context(), "1")

	if err != nil || lyrics.Plain != "ok" {
		t.Fatalf("Lookup = (%+v, %v), want the lyrics after one fresh token", lyrics, err)
	}
	if pipeHits != 2 {
		t.Errorf("lyrics calls = %d, want 2 (refused, then retried)", pipeHits)
	}
}

func TestLyricsSource_NoLyricsIsEmptyNotAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login/anonymous":
			_, _ = w.Write([]byte(`{"jwt":"anon-test-jwt"}`))
		default:
			_, _ = w.Write([]byte(`{"data":{"track":{"id":"1","lyrics":null}},"errors":[{"message":"LyricsNotFoundError"}]}`))
		}
	}))
	defer server.Close()
	client, _ := clientFor(t, server)

	lyrics, err := newSource(t, client).Lookup(t.Context(), "1")

	if err != nil || !lyrics.IsZero() {
		t.Errorf("Lookup = (%+v, %v), want empty lyrics and no error", lyrics, err)
	}
}

func TestLyricsSource_APipeAnswerThatIsNotOKIsAnError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login/anonymous" {
			_, _ = w.Write([]byte(`{"jwt":"anon-test-jwt"}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	client, _ := clientFor(t, server)

	_, err := newSource(t, client).Lookup(t.Context(), "3135556")

	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("err = %v, want the 500 named, so the reader answers degraded and does not cache", err)
	}
}

func TestParseSynchronizedLyrics_ATimedLineWithNoTextIsKeptAsAPause(t *testing.T) {
	body := `{"data":{"track":{"lyrics":{"text":"Hello","synchronizedLines":[{"lrcTimestamp":"[00:30.00]","line":"","milliseconds":30000,"duration":4000}]}}}}`

	lyrics, err := deezer.ParseSynchronizedLyrics([]byte(body))

	want := core.SyncedLine{Timecode: "[00:30.00]", Milliseconds: 30000, Duration: 4000}
	if err != nil || len(lyrics.SyncedLines) != 1 || lyrics.SyncedLines[0] != want {
		t.Errorf("synced lines = %+v, %v; want the timed pause %+v", lyrics.SyncedLines, err, want)
	}
}

func TestLyricsSource_ATokenBodyPastOneMebibyteIsRefused(t *testing.T) {
	oversized := `{"jwt":"` + strings.Repeat("x", 1<<20+1024) + `"}`
	var pipeHits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login/anonymous":
			_, _ = w.Write([]byte(oversized))
		default:
			atomic.AddInt32(&pipeHits, 1)
			_, _ = w.Write([]byte(`{"data":{"track":{"id":"1","lyrics":{"text":"ok"}}}}`))
		}
	}))
	defer server.Close()
	client, _ := clientFor(t, server)

	if _, err := newSource(t, client).Lookup(t.Context(), "1"); err == nil {
		t.Error("Lookup took a token off an oversized body, want an error")
	}
	if pipeHits != 0 {
		t.Errorf("lyrics calls = %d, want none without a token", pipeHits)
	}
}

func TestLyricsSource_ABlankTrackIDIsEmpty(t *testing.T) {
	lyrics, err := newSource(t, &http.Client{}).Lookup(t.Context(), " ")

	if err != nil || !lyrics.IsZero() {
		t.Errorf("Lookup(blank) = (%+v, %v), want empty and no error", lyrics, err)
	}
}

func TestNewLyricsSource_RefusesAMissingClientOrClock(t *testing.T) {
	if _, err := deezer.NewLyricsSource(nil, clock.Now); !errors.Is(err, core.ErrCollaboratorRequired) {
		t.Errorf("no client = %v, want ErrCollaboratorRequired", err)
	}
	if _, err := deezer.NewLyricsSource(&http.Client{}, nil); !errors.Is(err, core.ErrCollaboratorRequired) {
		t.Errorf("no clock = %v, want ErrCollaboratorRequired", err)
	}
}
