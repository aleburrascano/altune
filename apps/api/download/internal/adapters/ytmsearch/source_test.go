package ytmsearch_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeSongSearch struct {
	songs   []ytmsearch.Song
	err     error
	queries []string
}

func (f *fakeSongSearch) SearchSongs(_ context.Context, query string) ([]ytmsearch.Song, error) {
	f.queries = append(f.queries, query)
	return f.songs, f.err
}

type recordingDownloader struct{ gotURL string }

func (d *recordingDownloader) Download(_ context.Context, url, outDir string) (core.FetchedAudio, error) {
	d.gotURL = url
	return core.FetchedAudio{Path: outDir + "/a.m4a"}, nil
}

func atv(song ytmsearch.Song) ytmsearch.Song {
	song.Type = ytmsearch.VideoTypeAudioOnly
	return song
}

var vibesRequest = core.FindRequest{Title: "2021 Vibes", Artist: "LUCKI", Duration: music.KnownTrackLength(125)}

func find(t *testing.T, songs []ytmsearch.Song, req core.FindRequest) []core.AudioCandidate {
	t.Helper()
	got, err := ytmsearch.NewSource(&fakeSongSearch{songs: songs}, &recordingDownloader{}).Find(t.Context(), req)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	return got
}

func TestSource_AStrongArtTrackHitIsOneResolvedCandidate(t *testing.T) {
	search := &fakeSongSearch{songs: []ytmsearch.Song{atv(ytmsearch.Song{VideoID: "LMDLNLM6Ji8", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Explicit: true})}}
	got, err := ytmsearch.NewSource(search, &recordingDownloader{}).Find(t.Context(), vibesRequest)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("candidates = %v, want 1", got)
	}
	if got[0].URL != "https://music.youtube.com/watch?v=LMDLNLM6Ji8" || !got[0].IsResolved() || got[0].Duration.Seconds() != 125 || !got[0].Explicit {
		t.Errorf("candidate = %+v, want a resolved, explicit music.youtube.com candidate of 125 s", got[0])
	}
	if len(search.queries) != 1 || search.queries[0] != "2021 Vibes LUCKI" {
		t.Errorf("queries = %q, want one title + artist query", search.queries)
	}
}

func TestSource_AHitWithoutAValidVideoIDIsNeverTheCandidate(t *testing.T) {
	songs := []ytmsearch.Song{
		atv(ytmsearch.Song{VideoID: "short", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Explicit: true}),
		atv(ytmsearch.Song{VideoID: "LMDLNLM6Ji8", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Explicit: true}),
	}

	got := find(t, songs, vibesRequest)

	if len(got) != 1 || got[0].URL != "https://music.youtube.com/watch?v=LMDLNLM6Ji8" {
		t.Errorf("candidates = %+v, want only the hit with a valid video id", got)
	}
}

func TestSource_NoCandidateUnlessEveryCheckPasses(t *testing.T) {
	cases := map[string]ytmsearch.Song{
		"music video":        {VideoID: "u4GAeAYGAqE", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Type: ytmsearch.VideoTypeOfficialVideo},
		"user upload":        {VideoID: "abcdefghijk", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Type: ytmsearch.VideoTypeUserUpload},
		"other title":        atv(ytmsearch.Song{VideoID: "aaaaaaaaaaa", Title: "Karma A Bitch", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Explicit: true}),
		"remix of the title": atv(ytmsearch.Song{VideoID: "bbbbbbbbbbb", Title: "2021 Vibes (Remix)", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Explicit: true}),
		"other artist":       atv(ytmsearch.Song{VideoID: "ccccccccccc", Title: "2021 Vibes", Artists: []string{"Someone Else"}, Duration: music.KnownTrackLength(125), Explicit: true}),
	}
	for name, song := range cases {
		t.Run(name, func(t *testing.T) {
			if got := find(t, []ytmsearch.Song{song}, vibesRequest); len(got) != 0 {
				t.Errorf("candidates = %+v, want none", got)
			}
		})
	}
}

func TestSource_ExplicitBeatsCleanWhenBothMatch(t *testing.T) {
	got := find(t, []ytmsearch.Song{
		atv(ytmsearch.Song{VideoID: "88oFlVnMEsc", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125)}),
		atv(ytmsearch.Song{VideoID: "LMDLNLM6Ji8", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Explicit: true}),
	}, vibesRequest)
	if len(got) != 1 || got[0].URL != "https://music.youtube.com/watch?v=LMDLNLM6Ji8" {
		t.Errorf("candidates = %+v, want only the explicit LMDLNLM6Ji8", got)
	}
}

func TestSource_TheCatalogsCleanFlagPicksTheCleanTwin(t *testing.T) {
	clean := false
	req := vibesRequest
	req.CatalogExplicit = &clean
	got := find(t, []ytmsearch.Song{
		atv(ytmsearch.Song{VideoID: "88oFlVnMEsc", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125)}),
		atv(ytmsearch.Song{VideoID: "LMDLNLM6Ji8", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Explicit: true}),
	}, req)
	if len(got) != 1 || got[0].URL != "https://music.youtube.com/watch?v=88oFlVnMEsc" {
		t.Errorf("candidates = %+v, want only the clean 88oFlVnMEsc", got)
	}
}

func TestSource_CreditAndTitleQuirksStillMatch(t *testing.T) {
	cases := map[string]struct {
		req  core.FindRequest
		song ytmsearch.Song
	}{
		"dollar sign in the credit": {
			req:  core.FindRequest{Title: "Teen Bean", Artist: "Ken Carson", Duration: music.KnownTrackLength(119)},
			song: atv(ytmsearch.Song{VideoID: "eeeeeeeeeee", Title: "Teen Bean", Artists: []string{"Ken Car$on"}, Duration: music.KnownTrackLength(120), Explicit: true}),
		},
		"bonus tag on the title": {
			req:  core.FindRequest{Title: "Y NOT?", Artist: "LUCKI", Duration: music.KnownTrackLength(148)},
			song: atv(ytmsearch.Song{VideoID: "fffffffffff", Title: "Y NOT? (Bonus)", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(149), Explicit: true}),
		},
		"featured artist in the title": {
			req:  core.FindRequest{Title: "Syrup Sandwiches", Artist: "Cordae", Duration: music.KnownTrackLength(173)},
			song: atv(ytmsearch.Song{VideoID: "ggggggggggg", Title: "Syrup Sandwiches (feat. Joey Bada$$)", Artists: []string{"Cordae"}, Duration: music.KnownTrackLength(173), Explicit: true}),
		},
		"second credited artist": {
			req:  core.FindRequest{Title: "Our 25th Birthday", Artist: "Central Cee", Duration: music.KnownTrackLength(308)},
			song: atv(ytmsearch.Song{VideoID: "hhhhhhhhhhh", Title: "Our 25th Birthday", Artists: []string{"Dave", "Central Cee"}, Duration: music.KnownTrackLength(308), Explicit: true}),
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := find(t, []ytmsearch.Song{tc.song}, tc.req); len(got) != 1 {
				t.Errorf("candidates = %+v, want the one match", got)
			}
		})
	}
}

func TestSource_OnlyTheTopFiveResultsAreConsidered(t *testing.T) {
	filler := atv(ytmsearch.Song{VideoID: "iiiiiiiiiii", Title: "Other", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(100), Explicit: true})
	songs := []ytmsearch.Song{filler, filler, filler, filler, filler, atv(ytmsearch.Song{VideoID: "LMDLNLM6Ji8", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Explicit: true})}
	if got := find(t, songs, vibesRequest); len(got) != 0 {
		t.Errorf("candidates = %+v, want none past the top five", got)
	}
}

func TestSource_TheSavedLengthDoesNotGateTheMatch(t *testing.T) {
	cases := map[string]float64{
		"saved length from an old bad download": 122,
		"no saved length":                       0,
	}
	for name, saved := range cases {
		t.Run(name, func(t *testing.T) {
			req := core.FindRequest{Title: "Demigod", Artist: "SLAYR", Duration: music.KnownTrackLength(saved)}
			if got := find(t, []ytmsearch.Song{atv(ytmsearch.Song{VideoID: "jjjjjjjjjjj", Title: "Demigod", Artists: []string{"slayr"}, Duration: music.KnownTrackLength(168), Explicit: true})}, req); len(got) != 1 {
				t.Errorf("candidates = %+v, want the official track", got)
			}
		})
	}
}

func TestSource_TheClosestLengthBreaksATie(t *testing.T) {
	got := find(t, []ytmsearch.Song{
		atv(ytmsearch.Song{VideoID: "kkkkkkkkkkk", Title: "Human", Artists: []string{"The Human League"}, Duration: music.KnownTrackLength(300)}),
		atv(ytmsearch.Song{VideoID: "lllllllllll", Title: "Human", Artists: []string{"The Human League"}, Duration: music.KnownTrackLength(266)}),
	}, core.FindRequest{Title: "Human", Artist: "The Human League", Duration: music.KnownTrackLength(264)})
	if len(got) != 1 || got[0].URL != "https://music.youtube.com/watch?v=lllllllllll" {
		t.Errorf("candidates = %+v, want the 266 s track closest to the saved length", got)
	}
}

func TestSource_TheCatalogAlbumBreaksATie(t *testing.T) {
	compilation := atv(ytmsearch.Song{VideoID: "mmmmmmmmmmm", Title: "Human", Artists: []string{"The Human League"}, Duration: music.KnownTrackLength(264)})
	compilation.Album = "Greatest Hits"
	original := atv(ytmsearch.Song{VideoID: "nnnnnnnnnnn", Title: "Human", Artists: []string{"The Human League"}, Duration: music.KnownTrackLength(300)})
	original.Album = "Crash"
	req := core.FindRequest{Title: "Human", Artist: "The Human League", Album: "crash", Duration: music.KnownTrackLength(264)}

	got := find(t, []ytmsearch.Song{compilation, original}, req)
	if len(got) != 1 || got[0].URL != "https://music.youtube.com/watch?v=nnnnnnnnnnn" {
		t.Errorf("candidates = %+v, want the hit on the catalog album over the closer length", got)
	}
}

func TestSource_ReturnsTheClientsErrorUnderItsOwnKind(t *testing.T) {
	outage := &core.SourceUnavailableError{Source: "ytmsearch", Err: errors.New("innertube 503")}
	for name, searchErr := range map[string]error{"an outage": outage, "a cancelled caller": context.Canceled} {
		src := ytmsearch.NewSource(&fakeSongSearch{err: searchErr}, &recordingDownloader{})

		_, err := src.Find(t.Context(), vibesRequest)

		if !errors.Is(err, searchErr) || isSourceUnavailable(err) != isSourceUnavailable(searchErr) {
			t.Errorf("%s: Find error = %v, want %v so the fallback runs and only an outage is recorded", name, err, searchErr)
		}
	}
}

func TestSource_FetchDownloadsTheCandidateURL(t *testing.T) {
	downloader := &recordingDownloader{}
	src := ytmsearch.NewSource(&fakeSongSearch{}, downloader)
	if _, err := src.Fetch(t.Context(), downloadtest.Candidate("https://music.youtube.com/watch?v=LMDLNLM6Ji8"), t.TempDir()); err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if downloader.gotURL != "https://music.youtube.com/watch?v=LMDLNLM6Ji8" {
		t.Errorf("downloaded %q, want the candidate URL", downloader.gotURL)
	}
}

func TestSource_TheArtTrackCarriesWhatTheSearchObserved(t *testing.T) {
	song := atv(ytmsearch.Song{VideoID: "abc12345678", Title: "Finesse", Artists: []string{"Bruno Mars"}, Duration: music.KnownTrackLength(191)})
	song.Album = "24K Magic"
	req := core.FindRequest{Title: "Finesse", Artist: "Bruno Mars", Duration: music.KnownTrackLength(191)}

	got := find(t, []ytmsearch.Song{song}, req)
	if len(got) != 1 {
		t.Fatalf("candidates = %v, want 1", got)
	}
	if got[0].Kind != core.KindOfficialAudio || got[0].Album != "24K Magic" || len(got[0].Artists) != 1 || got[0].Artists[0] != "Bruno Mars" {
		t.Errorf("candidate = %+v, want the art track with its observed artists and album", got[0])
	}
}

func TestSource_AnOutageIsSourceUnavailable(t *testing.T) {
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) }))
	t.Cleanup(down.Close)
	hung := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) { <-hung }))
	t.Cleanup(slow.Close)
	t.Cleanup(func() { close(hung) })

	for name, client := range map[string]*ytmsearch.Client{
		"a 503":                clientFor(down, time.Second),
		"the client timed out": clientFor(slow, 30*time.Millisecond),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ytmsearch.NewSource(client, &recordingDownloader{}).Find(t.Context(), vibesRequest)

			if !isSourceUnavailable(err) {
				t.Errorf("Find err = %v, want source unavailable", err)
			}
			if errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("Find err = %v, must not satisfy DeadlineExceeded", err)
			}
		})
	}
}

func TestSource_ACancelledCallerIsNotAnOutage(t *testing.T) {
	hung := make(chan struct{})
	arrived := make(chan struct{}, 1)
	slow := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		select {
		case arrived <- struct{}{}:
		default:
		}
		<-hung
	}))
	t.Cleanup(slow.Close)
	t.Cleanup(func() { close(hung) })
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	go func() {
		select {
		case <-arrived:
			cancel()
		case <-ctx.Done():
		}
	}()

	_, err := ytmsearch.NewSource(clientFor(slow, time.Minute), &recordingDownloader{}).Find(ctx, vibesRequest)

	if !errors.Is(err, context.Canceled) || isSourceUnavailable(err) {
		t.Errorf("Find err = %v, want the caller's cancellation, not an outage", err)
	}
}

func TestSource_AnOutageNamesYtmsearch(t *testing.T) {
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) }))
	t.Cleanup(down.Close)

	_, err := ytmsearch.NewSource(clientFor(down, time.Second), &recordingDownloader{}).Find(t.Context(), vibesRequest)

	var unavailable *core.SourceUnavailableError
	if !errors.As(err, &unavailable) || unavailable.Source != core.SourceName("ytmsearch") {
		t.Errorf("Find err = %v, want SourceUnavailableError{Source: ytmsearch}", err)
	}
}

func TestSource_TheArtTrackCarriesNoPlaceholderText(t *testing.T) {
	got := find(t, []ytmsearch.Song{atv(ytmsearch.Song{VideoID: "LMDLNLM6Ji8", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Explicit: true})}, vibesRequest)
	if len(got) != 1 {
		t.Fatalf("candidates = %v, want 1", got)
	}
	if got[0].Channel != "" || got[0].IsMarkedMusic {
		t.Errorf("art track has channel %q and music mark %v, want neither: ytmsearch observes no channel", got[0].Channel, got[0].IsMarkedMusic)
	}
}

func TestSource_AFeaturingBracketIsACreditNotATitle(t *testing.T) {
	song := atv(ytmsearch.Song{VideoID: "abc12345678", Title: "Finesse (featuring Cardi B)", Artists: []string{"Bruno Mars"}, Duration: music.KnownTrackLength(191)})
	req := core.FindRequest{Title: "Finesse", Artist: "Bruno Mars", Duration: music.KnownTrackLength(191)}

	if got := find(t, []ytmsearch.Song{song}, req); len(got) != 1 {
		t.Fatalf("candidates = %v, want the featuring art track taken as a strong hit", got)
	}
}

func TestSource_AudioSourceContract(t *testing.T) {
	search := &fakeSongSearch{songs: []ytmsearch.Song{atv(ytmsearch.Song{VideoID: "LMDLNLM6Ji8", Title: "2021 Vibes", Artists: []string{"LUCKI"}, Duration: music.KnownTrackLength(125), Explicit: true})}}
	contracttest.AudioSourceContract(t, ytmsearch.NewSource(search, &recordingDownloader{}), vibesRequest)
}
