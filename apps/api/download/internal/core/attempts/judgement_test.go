package attempts_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/attempts"
	"altune/api/download/internal/core/matching"
	"altune/api/shared/music"
	"testing"
)

func fetchedFile(verdict matching.StoredVerdict, qualifiers []string, expected, probed float64) attempts.FetchedFile {
	evidence := core.AcquisitionEvidence{Verdict: string(verdict), Qualifiers: qualifiers}
	if expected > 0 && probed > 0 {
		delta := probed - expected
		evidence.DurationDeltaSeconds = &delta
	}
	return attempts.FetchedFile{Evidence: evidence, Expected: music.KnownTrackLength(expected), Probed: music.KnownTrackLength(probed)}
}

var radioEdit = []string{"radio edit"}

func TestJudge_AFingerprintedFileOfTheSongIsAcceptedAndAnUnknownOneIsHeld(t *testing.T) {
	tests := []struct {
		name    string
		verdict matching.StoredVerdict
		want    attempts.Status
	}{
		{"a hard match is accepted", matching.VerdictHard, attempts.Accepted},
		{"a soft match is accepted", matching.VerdictSoft, attempts.Accepted},
		{"an unknown verdict is held for the floor", matching.VerdictUnknown, attempts.Held},
		{"a file the fingerprint never judged is accepted", "", attempts.Accepted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := attempts.Judge(fetchedFile(tt.verdict, nil, 200, 200))

			if got.Status != tt.want || got.Refusal != "" {
				t.Errorf("Judge = %+v, want status %v and no refusal", got, tt.want)
			}
		})
	}
}

func TestJudge_AFileOfTheSongIsNotRefusedForItsLengthHere(t *testing.T) {
	got := attempts.Judge(fetchedFile(matching.VerdictHard, nil, 200, 260))

	if got.Status != attempts.Accepted {
		t.Errorf("Judge = %+v, want accepted: the probed-length gate runs before the judgement", got)
	}
}

func TestJudge_AnOtherVersionIsHeldOrRefusedByItsProbedLength(t *testing.T) {
	tests := []struct {
		name    string
		verdict matching.StoredVerdict
		probed  float64
		want    attempts.Status
		refusal string
	}{
		{"on length is held", matching.VerdictUnknown, 203, attempts.Held, ""},
		{"exactly the 5s allowance long is held", matching.VerdictUnknown, 205, attempts.Held, ""},
		{"exactly the 6s allowance long is held", matching.VerdictUnknown, 206, attempts.Held, ""},
		{"exactly the 6s allowance short is held", matching.VerdictUnknown, 194, attempts.Held, ""},
		{"just past the allowance long is refused", matching.VerdictUnknown, 206.5, attempts.Refused, "other version 6s off the expected length"},
		{"just past the allowance short is refused", matching.VerdictUnknown, 193.5, attempts.Refused, "other version -6s off the expected length"},
		{"inside the loose window but past the allowance is refused", matching.VerdictUnknown, 214, attempts.Refused, "other version 14s off the expected length"},
		{"a fingerprinted other version on length is still only held", matching.VerdictHard, 200, attempts.Held, ""},
		{"a fingerprinted other version off length is refused", matching.VerdictHard, 230, attempts.Refused, "other version 30s off the expected length"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := attempts.Judge(fetchedFile(tt.verdict, radioEdit, 200, tt.probed))

			if got.Status != tt.want || got.Refusal != tt.refusal || !got.Standing.OtherVersion {
				t.Errorf("Judge = %+v, want status %v, refusal %q, other version", got, tt.want, tt.refusal)
			}
		})
	}
}

func TestJudge_AnOtherVersionWithNoLengthToHoldItToIsRefused(t *testing.T) {
	tests := []struct {
		name             string
		expected, probed float64
	}{
		{"no expected length", 0, 236},
		{"no probed length", 236, 0},
		{"neither length", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := attempts.Judge(fetchedFile(matching.VerdictHard, radioEdit, tt.expected, tt.probed))

			if got.Status != attempts.Refused || got.Refusal != attempts.OtherVersionLengthUnknown {
				t.Errorf("Judge = %+v, want refused as %q", got, attempts.OtherVersionLengthUnknown)
			}
		})
	}
}

func TestJudge_AFileFromAnOfficialChannelStandsAboveTheSameFileFromAnyOther(t *testing.T) {
	official := fetchedFile(matching.VerdictUnknown, radioEdit, 200, 201)
	official.Evidence.Channel = matching.ChannelOfficial
	other := fetchedFile(matching.VerdictUnknown, radioEdit, 200, 201)

	fromOfficial, fromOther := attempts.Judge(official).Standing, attempts.Judge(other).Standing

	if !fromOfficial.Beats(fromOther) || fromOfficial.Confidence <= fromOther.Confidence {
		t.Errorf("official channel stands at %+v, any other at %+v, want the official one higher", fromOfficial, fromOther)
	}
}

func TestJudge_TheLengthBonusIsMeasuredAgainstTheExpectedLengthNotTheProbedOne(t *testing.T) {
	twentyTwoOff := fetchedFile(matching.VerdictUnknown, nil, 300, 322)
	farOff := fetchedFile(matching.VerdictUnknown, nil, 300, 400)
	withinSevenPercent := fetchedFile(matching.VerdictUnknown, nil, 300, 321)

	got, none, bonus := attempts.Judge(twentyTwoOff).Standing, attempts.Judge(farOff).Standing, attempts.Judge(withinSevenPercent).Standing

	if got.Confidence != none.Confidence {
		t.Errorf("22 s off a 300 s song scores %v, want %v as a file 100 s off: 7%% of the expected 300 s is 21 s, while 7%% of the probed 322 s would let it in", got.Confidence, none.Confidence)
	}
	if bonus.Confidence <= none.Confidence {
		t.Errorf("21 s off a 300 s song scores %v, want above the %v of a file 100 s off: it is within 7%% of 300 s", bonus.Confidence, none.Confidence)
	}
}

func TestStanding_ACleanHoldBeatsAnOtherVersionWhateverTheirConfidence(t *testing.T) {
	clean := attempts.Standing{Confidence: 0.2}
	edit := attempts.Standing{Confidence: 0.9, OtherVersion: true}

	if !clean.Beats(edit) || edit.Beats(clean) {
		t.Errorf("clean.Beats(edit) = %v, edit.Beats(clean) = %v, want only the clean hold to win", clean.Beats(edit), edit.Beats(clean))
	}
}

func TestStanding_BetweenHoldsOfTheSameKindTheHigherConfidenceWins(t *testing.T) {
	tests := []struct {
		name         string
		otherVersion bool
	}{
		{"two clean holds", false},
		{"two other versions", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			low := attempts.Standing{Confidence: 0.4, OtherVersion: tt.otherVersion}
			high := attempts.Standing{Confidence: 0.41, OtherVersion: tt.otherVersion}

			if !high.Beats(low) || low.Beats(high) || high.Beats(high) {
				t.Errorf("Beats: high over low = %v, low over high = %v, high over itself = %v; want only the first", high.Beats(low), low.Beats(high), high.Beats(high))
			}
		})
	}
}

func TestStanding_ClearsAFloorItReaches(t *testing.T) {
	tests := []struct {
		name       string
		confidence float64
		floor      float64
		want       bool
	}{
		{"above the floor", 0.51, 0.5, true},
		{"exactly at the floor", 0.5, 0.5, true},
		{"just below the floor", 0.49, 0.5, false},
		{"a zero floor is used as given", 0, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (attempts.Standing{Confidence: tt.confidence}).Clears(tt.floor); got != tt.want {
				t.Errorf("Clears(%v) at %v = %v, want %v", tt.floor, tt.confidence, got, tt.want)
			}
		})
	}
}
