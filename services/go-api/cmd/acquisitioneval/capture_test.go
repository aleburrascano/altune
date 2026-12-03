package main

import (
	"altune/go-api/internal/download"
	"altune/go-api/internal/shared/clock"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const testDump = `{
  "track": {
    "id": "3b0fe67b-1111-2222-3333-444455556666",
    "title": "Drinking in L.A.",
    "artist": "Bran Van 3000",
    "album": "Glee",
    "duration_seconds": 99,
    "catalog_duration_seconds": 236,
    "isrc": "CAA509814003",
    "acquisition_status": "failed",
    "failure_reason": "no correct candidate: all 2 candidates rejected (2 fingerprint)",
    "audio_source_url": ""
  },
  "logs": [
    {"time":"2026-09-01T00:00:00Z","level":"INFO","msg":"candidate_evaluated","track_id":"3b0fe67b","source":"youtube","candidate_title":"Drinking in L.A. (Who Mix?)","candidate_channel":"Bran Van 3000 - Topic","candidate_duration":307,"candidate_views":100,"identity_score":8,"metadata_rank":0.2,"qualifier_distance":1,"is_topic":true,"artist_match":true,"feature_match":true,"track_artist":"Bran Van 3000"},
    {"time":"2026-09-01T00:00:01Z","level":"INFO","msg":"candidate_evaluated","track_id":"3b0fe67b","source":"soundcloud","candidate_title":"Drinking in LA","candidate_channel":"randomuploader","candidate_duration":236,"candidate_views":50,"identity_score":9,"metadata_rank":0.5,"qualifier_distance":0,"is_topic":false,"artist_match":false,"feature_match":true,"track_artist":"Bran Van 3000"},
    {"time":"2026-09-01T00:00:02Z","level":"INFO","msg":"acquisition.rejection_summary","track_id":"3b0fe67b","summary":"all 2 candidates rejected (2 fingerprint)"}
  ]
}`

func TestRunCapture_PrintsCaseThatValidateCasesAccepts(t *testing.T) {
	var out bytes.Buffer
	now := time.Date(2026, 9, 28, 0, 0, 0, 0, time.UTC)

	code := runCapture([]string{"-tier", "staging"}, strings.NewReader(testDump), &out, now)
	if code != 0 {
		t.Fatalf("runCapture exit code = %d, stderr not captured; want 0", code)
	}

	var kase download.EvalCase
	if err := json.Unmarshal(out.Bytes(), &kase); err != nil {
		t.Fatalf("output is not a single json object: %v", err)
	}
	if kase.Class != "RW" {
		t.Fatalf("class = %q, want RW", kase.Class)
	}
	if !strings.Contains(kase.Note, "all 2 candidates rejected (2 fingerprint)") {
		t.Fatalf("note = %q, want it to record the rejection stage summary", kase.Note)
	}
	if !strings.Contains(kase.Note, "captured 2026-09-28 from staging") {
		t.Fatalf("note = %q, want the capture disclaimer", kase.Note)
	}

	gotCandidates := 0
	for _, src := range kase.Sources {
		gotCandidates += len(src.Candidates)
	}
	if gotCandidates != 2 {
		t.Fatalf("candidate count = %d, want one per candidate_evaluated line (2)", gotCandidates)
	}

	dir := t.TempDir()
	suite := map[string]any{"cases": []download.EvalCase{kase}}
	raw, err := json.Marshal(suite)
	if err != nil {
		t.Fatalf("marshal suite: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "captured.json"), raw, 0o600); err != nil {
		t.Fatalf("write golden: %v", err)
	}

	if _, err := download.LoadEvalDir(dir); err != nil {
		t.Fatalf("validateCases (via LoadDir) rejected the captured case: %v", err)
	}
}

func TestRunCapture_ExitsTwoOnUnparseableInput(t *testing.T) {
	var out bytes.Buffer
	code := runCapture(nil, strings.NewReader("not json"), &out, clock.Now())
	if code != 2 {
		t.Fatalf("exit code = %d, want 2 for unparseable input", code)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout = %q, want nothing written on failure", out.String())
	}
}

func TestRunCapture_ExitsTwoWhenNoCandidateLogsPresent(t *testing.T) {
	var out bytes.Buffer
	dump := `{"track":{"id":"t1","title":"T","artist":"A","duration_seconds":100},"logs":[]}`
	code := runCapture(nil, strings.NewReader(dump), &out, clock.Now())
	if code != 2 {
		t.Fatalf("exit code = %d, want 2 when the dump has no candidate_evaluated lines", code)
	}
}

func TestRun_DefaultBehaviourUnaffectedByCaptureSubcommand(t *testing.T) {
	if err := run("", ""); err != nil {
		t.Fatalf("default run() (no subcommand) still failed: %v", err)
	}
}

func probeCapture(t *testing.T, args []string, dump string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	code := runCapture(args, strings.NewReader(dump), &out, time.Date(2026, 9, 28, 0, 0, 0, 0, time.UTC))
	return code, out.String()
}

func probeDecodeAndValidate(t *testing.T, out string) download.EvalCase {
	t.Helper()
	var kase download.EvalCase
	if err := json.Unmarshal([]byte(out), &kase); err != nil {
		t.Fatalf("output %q is not one json case: %v", out, err)
	}
	dir := t.TempDir()
	raw, err := json.Marshal(map[string]any{"cases": []download.EvalCase{kase}})
	if err != nil {
		t.Fatalf("marshal suite: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "captured.json"), raw, 0o600); err != nil {
		t.Fatalf("write golden: %v", err)
	}
	if _, err := download.LoadEvalDir(dir); err != nil {
		t.Fatalf("validateCases rejected the captured case: %v\ncase: %s", err, out)
	}
	return kase
}

func probeCandidateCount(kase download.EvalCase) int {
	n := len(kase.Candidates)
	for _, src := range kase.Sources {
		n += len(src.Candidates)
	}
	return n
}

const probeTrack = `{"id":"3b0fe67b-1111-2222-3333-444455556666","title":"Drinking in L.A.","artist":"Bran Van 3000","album":"Glee","duration_seconds":236,"isrc":"CAA509814003","acquisition_status":"failed","failure_reason":"x","audio_source_url":""}`

func probeCandLine(source, title string) string {
	return `{"msg":"candidate_evaluated","source":"` + source + `","candidate_title":"` + title + `","candidate_channel":"ch","candidate_duration":236,"candidate_views":10}`
}

func TestRunCapture_RepeatedCandidateLinesStillProduceAValidCase(t *testing.T) {
	dump := `{"track":` + probeTrack + `,"logs":[` +
		probeCandLine("youtube", "Drinking in L.A.") + `,` +
		probeCandLine("youtube", "Drinking in L.A.") + `,` +
		probeCandLine("soundcloud", "Drinking in L.A.") + `]}`
	code, out := probeCapture(t, []string{"-tier", "staging"}, dump)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	kase := probeDecodeAndValidate(t, out)
	if got := probeCandidateCount(kase); got != 3 {
		t.Fatalf("candidate count = %d, want 3 (one per candidate_evaluated line)", got)
	}
}

func TestRunCapture_IgnoresLogLinesThatAreNotCandidatesOrRejections(t *testing.T) {
	dump := `{"track":` + probeTrack + `,"logs":[` +
		`{"msg":"http request","path":"/v1/tracks","status":200},` +
		probeCandLine("youtube", "A") + `,` +
		`{"level":"WARN","msg":"download failed","source":"youtube","candidate_title":"A"},` +
		probeCandLine("youtube", "B") + `]}`
	code, out := probeCapture(t, []string{"-tier", "staging"}, dump)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	kase := probeDecodeAndValidate(t, out)
	if got := probeCandidateCount(kase); got != 2 {
		t.Fatalf("candidate count = %d, want 2 (only candidate_evaluated lines count)", got)
	}
}

func TestRunCapture_CandidateMissingOptionalFieldsIsOmittedNotRejected(t *testing.T) {
	dump := `{"track":` + probeTrack + `,"logs":[` +
		`{"msg":"candidate_evaluated","source":"youtube","candidate_title":"Drinking in L.A."}]}`
	code, out := probeCapture(t, []string{"-tier", "staging"}, dump)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	kase := probeDecodeAndValidate(t, out)
	if got := probeCandidateCount(kase); got != 1 {
		t.Fatalf("candidate count = %d, want 1", got)
	}
	for _, src := range kase.Sources {
		for _, c := range src.Candidates {
			if c.Duration != 0 || c.ViewCount != 0 || c.Channel != "" {
				t.Fatalf("candidate = %+v, want absent duration/views/channel omitted", c)
			}
		}
	}
}

func TestRunCapture_SuccessfulAcquisitionStillCarriesReviewNote(t *testing.T) {
	dump := `{"track":` + probeTrack + `,"logs":[` + probeCandLine("youtube", "Drinking in L.A.") + `]}`
	code, out := probeCapture(t, []string{"-tier", "live"}, dump)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 for a dump with no rejection_summary", code)
	}
	kase := probeDecodeAndValidate(t, out)
	if !strings.Contains(kase.Note, "captured 2026-09-28 from live") || !strings.Contains(kase.Note, "review before committing") {
		t.Fatalf("note = %q, want \"captured 2026-09-28 from live; review before committing\"", kase.Note)
	}
	if kase.Class != "RW" {
		t.Fatalf("class = %q, want RW", kase.Class)
	}
}

func TestRunCapture_CarriesTheTrackRowIntoTheCase(t *testing.T) {
	code, out := probeCapture(t, []string{"-tier", "staging"}, testDump)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	kase := probeDecodeAndValidate(t, out)
	tr := kase.Track
	if tr.Title != "Drinking in L.A." || tr.Artist != "Bran Van 3000" || tr.Album != "Glee" || tr.CatalogDuration != 236 || tr.Duration != 0 || tr.ISRC != "CAA509814003" {
		t.Fatalf("track = %+v, want title/artist/album/duration/isrc from the dump row", tr)
	}
}

func TestRunCapture_WrongShapeOrTruncatedInputExitsTwoWithNoOutput(t *testing.T) {
	inputs := map[string]string{
		"empty":         "",
		"array":         `[]`,
		"track string":  `{"track":"x","logs":[]}`,
		"logs string":   `{"track":` + probeTrack + `,"logs":"x"}`,
		"truncated":     `{"track":` + probeTrack + `,"logs":[` + probeCandLine("youtube", "A"),
		"string number": `{"track":` + probeTrack + `,"logs":[{"msg":"candidate_evaluated","source":"youtube","candidate_title":"A","candidate_duration":"307"}]}`,
	}
	for name, in := range inputs {
		t.Run(name, func(t *testing.T) {
			code, out := probeCapture(t, nil, in)
			if code != 2 {
				t.Fatalf("exit code = %d for %q, want 2", code, in)
			}
			if out != "" {
				t.Fatalf("stdout = %q, want nothing on failure", out)
			}
		})
	}
}

func TestRunCapture_NonLatinTitleWithoutTrackIDStillGetsAValidCaseID(t *testing.T) {
	dump := `{"track":{"id":"","title":"東京","artist":"椎名林檎","duration_seconds":200},"logs":[` + probeCandLine("youtube", "東京") + `]}`
	code, out := probeCapture(t, []string{"-tier", "staging"}, dump)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	probeDecodeAndValidate(t, out)

	kase := probeDecodeAndValidate(t, out)
	if kase.ID == "" || kase.ID == "captured-" || !strings.HasPrefix(kase.ID, "captured-") {
		t.Fatalf("id = %q, want a non-empty id starting with \"captured-\" (a slug or hash fallback), not the bare prefix", kase.ID)
	}
}

func TestRunCapture_SameDumpTwiceGivesIdenticalCase(t *testing.T) {
	_, first := probeCapture(t, []string{"-tier", "staging"}, testDump)
	_, second := probeCapture(t, []string{"-tier", "staging"}, testDump)
	if first != second {
		t.Fatalf("capture is not deterministic:\nfirst:  %s\nsecond: %s", first, second)
	}
}

func TestRunCapture_ManyCandidatesAllCapturedAndValid(t *testing.T) {
	lines := make([]string, 0, 500)
	for i := range 500 {
		src := "youtube"
		if i%2 == 1 {
			src = "soundcloud"
		}
		lines = append(lines, probeCandLine(src, "Drinking in L.A. take "+strings.Repeat("x", i%7)))
	}
	dump := `{"track":` + probeTrack + `,"logs":[` + strings.Join(lines, ",") + `]}`
	code, out := probeCapture(t, []string{"-tier", "staging"}, dump)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	kase := probeDecodeAndValidate(t, out)
	if got := probeCandidateCount(kase); got != 500 {
		t.Fatalf("candidate count = %d, want 500", got)
	}
}

func TestRunCapture_PrintsExactlyOneJSONObject(t *testing.T) {
	_, out := probeCapture(t, []string{"-tier", "staging"}, testDump)
	dec := json.NewDecoder(strings.NewReader(out))
	var first map[string]any
	if err := dec.Decode(&first); err != nil {
		t.Fatalf("first decode: %v", err)
	}
	var extra any
	if err := dec.Decode(&extra); err == nil {
		t.Fatalf("stdout has a second json value %v after the case, want exactly one", extra)
	}
}

func TestRunCapture_NeverPrintsACaseThatValidateCasesRejects(t *testing.T) {
	dumps := map[string]string{
		"no source on candidate": `{"track":` + probeTrack + `,"logs":[{"msg":"candidate_evaluated","candidate_title":"A"}]}`,
		"no title on candidate":  `{"track":` + probeTrack + `,"logs":[{"msg":"candidate_evaluated","source":"youtube"}]}`,
		"track without artist":   `{"track":{"id":"t1","title":"T","artist":""},"logs":[` + probeCandLine("youtube", "A") + `]}`,
	}
	for name, dump := range dumps {
		t.Run(name, func(t *testing.T) {
			code, out := probeCapture(t, []string{"-tier", "staging"}, dump)
			if code != 0 {
				if out != "" {
					t.Fatalf("exit code = %d but stdout = %q, want nothing on failure", code, out)
				}
				return
			}
			probeDecodeAndValidate(t, out)
		})
	}
}

func TestCaptureCase_CarriesTheCatalogPins(t *testing.T) {
	dump := strings.Replace(testDump, `"isrc": "CAA509814003",`, `"isrc": "CAA509814003",
    "catalog_duration_seconds": 231.5,
    "catalog_mbid": "6f1c2a3e-0000-4000-8000-000000000001",
    "catalog_explicit": false,
    "catalog_sources": [{"provider":"musicbrainz","external_id":"abc"}],`, 1)

	kase, err := captureCase([]byte(dump), "prod", time.Date(2026, 9, 28, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("captureCase: %v", err)
	}
	track := kase.Track
	if track.CatalogDuration != 231.5 || track.CatalogMBID != "6f1c2a3e-0000-4000-8000-000000000001" {
		t.Errorf("catalog duration/mbid = %v / %q", track.CatalogDuration, track.CatalogMBID)
	}
	if track.CatalogExplicit == nil || *track.CatalogExplicit {
		t.Errorf("catalog explicit = %v, want false", track.CatalogExplicit)
	}
	if len(track.CatalogSources) != 1 || track.CatalogSources[0].ExternalID != "abc" {
		t.Errorf("catalog sources = %+v", track.CatalogSources)
	}
}

func TestRunCapture_ReadsProdLinesWhereTheLoggerAddsItsOwnSourceObject(t *testing.T) {
	prodLine := `{"time":"2026-10-16T04:29:14.3239588Z","level":"INFO","source":{"function":"altune/go-api/internal/acquisition/service.logCandidateEvaluated","file":"/src/internal/acquisition/service/matching.go","line":126},"msg":"candidate_evaluated","track_id":"03ae722b-52e2-4c42-a89b-5b7751020358","source":"ytdlp","candidate_title":"Smaxk Or Die","candidate_channel":"Fatt Smaxk","candidate_duration":98,"candidate_views":3147765,"identity_score":60,"metadata_rank":0.275,"qualifier_distance":0,"is_topic":false,"artist_match":true,"feature_match":false,"explicit":false,"track_artist":"Fatt Smaxk & Playboi Carti"}`
	startupLine := `{"time":"2026-10-16T04:17:47.40618187Z","level":"INFO","source":{"function":"altune/go-api/internal/shared/redis.NewClient","file":"/src/internal/shared/redis/redis.go","line":37},"msg":"redis connected"}`
	dump := `{"track":` + probeTrack + `,"logs":[` + startupLine + `,` + prodLine + `]}`
	code, out := probeCapture(t, []string{"-tier", "prod"}, dump)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	kase := probeDecodeAndValidate(t, out)
	if len(kase.Sources) != 1 || kase.Sources[0].Name != "ytdlp" || len(kase.Sources[0].Candidates) != 1 {
		t.Fatalf("sources = %+v, want one ytdlp source with one candidate", kase.Sources)
	}
	if c := kase.Sources[0].Candidates[0]; c.Title != "Smaxk Or Die" || c.Channel != "Fatt Smaxk" || c.Duration != 98 || c.ViewCount != 3147765 {
		t.Fatalf("candidate = %+v, want the prod line's title, channel, duration and views", c)
	}
}

func TestCaptureCase_KeepsTheStoredSourceURL(t *testing.T) {
	track := strings.Replace(probeTrack, `"audio_source_url":""`, `"audio_source_url":"https://music.youtube.com/watch?v=7wBgcalM4c4"`, 1)
	dump := `{"track":` + track + `,"logs":[` + probeCandLine("ytdlp", "Drinking in L.A.") + `]}`

	kase, err := captureCase([]byte(dump), "prod", time.Date(2026, 10, 16, 0, 0, 0, 0, time.UTC))
	capturedURL := kase.Track.AudioSourceURL

	if err != nil {
		t.Fatalf("captureCase: %v", err)
	}
	if want := "https://music.youtube.com/watch?v=7wBgcalM4c4"; kase.Track.AudioSourceURL != want {
		t.Errorf("track audio_source_url = %q, want %q", kase.Track.AudioSourceURL, want)
	}
	if capturedURL == "" {
		t.Error("the dump's audio_source_url was dropped")
	}
}

func TestRunCapture_ACaptureOfAReadyTrackLoadsAsIs(t *testing.T) {
	track := strings.Replace(probeTrack, `"audio_source_url":""`, `"audio_source_url":"https://music.youtube.com/watch?v=7wBgcalM4c4"`, 1)
	dump := `{"track":` + track + `,"logs":[` + probeCandLine("ytdlp", "Drinking in L.A.") + `]}`

	code, out := probeCapture(t, []string{"-tier", "prod"}, dump)

	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if kase := probeDecodeAndValidate(t, out); kase.Stored != nil || kase.Track.AudioSourceURL == "" {
		t.Errorf("stored = %+v, audio_source_url = %q, want the url kept and no stored block", kase.Stored, kase.Track.AudioSourceURL)
	}
}
