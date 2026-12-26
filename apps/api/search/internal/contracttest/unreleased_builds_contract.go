package contracttest

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"reflect"
	"slices"
	"testing"
	"time"
)

var (
	unreleasedNow     = time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	unreleasedChannel = mustContractChannel("UCr_iyUANcn9OX_yy9piYoLw")
	unreleasedOther   = mustContractChannel("UCyI0V6RmULLsRxegMTCmkWQ")
)

const (
	unreleasedLongAfter      = 40 * 24 * time.Hour
	unreleasedBuildExpired   = 8 * 24 * time.Hour
	unreleasedRetryAt        = 2 * time.Hour
	unreleasedBeforeAnyDue   = 30 * time.Minute
	unreleasedAfterBothDue   = 3 * time.Hour
	unreleasedPastWant       = 31 * 24 * time.Hour
	unreleasedRetryDaysLater = 48 * time.Hour
	unreleasedAfterRetryDays = 49 * time.Hour
	unreleasedWantedAgain    = 2 * 24 * time.Hour
)

func mustContractChannel(text string) artist.Channel {
	c, err := artist.NewChannel(text)
	if err != nil {
		panic(err)
	}
	return c
}

func UnreleasedBuildsContract(t *testing.T, newBuilds func(t *testing.T) ports.UnreleasedBuilds) {
	t.Helper()
	contracts := map[string]func(*testing.T, ports.UnreleasedBuilds){
		"a wanted artist reads back wanted and due":                        contractUnreleasedWanted,
		"a channel never wanted has no build":                              contractUnreleasedUnknown,
		"wanting a built artist again keeps its build and asks again":      contractUnreleasedWantedAgain,
		"a saved build reads back with every field and its songs in order": contractUnreleasedSaved,
		"saving a build again replaces its songs whole":                    contractUnreleasedResaved,
		"a saved try keeps the songs and moves the build":                  contractUnreleasedTry,
		"due gives the artist due soonest and none when nothing is due":    contractUnreleasedDue,
		"due skips an artist nobody asked for in thirty days":              contractUnreleasedDueAsked,
		"search finds stored songs by part of a title with their artist":   contractUnreleasedSearch,
		"search keeps to the limit and finds nothing for an unknown title": contractUnreleasedSearchLimit,
		"search gives an artist's songs in their stored order":             contractUnreleasedSearchOrder,
		"search reads an underscore or percent in the query as itself":     contractUnreleasedSearchLiteral,
		"due gives an artist asked for two days ago":                       contractUnreleasedDueAskedDaysAgo,
		"wanting an artist given up queues it again with every try back":   contractUnreleasedWantGivenUp,
		"a want while a build runs outlasts the build it saves":            contractUnreleasedWantDuringBuild,
		"a want while a build runs outlasts the try it saves":              contractUnreleasedWantDuringTry,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newBuilds(t)) })
	}
}

func mustBuild(t *testing.T, b ports.UnreleasedBuilds, channel artist.Channel) unreleased.Build {
	t.Helper()
	got, found, err := b.Build(t.Context(), channel)
	if err != nil || !found {
		t.Fatalf("Build = found %v, %v; want a stored build", found, err)
	}
	return got
}

func mustWantBuild(t *testing.T, b ports.UnreleasedBuilds, channel artist.Channel, at time.Time) {
	t.Helper()
	if err := b.Want(t.Context(), channel, at); err != nil {
		t.Fatalf("Want: %v", err)
	}
}

func contractSongs() []unreleased.Song {
	link := core.AudioLink{Provider: core.AudioProviderYouTube, ExternalID: "aBcDeFgHiJk", URL: "https://www.youtube.com/watch?v=aBcDeFgHiJk"}
	return []unreleased.Song{
		{
			Genius: 7, Title: "Lift", GeniusURL: "https://genius.com/Radiohead-lift-lyrics", CoverURL: "https://images.genius.com/lift.jpg",
			Released: unreleased.Date{Year: 1996, Month: 5}, Quality: "CD Quality", OffStreaming: true, OpenURL: "https://pillows.su/f/1", OpenHost: "pillows.su",
			AudioLinks: []core.AudioLink{link}, HasMedia: true, Sheet: true,
			Versions: []unreleased.Version{{Title: "Lift [V1]", Label: "V1", Quality: "CD Quality", OpenURL: "https://pillows.su/f/1", OpenHost: "pillows.su", AudioLinks: []core.AudioLink{link}}},
		},
		{Title: "Big Boots"},
	}
}

func contractUnreleasedWanted(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)

	got := mustBuild(t, b, unreleasedChannel)

	if want := unreleased.Wanted(unreleasedNow); !sameBuild(got, want) {
		t.Errorf("build = %+v, want %+v", got, want)
	}
	if channel, _, found, err := b.Due(t.Context(), unreleasedNow); err != nil || !found || channel != unreleasedChannel {
		t.Errorf("Due = %v found %v, %v; want the wanted channel", channel.ID(), found, err)
	}
}

func sameBuild(a, b unreleased.Build) bool {
	return a.State == b.State && a.Name == b.Name && a.Complete == b.Complete && a.Tries == b.Tries &&
		a.RequestedAt.Equal(b.RequestedAt) && a.BuiltAt.Equal(b.BuiltAt) && a.NextAt.Equal(b.NextAt)
}

func contractUnreleasedUnknown(t *testing.T, b ports.UnreleasedBuilds) {
	if _, found, err := b.Build(t.Context(), unreleasedChannel); err != nil || found {
		t.Errorf("Build = found %v, %v; want none", found, err)
	}
	if songs, err := b.Songs(t.Context(), unreleasedChannel); err != nil || len(songs) != 0 {
		t.Errorf("Songs = %v, %v; want none", songs, err)
	}
}

func contractUnreleasedWantedAgain(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	built := unreleased.Wanted(unreleasedNow).Built("Radiohead", true, unreleasedNow)
	if err := b.SaveBuild(t.Context(), unreleasedChannel, built, contractSongs()); err != nil {
		t.Fatalf("SaveBuild: %v", err)
	}
	later := unreleasedNow.Add(unreleasedLongAfter)

	mustWantBuild(t, b, unreleasedChannel, later)

	if got, want := mustBuild(t, b, unreleasedChannel), built.Asked(later); !sameBuild(got, want) {
		t.Errorf("build = %+v, want %+v", got, want)
	}
	if songs, err := b.Songs(t.Context(), unreleasedChannel); err != nil || len(songs) != 2 {
		t.Errorf("Songs = %d, %v; want the two built songs kept", len(songs), err)
	}
}

func contractUnreleasedSaved(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	built := unreleased.Wanted(unreleasedNow).Built("Radiohead", false, unreleasedNow.Add(time.Minute))

	if err := b.SaveBuild(t.Context(), unreleasedChannel, built, contractSongs()); err != nil {
		t.Fatalf("SaveBuild: %v", err)
	}

	if got := mustBuild(t, b, unreleasedChannel); !sameBuild(got, built) {
		t.Errorf("build = %+v, want %+v", got, built)
	}
	songs, err := b.Songs(t.Context(), unreleasedChannel)
	if err != nil || !reflect.DeepEqual(songs, contractSongs()) {
		t.Errorf("Songs =\n%+v, %v\nwant\n%+v", songs, err, contractSongs())
	}
}

func contractUnreleasedResaved(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	built := unreleased.Wanted(unreleasedNow).Built("Radiohead", true, unreleasedNow)
	if err := b.SaveBuild(t.Context(), unreleasedChannel, built, contractSongs()); err != nil {
		t.Fatalf("SaveBuild: %v", err)
	}

	if err := b.SaveBuild(t.Context(), unreleasedChannel, built, []unreleased.Song{{Title: "Nude"}}); err != nil {
		t.Fatalf("SaveBuild again: %v", err)
	}

	if songs, err := b.Songs(t.Context(), unreleasedChannel); err != nil || len(songs) != 1 || songs[0].Title != "Nude" {
		t.Errorf("Songs = %+v, %v; want only Nude", songs, err)
	}
}

func contractUnreleasedTry(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	built := unreleased.Wanted(unreleasedNow).Built("Radiohead", true, unreleasedNow)
	if err := b.SaveBuild(t.Context(), unreleasedChannel, built, contractSongs()); err != nil {
		t.Fatalf("SaveBuild: %v", err)
	}
	tried := built.Failed(unreleasedNow.Add(unreleasedBuildExpired), 0.5)

	if err := b.SaveTry(t.Context(), unreleasedChannel, tried); err != nil {
		t.Fatalf("SaveTry: %v", err)
	}

	if got := mustBuild(t, b, unreleasedChannel); !sameBuild(got, tried) {
		t.Errorf("build = %+v, want %+v", got, tried)
	}
	if songs, err := b.Songs(t.Context(), unreleasedChannel); err != nil || len(songs) != 2 {
		t.Errorf("Songs = %d, %v; want the built songs kept", len(songs), err)
	}
}

func contractUnreleasedDue(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	mustWantBuild(t, b, unreleasedOther, unreleasedNow)
	if err := b.SaveTry(t.Context(), unreleasedChannel, unreleased.Wanted(unreleasedNow).Later(unreleasedNow.Add(unreleasedRetryAt))); err != nil {
		t.Fatalf("SaveTry: %v", err)
	}
	if err := b.SaveTry(t.Context(), unreleasedOther, unreleased.Wanted(unreleasedNow).Later(unreleasedNow.Add(time.Hour))); err != nil {
		t.Fatalf("SaveTry: %v", err)
	}

	if _, _, found, err := b.Due(t.Context(), unreleasedNow.Add(unreleasedBeforeAnyDue)); err != nil || found {
		t.Errorf("Due before either = found %v, %v; want none", found, err)
	}
	channel, build, found, err := b.Due(t.Context(), unreleasedNow.Add(unreleasedAfterBothDue))
	if err != nil || !found || channel != unreleasedOther || !build.NextAt.Equal(unreleasedNow.Add(time.Hour)) {
		t.Errorf("Due = %v %+v found %v, %v; want the one due soonest", channel.ID(), build, found, err)
	}
}

func contractUnreleasedDueAsked(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	built := unreleased.Wanted(unreleasedNow).Built("Radiohead", true, unreleasedNow)
	if err := b.SaveBuild(t.Context(), unreleasedChannel, built, nil); err != nil {
		t.Fatalf("SaveBuild: %v", err)
	}

	if _, _, found, err := b.Due(t.Context(), unreleasedNow.Add(unreleasedPastWant)); err != nil || found {
		t.Errorf("Due = found %v, %v; want none, nobody asked in 30 days", found, err)
	}
}

func contractUnreleasedSearch(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	mustWantBuild(t, b, unreleasedOther, unreleasedNow)
	if err := b.SaveBuild(t.Context(), unreleasedChannel, unreleased.Wanted(unreleasedNow).Built("Radiohead", true, unreleasedNow), contractSongs()); err != nil {
		t.Fatalf("SaveBuild: %v", err)
	}
	if err := b.SaveBuild(t.Context(), unreleasedOther, unreleased.Wanted(unreleasedNow).Built("sombr", true, unreleasedNow), []unreleased.Song{{Title: "Lifted Up"}}); err != nil {
		t.Fatalf("SaveBuild: %v", err)
	}

	hits, err := b.Search(t.Context(), "lift", 20)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}

	got := make([]string, len(hits))
	for i, h := range hits {
		got[i] = h.Artist + ": " + h.Song.Title
	}
	slices.Sort(got)
	if want := []string{"Radiohead: Lift", "sombr: Lifted Up"}; !slices.Equal(got, want) {
		t.Errorf("Search = %v, want %v", got, want)
	}
	for _, h := range hits {
		if h.Song.Title == "Lift" && !reflect.DeepEqual(h.Song, contractSongs()[0]) {
			t.Errorf("hit = %+v, want the whole stored song", h.Song)
		}
	}
}

func contractUnreleasedSearchLimit(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	songs := []unreleased.Song{{Title: "Lift"}, {Title: "Lift [V2]"}, {Title: "Lift Off"}}
	if err := b.SaveBuild(t.Context(), unreleasedChannel, unreleased.Wanted(unreleasedNow).Built("Radiohead", true, unreleasedNow), songs); err != nil {
		t.Fatalf("SaveBuild: %v", err)
	}

	if hits, err := b.Search(t.Context(), "lift", 2); err != nil || len(hits) != 2 {
		t.Errorf("Search limit 2 = %d hits, %v; want 2", len(hits), err)
	}
	if hits, err := b.Search(t.Context(), "paranoid", 20); err != nil || len(hits) != 0 {
		t.Errorf("Search unknown = %v, %v; want none", hits, err)
	}
}

func contractUnreleasedSearchOrder(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	songs := []unreleased.Song{{Title: "Lift"}, {Title: "Lift [V2]"}, {Title: "Lift Off"}}
	if err := b.SaveBuild(t.Context(), unreleasedChannel, unreleased.Wanted(unreleasedNow).Built("Radiohead", true, unreleasedNow), songs); err != nil {
		t.Fatalf("SaveBuild: %v", err)
	}

	hits, err := b.Search(t.Context(), "lift", 2)

	if err != nil || len(hits) != 2 || hits[0].Song.Title != "Lift" || hits[1].Song.Title != "Lift [V2]" {
		t.Errorf("Search = %+v, %v; want Lift then Lift [V2], as stored", hits, err)
	}
}

func contractUnreleasedSearchLiteral(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	if err := b.SaveBuild(t.Context(), unreleasedChannel, unreleased.Wanted(unreleasedNow).Built("Radiohead", true, unreleasedNow), []unreleased.Song{{Title: "Lift"}}); err != nil {
		t.Fatalf("SaveBuild: %v", err)
	}

	for _, query := range []string{"l_ft", "l%t"} {
		if hits, err := b.Search(t.Context(), query, 20); err != nil || len(hits) != 0 {
			t.Errorf("Search(%q) = %+v, %v; want none: no title holds it", query, hits, err)
		}
	}
}

func contractUnreleasedDueAskedDaysAgo(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	if err := b.SaveTry(t.Context(), unreleasedChannel, unreleased.Wanted(unreleasedNow).Later(unreleasedNow.Add(unreleasedRetryDaysLater))); err != nil {
		t.Fatalf("SaveTry: %v", err)
	}

	channel, _, found, err := b.Due(t.Context(), unreleasedNow.Add(unreleasedAfterRetryDays))

	if err != nil || !found || channel != unreleasedChannel {
		t.Errorf("Due = %v found %v, %v; want the artist asked two days ago", channel.ID(), found, err)
	}
}

func contractUnreleasedWantGivenUp(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	givenUp := unreleased.Wanted(unreleasedNow)
	for range unreleased.MaxTries {
		givenUp = givenUp.Failed(unreleasedNow, 0.5)
	}
	if err := b.SaveTry(t.Context(), unreleasedChannel, givenUp); err != nil {
		t.Fatalf("SaveTry: %v", err)
	}
	later := unreleasedNow.Add(unreleasedWantedAgain)

	mustWantBuild(t, b, unreleasedChannel, later)

	got := mustBuild(t, b, unreleasedChannel)
	if want := givenUp.Asked(later); !sameBuild(got, want) || got.State != unreleased.StateWanted || got.Tries != 0 {
		t.Errorf("build = %+v, want %+v: wanted again with every try back", got, want)
	}
	if channel, _, found, err := b.Due(t.Context(), later); err != nil || !found || channel != unreleasedChannel {
		t.Errorf("Due = %v found %v, %v; want the artist due at once", channel.ID(), found, err)
	}
}

func contractUnreleasedWantDuringBuild(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	read := mustBuild(t, b, unreleasedChannel)
	asked := unreleasedNow.Add(unreleasedLongAfter)
	mustWantBuild(t, b, unreleasedChannel, asked)

	if err := b.SaveBuild(t.Context(), unreleasedChannel, read.Built("Radiohead", true, asked.Add(time.Minute)), contractSongs()); err != nil {
		t.Fatalf("SaveBuild: %v", err)
	}

	if got := mustBuild(t, b, unreleasedChannel); !got.RequestedAt.Equal(asked) || got.State != unreleased.StateBuilt {
		t.Errorf("build = %+v, want it built and asked for at %v, the want that came during the build", got, asked)
	}
}

func contractUnreleasedWantDuringTry(t *testing.T, b ports.UnreleasedBuilds) {
	mustWantBuild(t, b, unreleasedChannel, unreleasedNow)
	read := mustBuild(t, b, unreleasedChannel)
	asked := unreleasedNow.Add(unreleasedLongAfter)
	mustWantBuild(t, b, unreleasedChannel, asked)

	if err := b.SaveTry(t.Context(), unreleasedChannel, read.Failed(asked.Add(time.Minute), 0.5)); err != nil {
		t.Fatalf("SaveTry: %v", err)
	}

	if got := mustBuild(t, b, unreleasedChannel); !got.RequestedAt.Equal(asked) || got.Tries != 1 {
		t.Errorf("build = %+v, want one try and asked for at %v, the want that came during the build", got, asked)
	}
}
