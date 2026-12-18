package matching_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/domain"
	"altune/api/download/internal/service/matching"
	"testing"
)

var finesse = matching.TitleTarget{Title: "Finesse", Artist: "Bruno Mars"}

func finesseCandidate(url string, kind domain.CandidateKind, seconds float64) domain.AudioCandidate {
	return downloadtest.Candidate(
		url,
		downloadtest.WithTitle("Finesse"),
		downloadtest.WithArtists([]string{"Bruno Mars"}),
		downloadtest.WithKind(kind),
		downloadtest.WithDuration(seconds),
	)
}

func wantComparison(t *testing.T, got matching.CandidateComparison, pipelineURL, judgeURL string, verdict matching.ComparisonVerdict) {
	t.Helper()
	if got.PipelineURL != pipelineURL || got.JudgeURL != judgeURL || got.Verdict != verdict {
		t.Errorf("comparison = %+v, want pipeline %q, judge %q, verdict %s", got, pipelineURL, judgeURL, verdict)
	}
}

func TestCompare_TheCatalogPinIsJudgedAsThePinnedVideo(t *testing.T) {
	art := finesseCandidate("art", domain.KindArtTrack, 0)
	pin := finesseCandidate("pin", domain.KindCatalogPin, 0)

	got := matching.CompareCandidates(finesse, &pin, 0, []domain.AudioCandidate{art, pin})

	wantComparison(t, got, "pin", "pin", matching.VerdictAgree)
	if got.Reason == "" || got.Reason == "no candidate accepted" {
		t.Errorf("reason = %q, want the judge's own reason for the candidate it chose", got.Reason)
	}
}

func TestCompare_AnAbstainingJudgeIsNotADisagreement(t *testing.T) {
	upload := finesseCandidate("https://music.youtube.com/watch?v=up", domain.KindUpload, 0)

	got := matching.CompareCandidates(finesse, &upload, 191, []domain.AudioCandidate{upload})

	wantComparison(t, got, upload.URL, "", matching.VerdictJudgeAbstained)
	if got.Reason == "" {
		t.Error("an abstaining judge must say why")
	}
}

func TestCompare_OnlyTheKeptCandidateGainsTheProbedLength(t *testing.T) {
	target := matching.TitleTarget{Title: "Finesse", Artist: "Bruno Mars", Length: 300}
	kept := finesseCandidate("kept", domain.KindArtTrack, 0)
	other := finesseCandidate("other", domain.KindArtTrack, 0)

	got := matching.CompareCandidates(target, &kept, 191, []domain.AudioCandidate{kept, other})

	wantComparison(t, got, "kept", "other", matching.VerdictDisagree)
}

func TestCompare_APipelineThatKeptNothingFailed(t *testing.T) {
	art := finesseCandidate("art", domain.KindArtTrack, 0)

	got := matching.CompareCandidates(finesse, nil, 0, []domain.AudioCandidate{art})

	wantComparison(t, got, "", "art", matching.VerdictPipelineFailed)
}
