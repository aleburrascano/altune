package deezer_test

import (
	"altune/api/playback/internal/adapters/deezer"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func jwtExpiringAt(at time.Time) string {
	claims := base64.RawURLEncoding.EncodeToString([]byte(`{"exp":` + strconv.FormatInt(at.Unix(), 10) + `}`))
	return "eyJhbGciOiJIUzI1NiJ9." + claims + ".c2ln"
}

func TestLyricsSource_ATokenIsFetchedAgainAMinuteBeforeItExpires(t *testing.T) {
	start := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	now := start
	token := jwtExpiringAt(start.Add(time.Hour))
	var tokenHits int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/login/anonymous" {
			atomic.AddInt32(&tokenHits, 1)
			_, _ = w.Write([]byte(`{"jwt":"` + token + `"}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"track":{"id":"1","lyrics":{"text":"ok"}}}}`))
	}))
	defer server.Close()
	client, _ := clientFor(t, server)
	source, err := deezer.NewLyricsSource(client, func() time.Time { return now })
	if err != nil {
		t.Fatalf("NewLyricsSource: %v", err)
	}

	lookup := func() {
		t.Helper()
		if _, err := source.Lookup(t.Context(), "1"); err != nil {
			t.Fatalf("Lookup: %v", err)
		}
	}
	lookup()
	now = start.Add(58 * time.Minute)
	lookup()
	if got := atomic.LoadInt32(&tokenHits); got != 1 {
		t.Fatalf("token fetches inside its life = %d, want 1", got)
	}
	now = start.Add(59 * time.Minute)
	lookup()

	if got := atomic.LoadInt32(&tokenHits); got != 2 {
		t.Errorf("token fetches once a minute is left = %d, want 2", got)
	}
}
