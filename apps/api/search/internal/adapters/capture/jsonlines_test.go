package capture_test

import (
	"altune/api/search/internal/adapters/capture"
	"strings"
	"testing"
)

func TestReadTaps_ReturnsEachLineAndSkipsBlankOnes(t *testing.T) {
	got, err := capture.ReadTaps(strings.NewReader("{\"query_norm\":\"a\"}\n\n{\"query_norm\":\"b\"}\n"))
	if err != nil || len(got) != 2 || got[1].QueryNorm != "b" {
		t.Fatalf("ReadTaps = %v, %v; want two taps", got, err)
	}
}

func TestReadTaps_NamesTheLineOfAMalformedOne(t *testing.T) {
	_, err := capture.ReadTaps(strings.NewReader("{\"query_norm\":\"a\"}\n{oops\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("err = %v, want it to name line 2", err)
	}
}

func TestReadTaps_RefusesEmptyInput(t *testing.T) {
	if _, err := capture.ReadTaps(strings.NewReader("")); err == nil || !strings.Contains(err.Error(), "holds no taps") {
		t.Errorf("err = %v, want the empty-input refusal", err)
	}
}

func TestReadRecords_RefusesARecordWithoutAQueryAndNamesTheLine(t *testing.T) {
	_, err := capture.ReadRecords(strings.NewReader("{\"providers\":[]}\n"))
	if err == nil || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("err = %v, want it to name line 1", err)
	}
}

func TestReadPages_RefusesAPageWhoseSeedListingIsEmpty(t *testing.T) {
	_, err := capture.ReadPages(strings.NewReader("{\"seed\":\"deezer:1\",\"listings\":[{\"provider\":\"deezer\",\"releases\":[]}]}\n"))
	if err == nil || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("err = %v, want it to name line 1", err)
	}
}

func TestReadRecordings_TwoISRCsOfOneRecordingShareAnIndexEntry(t *testing.T) {
	index, err := capture.ReadRecordings(strings.NewReader("{\"isrc\":\"A\",\"mbids\":[\"m1\"]}\n{\"isrc\":\"B\",\"mbids\":[\"m1\"]}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if same, known := index.Between("A", "B"); !known || !same {
		t.Errorf("Between = %v, %v; want the same recording", same, known)
	}
}
