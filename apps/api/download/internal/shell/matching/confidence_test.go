package matching_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/adapters/youtubemusic"
	"altune/api/download/internal/adapters/ytmsearch"
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"context"
	"testing"

	"pgregory.net/rapid"
)

const (
	channelTopic  = "topic"
	channelArtist = "artist"
	channelOther  = "other"

	confidenceFloor = 0.5
)

func TestSourceKindOf_AnUnprovenUploadIsAFanUpload(t *testing.T) {
	cases := []struct {
		name    string
		kind    core.CandidateKind
		omv     bool
		channel string
		want    core.SourceKind
	}{
		{"art track", core.KindOfficialAudio, false, channelOther, core.OfficialAudio},
		{"observed official video", core.KindPinnedVideo, true, channelOther, core.OfficialVideo},
		{"pinned video of an unknown type is not official", core.KindPinnedVideo, false, channelTopic, core.FanUpload},
		{"upload from the artist's channel", core.KindUpload, false, channelArtist, core.LabelUpload},
		{"upload from a topic channel", core.KindUpload, false, channelTopic, core.LabelUpload},
		{"upload from any other channel", core.KindUpload, false, channelOther, core.FanUpload},
		{"catalog pin is not assumed official", core.KindCatalogPin, false, channelTopic, core.FanUpload},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := matching.SourceKindOf(downloadtest.Candidate("", downloadtest.WithKind(tc.kind), downloadtest.WithObservedOfficialVideo(tc.omv)), tc.channel); got != tc.want {
				t.Errorf("SourceKindOf = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFingerprintOf_AnUnknownVerdictIsSilent(t *testing.T) {
	cases := map[matching.StoredVerdict]core.FingerprintResult{
		matching.VerdictHard:          core.FingerprintMatches,
		matching.VerdictSoft:          core.FingerprintApproximates,
		matching.VerdictOtherVersion:  core.FingerprintContradicts,
		matching.VerdictDifferentSong: core.FingerprintUnsupported,
		matching.VerdictUnknown:       core.FingerprintSilent,
		"":                            core.FingerprintSilent,
	}
	for verdict, want := range cases {
		if got := matching.FingerprintOf(verdict); got != want {
			t.Errorf("FingerprintOf(%q) = %v, want %v", verdict, got, want)
		}
	}
}

func TestScoreConfidence_WeighsTheVerdictThenTheChannelLengthAndQualifiers(t *testing.T) {
	tests := []struct {
		name  string
		e     core.AcquisitionEvidence
		track float64
		want  float64
	}{
		{"hard", core.AcquisitionEvidence{Verdict: "hard", FingerprintScore: 0.97}, 204, 0.95},
		{"soft", core.AcquisitionEvidence{Verdict: "soft", FingerprintScore: 0.95}, 204, 0.85},
		{"hard with a low score", core.AcquisitionEvidence{Verdict: "hard", FingerprintScore: 0.8}, 204, 0.85},
		{"soft with a low score stays at the unknown cap", core.AcquisitionEvidence{Verdict: "soft", FingerprintScore: 0.8}, 204, 0.8},
		{"hard at exactly the low-score cutoff keeps full confidence", core.AcquisitionEvidence{Verdict: "hard", FingerprintScore: 0.92}, 204, 0.95},
		{"hard with no score recorded", core.AcquisitionEvidence{Verdict: "hard"}, 204, 0.95},
		{"topic one second off", core.AcquisitionEvidence{Verdict: "unknown", Channel: channelTopic, DurationDeltaSeconds: secs(1)}, 204, 0.7},
		{"other channel twenty seconds off", core.AcquisitionEvidence{Verdict: "unknown", Channel: channelOther, DurationDeltaSeconds: secs(20)}, 204, 0.2},
		{"artist channel on the spot", core.AcquisitionEvidence{Verdict: "unknown", Channel: channelArtist, DurationDeltaSeconds: secs(0)}, 204, 0.7},
		{"no fingerprint run", core.AcquisitionEvidence{Channel: channelTopic, DurationDeltaSeconds: secs(-1)}, 204, 0.7},
		{"topic twenty seconds short earns no length bonus", core.AcquisitionEvidence{Channel: channelTopic, DurationDeltaSeconds: secs(-20)}, 204, 0.5},
		{"loose duration window", core.AcquisitionEvidence{Channel: channelOther, DurationDeltaSeconds: secs(10)}, 204, 0.3},
		{"loose window grows with the track", core.AcquisitionEvidence{Channel: channelOther, DurationDeltaSeconds: secs(20)}, 400, 0.3},
		{"qualifier costs 0.2", core.AcquisitionEvidence{Channel: channelTopic, DurationDeltaSeconds: secs(0), Qualifiers: []string{"radio edit"}}, 204, 0.5},
		{"resolved adds 0.1 and the cap holds", core.AcquisitionEvidence{Channel: channelTopic, Resolved: true, DurationDeltaSeconds: secs(0)}, 204, 0.8},
		{"unknown length earns no length bonus", core.AcquisitionEvidence{Verdict: "unknown", Channel: channelTopic}, 204, 0.5},
		{"never below zero", core.AcquisitionEvidence{Channel: channelOther, DurationDeltaSeconds: secs(90), Qualifiers: []string{"edit"}}, 204, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := matching.ScoreConfidence(tt.e, tt.track); got != tt.want {
				t.Errorf("ScoreConfidence = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestScoreConfidence_ALengthExactlyAtEachToleranceEarnsThatTiersBonus(t *testing.T) {
	const short, long = 204.0, 400.0
	const nudge = 0.01
	const tight, loose, none = 0.4, 0.3, 0.2
	tightEdge := core.LengthTight.Allowance(short)
	looseSlackEdge := core.LengthLoose.Allowance(short)
	looseFractionEdge := core.LengthLoose.Allowance(long)
	cases := []struct {
		name  string
		delta float64
		track float64
		want  float64
	}{
		{"exactly the tight allowance long", tightEdge, short, tight},
		{"exactly the tight allowance short", -tightEdge, short, tight},
		{"just inside the tight allowance", tightEdge - nudge, short, tight},
		{"just past the tight allowance", tightEdge + nudge, short, loose},
		{"exactly the loose allowance's slack long", looseSlackEdge, short, loose},
		{"exactly the loose allowance's slack short", -looseSlackEdge, short, loose},
		{"just inside the loose allowance's slack", looseSlackEdge - nudge, short, loose},
		{"just past the loose allowance's slack", looseSlackEdge + nudge, short, none},
		{"exactly the loose allowance's share of a long track long", looseFractionEdge, long, loose},
		{"exactly the loose allowance's share of a long track short", -looseFractionEdge, long, loose},
		{"just inside the loose allowance's share of a long track", looseFractionEdge - nudge, long, loose},
		{"just past the loose allowance's share of a long track", looseFractionEdge + nudge, long, none},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := core.AcquisitionEvidence{Channel: channelOther, DurationDeltaSeconds: secs(tc.delta)}
			if got := matching.ScoreConfidence(e, tc.track); got != tc.want {
				t.Errorf("ScoreConfidence(%v s off a %v s track) = %v, want %v", tc.delta, tc.track, got, tc.want)
			}
		})
	}
}

func TestScoreConfidence_RanksHardOverSoftOverEveryUnknown(t *testing.T) {
	best := matching.ScoreConfidence(core.AcquisitionEvidence{Channel: channelTopic, Resolved: true, DurationDeltaSeconds: secs(0)}, 204)
	hard := matching.ScoreConfidence(core.AcquisitionEvidence{Verdict: "hard", FingerprintScore: 0.5}, 204)
	soft := matching.ScoreConfidence(core.AcquisitionEvidence{Verdict: "soft", FingerprintScore: 0.5}, 204)
	if !(hard > soft && soft >= best) {
		t.Errorf("hard %v, soft %v, best unknown %v: want hard > soft >= unknown", hard, soft, best)
	}
}

type tornerWatch struct{}

func (tornerWatch) Watch(context.Context, youtube.VideoID) (ytmsearch.Watch, error) {
	return ytmsearch.Watch{
		VideoID: "UeGkPDoLKjI",
		Title:   "Tornerò",
		Artists: []string{"I Santo California"},
		Type:    ytmsearch.VideoTypeAudioOnly,
	}, nil
}

func TestScoreConfidence_ATopicChannelTrackSixSecondsShortClearsTheFloor(t *testing.T) {
	req := core.FindRequest{
		Title:          "Tornerò",
		Artist:         "I Santo California",
		CatalogSources: []core.CatalogSource{{Provider: "youtube", ExternalID: "UeGkPDoLKjI"}},
	}
	found, err := youtubemusic.NewSource(nil, tornerWatch{}).Find(t.Context(), req)
	if err != nil || len(found) != 1 {
		t.Fatalf("Find = %+v, %v", found, err)
	}
	observed := core.AcquisitionEvidence{
		Channel:              channelTopic,
		Resolved:             found[0].IsResolved(),
		DurationDeltaSeconds: secs(-6.08),
		SourceTitle:          found[0].Title,
	}

	if got := matching.ScoreConfidence(observed, 245); got < confidenceFloor {
		t.Errorf("confidence = %v, want at least the %v floor", got, confidenceFloor)
	}
}

func secs(v float64) *float64 { return &v }

func TestScoreConfidence_AnUnknownVerdictScoresFromZeroToTheUnknownCap(t *testing.T) {
	lowest := core.AcquisitionEvidence{Channel: channelOther, DurationDeltaSeconds: secs(90), Qualifiers: []string{"edit"}}
	highest := core.AcquisitionEvidence{Channel: channelTopic, Resolved: true, DurationDeltaSeconds: secs(0)}
	unknownCap := matching.ScoreConfidence(core.AcquisitionEvidence{Verdict: "soft", FingerprintScore: 0.5}, 204)

	if got := matching.ScoreConfidence(lowest, 204); got != 0 {
		t.Errorf("lowest unknown score = %v, want 0: a constant change that drops it below 0 needs the zero clamp back", got)
	}
	if got := matching.ScoreConfidence(highest, 204); got != unknownCap {
		t.Errorf("highest unknown score = %v, want the unknown cap %v that a weak soft match falls to: a constant change that splits them needs the cap back", got, unknownCap)
	}
}

func drawUnmatchedEvidence(t *rapid.T) core.AcquisitionEvidence {
	e := core.AcquisitionEvidence{
		Verdict:  rapid.SampledFrom([]string{"", "unknown", "other_version", "different_song", "contradicted", "not-a-verdict"}).Draw(t, "verdict"),
		Channel:  rapid.SampledFrom([]string{channelTopic, channelArtist, channelOther, ""}).Draw(t, "channel"),
		Resolved: rapid.Bool().Draw(t, "resolved"),
	}
	if rapid.Bool().Draw(t, "length known") {
		e.DurationDeltaSeconds = secs(rapid.Float64Range(-600, 600).Draw(t, "delta"))
	}
	if rapid.Bool().Draw(t, "qualified") {
		e.Qualifiers = []string{"live"}
	}
	return e
}

func drawTrackSeconds(t *rapid.T) float64 {
	return rapid.Float64Range(30, 900).Draw(t, "track seconds")
}

func TestScoreConfidence_AnUnmatchedFileScoresWithinZeroAndTheUnknownCap(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		e := drawUnmatchedEvidence(t)

		if score := matching.ScoreConfidence(e, drawTrackSeconds(t)); score < 0 || score > 0.8 {
			t.Fatalf("unmatched score %v for %+v, want within [0, 0.8], the unknown cap", score, e)
		}
	})
}

func TestScoreConfidence_AFingerprintMatchNeverScoresBelowAnUnmatchedFile(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		track := drawTrackSeconds(t)
		unmatched := matching.ScoreConfidence(drawUnmatchedEvidence(t), track)
		verdict := rapid.SampledFrom([]string{"hard", "soft"}).Draw(t, "verdict")

		matched := matching.ScoreConfidence(core.AcquisitionEvidence{Verdict: verdict, FingerprintScore: rapid.Float64Range(0, 1).Draw(t, "score")}, track)

		if matched < unmatched || matched > 0.95 {
			t.Fatalf("%s match scored %v against unmatched %v, want at least the unmatched score and at most 0.95", verdict, matched, unmatched)
		}
	})
}

func TestScoreConfidence_TheScoreNeverRisesAsTheLengthGapGrows(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		e, track := drawUnmatchedEvidence(t), drawTrackSeconds(t)
		near := rapid.Float64Range(0, 600).Draw(t, "gap")
		far := near + rapid.Float64Range(0, 300).Draw(t, "more off")
		sign := rapid.SampledFrom([]float64{-1, 1}).Draw(t, "sign")
		e.DurationDeltaSeconds = secs(sign * near)
		farther := e
		farther.DurationDeltaSeconds = secs(sign * far)

		if before, after := matching.ScoreConfidence(e, track), matching.ScoreConfidence(farther, track); after > before {
			t.Fatalf("score rose from %v to %v as the length gap grew from %v to %v", before, after, near, far)
		}
	})
}

func TestScoreConfidence_OnlyTheSizeOfTheLengthGapCounts(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		e, track := drawUnmatchedEvidence(t), drawTrackSeconds(t)
		gap := rapid.Float64Range(0, 600).Draw(t, "gap")
		short, long := e, e
		short.DurationDeltaSeconds, long.DurationDeltaSeconds = secs(-gap), secs(gap)

		if a, b := matching.ScoreConfidence(short, track), matching.ScoreConfidence(long, track); a != b {
			t.Fatalf("a file %v s short scored %v and one %v s long scored %v, want the same", gap, a, gap, b)
		}
	})
}

func TestScoreConfidence_ATrustedChannelAResolvedCandidateAndNoQualifierNeverLowerTheScore(t *testing.T) {
	better := map[string]func(*core.AcquisitionEvidence){
		"topic channel": func(e *core.AcquisitionEvidence) { e.Channel = channelTopic },
		"resolved":      func(e *core.AcquisitionEvidence) { e.Resolved = true },
		"no qualifier":  func(e *core.AcquisitionEvidence) { e.Qualifiers = nil },
	}
	for name, improve := range better {
		t.Run(name, func(t *testing.T) {
			rapid.Check(t, func(t *rapid.T) {
				e, track := drawUnmatchedEvidence(t), drawTrackSeconds(t)
				improved := e
				improve(&improved)

				if before, after := matching.ScoreConfidence(e, track), matching.ScoreConfidence(improved, track); after < before {
					t.Fatalf("%s scored %v, below %v for %+v", name, after, before, e)
				}
			})
		})
	}
}
