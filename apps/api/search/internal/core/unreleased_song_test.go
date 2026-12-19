package core_test

import (
	"altune/api/search/internal/core"
	"testing"
)

func TestBestVersion_RanksADecimalVersionBetweenItsNeighbours(t *testing.T) {
	for _, c := range []struct {
		labels []string
		want   string
	}{
		{[]string{"V3", "V4", "V3.6"}, "V4"},
		{[]string{"V3", "V3.6"}, "V3.6"},
	} {
		versions := make([]core.UnreleasedVersion, 0, len(c.labels))
		for _, label := range c.labels {
			versions = append(versions, core.UnreleasedVersion{Label: label})
		}
		song := core.UnreleasedSong{Versions: versions}
		if got := song.BestVersion().Label; got != c.want {
			t.Errorf("best of %v = %q, want %q", c.labels, got, c.want)
		}
	}
}

func TestBestVersion_ComparesMinorVersionNumbersAsWholeNumbers(t *testing.T) {
	song := core.UnreleasedSong{Versions: []core.UnreleasedVersion{{Label: "V3.10"}, {Label: "V3.6"}, {Label: "V3.9"}}}
	if got := song.BestVersion().Label; got != "V3.10" {
		t.Errorf("best of V3.10, V3.6, V3.9 = %q, want V3.10", got)
	}
}
