package matching_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"altune/api/shared/music"
	"math"
	"testing"
)

func newPolicy(saved, resolved float64) matching.LengthPolicy {
	return matching.NewLengthPolicy(music.KnownTrackLength(saved), music.KnownTrackLength(resolved))
}

func doubtedPolicy(saved float64) matching.LengthPolicy {
	return matching.DoubtedLengthPolicy(music.KnownTrackLength(saved))
}

func upload(seconds float64) core.AudioCandidate {
	return downloadtest.Candidate("", downloadtest.WithDuration(seconds), downloadtest.WithKind(core.KindUpload))
}

func lengthArtTrack(seconds float64) core.AudioCandidate {
	return downloadtest.Candidate("", downloadtest.WithDuration(seconds), downloadtest.WithKind(core.KindOfficialAudio))
}

func fileAccepted(t *testing.T, p matching.LengthPolicy, actual float64) bool {
	t.Helper()
	judge, known := p.FileJudge(upload(0))
	if !known {
		t.Fatalf("FileJudge gave no judge for %+v, want one: a length is known", p)
	}
	return judge.Judge(music.KnownTrackLength(actual)).Fits
}

func TestPolicy_ADisagreementFallsBackToTheLooseWindow(t *testing.T) {
	p := newPolicy(232, 276)

	if !fileAccepted(t, p, 276) {
		t.Error("the resolved album cut must be acceptable when the two lengths disagree")
	}
	if !fileAccepted(t, p, 232) {
		t.Error("the saved single edit must stay acceptable too — neither claim is proven")
	}
	if fileAccepted(t, p, 600) {
		t.Error("a 10-minute upload is outside both windows and must still be rejected")
	}
}

func TestPolicy_AgreementKeepsTheTightWindow(t *testing.T) {
	p := newPolicy(262, 263)

	if !fileAccepted(t, p, 264) {
		t.Error("ordinary encoding trim must pass a corroborated length")
	}
	if fileAccepted(t, p, 276) {
		t.Error("a 14s excess against a corroborated length is contamination and must be rejected")
	}
}

func TestPolicy_NoResolvedLengthKeepsTheLooseWindow(t *testing.T) {
	p := newPolicy(200, 0)

	if !fileAccepted(t, p, 210) {
		t.Error("without corroboration the 15s window applies")
	}
	if fileAccepted(t, p, 260) {
		t.Error("60s off is a different recording under any window")
	}
}

func TestPolicy_AResolvedLengthAloneKeepsTheLooseWindow(t *testing.T) {
	p := newPolicy(0, 200)

	if !fileAccepted(t, p, 214) {
		t.Error("with only a resolved length, a 14s difference is inside the loose window")
	}
	if fileAccepted(t, p, 216) {
		t.Error("with only a resolved length, a 16s difference is outside the loose window")
	}
}

func TestPolicy_ANearSilentFileIsNeverCloseToAKnownLength(t *testing.T) {
	if fileAccepted(t, newPolicy(0, 200), 10) {
		t.Error("a 10s file must be rejected against a resolved 200s")
	}
	if fileAccepted(t, newPolicy(200, 0), 10) {
		t.Error("a 10s file must be rejected against a saved 200s")
	}
}

func TestPolicy_ASavedLengthAloneIsHeldToTheLooseWindow(t *testing.T) {
	tests := []struct {
		name             string
		expected, actual float64
		want             bool
	}{
		{name: "exact", expected: 226, actual: 226, want: true},
		{name: "few seconds off", expected: 226, actual: 231, want: true},
		{name: "within fraction", expected: 300, actual: 318, want: true},
		{name: "14-minute mix", expected: 226, actual: 840, want: false},
		{name: "30s preview", expected: 226, actual: 30, want: false},
		{name: "short track uses absolute slack", expected: 40, actual: 52, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := fileAccepted(t, newPolicy(tt.expected, 0), tt.actual); got != tt.want {
				t.Errorf("a %vs file against a saved %vs: accepted = %v, want %v", tt.actual, tt.expected, got, tt.want)
			}
		})
	}
}

func TestPolicy_CorroborationRequiresAgreement(t *testing.T) {
	tests := []struct {
		name            string
		saved, resolved float64
		want            bool
	}{
		{"two conflicting claims are not corroboration", 232, 276, false},
		{"two independent sources agreeing is exactly what corroboration means", 262, 263, true},
		{"a single resolved length is one source, not corroboration", 0, 262, false},
		{"a single saved length is one source, not corroboration", 262, 0, false},
		{"a missing saved length never agrees with a tiny resolved one", 0, 3, false},
		{"a missing resolved length never agrees with a tiny saved one", 3, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newPolicy(tt.saved, tt.resolved).Corroborated(); got != tt.want {
				t.Errorf("Corroborated() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPolicy_TightensWhenCorroborated(t *testing.T) {
	loose := newPolicy(181, 0)
	if !fileAccepted(t, loose, 193) {
		t.Error("without a corroborated length, a 12s excess is inside the loose tolerance")
	}

	tight := newPolicy(181, 181)
	if fileAccepted(t, tight, 193) {
		t.Error("with a corroborated length, a 12s excess is contamination and must be rejected")
	}
	if !fileAccepted(t, tight, 184) {
		t.Error("a 3s difference is ordinary encoding trim and must still pass")
	}
}

func TestPolicy_OneExpectedLengthForEveryReader(t *testing.T) {
	tests := []struct {
		name   string
		policy matching.LengthPolicy
		want   float64
	}{
		{"catalog length wins over a trusted resolved one", newPolicy(139, 167), 139},
		{"resolved length when no target length is saved", newPolicy(0, 140), 140},
		{"target length when the resolved one is doubted", doubtedPolicy(139), 139},
		{"target length when nothing was resolved", newPolicy(139, 0), 139},
		{"nothing when the only resolved length is doubted", doubtedPolicy(0), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.policy.Expected(); got != music.KnownTrackLength(tt.want) {
				t.Errorf("Expected() = %v, want %v", got.Seconds(), tt.want)
			}
		})
	}
}

func TestPolicy_ADoubtedResolvedLengthIsNoLength(t *testing.T) {
	if got := doubtedPolicy(139).Resolved(); got.Known() {
		t.Errorf("Resolved() = %v, want 0 for a doubted reference", got)
	}
	if got := newPolicy(139, 167).Resolved(); got != music.KnownTrackLength(167) {
		t.Errorf("Resolved() = %v, want the trusted 167", got)
	}
}

func TestPolicy_ADoubtedResolvedLengthWidensNothing(t *testing.T) {
	p := doubtedPolicy(139)

	if fileAccepted(t, p, 167) {
		t.Error("a 167s file matches only the doubted search pick and must be rejected")
	}
}

func TestPolicy_ADoubtedResolvedLengthDoesNotMoveThePreDownloadGate(t *testing.T) {
	p := doubtedPolicy(139)

	if !p.Plausible(upload(140)) {
		t.Error("the 140s art track must pass the pre-download gate against the catalog 139s")
	}
	if p.Plausible(upload(167)) {
		t.Error("the 167s upload must fail the pre-download gate against the catalog 139s")
	}
	if !fileAccepted(t, p, 140) || fileAccepted(t, p, 167) {
		t.Error("the file-length gate must accept 140s and reject 167s against the catalog 139s")
	}
}

func TestPolicy_RefusesACandidateFarFromALengthItCanBeHeldTo(t *testing.T) {
	tests := []struct {
		name      string
		policy    matching.LengthPolicy
		candidate core.AudioCandidate
		want      bool
	}{
		{"a candidate that claims no length passes", newPolicy(139, 0), upload(0), true},
		{"an upload far from the saved length fails", newPolicy(139, 0), upload(400), false},
		{"an upload is not held to a resolved length alone", newPolicy(0, 139), upload(400), true},
		{"a resolved candidate is held to a resolved length alone", newPolicy(0, 139), lengthArtTrack(400), false},
		{"a resolved candidate near the resolved length passes", newPolicy(0, 139), lengthArtTrack(141), true},
		{"a resolved candidate passes when no length is known", newPolicy(0, 0), lengthArtTrack(400), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.policy.Plausible(tt.candidate); got != tt.want {
				t.Errorf("Plausible(%+v) = %v, want %v", tt.candidate, got, tt.want)
			}
		})
	}
}

func TestPolicy_AFileLengthIsJudgedOnlyAgainstAKnownLength(t *testing.T) {
	tests := []struct {
		name      string
		policy    matching.LengthPolicy
		candidate core.AudioCandidate
		want      bool
	}{
		{"an upload with a saved length", newPolicy(139, 0), upload(140), true},
		{"an upload with only a resolved length", newPolicy(0, 139), upload(140), true},
		{"an upload with no known length", newPolicy(0, 0), upload(140), false},
		{"a resolved candidate carries its own length", newPolicy(0, 0), lengthArtTrack(140), true},
		{"a resolved candidate without a length and no known length", newPolicy(0, 0), lengthArtTrack(0), false},
		{"an upload with only a doubted resolved length", doubtedPolicy(0), upload(140), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, got := tt.policy.FileJudge(tt.candidate); got != tt.want {
				t.Errorf("FileJudge(%+v) gave a judge = %v, want %v", tt.candidate, got, tt.want)
			}
		})
	}
}

func TestPolicy_AResolvedCandidatesFileIsHeldToItsOwnLengthFirst(t *testing.T) {
	tests := []struct {
		name       string
		policy     matching.LengthPolicy
		candidate  core.AudioCandidate
		actual     float64
		acceptable bool
		held       float64
	}{
		{"a file far from the candidate's own length", newPolicy(0, 0), lengthArtTrack(200), 230, false, 200},
		{"a file at the candidate's length with nothing else known", newPolicy(0, 0), lengthArtTrack(200), 202, true, 0},
		{"a file at the candidate's length but far from the saved length", newPolicy(300, 0), lengthArtTrack(200), 202, false, 300},
		{"a file at the candidate's length and the saved length", newPolicy(205, 0), lengthArtTrack(200), 202, true, 205},
		{"a resolved candidate that claims no length is held to the saved length", newPolicy(205, 0), lengthArtTrack(0), 260, false, 205},
		{"an upload is held to the saved length", newPolicy(205, 0), upload(260), 260, false, 205},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			judge, known := tt.policy.FileJudge(tt.candidate)
			if !known {
				t.Fatalf("FileJudge(%+v) gave no judge, want one", tt.candidate)
			}
			got := judge.Judge(music.KnownTrackLength(tt.actual))
			want := matching.FileLength{Probed: music.KnownTrackLength(tt.actual), HeldAgainst: music.KnownTrackLength(tt.held), Fits: tt.acceptable}
			if got != want {
				t.Errorf("Judge(%v) for %+v = %+v, want %+v", tt.actual, tt.candidate, got, want)
			}
		})
	}
}

func TestFileJudge_AnOfficialTrackIsHeldToItsOwnLengthAndTheTarget(t *testing.T) {
	tests := []struct {
		name                   string
		target, byline, actual float64
		want                   matching.FileLength
	}{
		{"file matches the official length and the target", 168, 168, 168, matching.FileLength{Probed: music.KnownTrackLength(168), HeldAgainst: music.KnownTrackLength(168), Fits: true}},
		{"file is shorter than the official length", 168, 168, 122, matching.FileLength{Probed: music.KnownTrackLength(122), HeldAgainst: music.KnownTrackLength(168)}},
		{"file matches the official length but is off the target", 122, 168, 168, matching.FileLength{Probed: music.KnownTrackLength(168), HeldAgainst: music.KnownTrackLength(122)}},
		{"file matches its byline but is 30 s off the catalog", 264, 294, 294, matching.FileLength{Probed: music.KnownTrackLength(294), HeldAgainst: music.KnownTrackLength(264)}},
		{"file matches its byline and the catalog", 264, 264, 264, matching.FileLength{Probed: music.KnownTrackLength(264), HeldAgainst: music.KnownTrackLength(264), Fits: true}},
		{"byline within tolerance of the target but the file is not", 264, 275, 283, matching.FileLength{Probed: music.KnownTrackLength(283), HeldAgainst: music.KnownTrackLength(264)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			judge, known := newPolicy(tt.target, 0).FileJudge(lengthArtTrack(tt.byline))
			if !known {
				t.Fatal("FileJudge gave no judge, want one")
			}

			if got := judge.Judge(music.KnownTrackLength(tt.actual)); got != tt.want {
				t.Errorf("Judge(%v) = %+v, want %+v", tt.actual, got, tt.want)
			}
		})
	}
}

func TestFileLength_TheReasonNamesTheProbedAndTheHeldLengthInWholeSeconds(t *testing.T) {
	length := matching.FileLength{Probed: music.KnownTrackLength(283.4), HeldAgainst: music.KnownTrackLength(263.6)}

	if got, want := length.Reason(), "duration 283s vs expected 264s"; got != want {
		t.Errorf("Reason = %q, want %q", got, want)
	}
}

func TestFileJudge_ANonFiniteFileLengthIsNeverAcceptable(t *testing.T) {
	judges := []struct {
		name      string
		policy    matching.LengthPolicy
		candidate core.AudioCandidate
	}{
		{"held to a saved length", newPolicy(200, 0), upload(0)},
		{"held to a resolved length", newPolicy(0, 200), upload(0)},
		{"held to a corroborated length", newPolicy(200, 200), upload(0)},
		{"held to the candidate's own length", newPolicy(0, 0), lengthArtTrack(200)},
	}
	for _, j := range judges {
		judge, known := j.policy.FileJudge(j.candidate)
		if !known {
			t.Fatalf("%s: FileJudge gave no judge, want one", j.name)
		}
		for _, actual := range []float64{math.Inf(1), math.Inf(-1), math.NaN()} {
			if judge.Judge(music.KnownTrackLength(actual)).Fits {
				t.Errorf("%s: Judge(%v) = acceptable, want refused: a probe that measured no finite length must never reach the stored length", j.name, actual)
			}
		}
	}
}

func TestFileJudge_AFileWithNoMeasuredLengthIsNotTheSameRecordingAsAShortTrack(t *testing.T) {
	judges := []struct {
		name      string
		policy    matching.LengthPolicy
		candidate core.AudioCandidate
	}{
		{"held to the candidate's own four seconds", newPolicy(0, 0), lengthArtTrack(4)},
		{"held to a corroborated four seconds", newPolicy(4, 4), upload(0)},
		{"held to a saved fifteen seconds in the loose window", newPolicy(15, 0), upload(0)},
		{"held to a resolved fifteen seconds in the loose window", newPolicy(0, 15), upload(0)},
	}
	for _, j := range judges {
		judge, known := j.policy.FileJudge(j.candidate)
		if !known {
			t.Fatalf("%s: FileJudge gave no judge, want one", j.name)
		}
		if judge.Judge(music.TrackLength{}).Fits {
			t.Errorf("%s: Judge(0) = acceptable, want refused: an unknown measurement is never a match", j.name)
		}
	}
}

func TestSameRecording_ComparesSecondsOnlyWhenBothAreKnownAndPlausible(t *testing.T) {
	tests := []struct {
		name             string
		expected, actual float64
		want             bool
	}{
		{"within five seconds", 100, 105, true},
		{"past five seconds", 100, 105.1, false},
		{"within three percent of a long track", 400, 412, true},
		{"unknown actual length", 4, 0, false},
		{"unknown expected length", 0, 4, false},
		{"negative actual length", 4, -1, false},
		{"not a number", 200, math.NaN(), false},
		{"longer than seven days", 7*24*60*60 - 1, 7*24*60*60 + 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := music.KnownTrackLength(tt.expected).SameRecording(music.KnownTrackLength(tt.actual)); got != tt.want {
				t.Errorf("SameRecording(%v, %v) = %v, want %v", tt.expected, tt.actual, got, tt.want)
			}
		})
	}
}
