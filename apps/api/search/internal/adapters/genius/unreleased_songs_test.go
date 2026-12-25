package genius_test

import (
	"altune/api/search/internal/adapters/genius"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/core/unreleased"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const cartiID unreleased.GeniusArtistID = 289976

var geniusNow = time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)

func fixedClock() time.Time { return geniusNow }

func geniusServer(t *testing.T, routes map[string]string) (*genius.UnreleasedSongs, *atomic.Int32) {
	t.Helper()
	calls := &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("Authorization = %q, want the bearer token", r.Header.Get("Authorization"))
		}
		body, ok := routes[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Ratelimit-Limit", "10000")
		w.Header().Set("X-Ratelimit-Remaining", "6905")
		w.Header().Set("X-Ratelimit-Reset", "23263")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	songs, err := genius.NewUnreleasedSongs(contracttest.NewClient(server.URL), "test-token", fixedClock)
	if err != nil {
		t.Fatalf("NewUnreleasedSongs: %v", err)
	}
	return songs, calls
}

func fixture(t *testing.T, name string) string {
	t.Helper()
	body, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestNewUnreleasedSongs_RefusesAMissingClientOrToken(t *testing.T) {
	_, noClient := genius.NewUnreleasedSongs(nil, "token", fixedClock)
	_, noToken := genius.NewUnreleasedSongs(contracttest.NewClient("http://127.0.0.1"), "", fixedClock)
	_, noClock := genius.NewUnreleasedSongs(contracttest.NewClient("http://127.0.0.1"), "token", nil)

	if !errors.Is(noClient, genius.ErrUnreleasedClientRequired) || !errors.Is(noToken, genius.ErrUnreleasedTokenRequired) || !errors.Is(noClock, genius.ErrUnreleasedClockRequired) {
		t.Errorf("errors = %v, %v, %v; want a client, a token and a clock required", noClient, noToken, noClock)
	}
}

func TestUnreleasedSongs_FindArtistTakesTheHitWhoseArtistURLIsThePage(t *testing.T) {
	songs, _ := geniusServer(t, map[string]string{"/search": fixture(t, "search_playboi_carti.json")})

	id, found, err := songs.FindArtist(t.Context(), "Playboi Carti", "playboi-carti")
	if err != nil || !found || id != cartiID {
		t.Errorf("FindArtist = %d found %v, %v; want %d by its page, case ignored", id, found, err, cartiID)
	}
	if _, found, err := songs.FindArtist(t.Context(), "Playboi Carti", "Playboi-carti-and-friends"); err != nil || found {
		t.Errorf("another page: found %v, %v; want no artist, never a name guess", found, err)
	}
}

func TestUnreleasedSongs_ArtistSongsReadsTheLeadTheCreditsTheDateAndTheCover(t *testing.T) {
	songs, calls := geniusServer(t, map[string]string{"/artists/289976/songs": fixture(t, "songs_playboi_carti.json")})

	got, err := songs.ArtistSongs(t.Context(), cartiID)
	if err != nil {
		t.Fatalf("ArtistSongs: %v", err)
	}

	if calls.Load() != 1 || len(got) != 5 {
		t.Fatalf("calls = %d, songs = %d; want one page of five songs", calls.Load(), len(got))
	}
	magnolia := got[2].Song
	if magnolia.Genius != 3029830 || magnolia.Title != "Magnolia" || magnolia.GeniusURL != "https://genius.com/Playboi-carti-magnolia-lyrics" ||
		magnolia.Released != (unreleased.Date{Year: 2017, Month: 4, Day: 14}) || got[2].Lead != cartiID ||
		magnolia.CoverURL != "https://images.genius.com/cbe7d40e5f814ff27f232fe7ed3b2120.1000x1000x1.png" {
		t.Errorf("Magnolia = %+v", got[2])
	}
	if carnival := got[1]; carnival.Lead != 3688827 || !slices.Contains(carnival.Featured, cartiID) {
		t.Errorf("CARNIVAL = lead %d featured %v, want Carti featured", carnival.Lead, carnival.Featured)
	}
	if timeless := got[3]; timeless.Lead != 2358 || !slices.Contains(timeless.Featured, cartiID) {
		t.Errorf("Timeless = lead %d featured %v, want a second primary artist credited", timeless.Lead, timeless.Featured)
	}
	if notReal := got[4].Song; notReal.Released != (unreleased.Date{}) || notReal.CoverURL != "" {
		t.Errorf("Not Real = %+v, want no date and no cover: its art is the artist's picture", notReal)
	}
}

func TestUnreleasedSongs_ArtistSongsSkipsASongWithNoTitleAndAPlaceholderCover(t *testing.T) {
	page := `{"response":{"next_page":null,"songs":[
		{"id":1,"title":"","url":"https://genius.com/untitled-lyrics","primary_artist":{"id":289976}},
		{"id":2,"title":"Sky","url":"https://genius.com/Playboi-carti-sky-lyrics",
		 "song_art_image_url":"https://assets.genius.com/images/default_cover_image.png",
		 "header_image_url":"https://images.genius.com/sky.1000x1000x1.png","primary_artist":{"id":289976}}]}}`
	songs, _ := geniusServer(t, map[string]string{"/artists/289976/songs": page})

	got, err := songs.ArtistSongs(t.Context(), cartiID)

	if err != nil || len(got) != 1 || got[0].Song.Title != "Sky" || got[0].Song.CoverURL != "https://images.genius.com/sky.1000x1000x1.png" {
		t.Errorf("ArtistSongs = %+v, %v; want only Sky, with its header art in place of the placeholder", got, err)
	}
}

func TestUnreleasedSongs_ArtistSongsStopsAfterTenPages(t *testing.T) {
	endless := strings.Replace(fixture(t, "songs_playboi_carti.json"), `"next_page": null`, `"next_page": 2`, 1)
	songs, calls := geniusServer(t, map[string]string{"/artists/289976/songs": endless})

	got, err := songs.ArtistSongs(t.Context(), cartiID)

	if err != nil || calls.Load() != 10 || len(got) != 50 {
		t.Errorf("ArtistSongs = %d songs in %d calls, %v; want ten pages", len(got), calls.Load(), err)
	}
}

func TestUnreleasedSongs_SongDetailSaysReleasedByAnAppleIDOrASpotifyLinkAndKeepsTheAudio(t *testing.T) {
	songs, _ := geniusServer(t, map[string]string{
		"/songs/1": `{"response":{"song":{"album":{"name":"Whole Lotta Red","cover_art_url":"https://images.genius.com/wlr.jpg"},"media":[{"provider":"youtube","url":"https://youtu.be/dQw4w9WgXcQ"}]}}}`,
		"/songs/2": `{"response":{"song":{"album":null,"apple_music_id":"1440","media":[]}}}`,
		"/songs/3": `{"response":{"song":{"media":[{"provider":"spotify","url":"https://open.spotify.com/track/1"}]}}}`,
	})

	first, err := songs.SongDetail(t.Context(), 1)
	if err != nil {
		t.Fatalf("SongDetail: %v", err)
	}
	if first.Released || first.Album != "Whole Lotta Red" || first.AlbumCover != "https://images.genius.com/wlr.jpg" || !first.HasMedia ||
		len(first.AudioLinks) != 1 || first.AudioLinks[0].Provider != core.AudioProviderYouTube {
		t.Errorf("detail 1 = %+v, want the album, its cover and the YouTube link", first)
	}
	for _, id := range []core.GeniusID{2, 3} {
		if d, err := songs.SongDetail(t.Context(), id); err != nil || !d.Released {
			t.Errorf("detail %d = %+v, %v; want released", id, d, err)
		}
	}
}

func TestUnreleasedSongs_BudgetIsReadFromTheLastAnswersRateHeaders(t *testing.T) {
	songs, _ := geniusServer(t, map[string]string{"/songs/1": `{"response":{"song":{}}}`})
	if songs.Budget().Known {
		t.Error("before any call: the budget is known, want unknown")
	}

	if _, err := songs.SongDetail(t.Context(), 1); err != nil {
		t.Fatalf("SongDetail: %v", err)
	}

	if b := songs.Budget(); b != (unreleased.Budget{Remaining: 6905, ResetAt: geniusNow.Add(23263 * time.Second), Known: true}) {
		t.Errorf("budget = %+v, want 6905 left until 23263 s after the answer", b)
	}
}

func TestUnreleasedSongs_TheResetIsTheClockTimeOfTheAnswerPlusItsCountdown(t *testing.T) {
	now := geniusNow
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Ratelimit-Remaining", "120")
		w.Header().Set("X-Ratelimit-Reset", "600")
		_, _ = w.Write([]byte(`{"response":{"song":{}}}`))
	}))
	t.Cleanup(server.Close)
	songs, err := genius.NewUnreleasedSongs(contracttest.NewClient(server.URL), "test-token", func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	if _, err := songs.SongDetail(t.Context(), 1); err != nil {
		t.Fatalf("SongDetail: %v", err)
	}
	resetAt := geniusNow.Add(10 * time.Minute)

	now = geniusNow.Add(4 * time.Minute)
	if until, paused := unreleased.PauseOf(songs.Budget(), now); !paused || !until.Equal(resetAt) {
		t.Errorf("four minutes on: PauseOf = %v, %v; want paused until %v, ten minutes after the answer", until, paused, resetAt)
	}
	now = resetAt
	if _, paused := unreleased.PauseOf(songs.Budget(), now); paused {
		t.Error("at the reset: want no pause, so the next call reads fresh headers")
	}
}

func TestUnreleasedSongs_ARateHeaderItCannotReadLeavesTheBudgetUnknown(t *testing.T) {
	for name, reset := range map[string]string{"no number": "soon", "below zero": "-5"} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Ratelimit-Remaining", "120")
			w.Header().Set("X-Ratelimit-Reset", reset)
			_, _ = w.Write([]byte(`{"response":{"song":{}}}`))
		}))
		t.Cleanup(server.Close)
		songs, err := genius.NewUnreleasedSongs(contracttest.NewClient(server.URL), "test-token", fixedClock)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := songs.SongDetail(t.Context(), 1); err != nil {
			t.Fatalf("%s: SongDetail: %v", name, err)
		}

		if b := songs.Budget(); b.Known {
			t.Errorf("%s: budget = %+v, want unknown", name, b)
		}
	}
}

func TestUnreleasedSongs_ATooManyRequestsAnswerIsARefusalWithItsRetry(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(server.Close)
	songs, err := genius.NewUnreleasedSongs(contracttest.NewClient(server.URL), "test-token", fixedClock)
	if err != nil {
		t.Fatal(err)
	}

	_, err = songs.SongDetail(t.Context(), 1)

	var refused *store.RefusedError
	if !errors.As(err, &refused) || refused.RetryAfter != 2*time.Minute {
		t.Errorf("err = %v, want a refusal retried after two minutes", err)
	}
}
