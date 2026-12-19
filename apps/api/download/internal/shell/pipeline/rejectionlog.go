package pipeline

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"altune/api/shared/ids"
	"fmt"
	"sort"
	"strings"
)

type RejectionStage string

const (
	RejectIdentity     RejectionStage = RejectionStage(matching.StageIdentity)
	RejectQualifier    RejectionStage = RejectionStage(matching.StageQualifier)
	RejectDownload     RejectionStage = "download"
	RejectDRM          RejectionStage = RejectionStage(matching.StageDRM)
	RejectPreview      RejectionStage = RejectionStage(matching.StagePreview)
	RejectDuration     RejectionStage = "duration"
	RejectUndecodable  RejectionStage = "undecodable"
	RejectFingerprint  RejectionStage = "fingerprint"
	RejectNotAttempted RejectionStage = "not_attempted"
	RejectCurrentFile  RejectionStage = "current_file"
)

type RejectionEntry struct {
	URL        string
	SourceKey  core.SourceKey
	Title      string
	Source     core.SourceName
	Stage      RejectionStage
	Reason     string
	Unmeasured bool
}

func rejectionOf(c core.AudioCandidate, stage RejectionStage, reason string) RejectionEntry {
	return RejectionEntry{URL: c.URL, SourceKey: c.SourceKey, Title: c.Title, Source: c.Source, Stage: stage, Reason: reason}
}

func SummarizeRejections(entries []RejectionEntry) string {
	if len(entries) == 0 {
		return ""
	}
	byStage, rejected, notTried := tally(finalStages(entries))
	if rejected == 0 {
		return fmt.Sprintf("%d %s not tried", notTried, candidateNoun(notTried))
	}
	summary := fmt.Sprintf("all %d %s rejected (%s)", rejected, candidateNoun(rejected), stageCounts(byStage))
	if notTried > 0 {
		summary += fmt.Sprintf(", %d not tried", notTried)
	}
	return summary
}

func finalStages(entries []RejectionEntry) map[string]RejectionStage {
	final := make(map[string]RejectionStage, len(entries))
	for i, e := range entries {
		key := candidateKey(i, e)
		_, seen := final[key]
		switch {
		case e.Stage != RejectNotAttempted:
			final[key] = e.Stage
		case !seen:
			final[key] = ""
		}
	}
	return final
}

func candidateKey(i int, e RejectionEntry) string {
	if e.SourceKey != "" {
		return string(e.SourceKey)
	}
	if e.URL != "" {
		return e.URL
	}
	return fmt.Sprintf("#%d", i)
}

func tally(final map[string]RejectionStage) (byStage map[string]int, rejected, notTried int) {
	byStage = make(map[string]int, len(final))
	for _, stage := range final {
		if stage == "" {
			notTried++
			continue
		}
		byStage[string(stage)]++
		rejected++
	}
	return byStage, rejected, notTried
}

func stageCounts(byStage map[string]int) string {
	stages := make([]string, 0, len(byStage))
	for stage := range byStage {
		stages = append(stages, stage)
	}
	sort.Strings(stages)
	parts := make([]string, 0, len(stages))
	for _, stage := range stages {
		parts = append(parts, fmt.Sprintf("%d %s", byStage[stage], stage))
	}
	return strings.Join(parts, ", ")
}

func candidateNoun(n int) string {
	if n == 1 {
		return "candidate"
	}
	return "candidates"
}

func (s RejectionStage) lasting() bool {
	return s != RejectDownload && s != RejectNotAttempted && s != RejectCurrentFile
}

func LastingRejections(entries []RejectionEntry, trackID ids.TrackId, basis core.RejectionBasis) []core.CandidateRejectionRecord {
	recs := make([]core.CandidateRejectionRecord, 0, len(entries))
	for _, e := range entries {
		if !e.Stage.lasting() || e.Unmeasured || e.SourceKey == "" {
			continue
		}
		recs = append(recs, core.CandidateRejectionRecord{
			TrackID:   trackID,
			SourceKey: e.SourceKey,
			Reason:    string(e.Stage),
			Detail:    e.Reason,
			Basis:     basis,
		})
	}
	return recs
}
