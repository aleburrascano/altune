package searchreplay_test

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"bytes"
	"strings"
	"testing"
)

var foldAll = searchreplay.Ranker{Name: "fold all", Rank: func(groups [][]search.SearchResult, _ string) []search.SearchResult {
	var folded search.SearchResult
	for _, group := range groups {
		for _, r := range group {
			if folded.Title == "" {
				folded = r
				continue
			}
			folded.Sources = append(folded.Sources, r.Sources...)
		}
	}
	return []search.SearchResult{folded}
}}

func isrcTrack(t *testing.T, source, isrc string) search.SearchResult {
	t.Helper()
	r := sourced(t, search.ResultKindTrack, "Halo", "Beyonce", source)
	r.ISRC = isrc
	return r
}

func TestReadRecordings_TwoISRCsOnOneRecordingAreOneSongAndTheRestOfTheLineIsIgnored(t *testing.T) {
	in := `{"isrc":"USSM10800001","mbids":["rec-1"],"listens":5,"users":2}
{"isrc":"USSM10800002","mbids":["rec-1","rec-2"],"listens":0,"users":0}
{"isrc":"USSM10800003","mbids":[],"listens":0,"users":0}
`

	index, err := searchreplay.ReadRecordings(strings.NewReader(in))
	if err != nil {
		t.Fatalf("ReadRecordings: %v", err)
	}

	if same, known := index.Between("USSM10800001", "USSM10800002"); !same || !known {
		t.Errorf("Between = (%v, %v), want same: they share rec-1", same, known)
	}
	if _, known := index.Between("USSM10800001", "USSM10800003"); known {
		t.Error("an ISRC with no recording was treated as known")
	}
}

func TestReadRecordings_RefusesEmptyInputAndALineThatIsNotJSON(t *testing.T) {
	for name, in := range map[string]string{"empty": "", "not json": "isrc\n"} {
		if _, err := searchreplay.ReadRecordings(strings.NewReader(in)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestScoreRecordsAgainst_CountsAResultThatHoldsTwoISRCsOnDifferentRecordings(t *testing.T) {
	recordings, err := searchreplay.ReadRecordings(strings.NewReader(`{"isrc":"USSM10800001","mbids":["rec-1"]}` + "\n" + `{"isrc":"USSM10800002","mbids":["rec-2"]}` + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	first, second := isrcTrack(t, "deezer:1", "USSM10800001"), isrcTrack(t, "spotify:2", "USSM10800002")
	in := recordLine(t, "halo", first, []search.SearchResult{first}, []search.SearchResult{second})

	got, err := searchreplay.ScoreRecordsAgainst(strings.NewReader(in), foldAll, nil, recordings)
	if err != nil {
		t.Fatalf("ScoreRecordsAgainst: %v", err)
	}

	if got.FalseMerges.Queries != 1 || got.FalseMerges.Merged != 1 || got.FalseMerges.Checked != 1 {
		t.Fatalf("false merges = %+v, want one merged result in the one query", got.FalseMerges)
	}
	var out bytes.Buffer
	if err := searchreplay.Report(&out, got); err != nil {
		t.Fatalf("Report: %v", err)
	}
	if !strings.Contains(out.String(), "false merges") {
		t.Errorf("report does not print the false merges:\n%s", out.String())
	}
}

func TestScoreRecordsAgainst_TwoISRCsOnOneRecordingOrUnknownToMusicBrainzAreNotFalseMerges(t *testing.T) {
	recordings, err := searchreplay.ReadRecordings(strings.NewReader(`{"isrc":"USSM10800001","mbids":["rec-1"]}` + "\n" + `{"isrc":"USSM10800002","mbids":["rec-1"]}` + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	first, second, stranger := isrcTrack(t, "deezer:1", "USSM10800001"), isrcTrack(t, "spotify:2", "USSM10800002"), isrcTrack(t, "apple:3", "USSM10800003")
	in := recordLine(t, "halo", first, []search.SearchResult{first}, []search.SearchResult{second}, []search.SearchResult{stranger})

	got, err := searchreplay.ScoreRecordsAgainst(strings.NewReader(in), foldAll, nil, recordings)
	if err != nil {
		t.Fatalf("ScoreRecordsAgainst: %v", err)
	}

	if got.FalseMerges.Merged != 0 || got.FalseMerges.Checked != 1 {
		t.Fatalf("false merges = %+v, want none counted over the one query", got.FalseMerges)
	}
}

func TestScoreRecords_WithNoRecordingsPrintsNoFalseMergeLine(t *testing.T) {
	first := isrcTrack(t, "deezer:1", "USSM10800001")
	got, err := searchreplay.ScoreRecords(strings.NewReader(recordLine(t, "halo", first, []search.SearchResult{first})), foldAll, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}
	var out bytes.Buffer
	if err := searchreplay.Report(&out, got); err != nil {
		t.Fatalf("Report: %v", err)
	}

	if strings.Contains(out.String(), "false merges") {
		t.Errorf("report prints false merges without any MusicBrainz recordings:\n%s", out.String())
	}
}
