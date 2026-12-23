package ytmusic_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/adapters/ytmusic"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"altune/api/shared/random"
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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
