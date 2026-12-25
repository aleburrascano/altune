package ytmusic_test

import (
	"altune/api/search/internal/adapters/ytmusic"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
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

const (
	albumSearchFixture = "ytmusic_album_search_without_warning.json"
	albumSearchParams  = "EgWKAQIYAWoMEA4QChADEAQQCRAF"
	emptyAlbumSearch   = `{"contents":{"tabbedSearchResultsRenderer":{"tabs":[{"tabRenderer":{"content":{"sectionListRenderer":{"contents":[]}}}}]}}}`
	offsetLinked       = `{"text":"Offset","navigationEndpoint":{"browseEndpoint":{"browseId":"UCHnnN7-fplQL9W8G_pTkSxg","browseEndpointContextSupportedConfigs":{"browseEndpointContextMusicConfig":{"pageType":"MUSIC_PAGE_TYPE_ARTIST"}}}}}`
)

type albumSearchServer struct {
	mu     sync.Mutex
	bodies []map[string]any
}

func (s *albumSearchServer) seen() []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.bodies)
}

func albumSearchFixtureText(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", albumSearchFixture))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func storeAlbumsAnswering(t *testing.T, status int, answer string) (*ytmusic.StoreAlbums, *albumSearchServer) {
	t.Helper()
	seen := &albumSearchServer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		seen.mu.Lock()
		seen.bodies = append(seen.bodies, body)
		seen.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		if status != 0 {
			w.WriteHeader(status)
		}
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	albums, err := ytmusic.NewStoreAlbums(contracttest.NewClient(srv.URL))
	if err != nil {
		t.Fatalf("NewStoreAlbums: %v", err)
	}
	return albums, seen
}

func TestNewStoreAlbums_RefusesAMissingClient(t *testing.T) {
	if _, err := ytmusic.NewStoreAlbums(nil); !errors.Is(err, ytmusic.ErrStoreAlbumsClientRequired) {
		t.Errorf("err = %v, want a client required", err)
	}
}

func TestStoreAlbums_AFailedSearchIsAskedOnceWithTheClientItIsGiven(t *testing.T) {
	albums, seen := storeAlbumsAnswering(t, http.StatusServiceUnavailable, "")

	_, err := albums.FindAlbums(t.Context(), "Without Warning 21 Savage")

	if err == nil || len(seen.seen()) != 1 {
		t.Errorf("FindAlbums = %v after %d requests, want an error after one request", err, len(seen.seen()))
	}
}

func TestStoreAlbums_KeepsTheAlbumFinderContract(t *testing.T) {
	contracttest.AlbumFinderContract(t, func(t *testing.T) ports.AlbumFinder {
		albums, _ := storeAlbumsAnswering(t, 0, emptyAlbumSearch)
		return albums
	})
}

func TestStoreAlbums_SearchesWithTheAlbumFilter(t *testing.T) {
	albums, seen := storeAlbumsAnswering(t, 0, emptyAlbumSearch)

	if _, err := albums.FindAlbums(t.Context(), "Without Warning 21 Savage"); err != nil {
		t.Fatalf("FindAlbums: %v", err)
	}

	bodies := seen.seen()
	if len(bodies) != 1 || bodies[0]["query"] != "Without Warning 21 Savage" || bodies[0]["params"] != albumSearchParams {
		t.Errorf("requests = %v, want one album search for the query", bodies)
	}
}

func TestStoreAlbums_EachAlbumHoldsItsIDLinkTitleEveryArtistTypeYearLargestCoverAndBadge(t *testing.T) {
	albums, _ := storeAlbumsAnswering(t, 0, albumSearchFixtureText(t))

	got, err := albums.FindAlbums(t.Context(), "Without Warning 21 Savage")
	if err != nil || len(got) != 3 {
		t.Fatalf("FindAlbums = %+v, %v; want three albums", got, err)
	}

	first := got[0]
	if first.ID.ExternalID() != "MPREb_tL52sjnpJ76" || first.URL != "https://music.youtube.com/browse/MPREb_tL52sjnpJ76" || first.Title != "Without Warning" ||
		!slices.Equal(first.Artists, []string{"21 Savage", "Offset", "Metro Boomin"}) || first.Release != core.RecordTypeAlbum || first.Year != 2017 || !first.Explicit ||
		!strings.Contains(first.Image, "=w544-h544") {
		t.Errorf("first = %+v, want Without Warning by 21 Savage, Offset and Metro Boomin, an explicit album of 2017 with the 544 cover", first)
	}
	if ep := got[2]; ep.Release != core.RecordTypeEP || ep.Year != 2021 || !slices.Equal(ep.Artists, []string{"21 Savage"}) {
		t.Errorf("third = %+v, want an EP of 2021 by 21 Savage", ep)
	}
}

func TestStoreAlbums_ANameTheBylineDoesNotLinkIsStillAnArtist(t *testing.T) {
	albums, _ := storeAlbumsAnswering(t, 0, strings.Replace(albumSearchFixtureText(t), offsetLinked, `{"text":"Offset"}`, 1))

	got, err := albums.FindAlbums(t.Context(), "Without Warning 21 Savage")

	if err != nil || len(got) == 0 || !slices.Equal(got[0].Artists, []string{"21 Savage", "Offset", "Metro Boomin"}) {
		t.Errorf("FindAlbums = %+v, %v; want Offset kept though not linked", got, err)
	}
}

func TestStoreAlbums_ARowWithNoYearKeepsItsLastArtist(t *testing.T) {
	albums, _ := storeAlbumsAnswering(t, 0, strings.Replace(albumSearchFixtureText(t), `,{"text":" • "},{"text":"2017"}`, "", 1))

	got, err := albums.FindAlbums(t.Context(), "Without Warning 21 Savage")

	if err != nil || len(got) == 0 || got[0].Year != 0 || !slices.Equal(got[0].Artists, []string{"21 Savage", "Offset", "Metro Boomin"}) {
		t.Errorf("FindAlbums = %+v, %v; want Without Warning with no year and all three artists", got, err)
	}
}

func TestStoreAlbums_ARowWhoseIDIsNotAnAlbumIsLeftOut(t *testing.T) {
	albums, _ := storeAlbumsAnswering(t, 0, strings.Replace(albumSearchFixtureText(t), "MPREb_F7XpUm7FW8F", "VLPLsavage", 1))

	got, err := albums.FindAlbums(t.Context(), "Without Warning 21 Savage")

	titles := make([]string, len(got))
	for i, h := range got {
		titles[i] = h.Title
	}
	if want := []string{"Without Warning", "Spiral: From The Book of Saw Soundtrack"}; err != nil || !slices.Equal(titles, want) {
		t.Errorf("FindAlbums = %v, %v; want %v", titles, err, want)
	}
}

func TestStoreAlbums_AServerErrorIsAnErrorNotNoAlbum(t *testing.T) {
	albums, _ := storeAlbumsAnswering(t, http.StatusBadGateway, "")

	if got, err := albums.FindAlbums(t.Context(), "Without Warning 21 Savage"); err == nil {
		t.Errorf("FindAlbums = %+v, want an error", got)
	}
}

func TestStoreAlbums_APageWithoutSearchResultsIsAnErrorNotNoAlbum(t *testing.T) {
	albums, _ := storeAlbumsAnswering(t, 0, `{"contents":{}}`)

	if got, err := albums.FindAlbums(t.Context(), "Without Warning 21 Savage"); err == nil {
		t.Errorf("FindAlbums = %+v, want an error", got)
	}
}

var _ ports.AlbumFinder = (*ytmusic.StoreAlbums)(nil)
