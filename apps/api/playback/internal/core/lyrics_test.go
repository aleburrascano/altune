package core_test

import (
	"altune/api/playback/internal/core"
	"altune/api/shared/music"
	"errors"
	"strings"
	"testing"
)

func TestNewLyricsQuery_ATitleIsRequired(t *testing.T) {
	for _, title := range []string{"", "   "} {
		_, err := core.NewLyricsQuery(title, "Nas")

		var refused *core.LyricsQueryError
		if !errors.As(err, &refused) {
			t.Errorf("NewLyricsQuery(%q) = %v, want a lyrics query error", title, err)
		}
	}
}

func TestNewLyricsQuery_ATitleOrArtistPastTwoHundredRunesIsRefused(t *testing.T) {
	long := strings.Repeat("é", 201)
	for name, build := range map[string]func() error{
		"title":  func() error { _, err := core.NewLyricsQuery(long, "Nas"); return err },
		"artist": func() error { _, err := core.NewLyricsQuery("Halftime", long); return err },
	} {
		var refused *core.LyricsQueryError
		if err := build(); !errors.As(err, &refused) {
			t.Errorf("a %s of 201 runes = %v, want a lyrics query error", name, err)
		}
	}
	if _, err := core.NewLyricsQuery(strings.Repeat("é", 200), strings.Repeat("é", 200)); err != nil {
		t.Errorf("a title and artist of 200 runes = %v, want accepted", err)
	}
}

func TestNewLyricsQuery_TrimsTheTitleAndArtist(t *testing.T) {
	q, err := core.NewLyricsQuery("  N.Y. State of Mind ", " Nas  ")
	if err != nil {
		t.Fatalf("NewLyricsQuery: %v", err)
	}

	if q.Title() != "N.Y. State of Mind" || q.Artist() != "Nas" {
		t.Errorf("query = (%q, %q), want the trimmed title and artist", q.Title(), q.Artist())
	}
}

func TestLyricsQuery_TheCacheKeyIsTheTrackKeySearchWrote(t *testing.T) {
	q, err := core.NewLyricsQuery("HUMBLE.", "Kendrick Lamar")
	if err != nil {
		t.Fatalf("NewLyricsQuery: %v", err)
	}

	if want := "track" + music.KeySeparator + music.MatchKey("Kendrick Lamar", "HUMBLE."); q.CacheKey() != want {
		t.Errorf("CacheKey = %q, want %q", q.CacheKey(), want)
	}
}

func TestEmptyLyrics_HasEmptyListsAndIsZero(t *testing.T) {
	l := core.EmptyLyrics()

	if l.SyncedLines == nil || l.Writers == nil || len(l.SyncedLines) != 0 || len(l.Writers) != 0 {
		t.Errorf("EmptyLyrics = %#v, want empty, non-nil lists", l)
	}
	if !l.IsZero() {
		t.Error("EmptyLyrics is not zero")
	}
}

func TestLyrics_IsZeroWhenItHasNoWordsToShow(t *testing.T) {
	cases := []struct {
		name string
		l    core.Lyrics
		want bool
	}{
		{"empty", core.EmptyLyrics(), true},
		{"plain only", core.Lyrics{Plain: "line one"}, false},
		{"synced only", core.Lyrics{SyncedLines: []core.SyncedLine{{Line: "line one"}}}, false},
		{"credits only", core.Lyrics{Writers: []string{"K. Duckworth"}, Copyright: "© 2017"}, true},
	}
	for _, c := range cases {
		if got := c.l.IsZero(); got != c.want {
			t.Errorf("%s: IsZero = %v, want %v", c.name, got, c.want)
		}
	}
}
