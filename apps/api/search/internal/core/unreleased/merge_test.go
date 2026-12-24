package unreleased_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/unreleased"
	"slices"
	"testing"
)

func TestMerge_ASheetSongJoinsTheGeniusSongOfTheSameTitle(t *testing.T) {
	genius := []unreleased.Song{{Genius: 1, Title: "Lift", GeniusURL: "https://genius.com/Radiohead-lift-lyrics"}}
	sheets := []unreleased.Song{{
		Title: "LIFT", Sheet: true, Quality: "CD Quality", OpenURL: "https://pillows.su/f/1", OpenHost: "pillows.su",
		AudioLinks: []core.AudioLink{youtube("aBcDeFgHiJk")}, Versions: []unreleased.Version{{Title: "Lift [V1]", Label: "V1", Quality: "CD Quality"}},
	}}

	got := unreleased.Merge(genius, sheets)

	if len(got) != 1 {
		t.Fatalf("Merge = %v, want one song", titles(got))
	}
	s := got[0]
	if s.Genius != 1 || s.Title != "Lift" || !s.Sheet || s.Quality != "CD Quality" || s.OpenURL != "https://pillows.su/f/1" || s.OpenHost != "pillows.su" ||
		!s.HasMedia || !slices.Equal(s.AudioLinks, []core.AudioLink{youtube("aBcDeFgHiJk")}) || len(s.Versions) != 1 {
		t.Errorf("merged = %+v, want the Genius song with the sheet's quality, file, link and versions", s)
	}
}

func TestMerge_ASheetSongNoGeniusSongMatchesIsAddedAfterThem(t *testing.T) {
	got := unreleased.Merge(
		[]unreleased.Song{{Genius: 1, Title: "Lift"}},
		[]unreleased.Song{{Title: "True Love Waits", Sheet: true}},
	)

	if want := []string{"Lift", "True Love Waits"}; !slices.Equal(titles(got), want) {
		t.Errorf("Merge = %v, want %v", titles(got), want)
	}
}

func TestMerge_AGeniusDemoBecomesAVersionOfItsSong(t *testing.T) {
	got := unreleased.Merge([]unreleased.Song{
		{Genius: 1, Title: "Lift"},
		{Genius: 2, Title: "Lift (Demo)", AudioLinks: []core.AudioLink{youtube("aBcDeFgHiJk")}},
	}, nil)

	if len(got) != 1 || len(got[0].Versions) != 2 {
		t.Fatalf("Merge = %+v, want one song with two versions", got)
	}
	if demo := got[0].Versions[1]; demo.Title != "Lift (Demo)" || demo.Label != "Demo" {
		t.Errorf("second version = %+v, want the demo labelled Demo", demo)
	}
}

func TestMerge_ABareGeniusPageOfASetlistIsNotASong(t *testing.T) {
	got := unreleased.Merge([]unreleased.Song{
		{Genius: 1, Title: "Lift"},
		{Genius: 2, Title: "OK Computer Tour Setlist"},
	}, []unreleased.Song{{Title: "2024 Tracklist", Sheet: true}})

	if want := []string{"Lift", "2024 Tracklist"}; !slices.Equal(titles(got), want) {
		t.Errorf("Merge = %v, want %v: only a bare Genius page is dropped", titles(got), want)
	}
}
