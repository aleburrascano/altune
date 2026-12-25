package ytmusic_test

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/ytmusic"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core/store"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

const mapleSongsList = "VLOLAK5uy_mapleTopSongs"

type releasedServer struct {
	pageStatus  int
	albumStatus int
	endless     bool
	mu          sync.Mutex
	calls       []string
}

func (s *releasedServer) record(call string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, call)
}

func (s *releasedServer) count(prefix string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, c := range s.calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

func (s *releasedServer) titles(t *testing.T) *ytmusic.ReleasedTitles {
	t.Helper()
	read := func(name string) []byte {
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	write := func(w http.ResponseWriter, status int, body []byte) {
		w.Header().Set("Content-Type", "application/json")
		if status != 0 {
			w.WriteHeader(status)
		}
		_, _ = w.Write(body)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			BrowseID     string `json:"browseId"`
			Params       string `json:"params"`
			Continuation string `json:"continuation"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch {
		case body.Continuation == "mapleSongsMore":
			s.record("songs more")
			more := read("ytmusic_artist_songs_more.json")
			if s.endless {
				more = []byte(strings.Replace(string(more), `"continuationItems":[`, `"continuationItems":[{"continuationItemRenderer":{"continuationEndpoint":{"continuationCommand":{"token":"mapleSongsMore"}}}},`, 1))
			}
			write(w, 0, more)
		case body.BrowseID == mapleChannel:
			s.record("page")
			write(w, s.pageStatus, read("ytmusic_artist_page.json"))
		case body.BrowseID == "MPAD"+mapleChannel && body.Params == albumsParams:
			s.record("albums")
			write(w, 0, read("ytmusic_artist_albums.json"))
		case body.BrowseID == "MPAD"+mapleChannel && body.Params == singlesParams:
			s.record("singles")
			write(w, 0, read("ytmusic_artist_singles.json"))
		case body.BrowseID == mapleSongsList:
			s.record("songs")
			write(w, 0, read("ytmusic_artist_songs.json"))
		case strings.HasPrefix(body.BrowseID, "MPREb_mapleAlbum"):
			s.record("album " + body.BrowseID)
			write(w, s.albumStatus, read("ytmusic_album_page.json"))
		case strings.HasPrefix(body.BrowseID, "MPREb_mapleSingle"):
			s.record("ep " + body.BrowseID)
			write(w, 0, read("ytmusic_album_ep.json"))
		default:
			s.record("other")
			write(w, 0, read("ytmusic_artist_unknown.json"))
		}
	}))
	t.Cleanup(srv.Close)
	return ytmusic.NewReleasedTitles(&contracttest.RedirectTransport{TargetURL: srv.URL})
}

func TestReleasedTitles_NamesTheArtistAndEverySongOfItsListsAlbumsAndEPs(t *testing.T) {
	server := &releasedServer{}

	catalog, err := server.titles(t).Released(t.Context(), mapleChannelID(t))
	if err != nil {
		t.Fatalf("Released: %v", err)
	}

	if catalog.Name != "Maple Sails" {
		t.Errorf("name = %q, want the page's", catalog.Name)
	}
	for _, want := range []string{
		"Harbour Song 1", "Night Swim (feat. Guest Tide)", "Lighthouse Keeper", "Salt Air",
		"Tide Pool (feat. Guest Tide)", "Low Water", "Shore", "Gulls", "Single 01", "Single 12",
	} {
		if !slices.Contains(catalog.Titles, want) {
			t.Errorf("titles = %q, want %q", catalog.Titles, want)
		}
	}
	seen := map[string]int{}
	for _, title := range catalog.Titles {
		seen[title]++
	}
	if seen["Harbour Song 1"] != 1 {
		t.Errorf("titles = %q, want each title once", catalog.Titles)
	}
	for _, want := range []string{"Album 01", "Album 14", "Single 04"} {
		if !slices.Contains(catalog.Albums, want) {
			t.Errorf("albums = %q, want %q among the albums and EPs", catalog.Albums, want)
		}
	}
	if slices.Contains(catalog.Albums, "Single 01") || slices.Contains(catalog.Albums, "Live at the Pier") {
		t.Errorf("albums = %q, want no single and no live performance", catalog.Albums)
	}
}

func TestReleasedTitles_ReadsTheSongListToItsEndAndEachAlbumAndEPButNoSingle(t *testing.T) {
	server := &releasedServer{}

	if _, err := server.titles(t).Released(t.Context(), mapleChannelID(t)); err != nil {
		t.Fatalf("Released: %v", err)
	}

	if server.count("songs") != 2 || server.count("album ") != 14 || server.count("ep ") != 3 || server.count("other") != 0 {
		t.Errorf("calls = %v, want the song list and its continuation, 14 albums and 3 EPs", server.calls)
	}
}

func TestReleasedTitles_AFailedAlbumFailsTheWholeList(t *testing.T) {
	server := &releasedServer{albumStatus: http.StatusInternalServerError}

	if _, err := server.titles(t).Released(t.Context(), mapleChannelID(t)); err == nil {
		t.Error("err = nil, want a failure: a partial list would show released songs as unreleased")
	}
}

func TestReleasedTitles_ARefusedPageIsARefusal(t *testing.T) {
	server := &releasedServer{pageStatus: http.StatusTooManyRequests}

	_, err := server.titles(t).Released(t.Context(), mapleChannelID(t))

	var refused *store.RefusedError
	if !errors.As(err, &refused) {
		t.Errorf("err = %v, want a refusal", err)
	}
}

func TestReleasedTitles_ReadsTwentyContinuationsOfTheSongListAtMost(t *testing.T) {
	server := &releasedServer{endless: true}

	if _, err := server.titles(t).Released(t.Context(), mapleChannelID(t)); err != nil {
		t.Fatalf("Released: %v", err)
	}

	if more := server.count("songs more"); more != 20 {
		t.Errorf("continuations = %d, want 20", more)
	}
}

type noSpareCapacity struct{}

func (noSpareCapacity) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, outbound.ErrNoSpareCapacity
}

func TestReleasedTitles_ABusyLaneIsBusyNotAFailure(t *testing.T) {
	_, err := ytmusic.NewReleasedTitles(noSpareCapacity{}).Released(t.Context(), mapleChannelID(t))

	if !errors.Is(err, store.ErrBusy) {
		t.Errorf("err = %v, want busy, so the build is tried again with no try charged", err)
	}
}
