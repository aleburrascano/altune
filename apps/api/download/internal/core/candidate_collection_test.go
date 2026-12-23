package core_test

import (
	"altune/api/download/internal/core"
	"errors"
	"testing"
)

func TestCollectCandidates_NothingFoundWhileASourceWasDownIsAnOutageNotABrokenSearch(t *testing.T) {
	broken := errors.New("unreadable answer")
	down := &core.SourceUnavailableError{Source: "youtube", Err: errors.New("bot check")}
	answers := []error{broken, down, nil}

	found, outage, err := core.CollectCandidatesReportingOutage(core.CandidateSearches{
		Count:     len(answers),
		Run:       func(i int) ([]core.AudioCandidate, error) { return nil, answers[i] },
		OnSuccess: func(int, []core.AudioCandidate) {},
		OnError:   func(int, error) {},
		AllFailed: func(first error) error { return first },
	})

	if len(found) != 0 || !errors.Is(outage, down) || !errors.Is(err, down) || errors.Is(err, core.ErrSearchDegraded) {
		t.Errorf("found %v, outage %v, err %v, want the outage as both: it is retried, a broken search is not", found, outage, err)
	}
}

func TestSkipsFallback_OnlyAResolvedFirstTierHitMakesTheFallbackNeedless(t *testing.T) {
	upload := core.AudioCandidate{URL: "https://www.youtube.com/watch?v=def", Kind: core.KindUpload}
	unmarked := core.AudioCandidate{URL: "https://www.youtube.com/watch?v=ghi"}
	artTrack := core.AudioCandidate{URL: "https://music.youtube.com/watch?v=abc", Kind: core.KindOfficialAudio}
	cases := []struct {
		name      string
		firstTier [][]core.AudioCandidate
		want      bool
	}{
		{"an art track", [][]core.AudioCandidate{{artTrack}}, true},
		{"a pinned video", [][]core.AudioCandidate{{{Kind: core.KindPinnedVideo}}}, true},
		{"a catalog pin", [][]core.AudioCandidate{{{Kind: core.KindCatalogPin}}}, true},
		{"an upload", [][]core.AudioCandidate{{upload}}, false},
		{"a candidate of no kind", [][]core.AudioCandidate{{unmarked}}, false},
		{"nothing found", [][]core.AudioCandidate{nil, {}}, false},
		{"no first-tier source", nil, false},
		{"a resolved hit behind uploads of another source", [][]core.AudioCandidate{{upload, unmarked}, nil, {upload, artTrack}}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := core.SkipsFallback(tc.firstTier); got != tc.want {
				t.Errorf("SkipsFallback = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestStampSource_EveryCandidateNamesTheSourceThatFoundItInItsOrder(t *testing.T) {
	found := []core.AudioCandidate{{URL: "u1", Source: "claimed"}, {URL: "u2"}}

	stamped := core.StampSource("ytdlp", found)

	if len(stamped) != 2 || stamped[0].URL != "u1" || stamped[1].URL != "u2" {
		t.Fatalf("stamped = %+v, want u1 then u2", stamped)
	}
	for _, c := range stamped {
		if c.Source != "ytdlp" {
			t.Errorf("%s source = %q, want ytdlp over whatever the source claimed", c.URL, c.Source)
		}
	}
	if found[0].Source != "claimed" || found[1].Source != "" {
		t.Errorf("the source's own answer changed to %+v, want it left as given", found)
	}
}
