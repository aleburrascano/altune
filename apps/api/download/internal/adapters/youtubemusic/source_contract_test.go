package youtubemusic_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/adapters/youtubemusic"
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/music"
	"context"
	"errors"
	"os"
	"slices"
	"testing"
)

type stubLookup struct {
	watch ytmsearch.Watch
	err   error
}

func (l stubLookup) Watch(context.Context, youtube.VideoID) (ytmsearch.Watch, error) {
	return l.watch, l.err
}

func observedFixture(t *testing.T, videoID string) stubLookup {
	t.Helper()
	raw, err := os.ReadFile("../ytmsearch/testdata/next_" + videoID + ".json")
	if err != nil {
		t.Fatal(err)
	}
	watch, err := ytmsearch.ParseWatch(raw)
	if err != nil {
		t.Fatal(err)
	}
	return stubLookup{watch: watch}
}

func pinnedTo(title, videoID string) core.FindRequest {
	return core.FindRequest{
		Title:    title,
		Artist:   "slayr",
		Identity: core.ResolvedRecording{Duration: music.KnownTrackLength(151), Sources: []core.ProviderRef{{Provider: "youtube", ExternalID: core.ExternalID(videoID)}}},
	}
}

func TestFind_TheCandidateCarriesWhatThePinnedVideoIs(t *testing.T) {
	src := youtubemusic.NewSource(&recordingFetcher{}, observedFixture(t, "88oFlVnMEsc"))
	got, err := src.Find(t.Context(), pinnedTo("remember them days", "88oFlVnMEsc"))
	if err != nil || len(got) != 1 {
		t.Fatalf("Find = %+v, %v", got, err)
	}
	if got[0].Title != "2021 Vibes" || got[0].Duration.Known() || !slices.Contains(got[0].Artists, "LUCKI") {
		t.Errorf("candidate = %+v, want the pinned video's own title and no copied length", got[0])
	}
	if !got[0].IsMarkedMusic {
		t.Errorf("candidate = %+v, want it marked as music: every YouTube Music video is", got[0])
	}
}

func TestFind_AFailedLookupIsAnUnresolvedUploadWithUnknownFacts(t *testing.T) {
	src := youtubemusic.NewSource(&recordingFetcher{}, stubLookup{err: errors.New("ytm down")})
	got, err := src.Find(t.Context(), pinnedTo("remember them days", "88oFlVnMEsc"))
	if err != nil || len(got) != 1 {
		t.Fatalf("Find = %+v, %v", got, err)
	}
	if got[0].Kind != core.KindUpload || got[0].IsResolved() || got[0].Title != "" || got[0].Duration.Known() {
		t.Errorf("candidate = %+v, want an unresolved upload with no title and no length", got[0])
	}
}

func TestFind_AFailedLookupLeavesTheFactsUnknown(t *testing.T) {
	src := youtubemusic.NewSource(&recordingFetcher{}, stubLookup{err: errors.New("ytm down")})
	got, err := src.Find(t.Context(), pinnedTo("remember them days", "88oFlVnMEsc"))
	if err != nil || len(got) != 1 || got[0].Title != "" || got[0].Duration.Known() {
		t.Fatalf("Find = %+v, %v", got, err)
	}
}

func TestCandidateForWatch_OnlyAnObservedOfficialVideoIsMarkedOfficial(t *testing.T) {
	cases := map[ytmsearch.VideoType]bool{
		ytmsearch.VideoTypeOfficialVideo: true,
		ytmsearch.VideoTypeAudioOnly:     false,
		ytmsearch.VideoTypeUserUpload:    false,
		"":                               false,
	}
	for videoType, want := range cases {
		got := youtubemusic.CandidateForWatch("88oFlVnMEsc", ytmsearch.Watch{Type: videoType}, false)
		if got.ObservedOfficialVideo != want {
			t.Errorf("type %q: ObservedOMV = %v, want %v", videoType, got.ObservedOfficialVideo, want)
		}
	}
}

type recordingFetcher struct {
	gotURL string
	gotDir string
}

func (f *recordingFetcher) Download(_ context.Context, url, outDir string) (core.FetchedAudio, error) {
	f.gotURL, f.gotDir = url, outDir
	return core.FetchedAudio{Path: outDir + "/track.mp3"}, nil
}

func TestFind_ResolvesFromTheIdentityVideoID(t *testing.T) {
	src := youtubemusic.NewSource(&recordingFetcher{}, stubLookup{})
	req := core.FindRequest{
		Title:  "Blinding Lights",
		Artist: "The Weeknd",
		Identity: core.ResolvedRecording{
			Duration: music.KnownTrackLength(200),
			Sources:  []core.ProviderRef{{Provider: "youtube", ExternalID: "dQw4w9WgXcQ"}},
		},
	}

	got, err := src.Find(t.Context(), req)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("candidates = %d, want 1", len(got))
	}
	if got[0].URL != "https://music.youtube.com/watch?v=dQw4w9WgXcQ" {
		t.Errorf("URL = %q", got[0].URL)
	}
	if got[0].SourceKey != "youtube:dQw4w9WgXcQ" {
		t.Errorf("source key = %q, want the video's key: the registry drops a candidate with none", got[0].SourceKey)
	}
	if got[0].IsResolved() {
		t.Error("a resolver video whose lookup observed no type must stay unresolved so it faces the resemblance gate")
	}
	if got[0].Duration.Known() || got[0].Title != "" {
		t.Errorf("candidate = %+v, want no facts copied from the request", got[0])
	}
}

func TestFind_RejectsAVideoIDThatIsNotAWatchID(t *testing.T) {
	hostile := []string{
		"abc&list=1",
		"abc123",
		"dQw4w9WgXcQextra",
		"dQw4w9WgXc/",
		"dQw4w9WgXcQ\n",
		"../../../etc/pw",
		"dQw4w9WgX Q",
	}

	for _, videoID := range hostile {
		t.Run(videoID, func(t *testing.T) {
			src := youtubemusic.NewSource(&recordingFetcher{}, stubLookup{})
			got, err := src.Find(t.Context(), core.FindRequest{
				Title: "Song",
				Identity: core.ResolvedRecording{
					Sources: []core.ProviderRef{{Provider: "youtube", ExternalID: core.ExternalID(videoID)}},
				},
			})
			if err != nil {
				t.Fatalf("an unusable video id is not an error, got %v", err)
			}
			if len(got) != 0 {
				t.Errorf("id %q must not become a fetch target; got %+v", videoID, got)
			}
		})
	}
}

func TestFind_NoIdentityMeansNoCandidates(t *testing.T) {
	src := youtubemusic.NewSource(&recordingFetcher{}, stubLookup{})

	got, err := src.Find(t.Context(), core.FindRequest{Title: "T", Artist: "A"})
	if err != nil {
		t.Fatalf("an unresolvable track is not an error, got %v", err)
	}
	if len(got) != 0 {
		t.Errorf("candidates = %d, want none", len(got))
	}
}

func TestFind_IgnoresNonYouTubeSources(t *testing.T) {
	src := youtubemusic.NewSource(&recordingFetcher{}, stubLookup{})
	req := core.FindRequest{
		Title:  "T",
		Artist: "A",
		Identity: core.ResolvedRecording{
			Sources: []core.ProviderRef{{Provider: "deezer", ExternalID: "999"}},
		},
	}

	got, _ := src.Find(t.Context(), req)
	if len(got) != 0 {
		t.Errorf("a deezer id is not downloadable here; want no candidates, got %d", len(got))
	}
}

func TestFetch_DelegatesToTheDownloader(t *testing.T) {
	fetcher := &recordingFetcher{}
	src := youtubemusic.NewSource(fetcher, stubLookup{})

	fetched, err := src.Fetch(t.Context(),
		downloadtest.Candidate("https://music.youtube.com/watch?v=xyz"), "/tmp/out")
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if fetcher.gotURL != "https://music.youtube.com/watch?v=xyz" {
		t.Errorf("downloaded %q", fetcher.gotURL)
	}
	if fetched.Path != "/tmp/out/track.mp3" {
		t.Errorf("path = %q", fetched.Path)
	}
}

func TestName(t *testing.T) {
	if got := youtubemusic.NewSource(nil, nil).Name(); got != youtubemusic.SourceName {
		t.Errorf("Name() = %q, want %q", got, youtubemusic.SourceName)
	}
}

func TestFind_TheCatalogLinkIsThePinnedVideo(t *testing.T) {
	req := core.FindRequest{
		Title:          "Finesse",
		CatalogSources: []core.CatalogSource{{Provider: "youtube", ExternalID: "dQw4w9WgXcQ"}},
	}

	got, err := youtubemusic.NewSource(&recordingFetcher{}, stubLookup{}).Find(t.Context(), req)
	if err != nil || len(got) != 1 {
		t.Fatalf("Find = %v, %v", got, err)
	}
	if got[0].Kind != core.KindPinnedVideo {
		t.Errorf("Kind = %q, want the pinned video", got[0].Kind)
	}
}

func resolverVideoOnly(videoID string) core.ResolvedRecording {
	return core.ResolvedRecording{Sources: []core.ProviderRef{{Provider: "youtube", ExternalID: core.ExternalID(videoID)}}}
}

func findURLs(t *testing.T, req core.FindRequest) []string {
	t.Helper()
	got, err := youtubemusic.NewSource(&recordingFetcher{}, stubLookup{}).Find(t.Context(), req)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	urls := make([]string, len(got))
	for i, c := range got {
		urls[i] = c.URL
	}
	return urls
}

func TestFind_TheCatalogPinBeatsTheResolverVideo(t *testing.T) {
	req := core.FindRequest{
		Title:          "Mubu",
		Identity:       resolverVideoOnly("dQw4w9WgXcQ"),
		CatalogSources: []core.CatalogSource{{Provider: "deezer", ExternalID: "12345"}, {Provider: "youtube", ExternalID: "OkjmSTJOAL4"}},
	}

	got := findURLs(t, req)

	if want := []string{"https://music.youtube.com/watch?v=OkjmSTJOAL4"}; !slices.Equal(got, want) {
		t.Errorf("candidates = %v, want only the catalog-pinned video %v", got, want)
	}
}

func TestFind_TheCatalogPinStandsWhenTheResolverFoundNothing(t *testing.T) {
	req := core.FindRequest{
		Title:          "Mubu",
		CatalogSources: []core.CatalogSource{{Provider: "youtube", ExternalID: "OkjmSTJOAL4"}},
	}

	got := findURLs(t, req)

	if want := []string{"https://music.youtube.com/watch?v=OkjmSTJOAL4"}; !slices.Equal(got, want) {
		t.Errorf("candidates = %v, want the pinned video %v", got, want)
	}
}

func TestFind_WithoutAYouTubePinTheResolverVideoIsUsed(t *testing.T) {
	req := core.FindRequest{
		Title:          "Mubu",
		Identity:       resolverVideoOnly("dQw4w9WgXcQ"),
		CatalogSources: []core.CatalogSource{{Provider: "deezer", ExternalID: "12345"}},
	}

	got := findURLs(t, req)

	if want := []string{"https://music.youtube.com/watch?v=dQw4w9WgXcQ"}; !slices.Equal(got, want) {
		t.Errorf("candidates = %v, want the resolver's video %v", got, want)
	}
}

func TestFind_AMalformedCatalogPinIsNotReplacedByTheResolverVideo(t *testing.T) {
	req := core.FindRequest{
		Title:          "Mubu",
		Identity:       resolverVideoOnly("dQw4w9WgXcQ"),
		CatalogSources: []core.CatalogSource{{Provider: "youtube", ExternalID: "abc&list=1"}},
	}

	if got := findURLs(t, req); len(got) != 0 {
		t.Errorf("candidates = %v, want none for a malformed pin", got)
	}
}

func TestFind_TheCatalogPinCarriesWhatThatVideoIs(t *testing.T) {
	src := youtubemusic.NewSource(&recordingFetcher{}, observedFixture(t, "88oFlVnMEsc"))
	req := core.FindRequest{
		Title:          "remember them days",
		Identity:       resolverVideoOnly("dQw4w9WgXcQ"),
		CatalogSources: []core.CatalogSource{{Provider: "youtube", ExternalID: "88oFlVnMEsc"}},
	}

	got, err := src.Find(t.Context(), req)
	if err != nil || len(got) != 1 {
		t.Fatalf("Find = %+v, %v", got, err)
	}
	if got[0].Kind != core.KindOfficialAudio || !got[0].IsResolved() || got[0].Title != "2021 Vibes" {
		t.Errorf("candidate = %+v, want the art track, resolved video with its own title", got[0])
	}
}

func TestFind_TheObservedTypeIsTheKind(t *testing.T) {
	resolverOnly := func(videoID string) core.FindRequest {
		return core.FindRequest{Title: "t", Identity: resolverVideoOnly(videoID)}
	}
	catalogPinned := func(videoID string) core.FindRequest {
		return core.FindRequest{Title: "t", CatalogSources: []core.CatalogSource{{Provider: "youtube", ExternalID: core.ExternalID(videoID)}}}
	}
	tests := []struct {
		name         string
		lookup       stubLookup
		req          core.FindRequest
		wantKind     core.CandidateKind
		wantResolved bool
		wantArtist   string
	}{
		{"art track is the art track", observedFixture(t, "88oFlVnMEsc"), resolverOnly("88oFlVnMEsc"), core.KindOfficialAudio, true, "LUCKI"},
		{"official video is the pinned video", observedFixture(t, "u4GAeAYGAqE"), resolverOnly("u4GAeAYGAqE"), core.KindPinnedVideo, true, "slayr"},
		{"user upload is an unresolved upload", stubLookup{watch: ytmsearch.Watch{Type: ytmsearch.VideoTypeUserUpload}}, resolverOnly("dQw4w9WgXcQ"), core.KindUpload, false, ""},
		{"user upload the catalog pinned stays resolved", stubLookup{watch: ytmsearch.Watch{Type: ytmsearch.VideoTypeUserUpload}}, catalogPinned("dQw4w9WgXcQ"), core.KindPinnedVideo, true, ""},
		{"failed lookup of a resolver video is unresolved", stubLookup{err: errors.New("ytm down")}, resolverOnly("dQw4w9WgXcQ"), core.KindUpload, false, ""},
		{"failed lookup of a catalog pin stays resolved", stubLookup{err: errors.New("ytm down")}, catalogPinned("dQw4w9WgXcQ"), core.KindPinnedVideo, true, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := youtubemusic.NewSource(&recordingFetcher{}, tt.lookup).Find(t.Context(), tt.req)
			if err != nil || len(got) != 1 {
				t.Fatalf("Find = %+v, %v", got, err)
			}
			c := got[0]
			if c.Kind != tt.wantKind || c.IsResolved() != tt.wantResolved || c.Channel != "" {
				t.Errorf("candidate = %+v, want kind %q resolved %v and no channel", c, tt.wantKind, tt.wantResolved)
			}
			if tt.wantArtist != "" && !slices.Contains(c.Artists, tt.wantArtist) {
				t.Errorf("artists = %v, want %q credited", c.Artists, tt.wantArtist)
			}
		})
	}
}

func TestSource_AudioSourceContract(t *testing.T) {
	contracttest.AudioSourceContract(t, youtubemusic.NewSource(&recordingFetcher{}, observedFixture(t, "88oFlVnMEsc")), pinnedTo("remember them days", "88oFlVnMEsc"))
}
