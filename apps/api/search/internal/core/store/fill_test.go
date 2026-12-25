package store_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"slices"
	"testing"
	"time"
)

var fillNow = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

const day = 24 * time.Hour

func mustLink(t *testing.T, outcome store.Outcome, members ...core.MusicBrainzID) store.Link {
	t.Helper()
	link, err := store.NewLink(outcome, members)
	if err != nil {
		t.Fatalf("NewLink: %v", err)
	}
	return link
}

func linkedAt(t *testing.T, age time.Duration, members ...core.MusicBrainzID) store.Stored {
	t.Helper()
	return store.Stored{HasLink: true, Link: store.StoredLink{Link: mustLink(t, store.OutcomeLinked, members...), Version: store.RuleVersion, At: fillNow.Add(-age)}}
}

func queuedOf(kind find.Kind) store.Queued {
	return store.Queued{Wanted: store.Wanted{Key: store.Key{Kind: kind, YouTube: "yt1"}, Title: "back to friends", Artist: "sombr"}}
}

func fresh() store.Fetched { return store.FetchedAt(fillNow.Add(-day)) }

func assertTask(t *testing.T, got store.Task, kind store.TaskKind, of ...core.MusicBrainzID) {
	t.Helper()
	if got.Kind != kind || !slices.Equal(got.Of, of) {
		t.Errorf("Next = kind %d of %v, want kind %d of %v", got.Kind, got.Of, kind, of)
	}
}

func TestNext_AWantedArtistWithoutALinkAsksForItsYouTubeChannelFirst(t *testing.T) {
	got := store.Next(queuedOf(find.KindArtist), store.Stored{}, fillNow)

	assertTask(t, got, store.TaskChannel)
}

func TestNext_AnArtistWhoseChannelMusicBrainzDoesNotKnowIsSearchedByName(t *testing.T) {
	queued := queuedOf(find.KindArtist)
	queued.ChannelChecked = true

	got := store.Next(queued, store.Stored{}, fillNow)

	assertTask(t, got, store.TaskSearch)
}

func TestNext_AWantedTrackWithoutALinkIsSearched(t *testing.T) {
	got := store.Next(queuedOf(find.KindTrack), store.Stored{}, fillNow)

	assertTask(t, got, store.TaskSearch)
}

func TestNext_ALinkOfAnOlderRuleVersionIsSearchedAgain(t *testing.T) {
	stored := linkedAt(t, day, mbA)
	stored.Link.Version = store.RuleVersion - 1

	got := store.Next(queuedOf(find.KindTrack), stored, fillNow)

	assertTask(t, got, store.TaskSearch)
}

func TestNext_ALinkExpiresAfterThirtyDays(t *testing.T) {
	young := linkedAt(t, 29*day, mbA)
	young.Details = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	young.Listens = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}

	assertTask(t, store.Next(queuedOf(find.KindTrack), young, fillNow), store.TaskDone)
	assertTask(t, store.Next(queuedOf(find.KindTrack), linkedAt(t, 31*day, mbA), fillNow), store.TaskSearch)
}

func TestNext_ANoneOrAmbiguousOutcomeExpiresAfterSevenDays(t *testing.T) {
	for _, outcome := range []store.Outcome{store.OutcomeNone, store.OutcomeAmbiguous} {
		stored := func(age time.Duration) store.Stored {
			return store.Stored{HasLink: true, Link: store.StoredLink{Link: mustLink(t, outcome), Version: store.RuleVersion, At: fillNow.Add(-age)}}
		}

		assertTask(t, store.Next(queuedOf(find.KindTrack), stored(6*day), fillNow), store.TaskDone)
		assertTask(t, store.Next(queuedOf(find.KindTrack), stored(8*day), fillNow), store.TaskSearch)
	}
}

func TestNext_ALinkedTrackAsksForEachRecordingsDetailsThenTheirListensThenIsDone(t *testing.T) {
	stored := linkedAt(t, day, mbA, mbB)

	first := store.Next(queuedOf(find.KindTrack), stored, fillNow)
	stored.Details = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	second := store.Next(queuedOf(find.KindTrack), stored, fillNow)
	stored.Details[mbB] = fresh()
	listens := store.Next(queuedOf(find.KindTrack), stored, fillNow)
	stored.Listens = map[core.MusicBrainzID]store.Fetched{mbA: fresh(), mbB: fresh()}
	done := store.Next(queuedOf(find.KindTrack), stored, fillNow)

	assertTask(t, first, store.TaskDetail, mbA)
	assertTask(t, second, store.TaskDetail, mbB)
	assertTask(t, listens, store.TaskListens, mbA, mbB)
	assertTask(t, done, store.TaskDone)
}

func TestNext_ALinkedAlbumAsksReleasesListensCoverThenCopyrightAndNoDetailsTheMirrorHolds(t *testing.T) {
	stored := linkedAt(t, day, mbA)
	var tasks []store.TaskKind
	steps := []func(){
		func() { stored.Releases, stored.Barcode = fresh(), "602475470012" },
		func() { stored.Listens = map[core.MusicBrainzID]store.Fetched{mbA: fresh()} },
		func() { stored.Cover = fresh() },
		func() { stored.Copyright = fresh() },
	}
	for _, step := range steps {
		tasks = append(tasks, store.Next(queuedOf(find.KindAlbum), stored, fillNow).Kind)
		step()
	}
	last := store.Next(queuedOf(find.KindAlbum), stored, fillNow)

	want := []store.TaskKind{store.TaskReleases, store.TaskListens, store.TaskCover, store.TaskCopyright}
	if !slices.Equal(tasks, want) || last.Kind != store.TaskDone {
		t.Errorf("tasks = %v then %d, want %v then done", tasks, last.Kind, want)
	}
}

func TestNext_TheCopyrightTaskNamesTheAlbumsBarcode(t *testing.T) {
	stored := linkedAt(t, day, mbA)
	stored.Details = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	stored.Listens = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	stored.Releases, stored.Barcode, stored.Cover = fresh(), "602475470012", fresh()

	got := store.Next(queuedOf(find.KindAlbum), stored, fillNow)

	if got.Kind != store.TaskCopyright || got.Barcode != "602475470012" {
		t.Errorf("Next = %+v, want the copyright of barcode 602475470012", got)
	}
}

func TestNext_AnAlbumWithoutABarcodeIsDoneWithoutAskingForItsCopyright(t *testing.T) {
	stored := linkedAt(t, day, mbA)
	stored.Details = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	stored.Listens = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	stored.Releases, stored.Cover = fresh(), fresh()

	assertTask(t, store.Next(queuedOf(find.KindAlbum), stored, fillNow), store.TaskDone)
}

func TestNext_ADetailOlderThanThirtyDaysIsFetchedAgain(t *testing.T) {
	stored := linkedAt(t, day, mbA)
	stored.Details = map[core.MusicBrainzID]store.Fetched{mbA: store.FetchedAt(fillNow.Add(-31 * day))}
	stored.Listens = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}

	assertTask(t, store.Next(queuedOf(find.KindTrack), stored, fillNow), store.TaskDetail, mbA)
}

func TestNext_AnArtistAsksForItsListensThenAppearancesButNoDetailsTheMirrorHoldsAndNoCover(t *testing.T) {
	stored := linkedAt(t, day, mbA)
	listens := store.Next(queuedOf(find.KindArtist), stored, fillNow)
	stored.Listens = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	appearances := store.Next(queuedOf(find.KindArtist), stored, fillNow)
	stored.Appearances.Checked = fresh()

	assertTask(t, listens, store.TaskListens, mbA)
	assertTask(t, appearances, store.TaskAppearances)
	assertTask(t, store.Next(queuedOf(find.KindArtist), stored, fillNow), store.TaskDone)
}

func TestNext_ATrackOrAlbumNeverAsksForAppearances(t *testing.T) {
	stored := linkedAt(t, day, mbA)
	stored.Details = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	stored.Listens = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}

	assertTask(t, store.Next(queuedOf(find.KindTrack), stored, fillNow), store.TaskDone)
}

func filledArtist(t *testing.T) store.Stored {
	t.Helper()
	stored := linkedAt(t, day, mbA)
	stored.Details = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	stored.Listens = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	stored.Appearances.Apple = "271256"
	return stored
}

func pendingAppearance(collection string) store.StoredAppearance {
	return store.StoredAppearance{Candidate: song(collection, "Major Key", "DJ Khaled", core.RecordTypeAlbum)}
}

func checkedAppearance(collection string, linked bool, age time.Duration) store.StoredAppearance {
	a := pendingAppearance(collection)
	a.Checked, a.Linked = store.FetchedAt(fillNow.Add(-age)), linked
	return a
}

func TestNext_ALinkedArtistWhoseAppearancesWereNeverCheckedAsksForThemByItsAppleIDAfterItsDetailsAndListens(t *testing.T) {
	got := store.Next(queuedOf(find.KindArtist), filledArtist(t), fillNow)

	if got.Kind != store.TaskAppearances || got.Apple != "271256" {
		t.Errorf("Next = %+v, want the appearances of Apple artist 271256", got)
	}
}

func TestNext_AnArtistMusicBrainzNamesNoAppleArtistForStillHasItsAppearancesChecked(t *testing.T) {
	stored := filledArtist(t)
	stored.Appearances.Apple = ""

	got := store.Next(queuedOf(find.KindArtist), stored, fillNow)

	if got.Kind != store.TaskAppearances || got.Apple != "" {
		t.Errorf("Next = %+v, want the appearances checked with no Apple id", got)
	}
}

func TestNext_AppearancesCheckedThirtyDaysAgoAreAskedAgain(t *testing.T) {
	stored := filledArtist(t)
	stored.Appearances.Checked = store.FetchedAt(fillNow.Add(-store.FactsLast))
	stored.Appearances.Candidates = []store.StoredAppearance{checkedAppearance("200000002", true, day)}

	if got := store.Next(queuedOf(find.KindArtist), stored, fillNow); got.Kind != store.TaskAppearances {
		t.Errorf("Next = %+v, want the appearances asked again", got)
	}
}

func TestNext_FreshAppearancesLinkTheFirstPendingCandidateInOrder(t *testing.T) {
	stored := filledArtist(t)
	stored.Appearances.Checked = fresh()
	stored.Appearances.Candidates = []store.StoredAppearance{checkedAppearance("200000001", true, day), pendingAppearance("200000002"), pendingAppearance("200000003")}

	got := store.Next(queuedOf(find.KindArtist), stored, fillNow)

	if got.Kind != store.TaskAppearanceLink || got.Appearance.Collection != "200000002" || got.Appearance.Title != "Major Key" || got.Appearance.Lead != "DJ Khaled" {
		t.Errorf("Next = %+v, want the link of candidate 200000002", got)
	}
}

func TestNext_ACandidateLinkedToNothingIsSearchedAgainAfterSevenDaysAndALinkedOneAfterThirty(t *testing.T) {
	cases := map[string]struct {
		appearance store.StoredAppearance
		want       store.TaskKind
	}{
		"none, six days":   {checkedAppearance("200000001", false, 6*day), store.TaskDone},
		"none, seven days": {checkedAppearance("200000001", false, store.UnknownLast), store.TaskAppearanceLink},
		"linked, 29 days":  {checkedAppearance("200000001", true, 29*day), store.TaskDone},
		"linked, 30 days":  {checkedAppearance("200000001", true, store.FactsLast), store.TaskAppearanceLink},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			stored := filledArtist(t)
			stored.Appearances.Checked = fresh()
			stored.Appearances.Candidates = []store.StoredAppearance{c.appearance}

			if got := store.Next(queuedOf(find.KindArtist), stored, fillNow); got.Kind != c.want {
				t.Errorf("Next = %+v, want kind %d", got, c.want)
			}
		})
	}
}

func TestNext_AnArtistWithFreshAppearancesAndNoCandidateIsDone(t *testing.T) {
	stored := filledArtist(t)
	stored.Appearances.Checked = fresh()

	assertTask(t, store.Next(queuedOf(find.KindArtist), stored, fillNow), store.TaskDone)
}

func TestNext_ALinkedArtistOrAlbumTheMirrorNoLongerHoldsIsLinkedAgain(t *testing.T) {
	stored := linkedAt(t, day, mbA)
	stored.Missing = true
	stored.Listens = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	stored.Releases, stored.Cover = fresh(), fresh()
	stored.Appearances.Checked = fresh()

	assertTask(t, store.Next(queuedOf(find.KindArtist), stored, fillNow), store.TaskChannel)
	assertTask(t, store.Next(queuedOf(find.KindAlbum), stored, fillNow), store.TaskSearch)
}

func TestRuleVersion_EveryLinkIsMadeAgainOnceFromTheMirrorsFullCandidateList(t *testing.T) {
	if store.RuleVersion != 2 {
		t.Errorf("RuleVersion = %d, want 2: the mirror's candidates replace the search's top 25", store.RuleVersion)
	}
}

func TestLocal_LinkingAnArtistOrAlbumIsLocalAndEveryOtherTaskGoesOutside(t *testing.T) {
	local := []struct {
		kind find.Kind
		task store.TaskKind
	}{
		{find.KindArtist, store.TaskChannel},
		{find.KindArtist, store.TaskSearch},
		{find.KindAlbum, store.TaskSearch},
		{find.KindArtist, store.TaskDone},
		{find.KindTrack, store.TaskDone},
	}
	outside := []struct {
		kind find.Kind
		task store.TaskKind
	}{
		{find.KindTrack, store.TaskSearch},
		{find.KindTrack, store.TaskDetail},
		{find.KindAlbum, store.TaskReleases},
		{find.KindArtist, store.TaskListens},
		{find.KindAlbum, store.TaskCover},
		{find.KindAlbum, store.TaskCopyright},
		{find.KindArtist, store.TaskAppearances},
		{find.KindArtist, store.TaskAppearanceLink},
	}
	for _, c := range local {
		if !store.Local(c.kind, store.Task{Kind: c.task}) {
			t.Errorf("Local(kind %v, task %d) = false, want true", c.kind, c.task)
		}
	}
	for _, c := range outside {
		if store.Local(c.kind, store.Task{Kind: c.task}) {
			t.Errorf("Local(kind %v, task %d) = true, want false", c.kind, c.task)
		}
	}
}

func TestGiveUp_AnItemIsDroppedAfterItsEighthTry(t *testing.T) {
	if store.GiveUp(7) || !store.GiveUp(8) {
		t.Errorf("GiveUp(7) = %v, GiveUp(8) = %v; want false then true", store.GiveUp(7), store.GiveUp(8))
	}
}
