package ytdlp_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/core"
	"altune/api/shared/logging"
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"
)

func inspectedAs(info string) string {
	return ytDlpByMode("", "echo '"+info+"'", "")
}

func TestClient_MarkUnplayable_SetsTheExactPersistedReasonStrings(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		inspection string
		want       string
	}{
		{"drm", `{"duration":240,"formats":[{"format_id":"hls_aac_160k_encrypted","vcodec":"none"}]}`, "drm"},
		{"preview", `{"duration":30}`, "preview"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			installYtDlp(t, inspectedAs(tc.inspection))
			candidates := []core.AudioCandidate{downloadtest.Candidate(
				soundCloudTrackURL,
				downloadtest.WithTitle("Drinking in L.A."),
				downloadtest.WithDuration(240),
			)}

			ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep).MarkUnplayable(t.Context(), candidates)

			if got := candidates[0].Unplayable; got != tc.want {
				t.Fatalf("Unplayable = %q, want %q", got, tc.want)
			}
			if got := candidates[0].UnplayableDetail; got != "soundcloud "+tc.want {
				t.Errorf("detail = %q, want %q: rejected tracks store it", got, "soundcloud "+tc.want)
			}
		})
	}
}

func TestClient_MarkUnplayable_APanicInsideAnInspectionLeavesTheCandidatePlayable(t *testing.T) {
	t.Parallel()
	candidates := []core.AudioCandidate{downloadtest.Candidate(
		soundCloudTrackURL,
		downloadtest.WithTitle("Drinking in L.A."),
		downloadtest.WithDuration(240),
	)}

	ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep).MarkUnplayable(panickingContext{}, candidates)

	if got := candidates[0].Unplayable; got != "" {
		t.Errorf("Unplayable = %q, want it left empty", got)
	}
}

func TestClient_InspectFailureLogCapsStderr(t *testing.T) {
	installYtDlp(t, leakyStderr)
	logs := logging.CaptureJSON(t, slog.LevelDebug)
	candidates := []core.AudioCandidate{downloadtest.Candidate(soundCloudTrackURL, downloadtest.WithDuration(240))}

	ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep).MarkUnplayable(t.Context(), candidates)

	logged := loggedErrors(t, logs, "acquisition.soundcloud_inspect_failed")
	if len(logged) != 1 {
		t.Fatalf("inspect failure logs = %d, want 1", len(logged))
	}
	assertStderrEmbeddedSafely(t, logged[0])
}

func TestMarkUnplayable_InspectionUsesATempCopyOfTheCookieJarAndCleansItUp(t *testing.T) {
	t.Parallel()
	jar := cookieJar(t, "cookies.txt", liveJarContents)
	capture := captureCookieJar(t, "echo '{\"duration\":240}'")

	ytdlp.MustNewClient(ytdlp.ClientSettings{CookieFile: jar, Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep).MarkUnplayable(t.Context(),
		[]core.AudioCandidate{downloadtest.Candidate(soundCloudTrackURL, downloadtest.WithDuration(240))})

	capture.assertTempCopyUsedAndRemoved(t, jar)
}

type inspectedFormat struct {
	ID       string `json:"format_id"`
	Video    string `json:"vcodec"`
	Protocol string `json:"protocol,omitempty"`
	URL      string `json:"url,omitempty"`
	HasDRM   bool   `json:"has_drm"`
}

func audioFormat(id string) inspectedFormat { return inspectedFormat{ID: id, Video: "none"} }

func inspectedInfo(seconds float64, formats ...inspectedFormat) string {
	info := map[string]any{"duration": seconds}
	if len(formats) > 0 {
		info["formats"] = formats
	}
	return marshalled(info)
}

func flatEntry(title, url string, seconds float64) string {
	return marshalled(map[string]any{"title": title, "webpage_url": url, "duration": seconds})
}

func marshalled(value any) string {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("encode the yt-dlp answer: %v", err))
	}
	return string(raw)
}

func soundCloudOnlySearch(flatDuration float64, inspect string) string {
	flat := flatEntry("Drinking in L.A.", soundCloudTrackURL, flatDuration)
	return ytDlpByMode(searchAnswers("true", searchAnswer{"scsearch5:*", "echo '" + flat + "'"}), inspect, "")
}

func findUnplayable(t *testing.T, flatDuration float64, inspect string) string {
	t.Helper()
	installYtDlp(t, soundCloudOnlySearch(flatDuration, inspect))
	got, err := ytdlp.NewSource(ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep)).
		Find(t.Context(), core.FindRequest{Title: "Drinking in L.A.", Artist: "Bran Van 3000"})
	if err != nil {
		t.Fatalf("Find error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("candidates = %v, want the one soundcloud track", got)
	}
	return got[0].Unplayable
}

func inspected(info string) string {
	return "echo '" + info + "'"
}

func TestSource_Find_ASoundCloudTrackWithOnlyEncryptedFormatsIsMarkedDRM(t *testing.T) {
	t.Parallel()
	inspect := inspected(inspectedInfo(240, inspectedFormat{ID: "hls_aac_160k", Video: "none", HasDRM: true}, inspectedFormat{ID: "hls_opus_64k", Video: "none", Protocol: "m3u8_native_encrypted"}))

	if got := findUnplayable(t, 240, inspect); got != "drm" {
		t.Fatalf("Unplayable = %q, want drm", got)
	}
}

func TestSource_Find_SoundCloudTrackWithAClearFormatStaysPlayable(t *testing.T) {
	t.Parallel()
	inspect := inspected(inspectedInfo(240, inspectedFormat{ID: "hls_aac_160k_encrypted", Video: "none", HasDRM: true}, audioFormat("http_mp3_0_0")))

	if got := findUnplayable(t, 240, inspect); got != "" {
		t.Fatalf("Unplayable = %q, want playable", got)
	}
}

func TestSource_Find_SoundCloudThirtySecondExtractOfALongerTrackIsMarkedPreview(t *testing.T) {
	t.Parallel()
	if got := findUnplayable(t, 240, inspected(inspectedInfo(30))); got != "preview" {
		t.Fatalf("Unplayable = %q, want preview", got)
	}
}

func TestSource_Find_SoundCloudPreviewFormatURLIsMarkedPreview(t *testing.T) {
	t.Parallel()
	inspect := inspected(inspectedInfo(240, inspectedFormat{ID: "http_mp3_1_0", Video: "none", URL: "https://cf-media.sndcdn.com/preview/abc.mp3"}))

	if got := findUnplayable(t, 240, inspect); got != "preview" {
		t.Fatalf("Unplayable = %q, want preview", got)
	}
}

func TestSource_Find_TrackThatIsReallyThirtySecondsStaysPlayable(t *testing.T) {
	t.Parallel()
	if got := findUnplayable(t, 30, inspected(inspectedInfo(30))); got != "" {
		t.Fatalf("Unplayable = %q, want playable", got)
	}
}

func TestSource_Find_PreviewDurationBoundaries(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		extract    float64
		flat       float64
		unplayable string
	}{
		{"extract at the slack edge is a preview", 30.5, 240, "preview"},
		{"extract past the slack edge is playable", 30.6, 240, ""},
		{"flat duration at the margin is playable", 30, 35, ""},
		{"flat duration past the margin is a preview", 30, 35.1, "preview"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := findUnplayable(t, tc.flat, inspected(inspectedInfo(tc.extract))); got != tc.unplayable {
				t.Fatalf("Unplayable = %q, want %q", got, tc.unplayable)
			}
		})
	}
}

func TestSource_Find_InspectionFailureLeavesTheCandidatePlayableAndIsLogged(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)

	if got := findUnplayable(t, 240, "fail 'boom'"); got != "" {
		t.Fatalf("Unplayable = %q, want fail-open", got)
	}
	if !strings.Contains(logs.String(), "acquisition.soundcloud_inspect_failed") {
		t.Fatalf("inspection failure not logged:\n%s", logs.String())
	}
}

func inspectedURLs(t *testing.T, calls string) []string {
	t.Helper()
	var urls []string
	for _, argv := range recordedCalls(t, calls) {
		if slices.Contains(argv, "-J") {
			urls = append(urls, argv[len(argv)-1])
		}
	}
	return urls
}

func TestSource_Find_InspectsOnlySoundCloudURLsAndOncePerURL(t *testing.T) {
	t.Parallel()
	bothSources := fmt.Sprintf(`printf '%%s\n%%s\n' '%s' '%s'`, flatEntry("yt", "https://www.youtube.com/watch?v=aaaaaaaaaaa", 240), flatEntry("sc", soundCloudTrackURL, 240))
	calls := installYtDlp(t, ytDlpByMode(bothSources, inspected(inspectedInfo(240)), ""))
	src := ytdlp.NewSource(ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep))

	for range 2 {
		if _, err := src.Find(t.Context(), core.FindRequest{Title: "Drinking in L.A.", Artist: "Bran Van 3000"}); err != nil {
			t.Fatalf("Find error: %v", err)
		}
	}

	if urls := inspectedURLs(t, calls); !slices.Equal(urls, []string{soundCloudTrackURL}) {
		t.Fatalf("inspected = %v, want only the soundcloud url, once", urls)
	}
}

func soundCloudTracks(from, to int) []core.AudioCandidate {
	var tracks []core.AudioCandidate
	for i := from; i <= to; i++ {
		tracks = append(tracks, downloadtest.Candidate(fmt.Sprintf("https://soundcloud.com/a/track-%d", i), downloadtest.WithDuration(240)))
	}
	return tracks
}

func TestMarkUnplayable_RemembersTheLatest500InspectionsAndForgetsTheOldest(t *testing.T) {
	t.Parallel()
	calls := installYtDlp(t, inspectedAs(inspectedInfo(240)))
	s := ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep)
	mark := func(tracks []core.AudioCandidate) { s.MarkUnplayable(t.Context(), tracks) }

	mark(soundCloudTracks(0, 0))
	mark(soundCloudTracks(1, 500))
	mark(soundCloudTracks(1, 500))
	if got := len(inspectedURLs(t, calls)); got != 501 {
		t.Fatalf("inspections = %d, want 501: the newest 500 were all still remembered", got)
	}

	mark(soundCloudTracks(0, 0))
	if got := len(inspectedURLs(t, calls)); got != 502 {
		t.Fatalf("inspections = %d, want 502: the oldest was forgotten past the bound", got)
	}
}

func TestMarkUnplayable_ReinspectsAURLOnceItsDayIsUp(t *testing.T) {
	t.Parallel()
	calls := installYtDlp(t, inspectedAs(inspectedInfo(240)))
	inspectedAt := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	now := inspectedAt
	s := ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, func() time.Time { return now }, downloadtest.InstantSleep)
	inspectionsAt := func(at time.Time) int {
		now = at
		s.MarkUnplayable(t.Context(), soundCloudTracks(0, 0))
		return len(inspectedURLs(t, calls))
	}

	inspectionsAt(inspectedAt)
	if got := inspectionsAt(inspectedAt.Add(24*time.Hour - time.Nanosecond)); got != 1 {
		t.Fatalf("inspections = %d, want the first still served just before 24h", got)
	}
	if got := inspectionsAt(inspectedAt.Add(24*time.Hour + time.Nanosecond)); got != 2 {
		t.Fatalf("inspections = %d, want a fresh inspection once 24h have passed", got)
	}
}
