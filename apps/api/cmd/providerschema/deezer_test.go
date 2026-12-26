package main

import (
	"altune/api/shared/clock"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

type deezerCall struct {
	method string
	uri    string
	auth   string
	ctype  string
	body   string
}

type deezerFake struct {
	calls  []deezerCall
	logins atomic.Int32
	reply  string
	status int
}

func (f *deezerFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.calls = append(f.calls, deezerCall{r.Method, r.URL.RequestURI(), r.Header.Get("Authorization"), r.Header.Get("Content-Type"), string(body)})
	if r.URL.Path == "/login/anonymous" {
		f.logins.Add(1)
		_, _ = w.Write([]byte(`{"jwt":"anon-jwt","refresh_token":"r"}`))
		return
	}
	if f.status != 0 {
		w.WriteHeader(f.status)
	}
	_, _ = w.Write([]byte(f.reply))
}

func newDeezerFake(t *testing.T, reply string) (*deezerFake, liveSource) {
	t.Helper()
	fake := &deezerFake{reply: reply}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	urls := deezerURLs{auth: srv.URL + "/login/anonymous?jo=p&rto=c&i=c", pipe: srv.URL + "/api"}
	return fake, newDeezerSource(srv.Client(), urls, newIntervalGate(clock.Now, 0))
}

func TestDeezerFailsOnAnErrorStatus(t *testing.T) {
	fake, src := newDeezerFake(t, `{}`)
	fake.status = http.StatusServiceUnavailable
	if _, err := src.Resource(context.Background(), "lyrics", "1"); err == nil || !strings.Contains(err.Error(), "status 503") {
		t.Fatalf("lyrics: got %v", err)
	}
}

func TestDeezerLyricsPostsTheGraphQLQueryWithAnAnonymousToken(t *testing.T) {
	fake, src := newDeezerFake(t, `{"data":{"track":{"id":"7","lyrics":null}}}`)
	for _, id := range []string{"7", "8"} {
		if _, err := src.Resource(context.Background(), "lyrics", id); err != nil {
			t.Fatal(err)
		}
	}
	if got := fake.logins.Load(); got != 1 {
		t.Fatalf("logged in %d times, want once", got)
	}
	if login, want := fake.calls[0], (deezerCall{method: http.MethodGet, uri: "/login/anonymous?jo=p&rto=c&i=c"}); login != want {
		t.Fatalf("login %+v, want %+v", login, want)
	}
	checkLyricsPost(t, fake.calls[1], "7")
}

type lyricsPayload struct {
	OperationName string `json:"operationName"`
	Query         string `json:"query"`
	Variables     struct {
		TrackID string `json:"trackId"`
	} `json:"variables"`
}

func checkLyricsPost(t *testing.T, post deezerCall, trackID string) {
	t.Helper()
	var payload lyricsPayload
	if err := json.Unmarshal([]byte(post.body), &payload); err != nil {
		t.Fatal(err)
	}
	want := lyricsPayload{OperationName: "SynchronizedLyrics", Query: deezerLyricsQuery}
	want.Variables.TrackID = trackID
	if payload != want {
		t.Fatalf("payload %+v, want %+v", payload, want)
	}
	post.body = ""
	if wantCall := (deezerCall{http.MethodPost, "/api", "Bearer anon-jwt", "application/json", ""}); post != wantCall {
		t.Fatalf("post %+v, want %+v", post, wantCall)
	}
}

func TestDeezerAnonymousAuthReturnsTheLoginBody(t *testing.T) {
	_, src := newDeezerFake(t, `{}`)
	raw, err := src.Resource(context.Background(), "auth_anonymous", "anonymous")
	if err != nil || !strings.Contains(string(raw), `"jwt"`) {
		t.Fatalf("got %s, %v", raw, err)
	}
}

func TestDeezerLyricsFailsWhenTheLoginHasNoToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"jwt":" "}`))
	}))
	t.Cleanup(srv.Close)
	src := newDeezerSource(srv.Client(), deezerURLs{auth: srv.URL, pipe: srv.URL}, newIntervalGate(clock.Now, 0))
	if _, err := src.Resource(context.Background(), "lyrics", "7"); err == nil || !strings.Contains(err.Error(), "no jwt") {
		t.Fatalf("got %v", err)
	}
}
