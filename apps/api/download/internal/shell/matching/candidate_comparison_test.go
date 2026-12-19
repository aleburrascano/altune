package matching_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"testing"
)

var finesse = matching.TitleTarget{Title: "Finesse", Artist: "Bruno Mars"}

func finesseCandidate(url string, kind core.CandidateKind, seconds float64) core.AudioCandidate {
	return downloadtest.Candidate(
		url,
		downloadtest.WithTitle("Finesse"),
		downloadtest.WithArtists([]string{"Bruno Mars"}),
		downloadtest.WithKind(kind),
		downloadtest.WithDuration(seconds),
	)
}

func wantComparison(t *testing.T, got, want matching.CandidateComparison) {
	t.Helper()
	want.Reason = got.Reason
	if got != want {
		t.Errorf("comparison = %+v, want %+v", got, want)
	}
}

func TestCompare_TheCatalogPinIsJudgedAsThePinnedVideo(t *testing.T) {
	art := finesseCandidate("art", core.KindOfficialAudio, 0)
	pin := finesseCandidate("pin", core.KindCatalogPin, 0)

	got := matching.CompareCandidates(finesse, matching.KeptCandidate{Candidate: &pin}, []core.AudioCandidate{art, pin})

	wantComparison(t, got, matching.CandidateComparison{PipelineURL: "pin", JudgeURL: "pin", Verdict: matching.VerdictAgree})
	if got.Reason == "" || got.Reason == "no candidate accepted" {
		t.Errorf("reason = %q, want the judge's own reason for the candidate it chose", got.Reason)
	}
}

func TestCompare_AnAbstainingJudgeIsNotADisagreement(t *testing.T) {
	upload := finesseCandidate("https://music.youtube.com/watch?v=up", core.KindUpload, 0)

	got := matching.CompareCandidates(finesse, matching.KeptCandidate{Candidate: &upload, ProbedSeconds: 191}, []core.AudioCandidate{upload})

	wantComparison(t, got, matching.CandidateComparison{PipelineURL: upload.URL, JudgeURL: "", Verdict: matching.VerdictJudgeAbstained})
	if got.Reason == "" {
		t.Error("an abstaining judge must say why")
	}
}

func TestCompare_OnlyTheKeptCandidateGainsTheProbedLength(t *testing.T) {
	target := matching.TitleTarget{Title: "Finesse", Artist: "Bruno Mars", LengthSeconds: 300}
	kept := finesseCandidate("kept", core.KindOfficialAudio, 0)
	other := finesseCandidate("other", core.KindOfficialAudio, 0)

	got := matching.CompareCandidates(target, matching.KeptCandidate{Candidate: &kept, ProbedSeconds: 191}, []core.AudioCandidate{kept, other})

	wantComparison(t, got, matching.CandidateComparison{PipelineURL: "kept", JudgeURL: "other", Verdict: matching.VerdictDisagree})
}

func TestCompare_APipelineThatKeptNothingFailed(t *testing.T) {
	art := finesseCandidate("art", core.KindOfficialAudio, 0)

	got := matching.CompareCandidates(finesse, matching.KeptCandidate{}, []core.AudioCandidate{art})

	wantComparison(t, got, matching.CandidateComparison{PipelineURL: "", JudgeURL: "art", Verdict: matching.VerdictPipelineFailed})
}
