package pipeline_test

import (
	"altune/api/download/internal/adapters/sourcekey"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/pipeline"
	"altune/api/shared/ids"
	"altune/api/shared/ids/idstest"
	"testing"
)

var rejectionTrack = ids.TrackIdFromUUID(idstest.Named("t1"))

func TestSummarizeRejections_CountsEachStageInAlphabeticalOrder(t *testing.T) {
	tests := []struct {
		name string
		in   []pipeline.RejectionEntry
		want string
	}{
		{"none", nil, ""},
		{"one", []pipeline.RejectionEntry{{Stage: pipeline.RejectIdentity}}, "all 1 candidate rejected (1 identity)"},
		{
			"grouped and sorted",
			[]pipeline.RejectionEntry{{Stage: pipeline.RejectIdentity}, {Stage: pipeline.RejectDuration}, {Stage: pipeline.RejectIdentity}},
			"all 3 candidates rejected (1 duration, 2 identity)",
		},
		{
			"every stage that reaches a failure reason",
			[]pipeline.RejectionEntry{
				{Stage: pipeline.RejectFingerprint},
				{Stage: pipeline.RejectDownload},
				{Stage: pipeline.RejectUndecodable},
				{Stage: pipeline.RejectDuration},
				{Stage: pipeline.RejectIdentity},
				{Stage: pipeline.RejectDownload},
			},
			"all 6 candidates rejected (2 download, 1 duration, 1 fingerprint, 1 identity, 1 undecodable)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pipeline.SummarizeRejections(tt.in); got != tt.want {
				t.Errorf("Summary = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSummary_UntriedAndDuplicatesAreNotCountedAsRejected(t *testing.T) {
	tests := []struct {
		name string
		in   []pipeline.RejectionEntry
		want string
	}{
		{"same source in both tiers counts once, last real stage wins", []pipeline.RejectionEntry{
			{URL: "yt:a", SourceKey: sourcekey.Of("yt:a"), Stage: pipeline.RejectIdentity},
			{URL: "yt:a", SourceKey: sourcekey.Of("yt:a"), Stage: pipeline.RejectDownload},
		}, "all 1 candidate rejected (1 download)"},
		{"untried reported apart", []pipeline.RejectionEntry{
			{URL: "yt:a", SourceKey: sourcekey.Of("yt:a"), Stage: pipeline.RejectDownload},
			{URL: "yt:b", SourceKey: sourcekey.Of("yt:b"), Stage: pipeline.RejectDownload},
			{URL: "yt:c", SourceKey: sourcekey.Of("yt:c"), Stage: pipeline.RejectNotAttempted},
			{URL: "yt:d", SourceKey: sourcekey.Of("yt:d"), Stage: pipeline.RejectNotAttempted},
			{URL: "yt:d", SourceKey: sourcekey.Of("yt:d"), Stage: pipeline.RejectNotAttempted},
		}, "all 2 candidates rejected (2 download), 2 not tried"},
		{"skipped after being judged stays judged", []pipeline.RejectionEntry{
			{URL: "yt:a", SourceKey: sourcekey.Of("yt:a"), Stage: pipeline.RejectIdentity},
			{URL: "yt:a", SourceKey: sourcekey.Of("yt:a"), Stage: pipeline.RejectNotAttempted},
		}, "all 1 candidate rejected (1 identity)"},
		{"only untried", []pipeline.RejectionEntry{
			{URL: "yt:a", SourceKey: sourcekey.Of("yt:a"), Stage: pipeline.RejectNotAttempted},
		}, "1 candidate not tried"},
		{"several untried", []pipeline.RejectionEntry{
			{URL: "yt:a", SourceKey: sourcekey.Of("yt:a"), Stage: pipeline.RejectNotAttempted},
			{URL: "yt:b", SourceKey: sourcekey.Of("yt:b"), Stage: pipeline.RejectNotAttempted},
		}, "2 candidates not tried"},
		{"url-less entries count on their own", []pipeline.RejectionEntry{
			{Stage: pipeline.RejectIdentity}, {Stage: pipeline.RejectIdentity},
		}, "all 2 candidates rejected (2 identity)"},
		{"two spellings of one video count once", []pipeline.RejectionEntry{
			{URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ", SourceKey: sourcekey.Of("https://www.youtube.com/watch?v=dQw4w9WgXcQ"), Stage: pipeline.RejectIdentity},
			{URL: "https://music.youtube.com/watch?v=dQw4w9WgXcQ", SourceKey: sourcekey.Of("https://music.youtube.com/watch?v=dQw4w9WgXcQ"), Stage: pipeline.RejectDuration},
		}, "all 1 candidate rejected (1 duration)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pipeline.SummarizeRejections(tt.in); got != tt.want {
				t.Errorf("Summary = %q, want %q", got, tt.want)
			}
		})
	}
}

const rejectedURL = "https://youtube.com/watch?v=aaaaaaaaaaa"

func TestStage_NamesStoredInAcquisitionRejectionsStayStable(t *testing.T) {
	stored := map[pipeline.RejectionStage]string{
		pipeline.RejectIdentity:    "identity",
		pipeline.RejectQualifier:   "qualifier",
		pipeline.RejectDRM:         "drm",
		pipeline.RejectPreview:     "preview",
		pipeline.RejectDuration:    "duration",
		pipeline.RejectUndecodable: "undecodable",
		pipeline.RejectFingerprint: "fingerprint",
	}
	for stage, reason := range stored {
		recs := pipeline.LastingRejections([]pipeline.RejectionEntry{{URL: rejectedURL, SourceKey: sourcekey.Of(rejectedURL), Stage: stage}}, rejectionTrack, core.RejectionBasis{})
		if len(recs) != 1 || recs[0].Reason != reason {
			t.Errorf("stage %q stored as %+v, want one download_rejections row with reason %q", stage, recs, reason)
		}
	}

	for _, stage := range []pipeline.RejectionStage{pipeline.RejectDownload, pipeline.RejectNotAttempted, pipeline.RejectCurrentFile} {
		if recs := pipeline.LastingRejections([]pipeline.RejectionEntry{{URL: rejectedURL, SourceKey: sourcekey.Of(rejectedURL), Stage: stage}}, rejectionTrack, core.RejectionBasis{}); len(recs) != 0 {
			t.Errorf("stage %q stored as %+v, want no row: it says nothing lasting about the source", stage, recs)
		}
	}
}

func TestLasting_KeepsFingerprintAndDropsTransientStages(t *testing.T) {
	entries := []pipeline.RejectionEntry{
		{URL: "https://youtube.com/watch?v=aaaaaaaaaaa", SourceKey: sourcekey.Of("https://youtube.com/watch?v=aaaaaaaaaaa"), Stage: pipeline.RejectFingerprint, Reason: "other version"},
		{URL: "https://youtube.com/watch?v=bbbbbbbbbbb", SourceKey: sourcekey.Of("https://youtube.com/watch?v=bbbbbbbbbbb"), Stage: pipeline.RejectDownload, Reason: "download failed"},
		{URL: "https://youtube.com/watch?v=ccccccccccc", SourceKey: sourcekey.Of("https://youtube.com/watch?v=ccccccccccc"), Stage: pipeline.RejectNotAttempted, Reason: "skipped"},
	}

	recs := pipeline.LastingRejections(entries, rejectionTrack, core.RejectionBasis{})

	if len(recs) != 1 || recs[0].Reason != "fingerprint" || recs[0].TrackID != rejectionTrack ||
		recs[0].SourceKey != sourcekey.Of("https://youtube.com/watch?v=aaaaaaaaaaa") || recs[0].Detail != "other version" {
		t.Errorf("records = %+v, want only the fingerprint rejection", recs)
	}
}

func TestLasting_CarriesTheRunsBasis(t *testing.T) {
	basis := core.RejectionBasis{ExpectedSeconds: 322, ReferenceMBID: "mbid-1"}

	recs := pipeline.LastingRejections([]pipeline.RejectionEntry{{URL: "https://youtube.com/watch?v=aaaaaaaaaaa", SourceKey: sourcekey.Of("https://youtube.com/watch?v=aaaaaaaaaaa"), Stage: pipeline.RejectDuration, Reason: "too short"}}, rejectionTrack, basis)

	if len(recs) != 1 || recs[0].Basis != basis {
		t.Errorf("records = %+v, want one carrying basis %+v", recs, basis)
	}
}

func TestLasting_DropsAnUnmeasuredDuration(t *testing.T) {
	entries := []pipeline.RejectionEntry{
		{URL: "https://youtube.com/watch?v=aaaaaaaaaaa", SourceKey: sourcekey.Of("https://youtube.com/watch?v=aaaaaaaaaaa"), Stage: pipeline.RejectDuration, Reason: "search duration 30s vs expected 200s", Unmeasured: true},
		{URL: "https://youtube.com/watch?v=bbbbbbbbbbb", SourceKey: sourcekey.Of("https://youtube.com/watch?v=bbbbbbbbbbb"), Stage: pipeline.RejectDuration, Reason: "duration 30s vs expected 200s"},
	}

	recs := pipeline.LastingRejections(entries, rejectionTrack, core.RejectionBasis{})

	if len(recs) != 1 || recs[0].SourceKey != sourcekey.Of("https://youtube.com/watch?v=bbbbbbbbbbb") {
		t.Errorf("records = %+v, want only the measured duration rejection", recs)
	}
}

func TestLasting_DropsAnEntryWithNoSourceKey(t *testing.T) {
	if recs := pipeline.LastingRejections([]pipeline.RejectionEntry{{Stage: pipeline.RejectFingerprint}}, rejectionTrack, core.RejectionBasis{}); len(recs) != 0 {
		t.Errorf("records = %+v, want none: a row needs a source key", recs)
	}
}
