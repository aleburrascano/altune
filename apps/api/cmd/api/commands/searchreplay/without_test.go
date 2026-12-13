package searchreplay_test

import (
	"altune/api/cmd/api/commands/searchreplay"
	"altune/api/search"
	"bytes"
	"strings"
	"testing"
)

func TestScoreRecords_ScoresTheServedRankingWithEachProviderRemoved(t *testing.T) {
	track := search.ResultKindTrack
	right := fromProvider(t, track, "Right", "spotify", "", "")
	wrong := fromProvider(t, track, "Wrong", "deezer", "", "")
	in := recordLine(t, "q", right, []search.SearchResult{wrong}, []search.SearchResult{right})

	got, err := searchreplay.ScoreRecords(strings.NewReader(in), concat, nil)
	if err != nil {
		t.Fatalf("ScoreRecords: %v", err)
	}

	if got.Scores[0].AtOne != 0 {
		t.Fatalf("full set #1 = %d, want 0", got.Scores[0].AtOne)
	}
	if len(got.Without) != 2 || got.Without[0].Name != "without deezer" || got.Without[1].Name != "without spotify" {
		t.Fatalf("without = %+v, want deezer then spotify", got.Without)
	}
	if a, b := got.Without[0], got.Without[1]; a.AtOne != 1 || a.MRR != 1 || b.AtOne != 0 || b.Found != 0 {
		t.Errorf("without deezer = %+v, without spotify = %+v; want removing deezer to lift the tap to #1 and removing spotify to lose it", a, b)
	}

	var out bytes.Buffer
	if err := searchreplay.Report(&out, got); err != nil {
		t.Fatalf("Report: %v", err)
	}
	for _, want := range []string{"without deezer", "without spotify", "all"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("report lacks %q:\n%s", want, out.String())
		}
	}
}
