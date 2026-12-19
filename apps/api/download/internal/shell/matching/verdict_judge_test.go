package matching_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"altune/api/shared/music"
	"testing"
)

var productionCuts = matching.CutsWithProvenMax(0.10)

func linked(recording core.LinkedRecording) core.FingerprintHit {
	return core.FingerprintHit{ID: core.FingerprintID("aid-" + recording.MBID), Score: 0.97, Recordings: []core.LinkedRecording{recording}}
}

func preview(rate float64) *matching.PreviewEvidence {
	return &matching.PreviewEvidence{BitErrorRate: rate, OverlapSeconds: 29}
}

func TestJudge_RulesAndGradesEachMixOfFingerprintPreviewLengthAndTitle(t *testing.T) {
	identity := matching.IdentityEvidence{
		Version: "v1", ISRC: "USRC10000001", MBID: "mb-bound", Title: "Song", Artist: "Artist",
		CatalogSeconds: map[string]float64{"deezer": 200, "musicbrainz": 201},
	}
	noISRC := identity
	noISRC.ISRC = ""
	art := matching.SourceEvidence{Kind: core.OfficialAudio}
	fan := matching.SourceEvidence{Kind: core.FanUpload}

	cases := []struct {
		name      string
		identity  matching.IdentityEvidence
		audio     matching.AudioEvidence
		source    matching.SourceEvidence
		candidate string
		kind      matching.Ruling
		grade     core.Grade
	}{
		{"acoustid links the bound recording with matching length", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-bound", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)})}, LengthSeconds: 200}, art, "Song", matching.RulingProven, core.GradeA},
		{"acoustid links the bound recording when the audio's length is unknown", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-bound", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)})}, LengthSeconds: 0}, art, "Song", matching.RulingProven, core.GradeA},
		{"acoustid proof on a fan upload grades B", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-bound", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)})}, LengthSeconds: 200}, fan, "Song", matching.RulingProven, core.GradeB},
		{"acoustid links the bound recording at a length 100s off is no answer", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-bound", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(300)})}, LengthSeconds: 200}, art, "Song", matching.RulingUnknown, core.GradeC},
		{"preview at the A cut on an official source with matching tags", identity, matching.AudioEvidence{Preview: preview(0.10), LengthSeconds: 200}, art, "Song", matching.RulingProven, core.GradeA},
		{"preview at the A cut on a fan upload is only likely", identity, matching.AudioEvidence{Preview: preview(0.10), LengthSeconds: 200}, fan, "Song", matching.RulingLikely, core.GradeB},
		{"preview at the A cut but the version tags differ is only likely", identity, matching.AudioEvidence{Preview: preview(0.05), LengthSeconds: 200}, art, "Song (Live)", matching.RulingLikely, core.GradeB},
		{"preview at 0.18 is likely", identity, matching.AudioEvidence{Preview: preview(0.18), LengthSeconds: 200}, art, "Song", matching.RulingLikely, core.GradeB},
		{"preview at 0.19 proves nothing", identity, matching.AudioEvidence{Preview: preview(0.19), LengthSeconds: 200}, art, "Song", matching.RulingUnknown, core.GradeC},
		{"preview overlap too short is no preview", identity, matching.AudioEvidence{Preview: &matching.PreviewEvidence{BitErrorRate: 0.02, OverlapSeconds: 5}, LengthSeconds: 200}, art, "Song", matching.RulingUnknown, core.GradeC},
		{"same-title acoustid duplicate with no ISRC is likely", noISRC, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-dup", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)})}, LengthSeconds: 200}, art, "Song", matching.RulingLikely, core.GradeB},
		{"same-title acoustid duplicate with an ISRC is another recording, one source, unknown", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-dup", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)})}, LengthSeconds: 200}, art, "Song", matching.RulingUnknown, core.GradeD},
		{"same-title duplicate but the preview is absent is not likely", noISRC, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-dup", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)})}, Preview: preview(0.40), LengthSeconds: 200}, art, "Song", matching.RulingUnknown, core.GradeC},
		{"no catalog identity is unknown and best available, whatever the audio says", matching.IdentityEvidence{Version: "v1", Title: "Song", Artist: "Artist"}, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-other", Title: "Other Song", Artists: []string{"Someone"}, Duration: music.KnownTrackLength(200)})}, Preview: preview(0.45), LengthSeconds: 200}, fan, "Song (Live)", matching.RulingUnknown, core.BestAvailable},
		{"nothing to go on is unknown", identity, matching.AudioEvidence{}, art, "Song", matching.RulingUnknown, core.GradeD},
		{"a part number alone never contradicts", identity, matching.AudioEvidence{LengthSeconds: 200}, art, "Song pt 2", matching.RulingUnknown, core.GradeC},
		{"a preview that is absent alone never contradicts", identity, matching.AudioEvidence{Preview: preview(0.45), LengthSeconds: 200}, art, "Song", matching.RulingUnknown, core.GradeC},
		{"another acoustid recording alone never contradicts", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-other", Title: "Other Song", Artists: []string{"Someone"}, Duration: music.KnownTrackLength(200)})}, LengthSeconds: 200}, art, "Song", matching.RulingUnknown, core.GradeD},
		{"another acoustid recording and an absent preview contradict", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-other", Title: "Other Song", Artists: []string{"Someone"}, Duration: music.KnownTrackLength(200)})}, Preview: preview(0.40), LengthSeconds: 200}, art, "Song", matching.RulingContradicted, core.GradeF},
		{"a different version tag and a length outside the window contradict", identity, matching.AudioEvidence{LengthSeconds: 260}, art, "Song (Live)", matching.RulingContradicted, core.GradeF},
		{"a length outside the window alone never contradicts", identity, matching.AudioEvidence{LengthSeconds: 260}, art, "Song", matching.RulingUnknown, core.GradeD},
		{"a matching preview vetoes two sources against", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-other", Title: "Other Song", Artists: []string{"Someone"}, Duration: music.KnownTrackLength(200)})}, Preview: preview(0.12), LengthSeconds: 200}, fan, "Song", matching.RulingLikely, core.GradeB},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := matching.Judge(matching.VerdictInput{Identity: tc.identity, Audio: tc.audio, Source: tc.source, CandidateTitle: tc.candidate}, productionCuts)
			if got.Kind != tc.kind || got.Grade != tc.grade {
				t.Errorf("verdict = %s/%s, want %s/%s; reasons: %v", got.Kind, got.Grade, tc.kind, tc.grade, got.Reasons)
			}
			if len(got.Reasons) == 0 {
				t.Error("a verdict must say why")
			}
			if got.JudgedAgainst != tc.identity.Version {
				t.Errorf("JudgedAgainst = %q, want %q", got.JudgedAgainst, tc.identity.Version)
			}
		})
	}
}

var (
	goldenArtTrack  = matching.SourceEvidence{Kind: core.OfficialAudio}
	goldenFanUpload = matching.SourceEvidence{Kind: core.FanUpload}
)

var judgeGoldens = []struct {
	name string
	run  func(t *testing.T)
}{
	{"KANKAN Nun To Me 2: no MB part 2, acoustid names part 1, the preview matches part 2", goldenKankanNunToMe2},
	{"Autumn: a stale rejection expires when the identity is re-pinned", goldenAutumnRePin},
	{"Platinum Blonde Live: catalog lengths disagree and the preview matches", goldenPlatinumBlondeLive},
	{"Pavarotti: acoustid names another performance and the preview is absent", goldenPavarotti},
	{"Travis Scott outside: another song with the same title, AcoustID and length alone", goldenTravisScottOutside},
	{"unreleased track: no catalog identity is never contradicted, whatever the audio says", goldenUnreleasedTrack},
}

func TestJudge_AgreesWithTheRecordedVerdictsOfRealTracks(t *testing.T) {
	for _, g := range judgeGoldens {
		t.Run(g.name, g.run)
	}
}

func goldenKankanNunToMe2(t *testing.T) {
	identity := matching.IdentityEvidence{Version: "v1", ISRC: "JPPO02000002", Title: "Nun To Me 2", Artist: "KANKAN", CatalogSeconds: map[string]float64{"deezer": 188}}
	audio := matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-part1", Title: "Nun To Me", Artists: []string{"KANKAN"}, Duration: music.KnownTrackLength(188)})}, Preview: preview(0.08), LengthSeconds: 188}

	official := matching.Judge(matching.VerdictInput{Identity: identity, Audio: audio, Source: goldenArtTrack, CandidateTitle: "Nun To Me 2"}, productionCuts)
	if official.Kind != matching.RulingProven || official.Grade != core.GradeA {
		t.Errorf("official upload = %s/%s, want proven/A; reasons: %v", official.Kind, official.Grade, official.Reasons)
	}
	reupload := matching.Judge(matching.VerdictInput{Identity: identity, Audio: audio, Source: goldenFanUpload, CandidateTitle: "Nun To Me 2"}, productionCuts)
	if reupload.Kind != matching.RulingLikely {
		t.Errorf("fan re-upload = %s, want likely; reasons: %v", reupload.Kind, reupload.Reasons)
	}
}

func goldenAutumnRePin(t *testing.T) {
	wrongPin := matching.IdentityEvidence{Version: "pin-1", ISRC: "USAT20000001", Title: "Still The Same!", Artist: "Autumn!", CatalogSeconds: map[string]float64{"deezer": 201}}
	audio := matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-part1", Title: "Still The Same!", Artists: []string{"Autumn!"}, Duration: music.KnownTrackLength(201)})}, Preview: preview(0.40), LengthSeconds: 201}
	rejected := matching.Judge(matching.VerdictInput{Identity: wrongPin, Audio: audio, Source: goldenArtTrack, CandidateTitle: "Still The Same! 2"}, productionCuts)
	if rejected.Kind != matching.RulingContradicted {
		t.Fatalf("against the wrong pin = %s, want contradicted; reasons: %v", rejected.Kind, rejected.Reasons)
	}
	if !rejected.HoldsFor("pin-1") || rejected.HoldsFor("pin-2") {
		t.Error("a verdict holds only for the identity version it was judged against")
	}

	repinned := wrongPin
	repinned.Version, repinned.Title = "pin-2", "Still The Same! 2"
	audio.Preview = preview(0.06)
	rejudged := matching.Judge(matching.VerdictInput{Identity: repinned, Audio: audio, Source: goldenArtTrack, CandidateTitle: "Still The Same! 2"}, productionCuts)
	if rejudged.Kind != matching.RulingProven || rejudged.JudgedAgainst != "pin-2" {
		t.Errorf("after the re-pin = %s against %q, want proven against pin-2; reasons: %v", rejudged.Kind, rejudged.JudgedAgainst, rejudged.Reasons)
	}
}

func goldenPlatinumBlondeLive(t *testing.T) {
	identity := matching.IdentityEvidence{
		Version: "v1", ISRC: "ITA000000001", Title: "Live at City Hall", Artist: "Platinum Blonde",
		CatalogSeconds: map[string]float64{"deezer": 251, "musicbrainz": 297},
	}
	audio := matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-studio", Title: "City Hall", Artists: []string{"Platinum Blonde"}, Duration: music.KnownTrackLength(297)})}, Preview: preview(0.06), LengthSeconds: 297}
	for source, want := range map[matching.SourceEvidence]matching.Ruling{goldenArtTrack: matching.RulingProven, goldenFanUpload: matching.RulingLikely} {
		got := matching.Judge(matching.VerdictInput{Identity: identity, Audio: audio, Source: source, CandidateTitle: "Live at City Hall"}, productionCuts)
		if got.Kind != want {
			t.Errorf("%s source = %s, want %s; reasons: %v", source.Kind, got.Kind, want, got.Reasons)
		}
	}
	withoutPreview := matching.Judge(matching.VerdictInput{Identity: identity, Audio: matching.AudioEvidence{LengthSeconds: 297}, Source: goldenArtTrack, CandidateTitle: "Live at City Hall"}, productionCuts)
	if withoutPreview.Kind != matching.RulingUnknown || withoutPreview.Grade != core.GradeC {
		t.Errorf("no preview = %s/%s, want unknown/C", withoutPreview.Kind, withoutPreview.Grade)
	}
}

func goldenPavarotti(t *testing.T) {
	identity := matching.IdentityEvidence{Version: "v1", ISRC: "ITB000000001", MBID: "mb-studio", Title: "Nessun Dorma", Artist: "Luciano Pavarotti", CatalogSeconds: map[string]float64{"deezer": 195}}
	audio := matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-live", Title: "Nessun Dorma (Live)", Artists: []string{"Luciano Pavarotti"}, Duration: music.KnownTrackLength(195)})}, Preview: preview(0.45), LengthSeconds: 195}
	got := matching.Judge(matching.VerdictInput{Identity: identity, Audio: audio, Source: goldenFanUpload, CandidateTitle: "Nessun Dorma"}, productionCuts)
	if got.Kind != matching.RulingContradicted || got.Grade != core.GradeF {
		t.Errorf("verdict = %s/%s, want contradicted/F; reasons: %v", got.Kind, got.Grade, got.Reasons)
	}
}

func goldenTravisScottOutside(t *testing.T) {
	identity := matching.IdentityEvidence{Version: "v1", ISRC: "USSM10000001", MBID: "mb-ts", Title: "outside", Artist: "Travis Scott", CatalogSeconds: map[string]float64{"deezer": 241}}
	audio := matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-other", Title: "Outside", Artists: []string{"Another Artist"}, Duration: music.KnownTrackLength(215)})}, LengthSeconds: 215}
	got := matching.Judge(matching.VerdictInput{Identity: identity, Audio: audio, Source: goldenFanUpload, CandidateTitle: "outside"}, productionCuts)
	if got.Kind != matching.RulingContradicted {
		t.Errorf("verdict = %s, want contradicted; reasons: %v", got.Kind, got.Reasons)
	}
}

func goldenUnreleasedTrack(t *testing.T) {
	unreleased := matching.IdentityEvidence{Version: "v1", Title: "Leaked Song", Artist: "Artist"}
	other := []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-other", Title: "Another Song", Artists: []string{"Someone"}, Duration: music.KnownTrackLength(200)})}
	answers := map[string]matching.AudioEvidence{
		"an acoustid answer and a differing tag": {FingerprintHits: other, LengthSeconds: 200},
		"a preview that is absent":               {Preview: preview(0.45), LengthSeconds: 200},
		"both together":                          {FingerprintHits: other, Preview: preview(0.45), LengthSeconds: 200},
		"nothing":                                {},
	}
	for name, audio := range answers {
		got := matching.Judge(matching.VerdictInput{Identity: unreleased, Audio: audio, Source: goldenFanUpload, CandidateTitle: "Leaked Song (Live)"}, productionCuts)
		if got.Kind != matching.RulingUnknown || got.Grade != core.BestAvailable || len(got.Reasons) == 0 || got.JudgedAgainst != "v1" {
			t.Errorf("%s = %s/%s %v, want unknown/best_available with a reason", name, got.Kind, got.Grade, got.Reasons)
		}
	}
}

func TestJudge_UsesTheLookedUpFactsOfEachLinkedRecording(t *testing.T) {
	art := matching.SourceEvidence{Kind: core.OfficialAudio}
	identity := matching.IdentityEvidence{
		Version: "v1", ISRC: "USRC10000001", MBID: "mb-bound", MergedMBIDs: []core.MBID{"mb-merged"}, Title: "Song", Artist: "Artist",
		CatalogSeconds: map[string]float64{"deezer": 200},
	}
	noISRC := identity
	noISRC.ISRC = ""
	dup := []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-dup", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)})}

	cases := []struct {
		name      string
		identity  matching.IdentityEvidence
		audio     matching.AudioEvidence
		wantKind  matching.Ruling
		wantLower bool
	}{
		{"a merged MBID is the bound recording", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-merged", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)})}, LengthSeconds: 200}, matching.RulingProven, false},
		{"a link with no MBID names nothing, so it neither proves nor contradicts", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "", Title: "Other Song", Artists: []string{"Someone"}, Duration: music.KnownTrackLength(200)})}, Preview: preview(0.40), LengthSeconds: 200}, matching.RulingUnknown, false},
		{"links that carry no title name nothing", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-untitled", Title: "", Artists: []string{"Someone"}, Duration: music.KnownTrackLength(200)})}, Preview: preview(0.40), LengthSeconds: 200}, matching.RulingUnknown, false},
		{"a recording whose looked-up ISRCs include the bound one is the bound recording", identity, matching.AudioEvidence{FingerprintHits: dup, LengthSeconds: 200, RecordingFacts: map[core.MBID]core.RecordingFacts{"mb-dup": {MBID: "mb-dup", Title: "Song", ISRCs: []core.ISRC{"usrc10000001"}}}}, matching.RulingProven, false},
		{"a looked-up recording with another ISRC is another recording", identity, matching.AudioEvidence{FingerprintHits: dup, LengthSeconds: 200, RecordingFacts: map[core.MBID]core.RecordingFacts{"mb-dup": {MBID: "mb-dup", Title: "Song", ISRCs: []core.ISRC{"USRC19999999"}}}}, matching.RulingUnknown, false},
		{"a looked-up duplicate with no ISRC and the same version is likely", identity, matching.AudioEvidence{FingerprintHits: dup, LengthSeconds: 200, RecordingFacts: map[core.MBID]core.RecordingFacts{"mb-dup": {MBID: "mb-dup", Title: "Song"}}}, matching.RulingLikely, false},
		{"a looked-up duplicate whose disambiguation says live is another version", noISRC, matching.AudioEvidence{FingerprintHits: dup, LengthSeconds: 200, RecordingFacts: map[core.MBID]core.RecordingFacts{"mb-dup": {MBID: "mb-dup", Title: "Song", Disambiguation: "live"}}}, matching.RulingUnknown, false},
		{"a same-title link whose version cannot be looked up is not a duplicate when lookups are required", noISRC, matching.AudioEvidence{FingerprintHits: dup, LengthSeconds: 200, RequireVersionFacts: true}, matching.RulingUnknown, false},
		{"a same-title link is a duplicate by its own title when lookups are not required", noISRC, matching.AudioEvidence{FingerprintHits: dup, LengthSeconds: 200}, matching.RulingLikely, false},
		{"most surviving links naming other songs outvote one same-title duplicate", noISRC, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{
			linked(core.LinkedRecording{MBID: "mb-dup", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)}), linked(core.LinkedRecording{MBID: "mb-a", Title: "Other A", Artists: []string{"Someone"}, Duration: music.KnownTrackLength(200)}), linked(core.LinkedRecording{MBID: "mb-b", Title: "Other B", Artists: []string{"Someone"}, Duration: music.KnownTrackLength(200)}),
		}, Preview: preview(0.40), LengthSeconds: 200}, matching.RulingContradicted, true},
		{"a bound link with a length outside every catalog length is only likely and lowers a stored grade", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-bound", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(0)})}, LengthSeconds: 262}, matching.RulingLikely, true},
		{"a bound link inside the catalog length is proven and lowers nothing", identity, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-bound", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(0)})}, LengthSeconds: 201}, matching.RulingProven, false},
		{"a length outside every catalog length with no fingerprint answer lowers nothing", identity, matching.AudioEvidence{LengthSeconds: 262}, matching.RulingUnknown, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := matching.Judge(matching.VerdictInput{Identity: tc.identity, Audio: tc.audio, Source: art, CandidateTitle: "Song"}, productionCuts)
			if got.Kind != tc.wantKind || got.LowersStoredGrade != tc.wantLower {
				t.Errorf("verdict = %s lowers=%v, want %s lowers=%v; reasons: %v", got.Kind, got.LowersStoredGrade, tc.wantKind, tc.wantLower, got.Reasons)
			}
		})
	}
}

func TestJudge_ALengthContradictionLowersTheGradeBelowA(t *testing.T) {
	identity := matching.IdentityEvidence{Version: "v1", MBID: "mb-bound", Title: "Song", Artist: "Artist", CatalogSeconds: map[string]float64{"deezer": 200}}
	audio := func(length float64) matching.AudioEvidence {
		return matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-bound", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(0)})}, LengthSeconds: length}
	}

	fits := matching.Judge(matching.VerdictInput{Identity: identity, Audio: audio(200), Source: matching.SourceEvidence{Kind: core.OfficialAudio}, CandidateTitle: "Song"}, productionCuts)
	wrongLength := matching.Judge(matching.VerdictInput{Identity: identity, Audio: audio(262), Source: matching.SourceEvidence{Kind: core.OfficialAudio}, CandidateTitle: "Song"}, productionCuts)

	if fits.Grade != core.GradeA || wrongLength.Grade != core.GradeB || !wrongLength.Grade.IsKnown() {
		t.Errorf("grades = %s and %s, want A for the fitting file and B for the wrong-length one", fits.Grade, wrongLength.Grade)
	}
}

func TestJudge_ADoubtedReferenceCapsAFingerprintProofAtLikely(t *testing.T) {
	identity := matching.IdentityEvidence{Version: "v1", MBID: "mb-bound", Doubted: true, Title: "Song", Artist: "Artist", CatalogSeconds: map[string]float64{"deezer": 200}}

	byAcoustID := matching.Judge(matching.VerdictInput{Identity: identity, Audio: matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-bound", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)})}, LengthSeconds: 200}, Source: matching.SourceEvidence{Kind: core.OfficialAudio}, CandidateTitle: "Song"}, productionCuts)
	byPreview := matching.Judge(matching.VerdictInput{Identity: identity, Audio: matching.AudioEvidence{Preview: preview(0.05), LengthSeconds: 200}, Source: matching.SourceEvidence{Kind: core.OfficialAudio}, CandidateTitle: "Song"}, productionCuts)

	if byAcoustID.Kind != matching.RulingLikely || byPreview.Kind != matching.RulingLikely || byAcoustID.LowersStoredGrade {
		t.Errorf("verdicts = %s and %s (lowers %v), want likely for both and no lowering", byAcoustID.Kind, byPreview.Kind, byAcoustID.LowersStoredGrade)
	}
}

func TestJudge_AUserUploadIsProvenByAPreviewAtTheCutWhateverItsSource(t *testing.T) {
	identity := matching.IdentityEvidence{Version: "v1", ISRC: "USRC10000001", Title: "Song", Artist: "Artist", CatalogSeconds: map[string]float64{"deezer": 200}}

	got := matching.Judge(matching.VerdictInput{Identity: identity, Audio: matching.AudioEvidence{Preview: preview(0.08), LengthSeconds: 200}, Source: matching.SourceEvidence{Kind: core.UserUpload}}, productionCuts)

	if got.Kind != matching.RulingProven {
		t.Errorf("verdict = %s, want proven: a user's own file needs no official source", got.Kind)
	}
}

func TestJudge_TheLinkNotesKeepTheTextStoredInRejectionDetails(t *testing.T) {
	registered := matching.IdentityEvidence{Version: "v1", ISRC: "USRC10000001", MBID: "mb-bound", Title: "Song", Artist: "Artist"}
	unregistered := registered
	unregistered.ISRC = ""
	duplicate := []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-dup", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)})}
	cases := map[string]struct {
		identity matching.IdentityEvidence
		audio    matching.AudioEvidence
	}{
		"acoustid: no linked recording of the file's length": {registered, matching.AudioEvidence{LengthSeconds: 200}},
		"acoustid: links the bound recording mb-bound": {
			registered, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-bound", Title: "Song", Artists: []string{"Artist"}, Duration: music.KnownTrackLength(200)})}, LengthSeconds: 200},
		},
		"acoustid: links mb-dup, a same-title duplicate of the bound recording": {
			unregistered, matching.AudioEvidence{FingerprintHits: duplicate, LengthSeconds: 200},
		},
		"acoustid: links mb-dup, a same-title recording whose version could not be verified": {
			unregistered, matching.AudioEvidence{FingerprintHits: duplicate, LengthSeconds: 200, RequireVersionFacts: true},
		},
		"acoustid: links only untitled recordings, which name nothing": {
			registered, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-bare", Title: "", Artists: []string{}, Duration: music.KnownTrackLength(200)})}, LengthSeconds: 200},
		},
		`acoustid: names another recording "Other Song" (mb-other)`: {
			registered, matching.AudioEvidence{FingerprintHits: []core.FingerprintHit{linked(core.LinkedRecording{MBID: "mb-other", Title: "Other Song", Artists: []string{"Someone"}, Duration: music.KnownTrackLength(200)})}, LengthSeconds: 200},
		},
	}
	for want, tc := range cases {
		t.Run(want, func(t *testing.T) {
			got := matching.Judge(matching.VerdictInput{Identity: tc.identity, Audio: tc.audio, CandidateTitle: "Song"}, productionCuts)

			if len(got.Reasons) == 0 || got.Reasons[0] != want {
				t.Errorf("reasons = %q, want the first to be %q", got.Reasons, want)
			}
		})
	}
}

func TestCutsWithProvenMax_TheProvenCutComesFromTheCallerAndNeverExceedsTheLikelyCut(t *testing.T) {
	loose := matching.CutsWithProvenMax(0.25)
	strict := matching.CutsWithProvenMax(0.05)

	if loose.ProvenMax != 0.25 || loose.LikelyMax < loose.ProvenMax {
		t.Errorf("loose cuts = %+v, want a proven cut of 0.25 under the likely cut", loose)
	}
	if strict.ProvenMax != 0.05 || strict.LikelyMax != productionCuts.LikelyMax || strict.AbsentMin != productionCuts.AbsentMin {
		t.Errorf("strict cuts = %+v, want only the proven cut changed", strict)
	}
}
