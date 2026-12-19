package ytdlp_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/ytdlp"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/shared/errtest"
	"altune/api/shared/logging"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func findRequest() core.FindRequest {
	return core.FindRequest{
		Title:  "Blinding Lights",
		Artist: "The Weeknd",
		Album:  "After Hours",
		ISRC:   "USUG11904206",
	}
}

func findRequestSpecs() []string {
	var specs []string
	for _, query := range []string{"USUG11904206", "Blinding Lights The Weeknd", "Blinding Lights The Weeknd After Hours", "Blinding Lights The Weeknd audio"} {
		specs = append(specs, "ytsearch5:"+query, "scsearch5:"+query)
	}
	slices.Sort(specs)
	return specs
}

func findWithYtDlp(t *testing.T, s *ytdlp.Client) ([]core.AudioCandidate, error) {
	t.Helper()
	found, err := ytdlp.NewSource(s).Find(t.Context(), findRequest())
	return found, errtest.Surface(err)
}

func find(t *testing.T) ([]core.AudioCandidate, error) {
	t.Helper()
	return findWithYtDlp(t, ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep))
}

func TestSource_Find_RunsEveryQueryEvenAfterEnoughCandidatesAreFound(t *testing.T) {
	t.Parallel()
	calls := installSearch(t, "emit 5")

	got, err := find(t)
	if err != nil {
		t.Fatalf("Find error: %v", err)
	}

	if specs := searchedSpecs(t, calls); !slices.Equal(specs, findRequestSpecs()) {
		t.Fatalf("searches = %v, want all of %v even though the first query's engines already return 5 candidates", specs, findRequestSpecs())
	}
	if len(got) != 8*5 {
		t.Fatalf("merged candidates = %d, want %d", len(got), 8*5)
	}
}

func TestSource_Find_QueryFailureLogRedactsTheCookiePath(t *testing.T) {
	logs := logging.CaptureJSON(t, slog.LevelDebug)

	if _, err := findWithYtDlp(t, ytdlp.MustNewClient(ytdlp.ClientSettings{CookieFile: secretCookiePath, Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep)); err == nil {
		t.Fatal("every query failed, Find reported no error")
	}

	logged := loggedErrors(t, logs, "acquisition.search_query_failed")
	if len(logged) != 4 {
		t.Fatalf("query failure logs = %q, want one per query", logged)
	}
	for _, line := range logged {
		if strings.Contains(line, "/secret") {
			t.Fatalf("the cookie jar path leaked into the log: %s", line)
		}
		if !strings.Contains(line, "no such file or directory") {
			t.Fatalf("redaction dropped the diagnostic text: %s", line)
		}
	}
}

func TestSource_Find_RunsEveryQueryWhileCandidatesStayScarce(t *testing.T) {
	t.Parallel()
	calls := installSearch(t, "emit 1")

	got, err := find(t)
	if err != nil {
		t.Fatalf("Find error: %v", err)
	}

	if specs := searchedSpecs(t, calls); !slices.Equal(specs, findRequestSpecs()) {
		t.Fatalf("searches = %v, want all of %v when no query is fruitful", specs, findRequestSpecs())
	}
	if len(got) != 8 {
		t.Fatalf("merged candidates = %d, want 8", len(got))
	}
}

func TestSource_Find_AnISRCQueryWithManyHitsStillRunsEveryOtherQuery(t *testing.T) {
	t.Parallel()
	calls := installSearch(t, "emit 1", searchAnswer{"*USUG11904206", "emit 10"})

	got, err := find(t)
	if err != nil {
		t.Fatalf("Find error: %v", err)
	}

	if specs := searchedSpecs(t, calls); !slices.Equal(specs, findRequestSpecs()) {
		t.Fatalf("searches = %v, want all of %v: the ISRC hit count must never suppress another query variant", specs, findRequestSpecs())
	}
	if want := 10*2 + 3*2; len(got) != want {
		t.Fatalf("merged candidates = %d, want %d (the ISRC hits on both engines plus one per other query/engine pair)", len(got), want)
	}
}

func concurrencyMeasuringSearch(t *testing.T) string {
	t.Helper()
	running, counts := t.TempDir(), filepath.Join(t.TempDir(), "counts")
	installSearch(t, "touch '"+running+"/'$$; ls '"+running+"' | wc -l >> '"+counts+"'; sleep 0.3; rm -f '"+running+"/'$$; emit 1")
	return counts
}

func mostSearchesSeenAtOnce(t *testing.T, counts string) int {
	t.Helper()
	raw, err := os.ReadFile(counts)
	if err != nil {
		t.Fatal(err)
	}
	most := 0
	for line := range strings.Lines(string(raw)) {
		seen, err := strconv.Atoi(strings.TrimSpace(line))
		if err != nil {
			t.Fatalf("count line %q: %v", line, err)
		}
		most = max(most, seen)
	}
	return most
}

func TestSource_Find_NeverRunsMoreThanFourSearchesAtOnce(t *testing.T) {
	t.Parallel()
	counts := concurrencyMeasuringSearch(t)

	if _, err := find(t); err != nil {
		t.Fatalf("Find error: %v", err)
	}

	if most := mostSearchesSeenAtOnce(t, counts); most != 4 {
		t.Fatalf("max concurrent searches observed = %d, want the bound of 4 reached and never passed", most)
	}
}

func TestSource_Find_OrderIsDeterministicAndSurvivesOneFailingSearch(t *testing.T) {
	t.Parallel()
	installSearch(t, "emit 1", searchAnswer{"scsearch5:*audio*", "fail 'soundcloud blew up'"})

	first, err := find(t)
	if err != nil {
		t.Fatalf("Find error: %v", err)
	}
	second, err := find(t)
	if err != nil {
		t.Fatalf("Find error: %v", err)
	}

	if len(first) != 7 {
		t.Fatalf("Find returned %d candidates, want 7 with only one of eight searches failing", len(first))
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("Find order changed across runs with identical fake responses:\nfirst:  %+v\nsecond: %+v", first, second)
	}
}

func TestSource_Find_ThreeOfFourQueriesFailingStillMergesTheSurvivor(t *testing.T) {
	t.Parallel()
	installSearch(t, "fail 'provider blew up'", searchAnswer{`*"Blinding Lights The Weeknd audio"`, "emit 1"})

	got, err := find(t)
	if err != nil {
		t.Fatalf("Find error: %v, want nil since one query variant still answered", err)
	}
	if len(got) != 2 {
		t.Fatalf("merged candidates = %d, want 2 (only the surviving query's engines)", len(got))
	}
}

func TestSource_Find_EveryQueryUnavailableIsSourceUnavailable(t *testing.T) {
	t.Parallel()
	installSearch(t, "fail 'ERROR: HTTP Error 429: Too Many Requests'")

	_, err := find(t)

	if !isSourceUnavailable(err) {
		t.Fatalf("Find error = %v, want a source-unavailable error when every query and engine is unavailable", err)
	}
}

func TestSource_Find_NoQueryFindsAnythingReturnsEmptyNotError(t *testing.T) {
	t.Parallel()
	installSearch(t, "true")

	got, err := find(t)
	if err != nil {
		t.Fatalf("Find error: %v, want nil when every search simply found nothing", err)
	}
	if len(got) != 0 {
		t.Fatalf("merged candidates = %d, want 0", len(got))
	}
}

func TestNewClient_RefusesAMissingClockOrSleeper(t *testing.T) {
	t.Parallel()
	if s, err := ytdlp.NewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, nil, downloadtest.InstantSleep); s != nil || !errors.Is(err, ytdlp.ErrClockRequired) {
		t.Errorf("nil clock: got (%v, %v), want ErrClockRequired", s, err)
	}
	if s, err := ytdlp.NewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, nil); s != nil || !errors.Is(err, ytdlp.ErrSleeperRequired) {
		t.Errorf("nil sleeper: got (%v, %v), want ErrSleeperRequired", s, err)
	}
}

func TestSource_KeepsTheAudioSourceContract(t *testing.T) {
	t.Parallel()
	installSearch(t, `echo '{"title":"Song","webpage_url":"https://www.youtube.com/watch?v=aaaaaaaaaaa","duration":200}'`)
	client := ytdlp.MustNewClient(ytdlp.ClientSettings{Binary: fakeYtDlp(t)}, downloadtest.FixedNow, downloadtest.InstantSleep)
	contracttest.AudioSourceContract(t, ytdlp.NewSource(client), findRequest())
}
