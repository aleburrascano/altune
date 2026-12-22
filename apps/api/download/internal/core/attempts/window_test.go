package attempts_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/attempts"
	"altune/api/download/internal/core/matching"
	"altune/api/shared/music"
	"altune/api/shared/timingtest"
	"fmt"
	"slices"
	"testing"
)

func candidates(count int) []core.AudioCandidate {
	out := make([]core.AudioCandidate, count)
	for i := range out {
		out[i] = downloadtest.Candidate(fmt.Sprintf("u%d", i))
	}
	return out
}

func urlsOf(list []core.AudioCandidate) []string {
	urls := make([]string, len(list))
	for i, c := range list {
		urls[i] = c.URL
	}
	return urls
}

func rulesOfWidth(width int) attempts.WindowRules {
	return attempts.WindowRules{Width: width, Lengths: matching.NewLengthPolicy(music.KnownTrackLength(200), music.TrackLength{})}
}

func TestNextWindow_TakesTheWidthAndLeavesTheRestWhileTheBudgetLasts(t *testing.T) {
	tests := []struct {
		name                 string
		pending, used, width int
		tried, rest, untried []string
	}{
		{"a first window of three", 5, 0, 3, []string{"u0", "u1", "u2"}, []string{"u3", "u4"}, nil},
		{"fewer pending than the width", 2, 0, 3, []string{"u0", "u1"}, nil, nil},
		{"one start before the budget is spent leaves the rest", 3, attempts.MaxDownloads - 2, 1, []string{"u0"}, []string{"u1", "u2"}, nil},
		{"the window that spends the budget marks the rest untried", 3, attempts.MaxDownloads - 1, 1, []string{"u0"}, nil, []string{"u1", "u2"}},
		{"the last window is trimmed to the budget", 5, attempts.MaxDownloads - 2, 3, []string{"u0", "u1"}, nil, []string{"u2", "u3", "u4"}},
		{"a window that spends the budget exactly with nothing left marks nothing", 2, attempts.MaxDownloads - 2, 3, []string{"u0", "u1"}, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := attempts.NextWindow(candidates(tt.pending), tt.used, rulesOfWidth(tt.width))

			if !slices.Equal(urlsOf(got.Tried), tt.tried) || !slices.Equal(urlsOf(got.Rest), tt.rest) || !slices.Equal(urlsOf(got.Untried), tt.untried) || len(got.Skipped) != 0 {
				t.Errorf("NextWindow = tried %v, rest %v, untried %v, skipped %d; want %v, %v, %v, 0",
					urlsOf(got.Tried), urlsOf(got.Rest), urlsOf(got.Untried), len(got.Skipped), tt.tried, tt.rest, tt.untried)
			}
		})
	}
}

func TestNextWindow_ASkippedCandidateSpendsNoneOfTheBudget(t *testing.T) {
	pending := make([]core.AudioCandidate, 0, attempts.MaxDownloads+1)
	for i := range attempts.MaxDownloads {
		pending = append(pending, downloadtest.Candidate(fmt.Sprintf("mix%d", i), downloadtest.WithDuration(10800)))
	}
	pending = append(pending, downloadtest.Candidate("track", downloadtest.WithDuration(200)))

	got := attempts.NextWindow(pending, 0, rulesOfWidth(2))

	if !slices.Equal(urlsOf(got.Tried), []string{"track"}) || len(got.Skipped) != attempts.MaxDownloads || len(got.Untried) != 0 {
		t.Errorf("NextWindow = tried %v, %d skipped, untried %v; want only the track tried past %d skips",
			urlsOf(got.Tried), len(got.Skipped), urlsOf(got.Untried), attempts.MaxDownloads)
	}
}

func TestNextWindow_SkipsADeadSourceAndAnImplausibleLengthInRankOrder(t *testing.T) {
	pending := []core.AudioCandidate{
		downloadtest.Candidate("mix", downloadtest.WithDuration(10800)),
		downloadtest.Candidate("dead", downloadtest.WithSource("down")),
		downloadtest.Candidate("track", downloadtest.WithDuration(201)),
	}
	rules := rulesOfWidth(2)
	rules.DeadSources = map[core.SourceName]bool{"down": true}

	got := attempts.NextWindow(pending, 0, rules)

	want := []attempts.Skip{
		{Candidate: pending[0], Cause: attempts.ImplausibleLength, Expected: 200},
		{Candidate: pending[1], Cause: attempts.SourceDead, Expected: 200},
	}
	if !slices.Equal(urlsOf(got.Tried), []string{"track"}) || fmt.Sprint(got.Skipped) != fmt.Sprint(want) {
		t.Errorf("NextWindow = tried %v, skipped %+v; want [track] and %+v", urlsOf(got.Tried), got.Skipped, want)
	}
}

func TestNextWindow_ACandidateWithNoClaimedLengthOrNoLengthToHoldItToIsTried(t *testing.T) {
	tests := []struct {
		name      string
		lengths   matching.LengthPolicy
		candidate core.AudioCandidate
	}{
		{"search reported no length", matching.NewLengthPolicy(music.KnownTrackLength(200), music.TrackLength{}), downloadtest.Candidate("x")},
		{"the track has no saved length", matching.NewLengthPolicy(music.TrackLength{}, music.TrackLength{}), downloadtest.Candidate("x", downloadtest.WithDuration(10800))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := attempts.NextWindow([]core.AudioCandidate{tt.candidate}, 0, attempts.WindowRules{Width: 2, Lengths: tt.lengths})

			if len(got.Tried) != 1 || len(got.Skipped) != 0 {
				t.Errorf("NextWindow = tried %v, skipped %+v; want the candidate tried", urlsOf(got.Tried), got.Skipped)
			}
		})
	}
}

func TestNextWindow_ACandidateAfterAFullWindowIsLeftForTheNextOneUnjudged(t *testing.T) {
	pending := []core.AudioCandidate{downloadtest.Candidate("first"), downloadtest.Candidate("dead", downloadtest.WithSource("down"))}
	rules := rulesOfWidth(1)
	rules.DeadSources = map[core.SourceName]bool{"down": true}

	got := attempts.NextWindow(pending, 0, rules)

	if !slices.Equal(urlsOf(got.Rest), []string{"dead"}) || len(got.Skipped) != 0 {
		t.Errorf("NextWindow = rest %v, skipped %+v; want the dead candidate left in the rest", urlsOf(got.Rest), got.Skipped)
	}
}

func TestSkip_EachCauseHasTheStoredReason(t *testing.T) {
	tests := []struct {
		name string
		skip attempts.Skip
		want string
	}{
		{"a dead source", attempts.Skip{Cause: attempts.SourceDead}, "source reported itself unavailable earlier in this job"},
		{"an implausible length", attempts.Skip{Candidate: downloadtest.Candidate("mix", downloadtest.WithDuration(10800.4)), Cause: attempts.ImplausibleLength, Expected: 200.6}, "search duration 10800s vs expected 201s"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.skip.Reason(); got != tt.want {
				t.Errorf("Reason = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSkip_AnUnknownCauseHasNoReasonToStore(t *testing.T) {
	timingtest.ExpectPanicContaining(t, "unknown skip cause 0", func() {
		_ = attempts.Skip{Candidate: downloadtest.Candidate("u1")}.Reason()
	})
}

func TestUntriedReason_NamesTheBudget(t *testing.T) {
	if got, want := attempts.UntriedReason(), "skipped after 8 download attempts"; got != want {
		t.Errorf("UntriedReason = %q, want %q", got, want)
	}
}
