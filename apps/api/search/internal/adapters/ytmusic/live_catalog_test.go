package ytmusic_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/ytmusic"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/random"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func liveCatalog(t *testing.T, transport http.RoundTripper) *ytmusic.LiveCatalog {
	t.Helper()
	return liveCatalogLoggingTo(t, transport, io.Discard)
}

func liveCatalogLoggingTo(t *testing.T, transport http.RoundTripper, logs io.Writer) *ytmusic.LiveCatalog {
	t.Helper()
	catalog, err := ytmusic.NewLiveCatalog(transport, clock.Sleep, random.Real, slog.New(slog.NewTextHandler(logs, nil)))
	if err != nil {
		t.Fatalf("NewLiveCatalog: %v", err)
	}
	return catalog
}

func TestNewLiveCatalog_RefusesAMissingLogger(t *testing.T) {
	_, err := ytmusic.NewLiveCatalog(&contracttest.RedirectTransport{TargetURL: "http://127.0.0.1"}, clock.Sleep, random.Real, nil)

	if !errors.Is(err, ytmusic.ErrLiveCatalogLoggerRequired) {
		t.Errorf("NewLiveCatalog = %v, want a logger required", err)
	}
}

func askCatalog(t *testing.T, catalog *ytmusic.LiveCatalog, text string) (find.Answer, error) {
	t.Helper()
	query, err := find.NewQuery(text)
	if err != nil {
		t.Fatalf("NewQuery: %v", err)
	}
	return errtest.SurfaceValue(catalog.Search(t.Context(), query))
}

func sombrCatalog(t *testing.T) *ytmusic.LiveCatalog {
	t.Helper()
	srv := serveYTMFixture(t, "ytmusic_search_sombr.json")
	t.Cleanup(srv.Close)
	return liveCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL})
}

func itemWithID(answer find.Answer, id core.ProviderExternalID) (find.Item, bool) {
	for _, item := range answer.Items {
		if item.Source.ExternalID == id {
			return item, true
		}
	}
	return find.Item{}, false
}

func TestLiveCatalog_KeepsTheLiveCatalogContract(t *testing.T) {
	contracttest.LiveCatalogContract(t, func(t *testing.T) ports.LiveCatalog { return sombrCatalog(t) })
}

func TestMemoryLiveCatalog_KeepsTheLiveCatalogContract(t *testing.T) {
	contracttest.LiveCatalogContract(t, func(*testing.T) ports.LiveCatalog {
		return &memory.LiveCatalog{Items: []find.Item{{Kind: find.KindArtist, Title: "sombr", Source: core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "UCyI0V6RmULLsRxegMTCmkWQ"}}}}
	})
}

func TestLiveCatalog_MapsTheSongsVideosAlbumsAndArtistsOfAYouTubeMusicAnswer(t *testing.T) {
	answer, err := askCatalog(t, sombrCatalog(t), "sombr")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}

	counts := map[find.Kind]int{}
	for _, item := range answer.Items {
		counts[item.Kind]++
	}
	if counts[find.KindArtist] != 2 || counts[find.KindTrack] != 11 || counts[find.KindAlbum] != 3 {
		t.Errorf("kinds = %v, want 2 artists, 11 tracks (8 songs and 3 videos) and 3 albums; playlists, profiles and podcasts are left out", counts)
	}
	song, ok := itemWithID(answer, "c-8abSPAPOU")
	if !ok || song.Kind != find.KindTrack || song.Title != "back to friends" || len(song.Artists) != 1 || song.Artists[0] != "sombr" || song.Length.WholeSeconds() != 200 {
		t.Errorf("song c-8abSPAPOU = %+v, want back to friends by sombr, 200 s", song)
	}
	lp, ok := itemWithID(answer, "MPREb_DSMZfj7a1m6")
	if !ok || lp.Kind != find.KindAlbum || lp.Title != "in another life" || lp.Release != core.RecordTypeEP || lp.Year != 2023 {
		t.Errorf("album MPREb_DSMZfj7a1m6 = %+v, want the EP in another life of 2023", lp)
	}
	who, ok := itemWithID(answer, "UCyI0V6RmULLsRxegMTCmkWQ")
	if !ok || who.Kind != find.KindArtist || who.Title != "sombr" || who.Source.Provider != core.ProviderYouTube {
		t.Errorf("artist UCyI0V6RmULLsRxegMTCmkWQ = %+v, want sombr from YouTube", who)
	}
}

func TestLiveCatalog_ALengthWhereTheArtistShouldBeIsTheLengthNotAnArtist(t *testing.T) {
	byline := []any{ytmRun("Song"), ytmRun(" • "), ytmRun("3:02")}
	srv := servePage(t, ytmShelfPage(t, ytmPlayable("MUSIC_VIDEO_TYPE_ATV", "Halo", "v1", byline, nil)))

	answer, err := askCatalog(t, liveCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL}), "halo")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}

	if len(answer.Items) != 1 {
		t.Fatalf("items = %d, want 1", len(answer.Items))
	}
	got := answer.Items[0]
	if len(got.Artists) != 0 || got.Length.WholeSeconds() != 182 {
		t.Errorf("item = artists %v, length %d; want no artist and 182 s", got.Artists, got.Length.WholeSeconds())
	}
}

func TestLiveCatalog_ARefusedRequestIsASourceRefusedError(t *testing.T) {
	transport := &cannedRoundTripper{status: http.StatusTooManyRequests, body: `{"error":{"code":429}}`}

	_, err := askCatalog(t, liveCatalog(t, alreadyRetrying{transport}), "sombr")

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceRefused {
		t.Errorf("Search error = %v, want a SourceError for a refusal", err)
	}
}

func TestLiveCatalog_AServerErrorIsASourceFailedError(t *testing.T) {
	transport := &cannedRoundTripper{status: http.StatusInternalServerError, body: `{}`}

	_, err := askCatalog(t, liveCatalog(t, alreadyRetrying{transport}), "sombr")

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceFailed {
		t.Errorf("Search error = %v, want a SourceError for a failure", err)
	}
}

type deadlineTransport struct{}

func (deadlineTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, context.DeadlineExceeded
}

func (deadlineTransport) RetriesRequests() bool { return true }

func TestLiveCatalog_ARequestPastItsDeadlineIsASourceTimedOutError(t *testing.T) {
	_, err := askCatalog(t, liveCatalog(t, deadlineTransport{}), "sombr")

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceTimedOut {
		t.Errorf("Search error = %v, want a SourceError for a timeout", err)
	}
}

func TestLiveCatalog_AnAnswerOfAnotherShapeIsASourceFailedErrorNotAnEmptyAnswer(t *testing.T) {
	srv := servePage(t, []byte(`["not","an","object"]`))

	_, err := askCatalog(t, liveCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL}), "sombr")

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceFailed {
		t.Errorf("Search error = %v, want a SourceError for a failure", err)
	}
}

const ytmNoResultsPage = `{"contents":{"tabbedSearchResultsRenderer":{"tabs":[{"tabRenderer":{"content":{"sectionListRenderer":{"contents":[{"itemSectionRenderer":{"contents":[{"messageRenderer":{"text":{"runs":[{"text":"No results found"}]}}}]}}]}}}}]}}}`

func TestLiveCatalog_APageWithoutSearchResultsIsASourceFailedErrorNotAnEmptyAnswer(t *testing.T) {
	srv := servePage(t, []byte(`{"responseContext":{"visitorData":"x"}}`))

	_, err := askCatalog(t, liveCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL}), "sombr")

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceFailed {
		t.Errorf("Search error = %v, want a SourceError for a failure", err)
	}
}

func TestLiveCatalog_APageThatFoundNothingIsAnEmptyAnswer(t *testing.T) {
	srv := servePage(t, []byte(ytmNoResultsPage))

	answer, err := askCatalog(t, liveCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL}), "zzqx")

	if err != nil || len(answer.Items) != 0 || answer.Query.Text() != "zzqx" {
		t.Errorf("Search = %d items for %q, error %v; want an empty answer for zzqx and no error", len(answer.Items), answer.Query.Text(), err)
	}
}

func serveSearchAndQueue(t *testing.T, queueStatus int) *httptest.Server {
	t.Helper()
	page, err := os.ReadFile(filepath.Join("testdata", "ytmusic_search_sombr_lengths.json"))
	if err != nil {
		t.Fatal(err)
	}
	queue, err := os.ReadFile(filepath.Join("testdata", "ytmusic_queue_sombr_lengths.json"))
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/music/get_queue") {
			w.WriteHeader(queueStatus)
			_, _ = w.Write(queue)
			return
		}
		_, _ = w.Write(page)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestLiveCatalog_ASongOrVideoWithoutALengthInTheSearchGetsItFromYouTubesQueue(t *testing.T) {
	srv := serveSearchAndQueue(t, http.StatusOK)

	answer, err := askCatalog(t, liveCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL}), "sombr")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}

	for id, want := range map[core.ProviderExternalID]int{"E9onENVBmKY": 210, "Lylp6w7LpHc": 243, "gRJdHNIGTh4": 255, "eXw2R_CTlU8": 218} {
		item, ok := itemWithID(answer, id)
		if !ok || item.Length.WholeSeconds() != want {
			t.Errorf("item %s = %+v, want %d s long", id, item, want)
		}
	}
}

func TestLiveCatalog_WhenTheQueueFailsTheAnswerKeepsItsItemsWithoutTheirLengths(t *testing.T) {
	srv := serveSearchAndQueue(t, http.StatusNotFound)

	answer, err := askCatalog(t, liveCatalog(t, &contracttest.RedirectTransport{TargetURL: srv.URL}), "sombr")
	if err != nil {
		t.Fatalf("Search: %v, want the answer without the lengths", err)
	}

	homewrecker, ok := itemWithID(answer, "E9onENVBmKY")
	card, cardOK := itemWithID(answer, "eXw2R_CTlU8")
	if !ok || homewrecker.Length.Known() || !cardOK || card.Length.WholeSeconds() != 218 {
		t.Errorf("items = %+v and %+v, want Homewrecker without a length and the card song still 218 s", homewrecker, card)
	}
}

func TestLiveCatalog_WhenTheQueueFailsItSaysSoOnceInTheLogWithoutTheQuery(t *testing.T) {
	srv := serveSearchAndQueue(t, http.StatusNotFound)
	var logs bytes.Buffer

	_, err := askCatalog(t, liveCatalogLoggingTo(t, &contracttest.RedirectTransport{TargetURL: srv.URL}, &logs), "sombr")
	if err != nil {
		t.Fatalf("Search: %v, want the answer without the lengths", err)
	}

	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], "level=WARN") || !strings.Contains(lines[0], "msg=search.youtube.queue_lengths_failed") ||
		!strings.Contains(lines[0], "error=") || strings.Contains(lines[0], "sombr") {
		t.Errorf("logs = %q, want one WARN line naming the failed queue call and its error, without the query", logs.String())
	}
}

const (
	mapleChannel  = "UCmapleSailsChannel00001"
	albumsParams  = "ggMIegYIARoCAQI%3D"
	singlesParams = "ggMIegYIAhoCAQI%3D"
)

type artistServer struct {
	page          string
	albumsStatus  int
	singlesStatus int
	queueStatus   int
	pageStatus    int
	mu            sync.Mutex
	calls         []string
}

func (s *artistServer) record(call string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, call)
}

func (s *artistServer) serve(t *testing.T) *httptest.Server {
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
			BrowseID string `json:"browseId"`
			Params   string `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch {
		case strings.HasSuffix(r.URL.Path, "/music/get_queue"):
			s.record("queue")
			write(w, s.queueStatus, read("ytmusic_artist_queue.json"))
		case body.BrowseID == mapleChannel:
			s.record("page")
			write(w, s.pageStatus, read(cmp.Or(s.page, "ytmusic_artist_page.json")))
		case body.BrowseID == "MPAD"+mapleChannel && body.Params == albumsParams:
			s.record("albums")
			write(w, s.albumsStatus, read("ytmusic_artist_albums.json"))
		case body.BrowseID == "MPAD"+mapleChannel && body.Params == singlesParams:
			s.record("singles")
			write(w, s.singlesStatus, read("ytmusic_artist_singles.json"))
		default:
			s.record("other")
			write(w, 0, read("ytmusic_artist_unknown.json"))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (s *artistServer) catalog(t *testing.T, logs io.Writer) *ytmusic.LiveCatalog {
	t.Helper()
	return liveCatalogLoggingTo(t, &contracttest.RedirectTransport{TargetURL: s.serve(t).URL}, logs)
}

func mapleChannelID(t *testing.T) artist.Channel {
	t.Helper()
	channel, err := artist.NewChannel(mapleChannel)
	if err != nil {
		t.Fatalf("NewChannel: %v", err)
	}
	return channel
}

func askArtist(t *testing.T, catalog *ytmusic.LiveCatalog) artist.Page {
	t.Helper()
	page, err := catalog.ArtistPage(t.Context(), mapleChannelID(t))
	if err != nil {
		t.Fatalf("ArtistPage: %v", err)
	}
	return page
}

func itemTitles(items []find.Item) []string {
	out := make([]string, len(items))
	for i, item := range items {
		out[i] = item.Title
	}
	return out
}

func TestLiveCatalog_KeepsTheArtistCatalogContract(t *testing.T) {
	contracttest.ArtistCatalogContract(t, func(t *testing.T) ports.ArtistCatalog {
		return (&artistServer{}).catalog(t, io.Discard)
	})
}

func TestLiveCatalog_AnArtistPageGivesTheNameLargestPhotoWholeAboutTextAudienceAndViews(t *testing.T) {
	page := askArtist(t, (&artistServer{}).catalog(t, io.Discard))

	h := page.Header
	if h.Name != "Maple Sails" || h.Image != "https://lh3.googleusercontent.com/mapleHeader=w1080-h1080" || h.Audience != "1.77M monthly audience" || h.Views != 205716768 {
		t.Errorf("header = %+v, want Maple Sails, the 1080 photo, 1.77M monthly audience and 205,716,768 views", h)
	}
	wantAbout := "Maple Sails is a three-piece band from a harbour town.\n\nFrom Wikipedia (https://en.wikipedia.org/wiki/Maple_Sails) under Creative Commons " +
		"Attribution CC-BY-SA 3.0 (http://creativecommons.org/licenses/by-sa/3.0/legalcode)"
	if h.Description != wantAbout {
		t.Errorf("description = %q, want the About text whole with its attribution", h.Description)
	}
}

func TestLiveCatalog_AnArtistPageThatShowsSubscribersHasNoAudience(t *testing.T) {
	page := askArtist(t, (&artistServer{page: "ytmusic_artist_page_subscribers.json"}).catalog(t, io.Discard))

	if page.Header.Audience != "" || page.Header.Name != "Maple Sails" {
		t.Errorf("header = %+v, want Maple Sails with no audience", page.Header)
	}
}

func TestLiveCatalog_TopSongsHoldTheirArtistsAlbumExplicitFlagAndTheLengthsOfTheQueue(t *testing.T) {
	page := askArtist(t, (&artistServer{}).catalog(t, io.Discard))

	if len(page.TopSongs) != 5 {
		t.Fatalf("top songs = %v, want five", itemTitles(page.TopSongs))
	}
	first := page.TopSongs[0]
	if first.Title != "Harbour Song 1" || first.Source.ExternalID != "mapleSong01" || !slices.Equal(first.Artists, []string{"Maple Sails", "Guest Tide"}) ||
		first.Album != "Low Water" || first.Length.WholeSeconds() != 181 || first.Explicit || first.Kind != find.KindTrack {
		t.Errorf("first song = %+v, want Harbour Song 1 by Maple Sails and Guest Tide, on Low Water, 181 s, clean", first)
	}
	if !page.TopSongs[1].Explicit || page.TopSongs[4].Length.WholeSeconds() != 185 {
		t.Errorf("songs = %+v, want the second explicit and the fifth 185 s", page.TopSongs)
	}
}

func TestLiveCatalog_TheFullAlbumsAndSinglesListsReplaceTheFirstTen(t *testing.T) {
	page := askArtist(t, (&artistServer{}).catalog(t, io.Discard))

	if len(page.Albums.Items) != 14 || page.Albums.Partial || page.Albums.Items[13].Title != "Album 14" {
		t.Errorf("albums = %v, partial %v; want all 14", itemTitles(page.Albums.Items), page.Albums.Partial)
	}
	first := page.Albums.Items[0]
	if first.Year != 2024 || first.Release != core.RecordTypeAlbum || first.Source.ExternalID != "MPREb_mapleAlbum01" || !slices.Equal(first.Artists, []string{"Maple Sails"}) || first.Image == "" {
		t.Errorf("first album = %+v, want an album of 2024 by Maple Sails with its id and cover", first)
	}
	if len(page.Singles.Items) != 12 || page.Singles.Partial {
		t.Errorf("singles = %v, partial %v; want all 12", itemTitles(page.Singles.Items), page.Singles.Partial)
	}
	if ep, single := page.Singles.Items[3], page.Singles.Items[0]; ep.Release != core.RecordTypeEP || ep.Year != 2024 || single.Release != core.RecordTypeSingle || single.Year != 2025 {
		t.Errorf("singles = %+v and %+v, want Single 04 an EP of 2024 and Single 01 a single of 2025", ep, single)
	}
}

func TestLiveCatalog_AFullListThatFailsKeepsTheFirstTenOfThePageAndIsPartial(t *testing.T) {
	page := askArtist(t, (&artistServer{albumsStatus: http.StatusInternalServerError}).catalog(t, io.Discard))

	if len(page.Albums.Items) != 10 || !page.Albums.Partial {
		t.Fatalf("albums = %v, partial %v; want the first ten and partial", itemTitles(page.Albums.Items), page.Albums.Partial)
	}
	if first := page.Albums.Items[0]; first.Year != 2024 || first.Release != core.RecordTypeAlbum || !first.Explicit {
		t.Errorf("first album = %+v, want an explicit album of 2024", first)
	}
	if len(page.Singles.Items) != 12 || page.Singles.Partial {
		t.Errorf("singles = %d, partial %v; want the full list of 12", len(page.Singles.Items), page.Singles.Partial)
	}
}

func TestLiveCatalog_ASongLengthCallThatFailsLeavesTheSongsWithoutLengthsAndSaysSo(t *testing.T) {
	var logs bytes.Buffer

	page := askArtist(t, (&artistServer{queueStatus: http.StatusNotFound}).catalog(t, &logs))

	if len(page.TopSongs) != 5 || page.TopSongs[0].Length.Known() {
		t.Errorf("top songs = %+v, want five without lengths", page.TopSongs)
	}
	if !strings.Contains(logs.String(), "msg=search.youtube.queue_lengths_failed") || strings.Contains(logs.String(), mapleChannel) {
		t.Errorf("logs = %q, want the failed queue call without the channel", logs.String())
	}
}

func TestLiveCatalog_AnArtistPageMakesFourYouTubeCalls(t *testing.T) {
	server := &artistServer{}

	askArtist(t, server.catalog(t, io.Discard))

	calls := slices.Sorted(slices.Values(server.calls))
	if !slices.Equal(calls, []string{"albums", "page", "queue", "singles"}) {
		t.Errorf("calls = %v, want the page, both full lists and the queue, once each", server.calls)
	}
}

func TestLiveCatalog_FansAlsoLikeAreTheArtistsWithTheirChannels(t *testing.T) {
	page := askArtist(t, (&artistServer{}).catalog(t, io.Discard))

	if len(page.Fans) != 2 || page.Fans[0].Title != "Quiet Ferry" || page.Fans[0].Source.ExternalID != "UCquietFerryChannel00001" || page.Fans[0].Kind != find.KindArtist || page.Fans[0].Image == "" {
		t.Errorf("fans = %+v, want Quiet Ferry and Dune Lanterns with their channels and photos", page.Fans)
	}
}

func TestLiveCatalog_AnArtistPageLeavesOutVideosLivePerformancesAndPlaylists(t *testing.T) {
	page := askArtist(t, (&artistServer{}).catalog(t, io.Discard))

	for _, item := range slices.Concat(page.TopSongs, page.Albums.Items, page.Singles.Items, page.Fans) {
		switch item.Source.ExternalID {
		case "mapleVideo01", "MPREb_mapleLivePerf", "VLRDCLAK5uy_maple":
			t.Errorf("item %+v, want no video, live performance or playlist", item)
		}
	}
}

func TestLiveCatalog_AnArtistPageYouTubeRefusesIsTheSourceRefusedErrorSearchGives(t *testing.T) {
	transport := &cannedRoundTripper{status: http.StatusTooManyRequests, body: `{"error":{"code":429}}`}

	_, err := liveCatalog(t, alreadyRetrying{transport}).ArtistPage(t.Context(), mapleChannelID(t))

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceRefused {
		t.Errorf("ArtistPage error = %v, want a SourceError for a refusal", err)
	}
}

func TestLiveCatalog_AnArtistPagePastItsDeadlineIsTheSourceTimedOutError(t *testing.T) {
	_, err := liveCatalog(t, deadlineTransport{}).ArtistPage(t.Context(), mapleChannelID(t))

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceTimedOut {
		t.Errorf("ArtistPage error = %v, want a SourceError for a timeout", err)
	}
}

const (
	lowWaterAlbum = "MPREb_mapleLow001"
	shoreEPAlbum  = "MPREb_shoreEP0001"
)

type albumServer struct {
	page  string
	mu    sync.Mutex
	calls []string
}

func (s *albumServer) serve(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			BrowseID string `json:"browseId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		s.mu.Lock()
		s.calls = append(s.calls, body.BrowseID)
		s.mu.Unlock()
		name := "ytmusic_album_unknown.json"
		switch body.BrowseID {
		case lowWaterAlbum:
			name = cmp.Or(s.page, "ytmusic_album_page.json")
		case shoreEPAlbum:
			name = "ytmusic_album_ep.json"
		}
		data, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			t.Error(err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (s *albumServer) catalog(t *testing.T) *ytmusic.LiveCatalog {
	t.Helper()
	return liveCatalog(t, &contracttest.RedirectTransport{TargetURL: s.serve(t).URL})
}

func albumIDOf(t *testing.T, text string) album.ID {
	t.Helper()
	id, err := album.NewID(text)
	if err != nil {
		t.Fatalf("NewID: %v", err)
	}
	return id
}

func askAlbum(t *testing.T, catalog *ytmusic.LiveCatalog, text string) album.Page {
	t.Helper()
	page, err := catalog.AlbumPage(t.Context(), albumIDOf(t, text))
	if err != nil {
		t.Fatalf("AlbumPage: %v", err)
	}
	return page
}

func TestLiveCatalog_KeepsTheAlbumCatalogContract(t *testing.T) {
	contracttest.AlbumCatalogContract(t, func(t *testing.T) ports.AlbumCatalog { return (&albumServer{}).catalog(t) })
}

func TestLiveCatalog_AnAlbumPageGivesTheTitleArtistsYearTypeExplicitFlagLargestCoverAndLink(t *testing.T) {
	page := askAlbum(t, (&albumServer{}).catalog(t), lowWaterAlbum)

	h := page.Header
	if h.Title != "Low Water" || !slices.Equal(h.Artists, []string{"Maple Sails", "Dune Lanterns"}) || h.Year != 2019 || h.Release != core.RecordTypeAlbum ||
		!h.Explicit || h.Image != "https://lh3.googleusercontent.com/lowWater=w544-h544-l90-rj" {
		t.Errorf("header = %+v, want Low Water by Maple Sails and Dune Lanterns, an explicit album of 2019 with the 544 cover", h)
	}
	if page.ID != albumIDOf(t, lowWaterAlbum) || page.Source != (core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: lowWaterAlbum, URL: "https://music.youtube.com/browse/" + lowWaterAlbum}) {
		t.Errorf("page = %+v, want the album asked with its browse link", page.Source)
	}
}

func TestLiveCatalog_AnAlbumPageGivesEveryTrackInOrderWithItsNumberLengthExplicitFlagAndWatchLink(t *testing.T) {
	tracks := askAlbum(t, (&albumServer{}).catalog(t), lowWaterAlbum).Tracks

	if len(tracks) != 3 {
		t.Fatalf("tracks = %+v, want three", tracks)
	}
	first, second, third := tracks[0], tracks[1], tracks[2]
	if first.Title != "Harbour Song 1" || first.Number != 1 || first.Length.WholeSeconds() != 181 || first.Explicit ||
		first.Source != (core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "mapleSong01", URL: "https://music.youtube.com/watch?v=mapleSong01"}) {
		t.Errorf("first track = %+v, want Harbour Song 1, number 1, 3:01, clean, with its watch link", first)
	}
	if second.Number != 2 || second.Length.WholeSeconds() != 255 || !second.Explicit {
		t.Errorf("second track = %+v, want number 2, 4:15, explicit", second)
	}
	if third.Title != "Low Water" || third.Number != 3 || third.Length.WholeSeconds() != 3723 || third.Source.ExternalID != "mapleSong03" {
		t.Errorf("third track = %+v, want Low Water, number 3, 1:02:03, with the video id of its row", third)
	}
}

func TestLiveCatalog_ATrackThatNamesNoArtistHasTheAlbumsArtists(t *testing.T) {
	tracks := askAlbum(t, (&albumServer{}).catalog(t), lowWaterAlbum).Tracks

	if len(tracks) != 3 || !slices.Equal(tracks[0].Artists, []string{"Maple Sails", "Dune Lanterns"}) || !slices.Equal(tracks[2].Artists, []string{"Maple Sails", "Dune Lanterns"}) {
		t.Errorf("tracks = %+v, want the first and third by the album's Maple Sails and Dune Lanterns", tracks)
	}
}

func TestLiveCatalog_ArtistNamesWithoutALinkAreKeptAndTheSeparatorsLeftOut(t *testing.T) {
	low := askAlbum(t, (&albumServer{}).catalog(t), lowWaterAlbum)
	ep := askAlbum(t, (&albumServer{}).catalog(t), shoreEPAlbum)

	if len(low.Tracks) != 3 || !slices.Equal(low.Tracks[1].Artists, []string{"Maple Sails", "Guest Tide"}) {
		t.Errorf("second track of Low Water = %+v, want Maple Sails and the unlinked Guest Tide", low.Tracks)
	}
	if !slices.Equal(ep.Header.Artists, []string{"Various Artists"}) || ep.Header.Release != core.RecordTypeEP || ep.Header.Year != 2022 || ep.Header.Explicit {
		t.Errorf("header = %+v, want a clean EP of 2022 by the unlinked Various Artists", ep.Header)
	}
	if len(ep.Tracks) != 2 || !slices.Equal(ep.Tracks[0].Artists, []string{"Quiet Ferry"}) || !slices.Equal(ep.Tracks[1].Artists, []string{"Dune Lanterns", "Maple Sails"}) {
		t.Errorf("tracks = %+v, want Shore by Quiet Ferry and Gulls by Dune Lanterns and Maple Sails", ep.Tracks)
	}
}

func TestLiveCatalog_AnAlbumPageMakesOneYouTubeCall(t *testing.T) {
	server := &albumServer{}

	askAlbum(t, server.catalog(t), lowWaterAlbum)

	if !slices.Equal(server.calls, []string{lowWaterAlbum}) {
		t.Errorf("calls = %v, want one browse call for the album", server.calls)
	}
}

func TestLiveCatalog_AnAlbumPageYouTubeRefusesIsTheSourceRefusedErrorSearchGives(t *testing.T) {
	transport := &cannedRoundTripper{status: http.StatusTooManyRequests, body: `{"error":{"code":429}}`}

	_, err := liveCatalog(t, alreadyRetrying{transport}).AlbumPage(t.Context(), albumIDOf(t, lowWaterAlbum))

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceRefused {
		t.Errorf("AlbumPage error = %v, want a SourceError for a refusal", err)
	}
}

func TestLiveCatalog_AnAlbumPagePastItsDeadlineIsTheSourceTimedOutError(t *testing.T) {
	_, err := liveCatalog(t, deadlineTransport{}).AlbumPage(t.Context(), albumIDOf(t, lowWaterAlbum))

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceTimedOut {
		t.Errorf("AlbumPage error = %v, want a SourceError for a timeout", err)
	}
}

func TestLiveCatalog_AnAlbumPageThatFailsIsTheSourceFailedError(t *testing.T) {
	transport := &cannedRoundTripper{status: http.StatusInternalServerError, body: `{"error":{"code":500}}`}

	_, err := liveCatalog(t, alreadyRetrying{transport}).AlbumPage(t.Context(), albumIDOf(t, lowWaterAlbum))

	var source *find.SourceError
	if !errors.As(err, &source) || source.Reason != find.SourceFailed {
		t.Errorf("AlbumPage error = %v, want a SourceError for a failure", err)
	}
}
