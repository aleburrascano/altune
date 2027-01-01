package store_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	artistcore "altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	shellstore "altune/api/search/internal/shell/store"
	"altune/api/shared/music"
	"errors"
	"io"
	"log/slog"
	"slices"
	"testing"
	"time"
)

const (
	recA  core.MusicBrainzID = "a74b1b7f-71a5-4011-9441-d0b5e4122711"
	recB  core.MusicBrainzID = "b5f8d0a1-2c3e-4f5a-8b9c-0d1e2f3a4b5c"
	group core.MusicBrainzID = "c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f"
	who   core.MusicBrainzID = "d1e2f3a4-b5c6-4d7e-8f9a-0b1c2d3e4f5a"
)

var (
	fillStart = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	songKey   = store.Key{Kind: find.KindTrack, YouTube: "c-8abSPAPOU"}
	otherKey  = store.Key{Kind: find.KindTrack, YouTube: "E9onENVBmKY"}
	lpKey     = store.Key{Kind: find.KindAlbum, YouTube: "MPREb_Va0lfSWvZTo"}
	artistKey = store.Key{Kind: find.KindArtist, YouTube: "UCyI0V6RmULLsRxegMTCmkWQ"}
)

type fillRig struct {
	local   *memory.Catalog
	catalog *memory.Catalog
	listens *memory.Listens
	covers  *memory.Covers
	credits *memory.Credits
	albums  *memory.Albums
	facts   *memory.StoreFacts
	queue   *memory.StoreQueue
	now     time.Time
	filler  *shellstore.Filler
}

func quietLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func newFillRig(t *testing.T) *fillRig {
	t.Helper()
	rig := &fillRig{
		local: &memory.Catalog{}, catalog: &memory.Catalog{}, listens: &memory.Listens{}, covers: &memory.Covers{}, credits: &memory.Credits{}, albums: &memory.Albums{},
		facts: memory.NewStoreFacts(), queue: memory.NewStoreQueue(store.QueueCap), now: fillStart,
	}
	filler, err := shellstore.NewFiller(rig.deps())
	if err != nil {
		t.Fatalf("NewFiller: %v", err)
	}
	rig.filler = filler
	return rig
}

func (r *fillRig) deps() shellstore.FillerDeps {
	return shellstore.FillerDeps{
		Local: r.local, Remote: r.catalog, Listens: r.listens, Covers: r.covers, Credits: r.credits, Albums: r.albums,
		Facts: r.facts, Queue: r.queue, Lane: memory.Lane{},
		Now: func() time.Time { return r.now }, Jitter: func() float64 { return 0.5 }, Logger: quietLogger(),
	}
}

func (r *fillRig) want(t *testing.T, wanted ...store.Wanted) {
	t.Helper()
	if _, err := r.queue.Want(t.Context(), wanted, r.now); err != nil {
		t.Fatalf("Want: %v", err)
	}
}

func (r *fillRig) tick(t *testing.T, times int) {
	t.Helper()
	for range times {
		_ = r.filler.Fill(t.Context())
	}
}

func (r *fillRig) due(t *testing.T, at time.Time) []store.Queued {
	t.Helper()
	due, err := r.queue.Due(t.Context(), at, 10)
	if err != nil {
		t.Fatalf("Due: %v", err)
	}
	return due
}

func (r *fillRig) stored(t *testing.T, key store.Key) store.Stored {
	t.Helper()
	stored, err := r.facts.Stored(t.Context(), key)
	if err != nil {
		t.Fatalf("Stored: %v", err)
	}
	return stored
}

func (r *fillRig) calls() int { return r.catalog.Calls() + r.listens.Calls() }

func song() store.Wanted {
	return store.Wanted{Key: songKey, Title: "back to friends", Artist: "sombr", Length: music.KnownTrackLength(200)}
}

func otherSong() store.Wanted {
	return store.Wanted{Key: otherKey, Title: "Homewrecker", Artist: "sombr", Length: music.KnownTrackLength(210)}
}

func recordingOf(id core.MusicBrainzID, seconds float64) store.Candidate {
	return store.Candidate{MusicBrainz: id, Title: "back to friends", Artist: "sombr", Length: music.KnownTrackLength(seconds)}
}

func fetched(f store.Fetched) bool {
	_, ok := f.At()
	return ok
}

func TestNewFiller_RefusesEachMissingCollaborator(t *testing.T) {
	rig := newFillRig(t)
	cases := map[error]func(*shellstore.FillerDeps){
		shellstore.ErrLocalRequired:   func(d *shellstore.FillerDeps) { d.Local = nil },
		shellstore.ErrCatalogRequired: func(d *shellstore.FillerDeps) { d.Remote = nil },
		shellstore.ErrListensRequired: func(d *shellstore.FillerDeps) { d.Listens = nil },
		shellstore.ErrCoversRequired:  func(d *shellstore.FillerDeps) { d.Covers = nil },
		shellstore.ErrCreditsRequired: func(d *shellstore.FillerDeps) { d.Credits = nil },
		shellstore.ErrAlbumsRequired:  func(d *shellstore.FillerDeps) { d.Albums = nil },
		shellstore.ErrFactsRequired:   func(d *shellstore.FillerDeps) { d.Facts = nil },
		shellstore.ErrQueueRequired:   func(d *shellstore.FillerDeps) { d.Queue = nil },
		shellstore.ErrLaneRequired:    func(d *shellstore.FillerDeps) { d.Lane = nil },
		shellstore.ErrClockRequired:   func(d *shellstore.FillerDeps) { d.Now = nil },
		shellstore.ErrLoggerRequired:  func(d *shellstore.FillerDeps) { d.Logger = nil },
	}
	for want, drop := range cases {
		deps := rig.deps()
		drop(&deps)
		if _, err := shellstore.NewFiller(deps); !errors.Is(err, want) {
			t.Errorf("NewFiller error = %v, want %v", err, want)
		}
	}
}

func TestFiller_AWantedTrackIsSearchedOnTheBackgroundLaneAndItsLinkStored(t *testing.T) {
	rig := newFillRig(t)
	rig.catalog.Found = map[store.Key][]store.Candidate{songKey: {recordingOf(recA, 199)}}
	rig.want(t, song())

	rig.tick(t, 1)

	stored := rig.stored(t, songKey)
	if !stored.HasLink || stored.Link.Link.Outcome() != store.OutcomeLinked || len(stored.Link.Link.Members()) != 1 || stored.Link.Link.Members()[0] != recA {
		t.Errorf("stored = %+v, want linked to recording A", stored)
	}
	if rig.catalog.Calls() != 1 || rig.catalog.CallsInLane() != 1 {
		t.Errorf("catalog calls = %d, in lane %d; want one, on the lane", rig.catalog.Calls(), rig.catalog.CallsInLane())
	}
}

func TestFiller_EachTickMakesAtMostOneOutsideCall(t *testing.T) {
	rig := newFillRig(t)
	rig.catalog.Found = map[store.Key][]store.Candidate{songKey: {recordingOf(recA, 199)}, otherKey: {recordingOf(recB, 210)}}
	rig.want(t, song(), otherSong())

	rig.tick(t, 1)
	first := rig.calls()
	rig.tick(t, 1)

	if first != 1 || rig.calls() != 2 {
		t.Errorf("calls = %d after one tick and %d after two, want one per tick", first, rig.calls())
	}
}

func TestFiller_ALinkedTrackGetsEachRecordingsDetailsAndListensThenLeavesTheQueue(t *testing.T) {
	rig := newFillRig(t)
	rig.catalog.Found = map[store.Key][]store.Candidate{songKey: {recordingOf(recA, 199), recordingOf(recB, 201)}}
	rig.catalog.Tracks = map[core.MusicBrainzID]store.Recording{recA: {MusicBrainz: recA, Year: 2024}, recB: {MusicBrainz: recB, Year: 2025}}
	rig.listens.ByID = map[core.MusicBrainzID]store.ListenCount{recA: {MusicBrainz: recA, Listens: 120, Listeners: 30, Known: true}}
	rig.want(t, song())

	rig.tick(t, 6)

	stored := rig.stored(t, songKey)
	if !fetched(stored.Details[recA]) || !fetched(stored.Details[recB]) {
		t.Errorf("details = %+v, want both recordings fetched", stored.Details)
	}
	if !fetched(stored.Listens[recA]) || !fetched(stored.Listens[recB]) {
		t.Errorf("listens = %+v, want A counted and B known absent", stored.Listens)
	}
	if due := rig.due(t, rig.now.Add(time.Hour)); len(due) != 0 {
		t.Errorf("queue = %+v, want the filled track gone", due)
	}
	if rig.calls() != 4 {
		t.Errorf("calls = %d, want 4: a search, two details and one batch of listens", rig.calls())
	}
}

func TestFiller_ALinkedAlbumGetsItsReleasesCoverAndTheCopyrightOfItsBarcodeAndNoDetailCall(t *testing.T) {
	rig := newFillRig(t)
	rig.local.Found = map[store.Key][]store.Candidate{lpKey: {{MusicBrainz: group, Title: "I Barely Know Her", Artist: "sombr", Release: core.RecordTypeAlbum}}}
	if err := rig.facts.SaveReleaseGroup(t.Context(), store.ReleaseGroup{MusicBrainz: group, Release: core.RecordTypeAlbum, Year: 2025}, fillStart); err != nil {
		t.Fatal(err)
	}
	rig.catalog.Editions = map[core.MusicBrainzID][]store.Release{group: {{Year: 2025, Barcode: "093624838741", Label: "SMB Music"}}}
	rig.covers.Fronts = map[core.MusicBrainzID]string{group: "https://coverartarchive.org/release-group/c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e5f/front-500"}
	rig.credits.Copyrights = map[store.Barcode]string{"093624838741": "2025 SMB Music"}
	rig.want(t, store.Wanted{Key: lpKey, Title: "I Barely Know Her", Artist: "sombr", Release: core.RecordTypeAlbum})

	rig.tick(t, 8)

	stored := rig.stored(t, lpKey)
	if !fetched(stored.Releases) || stored.Barcode != "093624838741" || !fetched(stored.Cover) || !fetched(stored.Copyright) {
		t.Errorf("stored = %+v, want its releases and barcode, its cover and its copyright", stored)
	}
	if rig.catalog.Calls() != 1 || rig.local.Calls() != 1 {
		t.Errorf("remote calls = %d, local = %d; want the releases asked once and the link made from the mirror", rig.catalog.Calls(), rig.local.Calls())
	}
	if due := rig.due(t, rig.now.Add(time.Hour)); len(due) != 0 {
		t.Errorf("queue = %+v, want the filled album gone", due)
	}
}

func TestFiller_AnArtistIsLinkedByItsYouTubeChannelInTheMirrorOffTheLaneWithoutAnOutsideCall(t *testing.T) {
	rig := newFillRig(t)
	rig.local.Channels = map[core.ProviderExternalID]core.MusicBrainzID{artistKey.YouTube: who}
	rig.want(t, store.Wanted{Key: artistKey, Title: "sombr"})

	rig.tick(t, 1)

	stored := rig.stored(t, artistKey)
	if !stored.HasLink || stored.Link.Link.Outcome() != store.OutcomeLinked || stored.Link.Link.Members()[0] != who {
		t.Errorf("stored = %+v, want the channel's artist linked", stored)
	}
	if rig.local.Calls() != 1 || rig.local.CallsInLane() != 0 || rig.catalog.Calls() != 0 {
		t.Errorf("local calls = %d (in lane %d), remote = %d; want one mirror read off the lane and no outside call", rig.local.Calls(), rig.local.CallsInLane(), rig.catalog.Calls())
	}
}

func TestFiller_WhileTheMirrorIsNotLoadedALocalTaskWaitsWithoutATryAndLinksNothing(t *testing.T) {
	rig := newFillRig(t)
	rig.local.Err = catalog.ErrNotLoaded
	rig.want(t, store.Wanted{Key: artistKey, Title: "sombr"}, store.Wanted{Key: lpKey, Title: "I Barely Know Her", Artist: "sombr", Release: core.RecordTypeAlbum})

	rig.tick(t, 1)

	if rig.stored(t, artistKey).HasLink || rig.stored(t, lpKey).HasLink {
		t.Error("a link was saved from a mirror that is not loaded, want none until the load")
	}
	waiting := rig.due(t, rig.now.Add(store.MirrorWait))
	if len(rig.due(t, rig.now)) != 0 || len(waiting) != 2 || waiting[0].Tries != 0 || waiting[1].Tries != 0 {
		t.Errorf("due now = %d, due after the wait = %+v; want both postponed by the wait with no try charged", len(rig.due(t, rig.now)), waiting)
	}
}

func TestFiller_AnArtistWhoseChannelTheMirrorDoesNotNameIsLinkedByItsOneArtistOfThatName(t *testing.T) {
	rig := newFillRig(t)
	rig.local.Named = map[string][]store.Candidate{"sombr": {{MusicBrainz: who, Title: "sombr"}}}
	rig.want(t, store.Wanted{Key: artistKey, Title: "sombr"})

	rig.tick(t, 1)

	stored := rig.stored(t, artistKey)
	if !stored.HasLink || stored.Link.Link.Outcome() != store.OutcomeLinked || stored.Link.Link.Members()[0] != who || rig.catalog.Calls() != 0 {
		t.Errorf("stored = %+v after %d remote calls, want linked by name in one tick with no outside call", stored, rig.catalog.Calls())
	}
}

func wantedAlbum(n int) store.Wanted {
	return store.Wanted{Key: store.Key{Kind: find.KindAlbum, YouTube: core.ProviderExternalID("MPREb_lp" + string(rune('a'+n)))}, Title: "I Barely Know Her", Artist: "sombr", Release: core.RecordTypeAlbum}
}

func TestFiller_SeveralLocalLinksRunInOneTickBesideOneOutsideCall(t *testing.T) {
	rig := newFillRig(t)
	rig.catalog.Found = map[store.Key][]store.Candidate{songKey: {recordingOf(recA, 199)}}
	rig.want(t, song(), wantedAlbum(0), wantedAlbum(1), wantedAlbum(2))

	rig.tick(t, 1)

	for i := range 3 {
		if stored := rig.stored(t, wantedAlbum(i).Key); !stored.HasLink {
			t.Errorf("album %d has no link after one tick, want all three linked from the mirror", i)
		}
	}
	if !rig.stored(t, songKey).HasLink || rig.catalog.Calls() != 1 {
		t.Errorf("remote calls = %d, want the track searched once in the same tick", rig.catalog.Calls())
	}
}

func TestFiller_OneTickRunsAtMostItsBatchOfLocalTasks(t *testing.T) {
	rig := newFillRig(t)
	var wanted []store.Wanted
	for i := range store.LocalBatch + 5 {
		wanted = append(wanted, wantedAlbum(i))
	}
	rig.want(t, wanted...)

	rig.tick(t, 1)

	linked := 0
	for _, w := range wanted {
		if rig.stored(t, w.Key).HasLink {
			linked++
		}
	}
	if linked != store.LocalBatch {
		t.Errorf("linked = %d after one tick, want the batch of %d", linked, store.LocalBatch)
	}
}

func TestFiller_LocalWorkStopsOnceItHasTakenItsShareOfTheTick(t *testing.T) {
	rig := newFillRig(t)
	rig.want(t, wantedAlbum(0), wantedAlbum(1), wantedAlbum(2))
	reads := 0
	deps := rig.deps()
	deps.Now = func() time.Time {
		reads++
		if reads == 1 {
			return fillStart
		}
		return fillStart.Add(store.LocalBudget)
	}
	filler, err := shellstore.NewFiller(deps)
	if err != nil {
		t.Fatal(err)
	}

	_ = filler.Fill(t.Context())

	linked := 0
	for i := range 3 {
		if rig.stored(t, wantedAlbum(i).Key).HasLink {
			linked++
		}
	}
	if linked != 1 {
		t.Errorf("linked = %d, want the first task only, then a stop once %v had passed", linked, store.LocalBudget)
	}
}

func TestFiller_AFailedMirrorReadPostponesTheItemWithATry(t *testing.T) {
	rig := newFillRig(t)
	rig.local.Err = errors.New("mirror read timed out")
	rig.want(t, wantedAlbum(0))

	rig.tick(t, 1)

	due := rig.due(t, rig.now.Add(time.Hour))
	if len(due) != 1 || due[0].Tries != 1 || len(rig.due(t, rig.now)) != 0 || rig.catalog.Calls() != 0 {
		t.Errorf("queue = %+v, want the album postponed with one try and no outside call", due)
	}
}

func TestFiller_LocalLinksGoOnWhileARefusalPausesTheOutsideCalls(t *testing.T) {
	rig := newFillRig(t)
	rig.catalog.Err = &store.RefusedError{RetryAfter: time.Minute, Err: errors.New("503")}
	rig.want(t, song())
	rig.tick(t, 1)
	rig.now = fillStart.Add(time.Second)
	rig.want(t, wantedAlbum(0))

	rig.tick(t, 1)

	if !rig.stored(t, wantedAlbum(0).Key).HasLink || rig.catalog.Calls() != 1 {
		t.Errorf("album linked = %v after %d remote calls, want it linked during the pause with no new outside call", rig.stored(t, wantedAlbum(0).Key).HasLink, rig.catalog.Calls())
	}
}

func TestFiller_AnAlbumWhoseReleaseGroupLeftTheMirrorIsLinkedAgain(t *testing.T) {
	rig := newFillRig(t)
	merged, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{group})
	if err != nil {
		t.Fatal(err)
	}
	if err := rig.facts.SaveLink(t.Context(), lpKey, merged, fillStart); err != nil {
		t.Fatal(err)
	}
	if err := rig.facts.SaveReleaseGroup(t.Context(), store.ReleaseGroup{MusicBrainz: who, Title: "I Barely Know Her", Release: core.RecordTypeAlbum}, fillStart); err != nil {
		t.Fatal(err)
	}
	rig.local.Found = map[store.Key][]store.Candidate{lpKey: {{MusicBrainz: who, Title: "I Barely Know Her", Artist: "sombr", Release: core.RecordTypeAlbum}}}
	rig.want(t, store.Wanted{Key: lpKey, Title: "I Barely Know Her", Artist: "sombr", Release: core.RecordTypeAlbum})

	rig.tick(t, 1)

	if members := rig.stored(t, lpKey).Link.Link.Members(); len(members) != 1 || members[0] != who || rig.local.Calls() != 1 {
		t.Errorf("members = %v after %d mirror reads, want the album linked again once to the group the mirror holds now", members, rig.local.Calls())
	}
}

func TestFiller_AnItemIsLinkedAtMostOnceInATickEvenWhenItsMemberIsStillMissing(t *testing.T) {
	rig := newFillRig(t)
	rig.local.Found = map[store.Key][]store.Candidate{lpKey: {{MusicBrainz: group, Title: "I Barely Know Her", Artist: "sombr", Release: core.RecordTypeAlbum}}}
	rig.want(t, store.Wanted{Key: lpKey, Title: "I Barely Know Her", Artist: "sombr", Release: core.RecordTypeAlbum})

	rig.tick(t, 1)

	if rig.local.Calls() != 1 || !rig.stored(t, lpKey).HasLink {
		t.Errorf("mirror reads = %d, want one link and no second search in the same tick", rig.local.Calls())
	}
}

func TestFiller_NothingFoundStoresNoneAndTheItemLeavesTheQueue(t *testing.T) {
	rig := newFillRig(t)
	rig.want(t, song())

	rig.tick(t, 2)

	stored := rig.stored(t, songKey)
	if !stored.HasLink || stored.Link.Link.Outcome() != store.OutcomeNone || len(rig.due(t, rig.now.Add(time.Hour))) != 0 {
		t.Errorf("stored = %+v, want none stored and the queue empty", stored)
	}
}

func TestFiller_ARefusalPausesTheWholeFillUntilItsRetryTimeAndChargesNoTry(t *testing.T) {
	rig := newFillRig(t)
	rig.catalog.Found = map[store.Key][]store.Candidate{songKey: {recordingOf(recA, 199)}, otherKey: {recordingOf(recB, 210)}}
	rig.catalog.Err = &store.RefusedError{RetryAfter: 30 * time.Second, Err: errors.New("503")}
	rig.want(t, song(), otherSong())

	rig.tick(t, 1)
	rig.catalog.Err = nil
	rig.now = fillStart.Add(29 * time.Second)
	rig.tick(t, 3)
	paused := rig.calls()
	due := rig.due(t, rig.now)
	rig.now = fillStart.Add(30 * time.Second)
	rig.tick(t, 1)

	if paused != 1 || rig.calls() != 2 {
		t.Errorf("calls = %d while paused and %d after, want 1 then 2", paused, rig.calls())
	}
	if len(due) != 2 || due[0].Tries != 0 || due[1].Tries != 0 {
		t.Errorf("queue while paused = %+v, want both items still due with no try charged", due)
	}
}

func TestFiller_AFailedItemIsPostponedByTheBackoffAndTheNextItemIsTried(t *testing.T) {
	rig := newFillRig(t)
	rig.catalog.Err = errors.New("bad gateway")
	rig.want(t, song())
	rig.now = fillStart.Add(time.Second)
	rig.want(t, otherSong())

	rig.tick(t, 1)
	rig.tick(t, 1)

	if rig.catalog.Calls() != 2 {
		t.Errorf("calls = %d, want the second item tried on the next tick", rig.catalog.Calls())
	}
	if due := rig.due(t, rig.now.Add(time.Second)); len(due) != 0 {
		t.Errorf("due a second later = %+v, want both waiting", due)
	}
	due := rig.due(t, rig.now.Add(2*time.Second))
	if len(due) != 2 || due[0].Tries != 1 || due[1].Tries != 1 {
		t.Errorf("due two seconds later = %+v, want both again with one try", due)
	}
}

func TestFiller_ABusyHostSkipsTheTickWithoutATry(t *testing.T) {
	rig := newFillRig(t)
	rig.catalog.Err = store.ErrBusy
	rig.want(t, song())

	rig.tick(t, 1)

	due := rig.due(t, rig.now)
	if len(due) != 1 || due[0].Tries != 0 {
		t.Errorf("queue = %+v, want the item still due with no try", due)
	}
}

func TestFiller_AnItemIsDroppedAfterItsEighthFailure(t *testing.T) {
	rig := newFillRig(t)
	rig.catalog.Err = errors.New("bad gateway")
	rig.want(t, song())
	if err := rig.queue.Postpone(t.Context(), songKey, rig.now, store.MaxTries-1); err != nil {
		t.Fatal(err)
	}

	rig.tick(t, 1)

	if due := rig.due(t, rig.now.Add(2*time.Hour)); len(due) != 0 || rig.catalog.Calls() != 1 {
		t.Errorf("queue = %+v after %d calls, want the item tried once more and dropped", due, rig.catalog.Calls())
	}
}

func appearingArtist(t *testing.T, rig *fillRig, apple store.AppleArtistID, songs ...store.AppearanceCandidate) {
	rig.local.Channels = map[core.ProviderExternalID]core.MusicBrainzID{artistKey.YouTube: who}
	_ = rig.facts.SaveArtist(t.Context(), store.Artist{MusicBrainz: who, Name: "sombr", Apple: apple}, fillStart)
	if apple == "" {
		return
	}
	apples := make([]store.AppleSong, len(songs))
	for i, s := range songs {
		apples[i] = store.AppleSong{Candidate: s}
	}
	rig.credits.Songs = map[store.AppleArtistID][]store.AppleSong{apple: apples}
}

func TestFiller_ACandidateWhoseSearchFailsAnEighthTimeIsMarkedFailedAndTheNextOneIsSearched(t *testing.T) {
	rig := newFillRig(t)
	appearingArtist(t, rig, "271256", harderThanEver(), ds2())
	rig.albums.Failing = map[string]error{"Harder Than Ever Lil Baby": errors.New("bad gateway"), "DS2 (Deluxe) Future": errors.New("bad gateway")}
	rig.want(t, store.Wanted{Key: artistKey, Title: "sombr"})
	rig.tick(t, 3)
	if err := rig.queue.Postpone(t.Context(), artistKey, rig.now, store.MaxTries-1); err != nil {
		t.Fatal(err)
	}

	rig.tick(t, 2)

	if want := []string{"Harder Than Ever Lil Baby", "DS2 (Deluxe) Future"}; !slices.Equal(rig.albums.Queries(), want) {
		t.Errorf("album searches = %v, want %v", rig.albums.Queries(), want)
	}
	candidates := rig.stored(t, artistKey).Appearances.Candidates
	if len(candidates) != 2 || !fetched(candidates[0].Checked) || candidates[0].Linked {
		t.Errorf("candidates = %+v, want Harder Than Ever checked as failed", candidates)
	}
	if len(candidates) == 2 && fetched(candidates[1].Checked) {
		t.Errorf("DS2 = %+v, want it still pending after its first failure, its tries counted from zero", candidates[1])
	}
	if queued := rig.due(t, rig.now.Add(time.Hour)); len(queued) != 1 || queued[0].Tries != 1 {
		t.Errorf("queue = %+v, want the artist queued with the one try of DS2", queued)
	}
}

func sombrAlbum() store.AppearanceCandidate {
	return store.AppearanceCandidate{Collection: "1800000001", Title: "I Barely Know Her", Lead: "sombr", Release: core.RecordTypeAlbum}
}

func harderThanEver() store.AppearanceCandidate {
	return store.AppearanceCandidate{Collection: "1384782173", Title: "Harder Than Ever", Lead: "Lil Baby", Release: core.RecordTypeAlbum}
}

func ds2() store.AppearanceCandidate {
	return store.AppearanceCandidate{Collection: "1017053934", Title: "DS2 (Deluxe)", Lead: "Future", Release: core.RecordTypeAlbum}
}

func (r *fillRig) appearances(t *testing.T) artistcore.Appearances {
	t.Helper()
	got, err := r.facts.Appearances(t.Context(), artistKey.YouTube)
	if err != nil {
		t.Fatalf("Appearances: %v", err)
	}
	return got
}

func TestFiller_AnAlbumAppleNamesTheArtistsOwnByItsIDIsNotSearched(t *testing.T) {
	rig := newFillRig(t)
	appearingArtist(t, rig, "271256")
	own := store.AppearanceCandidate{Collection: "1418213110", Title: "Together", Lead: "sombr & Friends", Release: core.RecordTypeAlbum}
	rig.credits.Songs = map[store.AppleArtistID][]store.AppleSong{"271256": {
		{Candidate: own, LeadApple: "271256"},
		{Candidate: harderThanEver(), LeadApple: "1276656483"},
	}}
	rig.want(t, store.Wanted{Key: artistKey, Title: "sombr"})

	rig.tick(t, 8)

	if want := []string{"Harder Than Ever Lil Baby"}; !slices.Equal(rig.albums.Queries(), want) {
		t.Errorf("album searches = %v, want %v: the album Apple gives the artist's own id is not searched", rig.albums.Queries(), want)
	}
}

func TestFiller_ALinkedArtistGetsItsAppleSongsOnceThenOneAlbumSearchPerCandidateThenLeavesTheQueue(t *testing.T) {
	rig := newFillRig(t)
	appearingArtist(t, rig, "271256", sombrAlbum(), harderThanEver(), ds2())
	right := harderThanEverHit(t)
	rig.albums.Found = map[string][]artistcore.AlbumHit{"Harder Than Ever Lil Baby": {right}}
	rig.want(t, store.Wanted{Key: artistKey, Title: "sombr"})

	rig.tick(t, 8)

	if rig.credits.SongCalls() != 1 {
		t.Errorf("Apple song calls = %d, want one", rig.credits.SongCalls())
	}
	if want := []string{"Harder Than Ever Lil Baby", "DS2 (Deluxe) Future"}; !slices.Equal(rig.albums.Queries(), want) {
		t.Errorf("album searches = %v, want %v: one per candidate other than the artist's own", rig.albums.Queries(), want)
	}
	if got := rig.appearances(t); len(got.Linked) != 1 || got.Linked[0].ID != right.ID || !fetched(got.Checked) {
		t.Errorf("appearances = %+v, want Harder Than Ever linked and the set checked", got)
	}
	if due := rig.due(t, rig.now.Add(time.Hour)); len(due) != 0 {
		t.Errorf("queue = %+v, want the filled artist gone", due)
	}
}

func TestFiller_AnArtistMusicBrainzNamesNoAppleArtistForIsCheckedWithoutAnAppleCallAndLeavesTheQueue(t *testing.T) {
	rig := newFillRig(t)
	appearingArtist(t, rig, "")
	rig.want(t, store.Wanted{Key: artistKey, Title: "sombr"})

	rig.tick(t, 10)

	if rig.credits.SongCalls() != 0 || !fetched(rig.appearances(t).Checked) {
		t.Errorf("Apple calls = %d, appearances = %+v; want none and the empty set checked", rig.credits.SongCalls(), rig.appearances(t))
	}
	if due := rig.due(t, rig.now.Add(time.Hour)); len(due) != 0 {
		t.Errorf("queue = %+v, want the artist gone", due)
	}
}

func TestFiller_AnAppleArtistWithNoCandidateIsAskedOnceAndLeavesTheQueue(t *testing.T) {
	rig := newFillRig(t)
	appearingArtist(t, rig, "271256", sombrAlbum())
	rig.want(t, store.Wanted{Key: artistKey, Title: "sombr"})

	rig.tick(t, 10)

	if rig.credits.SongCalls() != 1 || len(rig.albums.Queries()) != 0 {
		t.Errorf("Apple calls = %d, album searches = %v; want one Apple call and no search", rig.credits.SongCalls(), rig.albums.Queries())
	}
	if due := rig.due(t, rig.now.Add(time.Hour)); len(due) != 0 {
		t.Errorf("queue = %+v, want the artist gone", due)
	}
}

func TestFiller_AFailedAlbumSearchKeepsTheCandidatePendingAndPostponesTheArtist(t *testing.T) {
	rig := newFillRig(t)
	appearingArtist(t, rig, "271256", harderThanEver())
	rig.albums.Err = errors.New("bad gateway")
	rig.want(t, store.Wanted{Key: artistKey, Title: "sombr"})

	rig.tick(t, 5)

	stored := rig.stored(t, artistKey)
	if len(stored.Appearances.Candidates) != 1 || fetched(stored.Appearances.Candidates[0].Checked) {
		t.Errorf("candidates = %+v, want Harder Than Ever still pending", stored.Appearances.Candidates)
	}
	due := rig.due(t, rig.now.Add(time.Hour))
	if len(due) != 1 || due[0].Tries != 1 || len(rig.due(t, rig.now)) != 0 {
		t.Errorf("queue = %+v, want the artist postponed with one try", due)
	}
}

func TestFiller_AnAppleRefusalPausesTheFillAndChargesNoTry(t *testing.T) {
	rig := newFillRig(t)
	appearingArtist(t, rig, "271256", harderThanEver())
	rig.credits.Err = &store.RefusedError{RetryAfter: 30 * time.Second, Err: errors.New("403")}
	rig.want(t, store.Wanted{Key: artistKey, Title: "sombr"})

	rig.tick(t, 6)

	due := rig.due(t, rig.now)
	if rig.credits.SongCalls() != 1 || len(due) != 1 || due[0].Tries != 0 {
		t.Errorf("Apple calls = %d, queue = %+v; want one call, then the fill paused with no try charged", rig.credits.SongCalls(), due)
	}
}

func TestFiller_AnEmptyQueueMakesNoCall(t *testing.T) {
	rig := newFillRig(t)

	if err := rig.filler.Fill(t.Context()); err != nil || rig.calls() != 0 {
		t.Errorf("Fill = %v after %d calls, want nothing done", err, rig.calls())
	}
}
