package unreleased_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/unreleased"
	"reflect"
	"testing"
)

func TestDate_PrintsTheKnownPartsYearFirst(t *testing.T) {
	for date, want := range map[unreleased.Date]string{
		{Year: 2019, Month: 5, Day: 3}: "2019-05-03",
		{Year: 2019, Month: 11}:        "2019-11",
		{Year: 2019}:                   "2019",
		{Year: 2019, Day: 3}:           "2019",
		{}:                             "",
		{Month: 5, Day: 3}:             "",
	} {
		if got := date.String(); got != want {
			t.Errorf("%+v.String() = %q, want %q", date, got, want)
		}
	}
}

func TestBestVersion_TheBestQualityWinsThenTheLatestVNumber(t *testing.T) {
	song := unreleased.Song{Title: "Lift", Versions: []unreleased.Version{
		{Title: "Lift [V1]", Label: "V1", Quality: "CD Quality"},
		{Title: "Lift [V3]", Label: "V3", Quality: "Low Quality"},
		{Title: "Lift [V2]", Label: "V2", Quality: "cd quality"},
		{Title: "Lift [V1.1]", Label: "V1.1", Quality: "Recording"},
	}}

	if got := song.BestVersion().Title; got != "Lift [V2]" {
		t.Errorf("BestVersion = %q, want the latest of the two CD quality versions, Lift [V2]", got)
	}
}

func TestBestVersion_ASongWithoutVersionsIsItsOwnVersion(t *testing.T) {
	link := core.AudioLink{Provider: core.AudioProviderYouTube, ExternalID: "dQw4w9WgXcQ", URL: "https://www.youtube.com/watch?v=dQw4w9WgXcQ"}
	song := unreleased.Song{Title: "Lift", Quality: "High Quality", OpenURL: "https://pillows.su/f/1", OpenHost: "pillows.su", AudioLinks: []core.AudioLink{link}}

	want := unreleased.Version{Title: "Lift", Quality: "High Quality", OpenURL: "https://pillows.su/f/1", OpenHost: "pillows.su", AudioLinks: []core.AudioLink{link}}
	if got := song.BestVersion(); !reflect.DeepEqual(got, want) {
		t.Errorf("BestVersion = %+v, want %+v", got, want)
	}
}
