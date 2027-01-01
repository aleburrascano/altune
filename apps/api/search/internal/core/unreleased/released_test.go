package unreleased_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/unreleased"
	"reflect"
	"slices"
	"testing"
)

func youtube(id string) unreleased.AudioLink {
	return unreleased.AudioLink{Provider: unreleased.AudioProviderYouTube, ExternalID: core.ProviderExternalID(id), URL: "https://www.youtube.com/watch?v=" + id}
}

func TestReleased_ATitleIsReleasedByItsBaseTitleIgnoringCaseCreditsAndVersionTags(t *testing.T) {
	released := unreleased.NewReleased([]string{"Creep"}, nil)

	for title, want := range map[string]bool{
		"Creep":                  true,
		"CREEP (feat. Somebody)": true,
		"Creep [V1]":             true,
		"Creep (Demo)":           true,
		"Creep (Live)":           false,
		"Creeping":               false,
	} {
		if got := released.Title(title); got != want {
			t.Errorf("Title(%q) = %v, want %v", title, got, want)
		}
	}
}

func TestReleased_AStreamingFlagOrAnAlbumOnTheArtistsListsReleasesADetail(t *testing.T) {
	released := unreleased.NewReleased(nil, []string{"OK Computer", "Unreleased"})

	for name, detail := range map[string]unreleased.Detail{
		"apple or spotify":         {Released: true},
		"album on the own lists":   {Album: "ok computer"},
		"album named the same way": {Album: "OK Computer!"},
	} {
		if !released.Detail(detail) {
			t.Errorf("%s: Detail(%+v) = false, want released", name, detail)
		}
	}
	for name, detail := range map[string]unreleased.Detail{
		"another album":       {Album: "Kid A"},
		"an unreleased album": {Album: "Unreleased"},
		"no album":            {},
	} {
		if released.Detail(detail) {
			t.Errorf("%s: Detail(%+v) = true, want not released", name, detail)
		}
	}
}

func TestDropReleased_ASongWhoseBaseTitleIsReleasedGoesWithAllItsVersions(t *testing.T) {
	songs := []unreleased.Song{
		{Title: "Creep", Sheet: true, Versions: []unreleased.Version{{Title: "Creep [V1]", Label: "V1"}, {Title: "Creep [V2]", Label: "V2"}}},
		{Title: "Lift"},
		{Title: "Nude (Demo)", Genius: 4},
	}

	got := unreleased.DropReleased(songs, unreleased.NewReleased([]string{"Creep", "Nude"}, nil))

	if want := []string{"Lift"}; !slices.Equal(titles(got), want) {
		t.Errorf("DropReleased = %v, want %v", titles(got), want)
	}
}

func TestDetailWanted_AsksForTheFirstFiveHundredGeniusSongsInOrder(t *testing.T) {
	songs := []unreleased.Song{{Title: "From a sheet", Sheet: true}}
	for i := 1; i <= 501; i++ {
		songs = append(songs, unreleased.Song{Genius: unreleased.GeniusID(i), Title: "Song"})
	}

	got := unreleased.DetailWanted(songs)

	if len(got) != 500 || got[0] != 1 || got[499] != 500 {
		t.Errorf("DetailWanted = %d ids from %v to %v, want 500 from 1 to 500", len(got), first(got), last(got))
	}
}

func first(ids []unreleased.GeniusID) unreleased.GeniusID {
	if len(ids) == 0 {
		return 0
	}
	return ids[0]
}

func last(ids []unreleased.GeniusID) unreleased.GeniusID {
	if len(ids) == 0 {
		return 0
	}
	return ids[len(ids)-1]
}

func TestWithDetails_ADetailWithoutMediaKeepsTheMediaTheSongHas(t *testing.T) {
	songs := []unreleased.Song{{Genius: 1, Title: "Leaked", HasMedia: true}}

	got := unreleased.WithDetails(songs, map[unreleased.GeniusID]unreleased.Detail{1: {}}, unreleased.NewReleased(nil, nil))

	if len(got) != 1 || !got[0].HasMedia {
		t.Errorf("WithDetails = %+v, want Leaked still with media", got)
	}
}

func TestWithDetails_DropsASongItsDetailReleasesFillsMediaAndCoverAndKeepsAnUnaskedOne(t *testing.T) {
	songs := []unreleased.Song{
		{Genius: 1, Title: "On Apple"},
		{Genius: 2, Title: "Leaked"},
		{Genius: 3, Title: "Not Asked"},
		{Genius: 4, Title: "Own Art", CoverURL: "https://images.genius.com/own.jpg"},
	}
	details := map[unreleased.GeniusID]unreleased.Detail{
		1: {Released: true, HasMedia: true},
		2: {HasMedia: true, AudioLinks: []unreleased.AudioLink{youtube("dQw4w9WgXcQ")}, AlbumCover: "https://images.genius.com/album.jpg", Album: "Leaks"},
		4: {AlbumCover: "https://images.genius.com/album.jpg"},
	}

	got := unreleased.WithDetails(songs, details, unreleased.NewReleased(nil, nil))

	want := []unreleased.Song{
		{Genius: 2, Title: "Leaked", HasMedia: true, AudioLinks: []unreleased.AudioLink{youtube("dQw4w9WgXcQ")}, CoverURL: "https://images.genius.com/album.jpg"},
		{Genius: 3, Title: "Not Asked"},
		{Genius: 4, Title: "Own Art", CoverURL: "https://images.genius.com/own.jpg"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("WithDetails =\n%+v\nwant\n%+v", got, want)
	}
}

func TestAssemble_MergesTheSourcesDropsReleasedSongsAndTakesTheCoverOfTheYouTubeVideo(t *testing.T) {
	genius := []unreleased.Song{{Genius: 1, Title: "Lift", GeniusURL: "https://genius.com/Radiohead-lift-lyrics"}}
	sheets := []unreleased.Song{
		{Title: "Lift", Sheet: true, Versions: []unreleased.Version{{Title: "Lift [V1]", Label: "V1", Quality: "CD Quality", AudioLinks: []unreleased.AudioLink{youtube("aBcDeFgHiJk")}}}},
		{Title: "Creep", Sheet: true, Versions: []unreleased.Version{{Title: "Creep [V1]", Label: "V1"}}},
	}

	got := unreleased.Assemble(genius, sheets, unreleased.NewReleased([]string{"Creep"}, nil))

	if len(got) != 1 {
		t.Fatalf("Assemble = %v, want only Lift", titles(got))
	}
	lift := got[0]
	if lift.Genius != 1 || lift.GeniusURL == "" || !lift.Sheet || lift.Quality != "CD Quality" || len(lift.Versions) != 1 {
		t.Errorf("Lift = %+v, want the Genius song joined with its sheet row", lift)
	}
	if want := "https://i.ytimg.com/vi/aBcDeFgHiJk/hqdefault.jpg"; lift.CoverURL != want {
		t.Errorf("cover = %q, want the picture of its YouTube video %q", lift.CoverURL, want)
	}
	if !lift.HasMedia || !slices.Equal(lift.AudioLinks, []unreleased.AudioLink{youtube("aBcDeFgHiJk")}) {
		t.Errorf("audio = %v %v, want the sheet's YouTube link", lift.HasMedia, lift.AudioLinks)
	}
}
