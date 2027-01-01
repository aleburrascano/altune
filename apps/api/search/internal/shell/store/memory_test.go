package store_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	albumcore "altune/api/search/internal/core/album"
	artistcore "altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	shellstore "altune/api/search/internal/shell/store"
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"
)

type launched struct {
	label  string
	budget time.Duration
}

type nowLauncher struct{ runs []launched }

func (l *nowLauncher) LaunchWithin(parent context.Context, label string, budget time.Duration, fn func(ctx context.Context)) bool {
	l.runs = append(l.runs, launched{label: label, budget: budget})
	fn(parent)
	return true
}

type memoryRig struct {
	facts    *memory.StoreFacts
	queue    *memory.StoreQueue
	launcher *nowLauncher
	memory   *shellstore.Memory
}

const (
	readTimeout  = 20 * time.Millisecond
	writeTimeout = 250 * time.Millisecond
)

func memoryDeps(facts *memory.StoreFacts, queue *memory.StoreQueue, launcher *nowLauncher) shellstore.MemoryDeps {
	return shellstore.MemoryDeps{
		Facts: facts, Queue: queue, Launcher: launcher, Now: func() time.Time { return fillStart },
		Logger: quietLogger(), ReadTimeout: readTimeout, WriteTimeout: writeTimeout,
	}
}

func newMemoryRig(t *testing.T) *memoryRig {
	t.Helper()
	rig := &memoryRig{facts: memory.NewStoreFacts(), queue: memory.NewStoreQueue(store.QueueCap), launcher: &nowLauncher{}}
	m, err := shellstore.NewMemory(memoryDeps(rig.facts, rig.queue, rig.launcher))
	if err != nil {
		t.Fatalf("NewMemory: %v", err)
	}
	rig.memory = m
	return rig
}

func youtube(id core.ProviderExternalID) []core.ProviderLink {
	return []core.ProviderLink{{Provider: core.ProviderYouTube, ExternalID: id}}
}

func lp() find.Result {
	return find.Result{Kind: find.KindAlbum, Title: "I Barely Know Her", Artists: []string{"sombr"}, Release: core.RecordTypeAlbum, Sources: youtube(lpKey.YouTube)}
}

func TestNewMemory_RefusesEachMissingCollaboratorAndATimeoutThatIsNotPositive(t *testing.T) {
	cases := map[error]func(*shellstore.MemoryDeps){
		shellstore.ErrFactsRequired:    func(d *shellstore.MemoryDeps) { d.Facts = nil },
		shellstore.ErrQueueRequired:    func(d *shellstore.MemoryDeps) { d.Queue = nil },
		shellstore.ErrLauncherRequired: func(d *shellstore.MemoryDeps) { d.Launcher = nil },
		shellstore.ErrClockRequired:    func(d *shellstore.MemoryDeps) { d.Now = nil },
		shellstore.ErrLoggerRequired:   func(d *shellstore.MemoryDeps) { d.Logger = nil },
		shellstore.ErrTimeoutRequired:  func(d *shellstore.MemoryDeps) { d.ReadTimeout = 0 },
	}
	for want, drop := range cases {
		deps := memoryDeps(memory.NewStoreFacts(), memory.NewStoreQueue(1), &nowLauncher{})
		drop(&deps)
		if _, err := shellstore.NewMemory(deps); !errors.Is(err, want) {
			t.Errorf("NewMemory error = %v, want %v", err, want)
		}
	}
}

func TestMemory_RecallFillsWhatTheStoreKnowsIntoTheCopies(t *testing.T) {
	rig := newMemoryRig(t)
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{group})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err := errors.Join(
		rig.facts.SaveLink(ctx, lpKey, link, fillStart),
		rig.facts.SaveReleaseGroup(ctx, store.ReleaseGroup{MusicBrainz: group, Title: "I Barely Know Her", Release: core.RecordTypeAlbum, Year: 2025}, fillStart),
	); err != nil {
		t.Fatal(err)
	}

	got, err := rig.memory.Recall(ctx, find.Copies{Results: []find.Result{lp()}})

	if err != nil || len(got.Results) != 1 || got.Results[0].Year != 2025 || got.Results[0].MusicBrainz != group || !got.Results[0].Stored {
		t.Errorf("Recall = %+v, %v; want the album of 2025 with its MusicBrainz id", got, err)
	}
}

func TestMemory_AStoreSlowerThanTheReadTimeoutLeavesTheCopiesAsYouTubeGaveThem(t *testing.T) {
	rig := newMemoryRig(t)
	rig.facts.Block = true
	copies := find.Copies{Results: []find.Result{lp()}}

	got, err := rig.memory.Recall(t.Context(), copies)

	if err != nil || len(got.Results) != 1 || got.Results[0].Stored || got.Results[0].Year != 0 {
		t.Errorf("Recall = %+v, %v; want the copies unchanged and no error", got, err)
	}
}

func TestMemory_AFailingStoreLeavesTheCopiesAsYouTubeGaveThem(t *testing.T) {
	rig := newMemoryRig(t)
	rig.facts.Err = errors.New("connection refused")

	got, err := rig.memory.Recall(t.Context(), find.Copies{Results: []find.Result{lp()}})

	if err != nil || len(got.Results) != 1 || got.Results[0].Stored {
		t.Errorf("Recall = %+v, %v; want the copies unchanged and no error", got, err)
	}
}

func TestMemory_RememberQueuesTheShownItemsWithoutALinkOffTheRequestWithinItsWriteTimeout(t *testing.T) {
	rig := newMemoryRig(t)
	stored := lp()
	stored.Stored = true
	track := find.Result{Kind: find.KindTrack, Title: "back to friends", Artists: []string{"sombr"}, Sources: youtube(songKey.YouTube)}
	slate := find.Slate{Top: &stored, Sections: []find.Section{{Kind: find.KindTrack, Results: []find.Result{track}}}}

	got, err := rig.memory.Remember(t.Context(), slate)

	if err != nil || got.Top != slate.Top {
		t.Errorf("Remember = %+v, %v; want the slate as it was", got, err)
	}
	if len(rig.launcher.runs) != 1 || rig.launcher.runs[0].budget != writeTimeout {
		t.Errorf("launched = %+v, want one run off the request with the write timeout", rig.launcher.runs)
	}
	due, err := rig.queue.Due(t.Context(), fillStart, 10)
	keys := make([]store.Key, 0, len(due))
	for _, d := range due {
		keys = append(keys, d.Wanted.Key)
	}
	if err != nil || !slices.Equal(keys, []store.Key{songKey}) {
		t.Errorf("queued = %v, %v; want only the track that has no link", keys, err)
	}
}

func artistPage(t *testing.T) artistcore.Page {
	t.Helper()
	channel, err := artistcore.NewChannel(string(artistKey.YouTube))
	if err != nil {
		t.Fatal(err)
	}
	album := find.Item{Kind: find.KindAlbum, Title: "I Barely Know Her", Artists: []string{"sombr"}, Release: core.RecordTypeAlbum, Source: youtube(lpKey.YouTube)[0]}
	single := find.Item{Kind: find.KindAlbum, Title: "back to friends", Artists: []string{"sombr"}, Release: core.RecordTypeSingle, Source: youtube("MPREb_btfSingle")[0]}
	return artistcore.Page{Channel: channel, Header: artistcore.Header{Name: "sombr"}, Albums: artistcore.Releases{Items: []find.Item{album}}, Singles: artistcore.Releases{Items: []find.Item{single}}}
}

func TestMemory_RecallArtistReadsTheStoredReleasesAndTheArtistOfTheChannel(t *testing.T) {
	rig := newMemoryRig(t)
	ctx := t.Context()
	albumLink, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{group})
	if err != nil {
		t.Fatal(err)
	}
	artistLink, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{who})
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(
		rig.facts.SaveLink(ctx, lpKey, albumLink, fillStart),
		rig.facts.SaveReleaseGroup(ctx, store.ReleaseGroup{MusicBrainz: group, Title: "I Barely Know Her", Release: core.RecordTypeAlbum, Live: true}, fillStart),
		rig.facts.SaveLink(ctx, artistKey, artistLink, fillStart),
		rig.facts.SaveArtist(ctx, store.Artist{MusicBrainz: who, Name: "sombr", Area: "United States"}, fillStart),
	); err != nil {
		t.Fatal(err)
	}
	page := artistPage(t)

	known, err := rig.memory.RecallArtist(ctx, page)
	if err != nil {
		t.Fatalf("RecallArtist: %v", err)
	}

	recalled, ok := known.Stored.Releases[lpKey]
	if !ok || len(recalled.Members) != 1 || !recalled.Members[0].Live {
		t.Errorf("releases = %+v, want the album linked to its live release group", known.Stored.Releases)
	}
	if a := known.Stored.Artist; !a.Found || a.MusicBrainz != who || a.Area != "United States" {
		t.Errorf("artist = %+v, want sombr of the United States", a)
	}
	if !known.Stored.At.Equal(fillStart) || known.Page.Header.Name != "sombr" || len(known.Page.Albums.Items) != 1 {
		t.Errorf("known = %+v, want the page as given, read at the clock's time", known)
	}
}

func harderThanEverHit(t *testing.T) artistcore.AlbumHit {
	t.Helper()
	id, err := albumcore.NewID("MPREb_harderEver1")
	if err != nil {
		t.Fatal(err)
	}
	return artistcore.AlbumHit{ID: id, URL: "https://music.youtube.com/browse/MPREb_harderEver1", Title: "Harder Than Ever", Artists: []string{"Lil Baby", "sombr"}, Release: core.RecordTypeAlbum, Year: 2018}
}

func TestMemory_RecallArtistReadsTheLinkedAppearancesOfTheChannel(t *testing.T) {
	rig := newMemoryRig(t)
	ctx := t.Context()
	candidates := []store.AppearanceCandidate{
		{Collection: "1384782173", Title: "Harder Than Ever", Lead: "Lil Baby", Release: core.RecordTypeAlbum},
		{Collection: "1017053934", Title: "DS2 (Deluxe)", Lead: "Future", Release: core.RecordTypeAlbum},
	}
	link, err := artistcore.NewAppearanceLink(artistcore.AppearanceLinked, harderThanEverHit(t))
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(
		rig.facts.SaveAppearances(ctx, artistKey.YouTube, candidates, fillStart),
		rig.facts.SaveAppearanceLink(ctx, artistKey.YouTube, "1384782173", link, fillStart),
	); err != nil {
		t.Fatal(err)
	}

	known, err := rig.memory.RecallArtist(ctx, artistPage(t))

	got := known.Stored.Appearances
	if err != nil || len(got.Linked) != 1 || got.Linked[0].Title != "Harder Than Ever" || !fetched(got.Checked) {
		t.Errorf("appearances = %+v, %v; want Harder Than Ever, checked", got, err)
	}
}

func TestMemory_AFailingAppearancesReadLeavesTheArtistPageYouTubeOnlyAndIsLogged(t *testing.T) {
	facts := memory.NewStoreFacts()
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{who})
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	if err := errors.Join(
		facts.SaveLink(ctx, artistKey, link, fillStart),
		facts.SaveArtist(ctx, store.Artist{MusicBrainz: who, Name: "sombr", Area: "United States"}, fillStart),
		facts.SaveAppearances(ctx, artistKey.YouTube, []store.AppearanceCandidate{{Collection: "1384782173", Title: "Harder Than Ever", Lead: "Lil Baby", Release: core.RecordTypeAlbum}}, fillStart),
	); err != nil {
		t.Fatal(err)
	}
	facts.AppearancesErr = errors.New("connection refused")
	var logs bytes.Buffer
	deps := memoryDeps(facts, memory.NewStoreQueue(store.QueueCap), &nowLauncher{})
	deps.Logger = slog.New(slog.NewTextHandler(&logs, nil))
	m, err := shellstore.NewMemory(deps)
	if err != nil {
		t.Fatalf("NewMemory: %v", err)
	}

	known, err := m.RecallArtist(ctx, artistPage(t))

	if err != nil || known.Stored.Artist.Found || len(known.Stored.Releases) != 0 || fetched(known.Stored.Appearances.Checked) || len(known.Page.Albums.Items) != 1 {
		t.Errorf("RecallArtist = %+v, %v; want the page with nothing from the store and no error", known, err)
	}
	if line := logs.String(); !strings.Contains(line, "level=WARN") || !strings.Contains(line, "search.store.recall_artist_failed") || !strings.Contains(line, "connection refused") {
		t.Errorf("logs = %q, want the failed read logged as a warning", line)
	}
}

func TestMemory_AStoreSlowerThanTheReadTimeoutLeavesTheArtistPageYouTubeOnly(t *testing.T) {
	rig := newMemoryRig(t)
	rig.facts.Block = true

	known, err := rig.memory.RecallArtist(t.Context(), artistPage(t))

	if err != nil || len(known.Stored.Releases) != 0 || known.Stored.Artist.Found || len(known.Page.Albums.Items) != 1 {
		t.Errorf("RecallArtist = %+v, %v; want the page with nothing from the store and no error", known, err)
	}
}

func TestMemory_AFailingStoreLeavesTheArtistPageYouTubeOnly(t *testing.T) {
	rig := newMemoryRig(t)
	rig.facts.Err = errors.New("connection refused")

	known, err := rig.memory.RecallArtist(t.Context(), artistPage(t))

	if err != nil || len(known.Stored.Releases) != 0 || known.Stored.Artist.Found {
		t.Errorf("RecallArtist = %+v, %v; want the page with nothing from the store and no error", known, err)
	}
}

func TestMemory_RememberArtistQueuesTheArtistAndItsReleasesOffTheRequestWithinItsWriteTimeout(t *testing.T) {
	rig := newMemoryRig(t)
	view := artistcore.ViewOf(artistcore.Known{Page: artistPage(t), Stored: artistcore.Stored{At: fillStart}})

	got, err := rig.memory.RememberArtist(t.Context(), view)

	if err != nil || got.Artist.Name != "sombr" {
		t.Errorf("RememberArtist = %+v, %v; want the view as it was", got, err)
	}
	if len(rig.launcher.runs) != 1 || rig.launcher.runs[0].budget != writeTimeout {
		t.Errorf("launched = %+v, want one run off the request with the write timeout", rig.launcher.runs)
	}
	due, err := rig.queue.Due(t.Context(), fillStart, 10)
	keys := make([]store.Key, 0, len(due))
	for _, d := range due {
		keys = append(keys, d.Wanted.Key)
	}
	want := []store.Key{artistKey, lpKey, {Kind: find.KindAlbum, YouTube: "MPREb_btfSingle"}}
	if err != nil || !slices.Equal(keys, want) {
		t.Errorf("queued = %v, %v; want the artist, the album and the single", keys, err)
	}
}

func albumKnown(t *testing.T) albumcore.Known {
	t.Helper()
	id, err := albumcore.NewID(string(lpKey.YouTube))
	if err != nil {
		t.Fatalf("NewID: %v", err)
	}
	track := albumcore.Track{Title: "back to friends", Artists: []string{"sombr"}, Number: 1, Source: youtube("btfSong0001")[0]}
	page := albumcore.Page{ID: id, Source: youtube(lpKey.YouTube)[0], Header: albumcore.Header{Title: "I Barely Know Her", Artists: []string{"sombr"}, Release: core.RecordTypeAlbum}, Tracks: []albumcore.Track{track}}
	return albumcore.Known{Page: page}
}

func TestMemory_RecallAlbumReadsTheStoredFactsOfTheAlbum(t *testing.T) {
	rig := newMemoryRig(t)
	ctx := t.Context()
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{group})
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(
		rig.facts.SaveLink(ctx, lpKey, link, fillStart),
		rig.facts.SaveReleaseGroup(ctx, store.ReleaseGroup{MusicBrainz: group, Title: "I Barely Know Her", Release: core.RecordTypeAlbum, Live: true}, fillStart),
		rig.facts.SaveReleases(ctx, group, store.Releases{Label: "Warner"}, fillStart),
	); err != nil {
		t.Fatal(err)
	}

	known, err := rig.memory.RecallAlbum(ctx, albumKnown(t))
	if err != nil {
		t.Fatalf("RecallAlbum: %v", err)
	}

	if s := known.Stored; !s.Found || s.MusicBrainz != group || !s.Live || s.Label != "Warner" {
		t.Errorf("stored = %+v, want the live release group on Warner", s)
	}
	if !known.At.Equal(fillStart) || known.Page.Header.Title != "I Barely Know Her" || len(known.Page.Tracks) != 1 {
		t.Errorf("known = %+v, want the page as given, read at the clock's time", known)
	}
}

func TestMemory_AStoreSlowerThanTheReadTimeoutLeavesTheAlbumPageYouTubeOnly(t *testing.T) {
	rig := newMemoryRig(t)
	rig.facts.Block = true

	known, err := rig.memory.RecallAlbum(t.Context(), albumKnown(t))

	if err != nil || known.Stored.Found || len(known.Page.Tracks) != 1 || !known.At.Equal(fillStart) {
		t.Errorf("RecallAlbum = %+v, %v; want the page read at the clock's time with nothing from the store and no error", known, err)
	}
}

func TestMemory_AFailingStoreLeavesTheAlbumPageYouTubeOnly(t *testing.T) {
	rig := newMemoryRig(t)
	rig.facts.Err = errors.New("connection refused")

	known, err := rig.memory.RecallAlbum(t.Context(), albumKnown(t))

	if err != nil || known.Stored.Found || len(known.Page.Tracks) != 1 || !known.At.Equal(fillStart) {
		t.Errorf("RecallAlbum = %+v, %v; want the page read at the clock's time with nothing from the store and no error", known, err)
	}
}

func stoppedContext(t *testing.T) context.Context {
	t.Helper()
	ctx, stop := context.WithCancel(t.Context())
	stop()
	return ctx
}

func TestMemory_ARecallItsCallerStopsReturnsTheStop(t *testing.T) {
	rig := newMemoryRig(t)
	rig.facts.Block = true

	_, err := rig.memory.Recall(stoppedContext(t), find.Copies{Results: []find.Result{lp()}})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Recall error = %v, want the caller's stop", err)
	}
}

func TestMemory_AnArtistRecallItsCallerStopsReturnsTheStop(t *testing.T) {
	rig := newMemoryRig(t)
	rig.facts.Block = true

	_, err := rig.memory.RecallArtist(stoppedContext(t), artistPage(t))

	if !errors.Is(err, context.Canceled) {
		t.Errorf("RecallArtist error = %v, want the caller's stop", err)
	}
}

func TestMemory_AnAlbumRecallItsCallerStopsReturnsTheStop(t *testing.T) {
	rig := newMemoryRig(t)
	rig.facts.Block = true

	_, err := rig.memory.RecallAlbum(stoppedContext(t), albumKnown(t))

	if !errors.Is(err, context.Canceled) {
		t.Errorf("RecallAlbum error = %v, want the caller's stop", err)
	}
}

func TestMemory_RememberAlbumQueuesTheAlbumAndNoTrackOffTheRequestWithinItsWriteTimeout(t *testing.T) {
	rig := newMemoryRig(t)
	known := albumKnown(t)
	known.At = fillStart
	view := albumcore.ViewOf(known)

	got, err := rig.memory.RememberAlbum(t.Context(), view)

	if err != nil || got.Album.Title != "I Barely Know Her" {
		t.Errorf("RememberAlbum = %+v, %v; want the view as it was", got, err)
	}
	if len(rig.launcher.runs) != 1 || rig.launcher.runs[0].budget != writeTimeout {
		t.Errorf("launched = %+v, want one run off the request with the write timeout", rig.launcher.runs)
	}
	due, err := rig.queue.Due(t.Context(), fillStart, 10)
	keys := make([]store.Key, 0, len(due))
	for _, d := range due {
		keys = append(keys, d.Wanted.Key)
	}
	if err != nil || !slices.Equal(keys, []store.Key{lpKey}) {
		t.Errorf("queued = %v, %v; want the album only", keys, err)
	}
}
