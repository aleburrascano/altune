package shell_test

import (
	"altune/api/playback/internal/adapters/memory"
	"altune/api/playback/internal/core"
	"altune/api/playback/internal/shell"
	"errors"
	"testing"
)

var errDeezerDown = errors.New("deezer answered 503")

func nasQuery(t *testing.T) core.LyricsQuery {
	t.Helper()
	q, err := core.NewLyricsQuery("N.Y. State of Mind", "Nas")
	if err != nil {
		t.Fatalf("NewLyricsQuery: %v", err)
	}
	return q
}

func nasLyrics() core.Lyrics {
	l := core.EmptyLyrics()
	l.Plain = "I never sleep"
	l.SyncedLines = []core.SyncedLine{{Timecode: "[00:12.30]", Line: "I never sleep", Milliseconds: 12300, Duration: 2100}}
	l.Writers = []string{"Nasir Jones"}
	l.Copyright = "© 1994 Columbia"
	return l
}

func newReader(t *testing.T, source *memory.LyricsSource, cache *memory.LyricsCache) *shell.LyricsReader {
	t.Helper()
	r, err := shell.NewLyricsReader(source, cache, &memory.LyricsCacheCounts{})
	if err != nil {
		t.Fatalf("NewLyricsReader: %v", err)
	}
	return r
}

func TestLyricsReader_FoundLyricsAreAnsweredAndCachedUnderTheTrackKey(t *testing.T) {
	source := &memory.LyricsSource{TrackID: "t-1", Lyrics: nasLyrics()}
	cache := memory.NewLyricsCache()
	r := newReader(t, source, cache)

	first := r.Read(t.Context(), nasQuery(t))
	second := r.Read(t.Context(), nasQuery(t))

	if first.Degraded || first.Lyrics.Plain != "I never sleep" || len(first.Lyrics.SyncedLines) != 1 {
		t.Errorf("first read = %+v, want the found lyrics, not degraded", first)
	}
	if second.Lyrics.Plain != "I never sleep" {
		t.Errorf("second read = %+v, want the cached lyrics", second)
	}
	if source.Calls() != 2 {
		t.Errorf("source calls = %d, want 2 (resolve and look up once, then the cache)", source.Calls())
	}
	if keys := cache.Keys(); len(keys) != 1 || keys[0] != nasQuery(t).CacheKey() {
		t.Errorf("cache keys = %q, want only %q", keys, nasQuery(t).CacheKey())
	}
}

func TestLyricsReader_AnUnresolvedTrackIsEmptyAndCachedAsNone(t *testing.T) {
	source := &memory.LyricsSource{}
	r := newReader(t, source, memory.NewLyricsCache())

	first := r.Read(t.Context(), nasQuery(t))
	_ = r.Read(t.Context(), nasQuery(t))

	if first.Degraded || !first.Lyrics.IsZero() || first.Lyrics.SyncedLines == nil || first.Lyrics.Writers == nil {
		t.Errorf("read = %#v, want empty lyrics with empty lists, not degraded", first)
	}
	if source.Calls() != 1 {
		t.Errorf("source calls = %d, want 1: the miss is remembered", source.Calls())
	}
}

func TestLyricsReader_ATrackWithNoLyricsIsCachedAsNone(t *testing.T) {
	source := &memory.LyricsSource{TrackID: "t-1", Lyrics: core.EmptyLyrics()}
	r := newReader(t, source, memory.NewLyricsCache())

	_ = r.Read(t.Context(), nasQuery(t))
	second := r.Read(t.Context(), nasQuery(t))

	if second.Degraded || !second.Lyrics.IsZero() {
		t.Errorf("read = %+v, want empty and not degraded", second)
	}
	if source.Calls() != 2 {
		t.Errorf("source calls = %d, want 2: resolve and look up once", source.Calls())
	}
}

func TestLyricsReader_AFailedSourceIsDegradedAndNotRemembered(t *testing.T) {
	for name, source := range map[string]*memory.LyricsSource{
		"resolve": {ResolveErr: errDeezerDown},
		"lookup":  {TrackID: "t-1", LookupErr: errDeezerDown},
	} {
		t.Run(name, func(t *testing.T) {
			cache := memory.NewLyricsCache()
			r := newReader(t, source, cache)

			answer := r.Read(t.Context(), nasQuery(t))
			calls := source.Calls()
			_ = r.Read(t.Context(), nasQuery(t))

			if !answer.Degraded || !answer.Lyrics.IsZero() || answer.Lyrics.SyncedLines == nil {
				t.Errorf("read = %#v, want empty lyrics marked degraded", answer)
			}
			if source.Calls() != 2*calls || len(cache.Keys()) != 0 {
				t.Errorf("source calls %d after two reads, cache %q: a failure must be asked again, never cached", source.Calls(), cache.Keys())
			}
		})
	}
}

func TestLyricsReader_ABrokenCacheStillAnswersFromTheSource(t *testing.T) {
	cache := memory.NewLyricsCache()
	cache.Err = errors.New("redis refused")
	r := newReader(t, &memory.LyricsSource{TrackID: "t-1", Lyrics: nasLyrics()}, cache)

	answer := r.Read(t.Context(), nasQuery(t))

	if answer.Degraded || answer.Lyrics.Plain != "I never sleep" {
		t.Errorf("read = %+v, want the source's lyrics when the cache fails", answer)
	}
}

func TestLyricsReader_ACachedAnswerCountsAHitAndAFetchedOneAMiss(t *testing.T) {
	source := &memory.LyricsSource{TrackID: "t-1", Lyrics: nasLyrics()}
	counts := &memory.LyricsCacheCounts{}
	r, err := shell.NewLyricsReader(source, memory.NewLyricsCache(), counts)
	if err != nil {
		t.Fatalf("NewLyricsReader: %v", err)
	}

	r.Read(t.Context(), nasQuery(t))
	r.Read(t.Context(), nasQuery(t))
	r.Read(t.Context(), nasQuery(t))

	if counts.Misses() != 1 || counts.Hits() != 2 {
		t.Errorf("cache misses %d and hits %d, want 1 miss for the first read and 2 hits after", counts.Misses(), counts.Hits())
	}
}

func TestLyricsReader_ACachedNoneCountsAHit(t *testing.T) {
	counts := &memory.LyricsCacheCounts{}
	r, err := shell.NewLyricsReader(&memory.LyricsSource{}, memory.NewLyricsCache(), counts)
	if err != nil {
		t.Fatalf("NewLyricsReader: %v", err)
	}

	r.Read(t.Context(), nasQuery(t))
	r.Read(t.Context(), nasQuery(t))

	if counts.Misses() != 1 || counts.Hits() != 1 {
		t.Errorf("cache misses %d and hits %d, want 1 miss, then 1 hit on the remembered none", counts.Misses(), counts.Hits())
	}
}

func TestNewLyricsReader_RefusesAMissingSourceOrCache(t *testing.T) {
	counts := &memory.LyricsCacheCounts{}
	if _, err := shell.NewLyricsReader(nil, memory.NewLyricsCache(), counts); !errors.Is(err, core.ErrCollaboratorRequired) {
		t.Errorf("no source = %v, want ErrCollaboratorRequired", err)
	}
	if _, err := shell.NewLyricsReader(&memory.LyricsSource{}, nil, counts); !errors.Is(err, core.ErrCollaboratorRequired) {
		t.Errorf("no cache = %v, want ErrCollaboratorRequired", err)
	}
	if _, err := shell.NewLyricsReader(&memory.LyricsSource{}, memory.NewLyricsCache(), nil); !errors.Is(err, core.ErrCollaboratorRequired) {
		t.Errorf("no cache metrics = %v, want ErrCollaboratorRequired", err)
	}
}
