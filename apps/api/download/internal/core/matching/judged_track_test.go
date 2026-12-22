package matching_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/core/matching"
	"altune/api/shared/music"
	"reflect"
	"testing"
)

func boysDontCry() matching.JudgedTrack {
	return matching.JudgedTrack{
		Title:           "Boys Don't Cry",
		Artist:          "The Cure",
		ISRC:            "GBAKW7900012",
		CatalogLength:   music.KnownTrackLength(157),
		RecordingLength: music.KnownTrackLength(155),
		Identity: core.ResolvedRecording{
			ISRC:             "GBAKW0000099",
			MBID:             "mbid-boys",
			MBIDs:            []core.MBID{"mbid-boys", "mbid-boys-merged"},
			ReferenceDoubted: true,
		},
	}
}

func TestJudgedTrack_TheEvidenceCarriesEveryFactTheJudgeReads(t *testing.T) {
	track := boysDontCry()

	got := track.Evidence()

	want := matching.IdentityEvidence{
		Version:        track.Version(),
		ISRC:           "GBAKW7900012",
		MBID:           "mbid-boys",
		MergedMBIDs:    []core.MBID{"mbid-boys", "mbid-boys-merged"},
		Doubted:        true,
		CatalogSeconds: map[string]float64{"catalog": 157, "recording": 155},
		Title:          "Boys Don't Cry",
		Artist:         "The Cure",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Evidence() = %+v, want %+v", got, want)
	}
}

func TestJudgedTrack_TheEvidenceTakesTheResolvedISRCOnlyWhenTheTrackHasNone(t *testing.T) {
	track := boysDontCry()
	track.ISRC = ""

	if got := track.Evidence().ISRC; got != "GBAKW0000099" {
		t.Errorf("Evidence().ISRC = %q, want the resolver's when the track has none", got)
	}
}

func TestJudgedTrack_TheVersionChangesWithEachFactAVerdictWasJudgedAgainst(t *testing.T) {
	base := boysDontCry()
	changes := map[string]func(*matching.JudgedTrack){
		"another bound recording":                     func(t *matching.JudgedTrack) { t.Identity.MBID = "mbid-other" },
		"another own ISRC":                            func(t *matching.JudgedTrack) { t.ISRC = "GBAKW7900013" },
		"the reference trusted":                       func(t *matching.JudgedTrack) { t.Identity.ReferenceDoubted = false },
		"the resolver's ISRC once the track has none": func(t *matching.JudgedTrack) { t.ISRC = "" },
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			changed := boysDontCry()
			change(&changed)

			if changed.Version() == base.Version() {
				t.Errorf("Version() = %q both times, want a new version", base.Version())
			}
		})
	}
}

func TestJudgedTrack_TheVersionIgnoresWhatNoVerdictDependsOn(t *testing.T) {
	base := boysDontCry()
	changes := map[string]func(*matching.JudgedTrack){
		"the resolver's ISRC under the track's own": func(t *matching.JudgedTrack) { t.Identity.ISRC = "GBAKW0000100" },
		"the title":           func(t *matching.JudgedTrack) { t.Title = "Boys Don't Cry (Remastered)" },
		"the catalog length":  func(t *matching.JudgedTrack) { t.CatalogLength = music.KnownTrackLength(160) },
		"the merged siblings": func(t *matching.JudgedTrack) { t.Identity.MBIDs = nil },
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			changed := boysDontCry()
			change(&changed)

			if changed.Version() != base.Version() {
				t.Errorf("Version() = %q, want %q kept", changed.Version(), base.Version())
			}
		})
	}
}

func TestJudgedTrack_TheVerdictsOfOneVersionHoldOnlyForThatVersion(t *testing.T) {
	track := boysDontCry()
	verdict := matching.Judge(track.Input(matching.AudioEvidence{LengthSeconds: 157}, matching.JudgedSource{Kind: core.OfficialAudio}), matching.DefaultCuts())
	trusted := boysDontCry()
	trusted.Identity.ReferenceDoubted = false

	if !verdict.HoldsFor(track.Version()) || verdict.HoldsFor(trusted.Version()) {
		t.Errorf("verdict judged against %q, want it to hold for %q only", verdict.JudgedAgainst, track.Version())
	}
}

func TestJudgedTrack_TheInputAlwaysAsksForVersionFactsAndKeepsTheAudioAndSource(t *testing.T) {
	audio := matching.AudioEvidence{
		FingerprintHits: []core.FingerprintHit{{Score: 0.9}},
		LengthSeconds:   156,
	}

	input := boysDontCry().Input(audio, matching.JudgedSource{Kind: core.LabelUpload, Title: "The Cure - Boys Don't Cry"})

	if !input.Audio.RequireVersionFacts {
		t.Error("RequireVersionFacts = false, want every judged input to ask for version facts")
	}
	if input.Audio.LengthSeconds != 156 || len(input.Audio.FingerprintHits) != 1 {
		t.Errorf("audio = %+v, want the given audio kept", input.Audio)
	}
	if input.Source.Kind != core.LabelUpload || input.CandidateTitle != "The Cure - Boys Don't Cry" {
		t.Errorf("source = %+v, title %q, want the label upload and its title", input.Source, input.CandidateTitle)
	}
	if !reflect.DeepEqual(input.Identity, boysDontCry().Evidence()) {
		t.Errorf("identity = %+v, want the track's evidence", input.Identity)
	}
}

func TestCandidateSourceOf_TheChannelIsClassedAgainstTheTracksArtist(t *testing.T) {
	upload := downloadtest.Candidate("https://www.youtube.com/watch?v=aaaaaaaaaaa", downloadtest.WithTitle("Boys Don't Cry"), downloadtest.WithChannel("The Cure"), downloadtest.WithKind(core.KindUpload))
	cases := map[string]struct {
		artist string
		want   core.SourceKind
	}{
		"an upload on the artist's own channel": {"The Cure", core.LabelUpload},
		"the same upload for another artist":    {"Siouxsie and the Banshees", core.FanUpload},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			got := matching.CandidateSourceOf(tc.artist, upload)

			if got.Kind != tc.want || got.Title != "Boys Don't Cry" {
				t.Errorf("CandidateSourceOf = %+v, want kind %q and the candidate's title", got, tc.want)
			}
		})
	}
}

func TestStoredSourceOf_TheStoredKindStandsUnlessTheUserUploadedTheFile(t *testing.T) {
	link := "https://www.youtube.com/watch?v=aaaaaaaaaaa"
	empty := ""
	cases := []struct {
		name   string
		url    *string
		stored core.AcquisitionEvidence
		want   core.SourceKind
	}{
		{"a fetched file keeps its stored kind", &link, core.AcquisitionEvidence{SourceKind: core.OfficialAudio, SourceTitle: "Boys Don't Cry"}, core.OfficialAudio},
		{"a fetched file with no stored kind is a fan upload", &link, core.AcquisitionEvidence{SourceTitle: "Boys Don't Cry"}, core.FanUpload},
		{"a file with no source link is the user's upload", nil, core.AcquisitionEvidence{SourceKind: core.OfficialAudio, SourceTitle: "Boys Don't Cry"}, core.UserUpload},
		{"an empty source link is the user's upload", &empty, core.AcquisitionEvidence{SourceKind: core.OfficialAudio, SourceTitle: "Boys Don't Cry"}, core.UserUpload},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := matching.StoredSourceOf(&core.TrackSnapshot{AudioSourceURL: tc.url}, tc.stored)

			if got.Kind != tc.want || got.Title != "Boys Don't Cry" {
				t.Errorf("StoredSourceOf = %+v, want kind %q and the stored title", got, tc.want)
			}
		})
	}
}
