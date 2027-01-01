package unreleased_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/core/unreleased"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	shellunreleased "altune/api/search/internal/shell/unreleased"
)

const (
	radioheadMB  core.MusicBrainzID        = "a74b1b7f-71a5-4011-9441-d0b5e4122711"
	radioheadID  unreleased.GeniusArtistID = 604
	radioheadPg  store.GeniusPage          = "Radiohead"
	radioheadQ   store.WikidataID          = "Q44190"
	radioheadApl store.AppleArtistID       = "657515"
)

var (
	buildStart = time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	radiohead  = mustChannel("UCr_iyUANcn9OX_yy9piYoLw")
)

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func mustChannel(text string) artist.Channel {
	c, err := artist.NewChannel(text)
	if err != nil {
		panic(err)
	}
	return c
}

func youtube(id string) unreleased.AudioLink {
	return unreleased.AudioLink{Provider: unreleased.AudioProviderYouTube, ExternalID: core.ProviderExternalID(id), URL: "https://www.youtube.com/watch?v=" + id}
}

type buildRig struct {
	facts   *memory.StoreFacts
	sources *memory.UnreleasedSources
	details *memory.GeniusDetails
	builder *shellunreleased.Builder
}

func newBuildRig(t *testing.T) *buildRig {
	t.Helper()
	return newBuildRigAt(t, func() time.Time { return buildStart })
}

func newBuildRigAt(t *testing.T, now func() time.Time) *buildRig {
	t.Helper()
	rig := &buildRig{facts: memory.NewStoreFacts(), details: memory.NewGeniusDetails(), sources: &memory.UnreleasedSources{
		Catalogs:      map[artist.Channel]unreleased.Catalog{radiohead: {Name: "Radiohead", Titles: []string{"Creep", "Karma Police"}, Albums: []string{"OK Computer"}}},
		Credited:      map[store.AppleArtistID][]string{radioheadApl: {"Hot Boy"}},
		GeniusArtists: map[store.GeniusPage]unreleased.GeniusArtistID{radioheadPg: radioheadID},
		GeniusLists: map[unreleased.GeniusArtistID][]unreleased.GeniusSong{radioheadID: {
			{Song: unreleased.Song{Genius: 1, Title: "Lift", GeniusURL: "https://genius.com/Radiohead-lift-lyrics", Released: unreleased.Date{Year: 1996}}, Lead: radioheadID},
			{Song: unreleased.Song{Genius: 2, Title: "Hot Boy"}, Lead: 77, Featured: []unreleased.GeniusArtistID{radioheadID}},
			{Song: unreleased.Song{Genius: 3, Title: "Creep (Demo)"}, Lead: radioheadID},
			{Song: unreleased.Song{Genius: 4, Title: "Lucky"}, Lead: radioheadID},
			{Song: unreleased.Song{Genius: 5, Title: "Bishop's Robes (Collab)"}, Lead: 77, Featured: []unreleased.GeniusArtistID{radioheadID}},
			{Song: unreleased.Song{Genius: 6, Title: "Not Theirs"}, Lead: 77},
		}},
		Details: map[unreleased.GeniusID]unreleased.Detail{
			1: {HasMedia: true, AudioLinks: []unreleased.AudioLink{youtube("aBcDeFgHiJk")}},
			4: {Album: "OK Computer"},
			5: {},
		},
		Sheets: map[string][]unreleased.Song{"Radiohead": {
			{Title: "Lift", Sheet: true, Versions: []unreleased.Version{{Title: "Lift [V1]", Label: "V1", Quality: "CD Quality"}}},
			{Title: "Creep", Sheet: true, Versions: []unreleased.Version{{Title: "Creep [V1]", Label: "V1"}, {Title: "Creep [V2]", Label: "V2"}}},
			{Title: "Big Boots", Sheet: true, Versions: []unreleased.Version{{Title: "Big Boots [V1]", Label: "V1"}}},
		}},
	}}
	builder, err := shellunreleased.NewBuilder(shellunreleased.BuilderDeps{
		Links: rig.facts, Released: rig.sources, Credited: rig.sources, Pages: rig.sources, Genius: rig.sources,
		Details: rig.details, Sheets: rig.sources, Lane: memory.Lane{}, Now: now, Logger: quietLogger(),
	})
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	rig.builder = builder
	return rig
}

func (rig *buildRig) linked(t *testing.T, a store.Artist) {
	t.Helper()
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{a.MusicBrainz})
	if err != nil {
		t.Fatal(err)
	}
	if err := rig.facts.SaveLink(t.Context(), store.Key{Kind: find.KindArtist, YouTube: radiohead.ID()}, link, buildStart); err != nil {
		t.Fatal(err)
	}
	if err := rig.facts.SaveArtist(t.Context(), a, buildStart); err != nil {
		t.Fatal(err)
	}
}

func fullArtist() store.Artist {
	return store.Artist{MusicBrainz: radioheadMB, Name: "Radiohead", Apple: radioheadApl, Genius: radioheadPg, Wikidata: radioheadQ}
}

func songTitles(songs []unreleased.Song) []string {
	out := make([]string, len(songs))
	for i, s := range songs {
		out[i] = s.Title
	}
	return out
}

func TestBuilder_JoinsGeniusAndTheSheetsAndDropsEverySongTheReleasedListsName(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())

	built, err := rig.builder.Build(t.Context(), radiohead)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if want := []string{"Lift", "Bishop's Robes (Collab)", "Big Boots"}; !slices.Equal(songTitles(built.Songs), want) {
		t.Fatalf("songs = %v, want %v: Hot Boy is on Apple, Creep on YouTube, Lucky on OK Computer, Not Theirs is another artist's", songTitles(built.Songs), want)
	}
	if built.Name != "Radiohead" || !built.Complete {
		t.Errorf("built = %q complete %v, want Radiohead and complete", built.Name, built.Complete)
	}
	lift := built.Songs[0]
	if lift.Genius != 1 || !lift.Sheet || lift.Quality != "CD Quality" || !lift.HasMedia || lift.Released != (unreleased.Date{Year: 1996}) {
		t.Errorf("Lift = %+v, want Genius and its sheet row joined, with the detail's audio", lift)
	}
	if rig.sources.CallsOutsideLane() != 0 {
		t.Errorf("%d outside calls left the background lane, want none", rig.sources.CallsOutsideLane())
	}
	if rig.sources.Calls(memory.CallPage) != 0 {
		t.Error("MusicBrainz named the Genius page, want no Wikidata call")
	}
}

func TestBuilder_AsksForTheDetailOfOnlyTheGeniusSongsNoReleasedTitleDrops(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())

	if _, err := rig.builder.Build(t.Context(), radiohead); err != nil {
		t.Fatalf("Build: %v", err)
	}

	if got := rig.sources.Calls(memory.CallDetail); got != 3 {
		t.Errorf("detail calls = %d, want 3: Lift, Lucky and Bishop's Robes", got)
	}
}

func TestBuilder_AStoredDetailIsReadInsteadOfAskedAndANewOneIsStored(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	if err := rig.details.SaveDetail(t.Context(), 4, unreleased.Detail{Album: "OK Computer"}, buildStart.Add(-24*time.Hour)); err != nil {
		t.Fatal(err)
	}

	if _, err := rig.builder.Build(t.Context(), radiohead); err != nil {
		t.Fatalf("Build: %v", err)
	}

	if got := rig.sources.Calls(memory.CallDetail); got != 2 {
		t.Errorf("detail calls = %d, want 2: Lucky's detail is stored", got)
	}
	stored, err := rig.details.Details(t.Context(), []unreleased.GeniusID{1, 5}, buildStart)
	if err != nil || len(stored) != 2 {
		t.Errorf("stored details = %v, %v; want the two details just asked", stored, err)
	}
}

func TestBuilder_TheGeniusPageComesFromTheWikidataItemWhenMusicBrainzNamesNone(t *testing.T) {
	rig := newBuildRig(t)
	a := fullArtist()
	a.Genius = ""
	rig.linked(t, a)
	rig.sources.Pages = map[store.WikidataID]store.GeniusPage{radioheadQ: radioheadPg}

	built, err := rig.builder.Build(t.Context(), radiohead)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if rig.sources.Calls(memory.CallPage) != 1 || !slices.Contains(songTitles(built.Songs), "Bishop's Robes (Collab)") {
		t.Errorf("songs = %v after %d Wikidata calls, want one call and the Genius songs", songTitles(built.Songs), rig.sources.Calls(memory.CallPage))
	}
}

func TestBuilder_AnArtistWithNoGeniusPageGetsItsSheetsOnlyAndIsComplete(t *testing.T) {
	rig := newBuildRig(t)
	a := fullArtist()
	a.Genius, a.Wikidata = "", ""
	rig.linked(t, a)

	built, err := rig.builder.Build(t.Context(), radiohead)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if want := []string{"Lift", "Big Boots"}; !slices.Equal(songTitles(built.Songs), want) || !built.Complete {
		t.Errorf("built = %v complete %v, want %v and complete", songTitles(built.Songs), built.Complete, want)
	}
	if rig.sources.Calls(memory.CallFind)+rig.sources.Calls(memory.CallPage) != 0 {
		t.Error("want no Genius or Wikidata call")
	}
}

func TestBuilder_AGeniusSearchWithoutThePagesArtistGetsSheetsOnly(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	rig.sources.GeniusArtists = nil

	built, err := rig.builder.Build(t.Context(), radiohead)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if want := []string{"Lift", "Big Boots"}; !slices.Equal(songTitles(built.Songs), want) || !built.Complete || rig.sources.Calls(memory.CallList) != 0 {
		t.Errorf("built = %v complete %v, want %v, complete and no song list", songTitles(built.Songs), built.Complete, want)
	}
}

func TestBuilder_AChannelLinkedToNoMusicBrainzArtistGetsItsSheetsOnly(t *testing.T) {
	rig := newBuildRig(t)
	none, err := store.NewLink(store.OutcomeNone, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := rig.facts.SaveLink(t.Context(), store.Key{Kind: find.KindArtist, YouTube: radiohead.ID()}, none, buildStart); err != nil {
		t.Fatal(err)
	}

	built, err := rig.builder.Build(t.Context(), radiohead)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if want := []string{"Lift", "Big Boots"}; !slices.Equal(songTitles(built.Songs), want) || !built.Complete || rig.sources.Calls(memory.CallCredited) != 0 {
		t.Errorf("built = %v complete %v, want %v, complete and no Apple call", songTitles(built.Songs), built.Complete, want)
	}
}

func TestBuilder_AChannelLinkedToTwoMusicBrainzArtistsGetsItsSheetsOnly(t *testing.T) {
	rig := newBuildRig(t)
	two, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{radioheadMB, "b1a9c0e9-d987-4042-ae91-78d6a3267d69"})
	if err != nil {
		t.Fatal(err)
	}
	if err := rig.facts.SaveLink(t.Context(), store.Key{Kind: find.KindArtist, YouTube: radiohead.ID()}, two, buildStart); err != nil {
		t.Fatal(err)
	}

	built, err := rig.builder.Build(t.Context(), radiohead)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if want := []string{"Lift", "Big Boots"}; !slices.Equal(songTitles(built.Songs), want) || rig.sources.Calls(memory.CallCredited) != 0 {
		t.Errorf("built = %v, want %v and no Apple call: two artists name no one MusicBrainz artist", songTitles(built.Songs), want)
	}
}

func TestBuilder_AFailedLinksReadReturnsItsError(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	down := errors.New("store facts down")
	rig.facts.Err = down

	if _, err := rig.builder.Build(t.Context(), radiohead); !errors.Is(err, down) {
		t.Errorf("err = %v, want the links read's error", err)
	}
}

func TestBuilder_AChannelTheStoreHasNotLinkedOrDetailedYetIsNotReady(t *testing.T) {
	unlinked := newBuildRig(t)
	if _, err := unlinked.builder.Build(t.Context(), radiohead); !errors.Is(err, unreleased.ErrNotReady) {
		t.Errorf("no link: err = %v, want not ready", err)
	}
	undetailed := newBuildRig(t)
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{radioheadMB})
	if err != nil {
		t.Fatal(err)
	}
	if err := undetailed.facts.SaveLink(t.Context(), store.Key{Kind: find.KindArtist, YouTube: radiohead.ID()}, link, buildStart); err != nil {
		t.Fatal(err)
	}
	if _, err := undetailed.builder.Build(t.Context(), radiohead); !errors.Is(err, unreleased.ErrNotDetailed) {
		t.Errorf("linked, no details: err = %v, want not detailed, so the wait counts a try", err)
	}
	if unlinked.sources.Calls(memory.CallReleased)+undetailed.sources.Calls(memory.CallReleased) != 0 {
		t.Error("want no outside call before the store is ready")
	}
}

func TestBuilder_FailedReleasedTitlesFailTheBuildBeforeAnyGeniusCall(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	rig.sources.CatalogErr = errors.New("youtube music answered 500")

	_, err := rig.builder.Build(t.Context(), radiohead)

	if err == nil || errors.Is(err, unreleased.ErrNotReady) {
		t.Errorf("err = %v, want the build to fail", err)
	}
	if rig.sources.Calls(memory.CallFind)+rig.sources.Calls(memory.CallSheet) != 0 {
		t.Error("want no Genius or sheet call without the released titles")
	}
}

func TestBuilder_AnAppleFailureBuildsWithoutTheFeaturesAsPartial(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	rig.sources.CreditedErr = errors.New("itunes answered 500")

	built, err := rig.builder.Build(t.Context(), radiohead)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if !slices.Contains(songTitles(built.Songs), "Hot Boy") || built.Complete {
		t.Errorf("built = %v complete %v, want Hot Boy kept and the build partial", songTitles(built.Songs), built.Complete)
	}
}

func TestBuilder_AFailedSongDetailKeepsTheSongUnfilteredAsPartial(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	rig.sources.DetailErrs = map[unreleased.GeniusID]error{4: errors.New("genius answered 500")}

	built, err := rig.builder.Build(t.Context(), radiohead)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if !slices.Contains(songTitles(built.Songs), "Lucky") || built.Complete {
		t.Errorf("built = %v complete %v, want Lucky kept and the build partial", songTitles(built.Songs), built.Complete)
	}
}

func TestBuilder_AFanSheetFailureBuildsFromGeniusAsPartial(t *testing.T) {
	failed := newBuildRig(t)
	failed.linked(t, fullArtist())
	failed.sources.SheetsErr = errors.New("sheets answered 500")
	built, err := failed.builder.Build(t.Context(), radiohead)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if want := []string{"Lift", "Bishop's Robes (Collab)"}; !slices.Equal(songTitles(built.Songs), want) || built.Complete {
		t.Errorf("sheet failed: built = %v complete %v, want %v and partial", songTitles(built.Songs), built.Complete, want)
	}

	partial := newBuildRig(t)
	partial.linked(t, fullArtist())
	partial.sources.SheetsPartial = true
	if built, err := partial.builder.Build(t.Context(), radiohead); err != nil || built.Complete {
		t.Errorf("sheet partly read: complete %v, %v; want partial", built.Complete, err)
	}
}

func TestBuilder_ABusyGeniusLaneStopsTheBuildInsteadOfBuildingItPartial(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	rig.sources.GeniusErr = fmt.Errorf("genius: %w", store.ErrBusy)

	_, err := rig.builder.Build(t.Context(), radiohead)

	if !errors.Is(err, store.ErrBusy) {
		t.Errorf("err = %v, want busy, so the worker tries again later with no partial list saved", err)
	}
}

func TestBuilder_StopsWithARefusalUntilTheResetWhenTheGeniusBudgetFallsUnderTheFloor(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	rig.sources.Left = unreleased.Budget{Remaining: 2500, ResetAt: buildStart.Add(20 * time.Minute), Known: true}

	_, err := rig.builder.Build(t.Context(), radiohead)

	var refused *store.RefusedError
	if !errors.Is(err, unreleased.ErrBudgetSpent) || !errors.As(err, &refused) || refused.RetryAfter != 20*time.Minute {
		t.Errorf("err = %v, want a budget refusal that retries after the 20 minute reset", err)
	}
	if rig.sources.Calls(memory.CallFind) != 0 {
		t.Error("want no Genius call once the budget is under the floor")
	}
}

func TestBuilder_AsksGeniusAgainOnceTheClockPassesTheBudgetsReset(t *testing.T) {
	now := buildStart
	rig := newBuildRigAt(t, func() time.Time { return now })
	rig.linked(t, fullArtist())
	rig.sources.Left = unreleased.Budget{Remaining: 2500, ResetAt: buildStart.Add(20 * time.Minute), Known: true}
	if _, err := rig.builder.Build(t.Context(), radiohead); !errors.Is(err, unreleased.ErrBudgetSpent) {
		t.Fatalf("before the reset: err = %v, want the budget spent", err)
	}

	now = buildStart.Add(21 * time.Minute)
	built, err := rig.builder.Build(t.Context(), radiohead)

	if err != nil || rig.sources.Calls(memory.CallFind) != 1 || !slices.Contains(songTitles(built.Songs), "Lift") {
		t.Errorf("after the reset: built %v, %v, %d Genius finds; want Genius asked again and its songs built", songTitles(built.Songs), err, rig.sources.Calls(memory.CallFind))
	}
}

func TestBuilder_ABusyAppleLaneStopsTheBuildInsteadOfBuildingItPartial(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	rig.sources.CreditedErr = fmt.Errorf("itunes: %w", store.ErrBusy)

	_, err := rig.builder.Build(t.Context(), radiohead)

	if !errors.Is(err, store.ErrBusy) {
		t.Errorf("err = %v, want busy, so no list without the featured songs is saved for an hour", err)
	}
	if rig.sources.Calls(memory.CallFind)+rig.sources.Calls(memory.CallSheet) != 0 {
		t.Error("want no Genius or sheet call once Apple's lane is busy")
	}
}

func TestBuilder_EveryCallOfABuildEndsByTheBuildsDeadline(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())

	if _, err := rig.builder.Build(t.Context(), radiohead); err != nil {
		t.Fatalf("Build: %v", err)
	}

	deadlines, without := rig.sources.Deadlines()
	if without != 0 || len(deadlines) == 0 {
		t.Fatalf("calls with a deadline = %d, without = %d; want every call to have one", len(deadlines), without)
	}
	for _, d := range deadlines {
		if left := d.Sub(clock.Now()); left > unreleased.BuildDeadline || left < unreleased.BuildDeadline-time.Minute {
			t.Errorf("a call's deadline is %v away, want the build's %v", left, unreleased.BuildDeadline)
		}
	}
}

func spentBudget() unreleased.Budget {
	return unreleased.Budget{Remaining: 2500, ResetAt: buildStart.Add(3 * time.Hour), Known: true}
}

func TestBuilder_ASpentGeniusBudgetRefusesAnArtistWithAGeniusPageBeforeAnyYouTubeOrAppleCall(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	rig.sources.Left = spentBudget()

	_, err := rig.builder.Build(t.Context(), radiohead)

	var refused *store.RefusedError
	if !errors.Is(err, unreleased.ErrBudgetSpent) || !errors.As(err, &refused) || refused.RetryAfter != 3*time.Hour {
		t.Errorf("err = %v, want a budget refusal that retries after the 3 hour reset", err)
	}
	if calls := rig.sources.Calls(memory.CallReleased) + rig.sources.Calls(memory.CallCredited); calls != 0 {
		t.Errorf("YouTube Music and Apple calls = %d, want none before a build Genius would refuse", calls)
	}
}

func TestBuilder_ASpentGeniusBudgetRefusesAnArtistWithAGeniusPageAndNoWikidataItemBeforeAnyYouTubeOrAppleCall(t *testing.T) {
	rig := newBuildRig(t)
	a := fullArtist()
	a.Wikidata = ""
	rig.linked(t, a)
	rig.sources.Left = spentBudget()

	_, err := rig.builder.Build(t.Context(), radiohead)

	if !errors.Is(err, unreleased.ErrBudgetSpent) {
		t.Errorf("err = %v, want a budget refusal, as MusicBrainz names the Genius page", err)
	}
	if calls := rig.sources.Calls(memory.CallReleased) + rig.sources.Calls(memory.CallCredited); calls != 0 {
		t.Errorf("YouTube Music and Apple calls = %d, want none before a build Genius would refuse", calls)
	}
}

func TestBuilder_ASpentGeniusBudgetStillBuildsAnArtistWithNoGeniusPageFromItsSheets(t *testing.T) {
	rig := newBuildRig(t)
	a := fullArtist()
	a.Genius, a.Wikidata = "", ""
	rig.linked(t, a)
	rig.sources.Left = spentBudget()

	built, err := rig.builder.Build(t.Context(), radiohead)

	if want := []string{"Lift", "Big Boots"}; err != nil || !slices.Equal(songTitles(built.Songs), want) || !built.Complete {
		t.Errorf("built = %v complete %v, %v; want %v, complete, as no Genius call is needed", songTitles(built.Songs), built.Complete, err, want)
	}
}

type endingDetails struct {
	*memory.GeniusDetails
	end context.CancelFunc
}

func (e endingDetails) SaveDetail(ctx context.Context, song unreleased.GeniusID, detail unreleased.Detail, now time.Time) error {
	e.end()
	if err := e.GeniusDetails.SaveDetail(ctx, song, detail, now); err != nil {
		return fmt.Errorf("save the detail: %w", err)
	}
	return nil
}

type countedSheets struct {
	*memory.UnreleasedSources
	afterStop *int
}

func (c countedSheets) SheetSongs(ctx context.Context, name string) ([]unreleased.Song, bool, error) {
	if ctx.Err() != nil {
		*c.afterStop++
	}
	songs, complete, err := c.UnreleasedSources.SheetSongs(ctx, name)
	if err != nil {
		return nil, false, fmt.Errorf("read the sheets: %w", err)
	}
	return songs, complete, nil
}

func (rig *buildRig) builderEndingAfterOneDetail(t *testing.T, end context.CancelFunc, sheets ports.FanSheets) *shellunreleased.Builder {
	t.Helper()
	builder, err := shellunreleased.NewBuilder(shellunreleased.BuilderDeps{
		Links: rig.facts, Released: rig.sources, Credited: rig.sources, Pages: rig.sources, Genius: rig.sources,
		Details: endingDetails{GeniusDetails: rig.details, end: end}, Sheets: sheets, Lane: memory.Lane{},
		Now: func() time.Time { return buildStart }, Logger: quietLogger(),
	})
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	return builder
}

type outOfTimeDetails struct {
	*memory.GeniusDetails
}

func (o outOfTimeDetails) SaveDetail(ctx context.Context, song unreleased.GeniusID, detail unreleased.Detail, now time.Time) error {
	if err := o.GeniusDetails.SaveDetail(ctx, song, detail, now); err != nil {
		return fmt.Errorf("save the detail: %w", err)
	}
	<-ctx.Done()
	return nil
}

func (rig *buildRig) builderOutOfTimeAfterOneDetail(t *testing.T, logs *bytes.Buffer) *shellunreleased.Builder {
	t.Helper()
	builder, err := shellunreleased.NewBuilder(shellunreleased.BuilderDeps{
		Links: rig.facts, Released: rig.sources, Credited: rig.sources, Pages: rig.sources, Genius: rig.sources,
		Details: outOfTimeDetails{GeniusDetails: rig.details}, Sheets: rig.sources, Lane: memory.Lane{},
		Now: func() time.Time { return buildStart }, Logger: slog.New(slog.NewTextHandler(logs, nil)),
	})
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	return builder
}

func TestBuilder_TheDetailsStopAtTheBuildsEndAndLogItOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rig := newBuildRig(t)
		rig.linked(t, fullArtist())
		var logs bytes.Buffer

		built, err := rig.builderOutOfTimeAfterOneDetail(t, &logs).Build(t.Context(), radiohead)
		if err != nil {
			t.Fatalf("Build: %v; want the partial build its own deadline ended", err)
		}

		if got := strings.Count(logs.String(), "step=genius_detail"); got != 1 || built.Complete {
			t.Errorf("genius_detail warnings = %d, complete %v; want the end logged once for the two details left, and the build partial", got, built.Complete)
		}
	})
}

func TestBuilder_ABuildItsOwnDeadlineEndsStillHasItsSheetSongs(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		rig := newBuildRig(t)
		rig.linked(t, fullArtist())
		start := clock.Now()

		built, err := rig.builderOutOfTimeAfterOneDetail(t, &bytes.Buffer{}).Build(t.Context(), radiohead)
		if err != nil {
			t.Fatalf("Build: %v; want the partial build its own deadline ended", err)
		}

		var sheetSongs []string
		for _, s := range built.Songs {
			if s.Sheet {
				sheetSongs = append(sheetSongs, s.Title)
			}
		}
		slices.Sort(sheetSongs)
		if ended := clock.Now().Sub(start); ended != unreleased.BuildDeadline || built.Complete {
			t.Errorf("the build ended after %v, complete %v; want its own %v deadline to end it partial", ended, built.Complete, unreleased.BuildDeadline)
		}
		if want := []string{"Big Boots", "Lift"}; !slices.Equal(sheetSongs, want) {
			t.Errorf("sheet songs = %q, want %q, so a partial build still shows the fan-sheet songs", sheetSongs, want)
		}
	})
}

func TestBuilder_ABuildItsCallerStopsReturnsTheStopAndNoBuild(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	ctx, stop := context.WithCancel(t.Context())
	defer stop()

	afterStop := 0

	built, err := rig.builderEndingAfterOneDetail(t, stop, countedSheets{rig.sources, &afterStop}).Build(ctx, radiohead)

	if !errors.Is(err, context.Canceled) || built.Name != "" || len(built.Songs) != 0 {
		t.Errorf("Build = %q with %d songs, %v; want no build and the caller's stop", built.Name, len(built.Songs), err)
	}
	if afterStop != 0 {
		t.Errorf("sheet reads after the stop = %d, want none after the caller stopped the build", afterStop)
	}
}

type stoppingCredited struct {
	*memory.UnreleasedSources
	stop context.CancelFunc
}

func (s stoppingCredited) CreditedTitles(ctx context.Context, apple store.AppleArtistID) ([]string, error) {
	s.stop()
	titles, err := s.UnreleasedSources.CreditedTitles(ctx, apple)
	if err != nil {
		return nil, fmt.Errorf("read the credited titles: %w", err)
	}
	return titles, nil
}

type stoppingSheets struct {
	*memory.UnreleasedSources
	stop context.CancelFunc
}

func (s stoppingSheets) SheetSongs(ctx context.Context, name string) ([]unreleased.Song, bool, error) {
	s.stop()
	songs, complete, err := s.UnreleasedSources.SheetSongs(ctx, name)
	if err != nil {
		return nil, false, fmt.Errorf("read the sheets: %w", err)
	}
	return songs, complete, nil
}

func (rig *buildRig) builderWith(t *testing.T, credited ports.CreditedSongs, sheets ports.FanSheets) *shellunreleased.Builder {
	t.Helper()
	builder, err := shellunreleased.NewBuilder(shellunreleased.BuilderDeps{
		Links: rig.facts, Released: rig.sources, Credited: credited, Pages: rig.sources, Genius: rig.sources,
		Details: rig.details, Sheets: sheets, Lane: memory.Lane{},
		Now: func() time.Time { return buildStart }, Logger: quietLogger(),
	})
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	return builder
}

func TestBuilder_ABuildItsCallerStopsInTheAppleStepReturnsTheStopAndNoBuild(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	ctx, stop := context.WithCancel(t.Context())
	defer stop()

	built, err := rig.builderWith(t, stoppingCredited{rig.sources, stop}, rig.sources).Build(ctx, radiohead)

	if !errors.Is(err, context.Canceled) || built.Name != "" || len(built.Songs) != 0 {
		t.Errorf("Build = %q with %d songs, %v; want no build and the caller's stop", built.Name, len(built.Songs), err)
	}
}

func TestBuilder_ABuildItsCallerStopsInTheSheetsStepReturnsTheStopAndNoBuild(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	ctx, stop := context.WithCancel(t.Context())
	defer stop()

	built, err := rig.builderWith(t, rig.sources, stoppingSheets{rig.sources, stop}).Build(ctx, radiohead)

	if !errors.Is(err, context.Canceled) || built.Name != "" || len(built.Songs) != 0 {
		t.Errorf("Build = %q with %d songs, %v; want no build and the caller's stop", built.Name, len(built.Songs), err)
	}
}

func TestBuilder_AFailedDetailWhileTheBuildRunsStillAsksTheDetailsAfterIt(t *testing.T) {
	rig := newBuildRig(t)
	rig.linked(t, fullArtist())
	rig.sources.DetailErrs = map[unreleased.GeniusID]error{1: errors.New("genius answered 500")}

	built, err := rig.builder.Build(t.Context(), radiohead)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if got := rig.sources.Calls(memory.CallDetail); got != 3 || built.Complete {
		t.Errorf("detail calls = %d, complete %v; want Lift, Lucky and Bishop's Robes asked and the build partial", got, built.Complete)
	}
}
