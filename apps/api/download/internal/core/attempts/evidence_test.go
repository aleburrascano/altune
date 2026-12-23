package attempts_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/attempts"
	"altune/api/download/internal/core/matching"
	"altune/api/shared/music"
	"testing"
)

func measured(candidate core.AudioCandidate, expected, probed float64) attempts.MeasuredFile {
	return attempts.MeasuredFile{
		TrackTitle:  "Sunglasses at Night",
		TrackArtist: "Corey Hart",
		Candidate:   candidate,
		Verdict:     matching.AudioVerdict{Kind: matching.VerdictSoft, Score: 0.91},
		Expected:    music.KnownTrackLength(expected),
		Probed:      music.KnownTrackLength(probed),
	}
}

func TestEvidenceOf_CarriesTheVerdictTheSourceAndTheSignedLengthGap(t *testing.T) {
	candidate := downloadtest.Candidate("pin", downloadtest.WithTitle("Corey Hart - Sunglasses at Night"), downloadtest.WithKind(core.KindCatalogPin))

	got := attempts.EvidenceOf(measured(candidate, 236, 230.5))

	if got.Verdict != string(matching.VerdictSoft) || got.FingerprintScore != 0.91 || got.Channel != matching.ChannelOfficial ||
		got.SourceTitle != "Corey Hart - Sunglasses at Night" || got.Resolved != candidate.IsResolved() || len(got.Qualifiers) != 0 {
		t.Errorf("EvidenceOf = %+v, want the soft verdict at 0.91, the official channel, the source title and no qualifiers", got)
	}
	if got.DurationDeltaSeconds == nil || *got.DurationDeltaSeconds != -5.5 {
		t.Errorf("DurationDeltaSeconds = %v, want -5.5: the probed length minus the expected one", got.DurationDeltaSeconds)
	}
}

func TestEvidenceOf_AnUploadFromAStrangerIsNeitherResolvedNorOfficial(t *testing.T) {
	candidate := downloadtest.Candidate("upload", downloadtest.WithTitle("Sunglasses at Night"), downloadtest.WithChannel("chill uploads"), downloadtest.WithKind(core.KindUpload))

	got := attempts.EvidenceOf(measured(candidate, 236, 236))

	if got.Channel != matching.ChannelOther || got.Resolved {
		t.Errorf("EvidenceOf = channel %q, resolved %v; want %q and not resolved", got.Channel, got.Resolved, matching.ChannelOther)
	}
}

func TestEvidenceOf_TheChannelIsClassedByTheTracksArtist(t *testing.T) {
	candidate := downloadtest.Candidate("upload", downloadtest.WithTitle("Sunglasses at Night"), downloadtest.WithChannel("Corey Hart"), downloadtest.WithKind(core.KindUpload))

	got := attempts.EvidenceOf(measured(candidate, 236, 236))

	if got.Channel != matching.ChannelArtist {
		t.Errorf("Channel = %q, want %q: the channel carries the track's artist", got.Channel, matching.ChannelArtist)
	}
}

func TestEvidenceOf_ATitleTheTrackDidNotAskForCarriesItsQualifiers(t *testing.T) {
	candidate := downloadtest.Candidate("edit", downloadtest.WithTitle("Sunglasses at Night (Radio Edit)"))

	got := attempts.EvidenceOf(measured(candidate, 236, 236))

	if len(got.Qualifiers) == 0 {
		t.Errorf("Qualifiers = %v, want the radio edit named", got.Qualifiers)
	}
}

func TestEvidenceOf_HasNoLengthGapWithoutBothLengths(t *testing.T) {
	tests := []struct {
		name             string
		expected, probed float64
	}{
		{"no expected length", 0, 236},
		{"no probed length", 236, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := attempts.EvidenceOf(measured(downloadtest.Candidate("x"), tt.expected, tt.probed))

			if got.DurationDeltaSeconds != nil {
				t.Errorf("DurationDeltaSeconds = %v, want none", *got.DurationDeltaSeconds)
			}
		})
	}
}
