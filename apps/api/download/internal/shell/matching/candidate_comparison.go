package matching

import (
	"altune/api/download/internal/core"
)

type ComparisonVerdict string

const (
	VerdictAgree          ComparisonVerdict = "agree"
	VerdictDisagree       ComparisonVerdict = "disagree"
	VerdictJudgeAbstained ComparisonVerdict = "judge_abstained"
	VerdictPipelineFailed ComparisonVerdict = "pipeline_failed"
)

type CandidateComparison struct {
	PipelineURL string
	JudgeURL    string
	Reason      string
	Verdict     ComparisonVerdict
}

func CompareCandidates(target TitleTarget, kept *core.AudioCandidate, keptProbedSeconds float64, candidates []core.AudioCandidate) CandidateComparison {
	keptURL := ""
	if kept != nil {
		keptURL = kept.URL
	}
	judgeURL, reason := "", "no candidate accepted"
	if best, decision, found := ChooseTitle(target, observed(candidates, keptURL, keptProbedSeconds)); found {
		judgeURL, reason = best.URL, decision.Reason
	}
	return CandidateComparison{
		PipelineURL: keptURL,
		JudgeURL:    judgeURL,
		Reason:      reason,
		Verdict:     verdictOf(kept != nil, keptURL, judgeURL),
	}
}

func verdictOf(keptAny bool, keptURL, judgeURL string) ComparisonVerdict {
	switch {
	case !keptAny:
		return VerdictPipelineFailed
	case judgeURL == "":
		return VerdictJudgeAbstained
	case judgeURL == keptURL:
		return VerdictAgree
	default:
		return VerdictDisagree
	}
}

func observed(candidates []core.AudioCandidate, keptURL string, keptProbedSeconds float64) []TitleCandidate {
	out := make([]TitleCandidate, 0, len(candidates))
	for _, c := range candidates {
		length := c.Duration.Seconds()
		if !c.Duration.Known() && keptURL != "" && c.URL == keptURL {
			length = keptProbedSeconds
		}
		out = append(out, TitleCandidate{
			URL:      c.URL,
			Kind:     kindOf(c.Kind),
			Title:    c.Title,
			Artists:  c.Artists,
			Album:    c.Album,
			Length:   length,
			Explicit: c.Explicit,
		})
	}
	return out
}

func kindOf(k core.CandidateKind) TitleKind {
	switch k {
	case core.KindArtTrack:
		return TitleArtTrack
	case core.KindPinnedVideo, core.KindCatalogPin:
		return TitlePinnedVideo
	case core.KindUpload:
		return TitleUpload
	}
	return TitleUpload
}
