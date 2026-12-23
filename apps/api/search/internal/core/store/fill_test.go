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

func TestNext_ALinkedAlbumAsksDetailsReleasesListensCoverThenCopyright(t *testing.T) {
	stored := linkedAt(t, day, mbA)
	var tasks []store.TaskKind
	steps := []func(){
		func() { stored.Details = map[core.MusicBrainzID]store.Fetched{mbA: fresh()} },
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

	want := []store.TaskKind{store.TaskDetail, store.TaskReleases, store.TaskListens, store.TaskCover, store.TaskCopyright}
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

func TestNext_AnArtistAsksForItsDetailsAndListensButNoCover(t *testing.T) {
	stored := linkedAt(t, day, mbA)
	stored.Details = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}
	listens := store.Next(queuedOf(find.KindArtist), stored, fillNow)
	stored.Listens = map[core.MusicBrainzID]store.Fetched{mbA: fresh()}

	assertTask(t, listens, store.TaskListens, mbA)
	assertTask(t, store.Next(queuedOf(find.KindArtist), stored, fillNow), store.TaskDone)
}

func TestGiveUp_AnItemIsDroppedAfterItsEighthTry(t *testing.T) {
	if store.GiveUp(7) || !store.GiveUp(8) {
		t.Errorf("GiveUp(7) = %v, GiveUp(8) = %v; want false then true", store.GiveUp(7), store.GiveUp(8))
	}
}
