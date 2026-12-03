package service_test

import (
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/service"
	"altune/go-api/internal/shared/music"
	"testing"
)

var productionCuts = service.CutsWithProvenMax(0.10)

func linked(mbid, title string, length float64, artists ...string) domain.AcoustIDResult {
	return domain.AcoustIDResult{ID: domain.AcoustID("aid-" + mbid), Score: 0.97, Recordings: []domain.LinkedRecording{{MBID: domain.MBID(mbid), Title: title, Artists: artists, Duration: music.KnownTrackLength(length)}}}
}

func preview(rate float64) *service.PreviewEvidence {
	return &service.PreviewEvidence{BitErrorRate: rate, OverlapSeconds: 29}
}

func TestJudge_Table(t *testing.T) {
	identity := service.IdentityEvidence{
		Version: "v1", ISRC: "USRC10000001", MBID: "mb-bound", Title: "Song", Artist: "Artist",
		CatalogLengths: map[string]float64{"deezer": 200, "musicbrainz": 201},
	}
	noISRC := identity
	noISRC.ISRC = ""
	art := service.SourceEvidence{Kind: domain.ArtTrack}
	fan := service.SourceEvidence{Kind: domain.FanUpload}

	cases := []struct {
		name      string
		identity  service.IdentityEvidence
		audio     service.AudioEvidence
		source    service.SourceEvidence
		candidate string
		kind      service.JudgedKind
		grade     domain.Grade
	}{
		{"acoustid links the bound recording with matching length", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-bound", "Song", 200, "Artist")}, Length: 200}, art, "Song", service.JudgedProven, domain.GradeA},
		{"acoustid links the bound recording when the audio's length is unknown", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-bound", "Song", 200, "Artist")}, Length: 0}, art, "Song", service.JudgedProven, domain.GradeA},
		{"acoustid proof on a fan upload grades B", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-bound", "Song", 200, "Artist")}, Length: 200}, fan, "Song", service.JudgedProven, domain.GradeB},
		{"acoustid links the bound recording at a length 100s off is no answer", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-bound", "Song", 300, "Artist")}, Length: 200}, art, "Song", service.JudgedUnknown, domain.GradeC},
		{"preview at the A cut on an official source with matching tags", identity, service.AudioEvidence{Preview: preview(0.10), Length: 200}, art, "Song", service.JudgedProven, domain.GradeA},
		{"preview at the A cut on a fan upload is only likely", identity, service.AudioEvidence{Preview: preview(0.10), Length: 200}, fan, "Song", service.JudgedLikely, domain.GradeB},
		{"preview at the A cut but the version tags differ is only likely", identity, service.AudioEvidence{Preview: preview(0.05), Length: 200}, art, "Song (Live)", service.JudgedLikely, domain.GradeB},
		{"preview at 0.18 is likely", identity, service.AudioEvidence{Preview: preview(0.18), Length: 200}, art, "Song", service.JudgedLikely, domain.GradeB},
		{"preview at 0.19 proves nothing", identity, service.AudioEvidence{Preview: preview(0.19), Length: 200}, art, "Song", service.JudgedUnknown, domain.GradeC},
		{"preview overlap too short is no preview", identity, service.AudioEvidence{Preview: &service.PreviewEvidence{BitErrorRate: 0.02, OverlapSeconds: 5}, Length: 200}, art, "Song", service.JudgedUnknown, domain.GradeC},
		{"same-title acoustid duplicate with no ISRC is likely", noISRC, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-dup", "Song", 200, "Artist")}, Length: 200}, art, "Song", service.JudgedLikely, domain.GradeB},
		{"same-title acoustid duplicate with an ISRC is another recording, one source, unknown", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-dup", "Song", 200, "Artist")}, Length: 200}, art, "Song", service.JudgedUnknown, domain.GradeD},
		{"same-title duplicate but the preview is absent is not likely", noISRC, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-dup", "Song", 200, "Artist")}, Preview: preview(0.40), Length: 200}, art, "Song", service.JudgedUnknown, domain.GradeC},
		{"no catalog identity is unknown and best available, whatever the audio says", service.IdentityEvidence{Version: "v1", Title: "Song", Artist: "Artist"}, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-other", "Other Song", 200, "Someone")}, Preview: preview(0.45), Length: 200}, fan, "Song (Live)", service.JudgedUnknown, domain.BestAvailable},
		{"nothing to go on is unknown", identity, service.AudioEvidence{}, art, "Song", service.JudgedUnknown, domain.GradeD},
		{"a part number alone never contradicts", identity, service.AudioEvidence{Length: 200}, art, "Song pt 2", service.JudgedUnknown, domain.GradeC},
		{"a preview that is absent alone never contradicts", identity, service.AudioEvidence{Preview: preview(0.45), Length: 200}, art, "Song", service.JudgedUnknown, domain.GradeC},
		{"another acoustid recording alone never contradicts", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-other", "Other Song", 200, "Someone")}, Length: 200}, art, "Song", service.JudgedUnknown, domain.GradeD},
		{"another acoustid recording and an absent preview contradict", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-other", "Other Song", 200, "Someone")}, Preview: preview(0.40), Length: 200}, art, "Song", service.JudgedContradicted, domain.GradeF},
		{"a different version tag and a length outside the window contradict", identity, service.AudioEvidence{Length: 260}, art, "Song (Live)", service.JudgedContradicted, domain.GradeF},
		{"a length outside the window alone never contradicts", identity, service.AudioEvidence{Length: 260}, art, "Song", service.JudgedUnknown, domain.GradeD},
		{"a matching preview vetoes two sources against", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-other", "Other Song", 200, "Someone")}, Preview: preview(0.12), Length: 200}, fan, "Song", service.JudgedLikely, domain.GradeB},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := service.Judge(service.VerdictInput{Identity: tc.identity, Audio: tc.audio, Source: tc.source, CandidateTitle: tc.candidate}, productionCuts)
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
	goldenArtTrack  = service.SourceEvidence{Kind: domain.ArtTrack}
	goldenFanUpload = service.SourceEvidence{Kind: domain.FanUpload}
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

func TestJudge_Goldens(t *testing.T) {
	for _, g := range judgeGoldens {
		t.Run(g.name, g.run)
	}
}

func goldenKankanNunToMe2(t *testing.T) {
	identity := service.IdentityEvidence{Version: "v1", ISRC: "JPPO02000002", Title: "Nun To Me 2", Artist: "KANKAN", CatalogLengths: map[string]float64{"deezer": 188}}
	audio := service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-part1", "Nun To Me", 188, "KANKAN")}, Preview: preview(0.08), Length: 188}

	official := service.Judge(service.VerdictInput{Identity: identity, Audio: audio, Source: goldenArtTrack, CandidateTitle: "Nun To Me 2"}, productionCuts)
	if official.Kind != service.JudgedProven || official.Grade != domain.GradeA {
		t.Errorf("official upload = %s/%s, want proven/A; reasons: %v", official.Kind, official.Grade, official.Reasons)
	}
	reupload := service.Judge(service.VerdictInput{Identity: identity, Audio: audio, Source: goldenFanUpload, CandidateTitle: "Nun To Me 2"}, productionCuts)
	if reupload.Kind != service.JudgedLikely {
		t.Errorf("fan re-upload = %s, want likely; reasons: %v", reupload.Kind, reupload.Reasons)
	}
}

func goldenAutumnRePin(t *testing.T) {
	wrongPin := service.IdentityEvidence{Version: "pin-1", ISRC: "USAT20000001", Title: "Still The Same!", Artist: "Autumn!", CatalogLengths: map[string]float64{"deezer": 201}}
	audio := service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-part1", "Still The Same!", 201, "Autumn!")}, Preview: preview(0.40), Length: 201}
	rejected := service.Judge(service.VerdictInput{Identity: wrongPin, Audio: audio, Source: goldenArtTrack, CandidateTitle: "Still The Same! 2"}, productionCuts)
	if rejected.Kind != service.JudgedContradicted {
		t.Fatalf("against the wrong pin = %s, want contradicted; reasons: %v", rejected.Kind, rejected.Reasons)
	}
	if !rejected.HoldsFor("pin-1") || rejected.HoldsFor("pin-2") {
		t.Error("a verdict holds only for the identity version it was judged against")
	}

	repinned := wrongPin
	repinned.Version, repinned.Title = "pin-2", "Still The Same! 2"
	audio.Preview = preview(0.06)
	rejudged := service.Judge(service.VerdictInput{Identity: repinned, Audio: audio, Source: goldenArtTrack, CandidateTitle: "Still The Same! 2"}, productionCuts)
	if rejudged.Kind != service.JudgedProven || rejudged.JudgedAgainst != "pin-2" {
		t.Errorf("after the re-pin = %s against %q, want proven against pin-2; reasons: %v", rejudged.Kind, rejudged.JudgedAgainst, rejudged.Reasons)
	}
}

func goldenPlatinumBlondeLive(t *testing.T) {
	identity := service.IdentityEvidence{
		Version: "v1", ISRC: "ITA000000001", Title: "Live at City Hall", Artist: "Platinum Blonde",
		CatalogLengths: map[string]float64{"deezer": 251, "musicbrainz": 297},
	}
	audio := service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-studio", "City Hall", 297, "Platinum Blonde")}, Preview: preview(0.06), Length: 297}
	for source, want := range map[service.SourceEvidence]service.JudgedKind{goldenArtTrack: service.JudgedProven, goldenFanUpload: service.JudgedLikely} {
		got := service.Judge(service.VerdictInput{Identity: identity, Audio: audio, Source: source, CandidateTitle: "Live at City Hall"}, productionCuts)
		if got.Kind != want {
			t.Errorf("%s source = %s, want %s; reasons: %v", source.Kind, got.Kind, want, got.Reasons)
		}
	}
	withoutPreview := service.Judge(service.VerdictInput{Identity: identity, Audio: service.AudioEvidence{Length: 297}, Source: goldenArtTrack, CandidateTitle: "Live at City Hall"}, productionCuts)
	if withoutPreview.Kind != service.JudgedUnknown || withoutPreview.Grade != domain.GradeC {
		t.Errorf("no preview = %s/%s, want unknown/C", withoutPreview.Kind, withoutPreview.Grade)
	}
}

func goldenPavarotti(t *testing.T) {
	identity := service.IdentityEvidence{Version: "v1", ISRC: "ITB000000001", MBID: "mb-studio", Title: "Nessun Dorma", Artist: "Luciano Pavarotti", CatalogLengths: map[string]float64{"deezer": 195}}
	audio := service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-live", "Nessun Dorma (Live)", 195, "Luciano Pavarotti")}, Preview: preview(0.45), Length: 195}
	got := service.Judge(service.VerdictInput{Identity: identity, Audio: audio, Source: goldenFanUpload, CandidateTitle: "Nessun Dorma"}, productionCuts)
	if got.Kind != service.JudgedContradicted || got.Grade != domain.GradeF {
		t.Errorf("verdict = %s/%s, want contradicted/F; reasons: %v", got.Kind, got.Grade, got.Reasons)
	}
}

func goldenTravisScottOutside(t *testing.T) {
	identity := service.IdentityEvidence{Version: "v1", ISRC: "USSM10000001", MBID: "mb-ts", Title: "outside", Artist: "Travis Scott", CatalogLengths: map[string]float64{"deezer": 241}}
	audio := service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-other", "Outside", 215, "Another Artist")}, Length: 215}
	got := service.Judge(service.VerdictInput{Identity: identity, Audio: audio, Source: goldenFanUpload, CandidateTitle: "outside"}, productionCuts)
	if got.Kind != service.JudgedContradicted {
		t.Errorf("verdict = %s, want contradicted; reasons: %v", got.Kind, got.Reasons)
	}
}

func goldenUnreleasedTrack(t *testing.T) {
	unreleased := service.IdentityEvidence{Version: "v1", Title: "Leaked Song", Artist: "Artist"}
	other := []domain.AcoustIDResult{linked("mb-other", "Another Song", 200, "Someone")}
	answers := map[string]service.AudioEvidence{
		"an acoustid answer and a differing tag": {AcoustID: other, Length: 200},
		"a preview that is absent":               {Preview: preview(0.45), Length: 200},
		"both together":                          {AcoustID: other, Preview: preview(0.45), Length: 200},
		"nothing":                                {},
	}
	for name, audio := range answers {
		got := service.Judge(service.VerdictInput{Identity: unreleased, Audio: audio, Source: goldenFanUpload, CandidateTitle: "Leaked Song (Live)"}, productionCuts)
		if got.Kind != service.JudgedUnknown || got.Grade != domain.BestAvailable || len(got.Reasons) == 0 || got.JudgedAgainst != "v1" {
			t.Errorf("%s = %s/%s %v, want unknown/best_available with a reason", name, got.Kind, got.Grade, got.Reasons)
		}
	}
}

func TestJudge_CallerFacts(t *testing.T) {
	art := service.SourceEvidence{Kind: domain.ArtTrack}
	identity := service.IdentityEvidence{
		Version: "v1", ISRC: "USRC10000001", MBID: "mb-bound", MergedMBIDs: []domain.MBID{"mb-merged"}, Title: "Song", Artist: "Artist",
		CatalogLengths: map[string]float64{"deezer": 200},
	}
	noISRC := identity
	noISRC.ISRC = ""
	dup := []domain.AcoustIDResult{linked("mb-dup", "Song", 200, "Artist")}

	cases := []struct {
		name      string
		identity  service.IdentityEvidence
		audio     service.AudioEvidence
		wantKind  service.JudgedKind
		wantLower bool
	}{
		{"a merged MBID is the bound recording", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-merged", "Song", 200, "Artist")}, Length: 200}, service.JudgedProven, false},
		{"a link with no MBID names nothing, so it neither proves nor contradicts", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("", "Other Song", 200, "Someone")}, Preview: preview(0.40), Length: 200}, service.JudgedUnknown, false},
		{"links that carry no title name nothing", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-untitled", "", 200, "Someone")}, Preview: preview(0.40), Length: 200}, service.JudgedUnknown, false},
		{"a recording whose looked-up ISRCs include the bound one is the bound recording", identity, service.AudioEvidence{AcoustID: dup, Length: 200, RecordingFacts: map[domain.MBID]domain.RecordingFacts{"mb-dup": {MBID: "mb-dup", Title: "Song", ISRCs: []string{"usrc10000001"}}}}, service.JudgedProven, false},
		{"a looked-up recording with another ISRC is another recording", identity, service.AudioEvidence{AcoustID: dup, Length: 200, RecordingFacts: map[domain.MBID]domain.RecordingFacts{"mb-dup": {MBID: "mb-dup", Title: "Song", ISRCs: []string{"USRC19999999"}}}}, service.JudgedUnknown, false},
		{"a looked-up duplicate with no ISRC and the same version is likely", identity, service.AudioEvidence{AcoustID: dup, Length: 200, RecordingFacts: map[domain.MBID]domain.RecordingFacts{"mb-dup": {MBID: "mb-dup", Title: "Song"}}}, service.JudgedLikely, false},
		{"a looked-up duplicate whose disambiguation says live is another version", noISRC, service.AudioEvidence{AcoustID: dup, Length: 200, RecordingFacts: map[domain.MBID]domain.RecordingFacts{"mb-dup": {MBID: "mb-dup", Title: "Song", Disambiguation: "live"}}}, service.JudgedUnknown, false},
		{"a same-title link whose version cannot be looked up is not a duplicate when lookups are required", noISRC, service.AudioEvidence{AcoustID: dup, Length: 200, RequireVersionFacts: true}, service.JudgedUnknown, false},
		{"a same-title link is a duplicate by its own title when lookups are not required", noISRC, service.AudioEvidence{AcoustID: dup, Length: 200}, service.JudgedLikely, false},
		{"most surviving links naming other songs outvote one same-title duplicate", noISRC, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{
			linked("mb-dup", "Song", 200, "Artist"), linked("mb-a", "Other A", 200, "Someone"), linked("mb-b", "Other B", 200, "Someone"),
		}, Preview: preview(0.40), Length: 200}, service.JudgedContradicted, true},
		{"a bound link with a length outside every catalog length is only likely and lowers a stored grade", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-bound", "Song", 0, "Artist")}, Length: 262}, service.JudgedLikely, true},
		{"a bound link inside the catalog length is proven and lowers nothing", identity, service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-bound", "Song", 0, "Artist")}, Length: 201}, service.JudgedProven, false},
		{"a length outside every catalog length with no fingerprint answer lowers nothing", identity, service.AudioEvidence{Length: 262}, service.JudgedUnknown, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := service.Judge(service.VerdictInput{Identity: tc.identity, Audio: tc.audio, Source: art, CandidateTitle: "Song"}, productionCuts)
			if got.Kind != tc.wantKind || got.LowersStoredGrade != tc.wantLower {
				t.Errorf("verdict = %s lowers=%v, want %s lowers=%v; reasons: %v", got.Kind, got.LowersStoredGrade, tc.wantKind, tc.wantLower, got.Reasons)
			}
		})
	}
}

func TestJudge_ALengthContradictionLowersTheGradeBelowA(t *testing.T) {
	identity := service.IdentityEvidence{Version: "v1", MBID: "mb-bound", Title: "Song", Artist: "Artist", CatalogLengths: map[string]float64{"deezer": 200}}
	audio := func(length float64) service.AudioEvidence {
		return service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-bound", "Song", 0, "Artist")}, Length: length}
	}

	fits := service.Judge(service.VerdictInput{Identity: identity, Audio: audio(200), Source: service.SourceEvidence{Kind: domain.ArtTrack}, CandidateTitle: "Song"}, productionCuts)
	wrongLength := service.Judge(service.VerdictInput{Identity: identity, Audio: audio(262), Source: service.SourceEvidence{Kind: domain.ArtTrack}, CandidateTitle: "Song"}, productionCuts)

	if fits.Grade != domain.GradeA || wrongLength.Grade != domain.GradeB || !wrongLength.Grade.IsKnown() {
		t.Errorf("grades = %s and %s, want A for the fitting file and B for the wrong-length one", fits.Grade, wrongLength.Grade)
	}
}

func TestJudge_ADoubtedReferenceCapsAFingerprintProofAtLikely(t *testing.T) {
	identity := service.IdentityEvidence{Version: "v1", MBID: "mb-bound", Doubted: true, Title: "Song", Artist: "Artist", CatalogLengths: map[string]float64{"deezer": 200}}

	byAcoustID := service.Judge(service.VerdictInput{Identity: identity, Audio: service.AudioEvidence{AcoustID: []domain.AcoustIDResult{linked("mb-bound", "Song", 200, "Artist")}, Length: 200}, Source: service.SourceEvidence{Kind: domain.ArtTrack}, CandidateTitle: "Song"}, productionCuts)
	byPreview := service.Judge(service.VerdictInput{Identity: identity, Audio: service.AudioEvidence{Preview: preview(0.05), Length: 200}, Source: service.SourceEvidence{Kind: domain.ArtTrack}, CandidateTitle: "Song"}, productionCuts)

	if byAcoustID.Kind != service.JudgedLikely || byPreview.Kind != service.JudgedLikely || byAcoustID.LowersStoredGrade {
		t.Errorf("verdicts = %s and %s (lowers %v), want likely for both and no lowering", byAcoustID.Kind, byPreview.Kind, byAcoustID.LowersStoredGrade)
	}
}

func TestJudge_AUserUploadIsProvenByAPreviewAtTheCutWhateverItsSource(t *testing.T) {
	identity := service.IdentityEvidence{Version: "v1", ISRC: "USRC10000001", Title: "Song", Artist: "Artist", CatalogLengths: map[string]float64{"deezer": 200}}

	got := service.Judge(service.VerdictInput{Identity: identity, Audio: service.AudioEvidence{Preview: preview(0.08), Length: 200}, Source: service.SourceEvidence{Kind: domain.UserUpload}}, productionCuts)

	if got.Kind != service.JudgedProven {
		t.Errorf("verdict = %s, want proven: a user's own file needs no official source", got.Kind)
	}
}

func TestCutsWithProvenMax_TheProvenCutComesFromTheCallerAndNeverExceedsTheLikelyCut(t *testing.T) {
	loose := service.CutsWithProvenMax(0.25)
	strict := service.CutsWithProvenMax(0.05)

	if loose.ProvenMax != 0.25 || loose.LikelyMax < loose.ProvenMax {
		t.Errorf("loose cuts = %+v, want a proven cut of 0.25 under the likely cut", loose)
	}
	if strict.ProvenMax != 0.05 || strict.LikelyMax != productionCuts.LikelyMax || strict.AbsentMin != productionCuts.AbsentMin {
		t.Errorf("strict cuts = %+v, want only the proven cut changed", strict)
	}
}
