package unreleased_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/unreleased"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"errors"
	"slices"
	"testing"
	"time"

	shellunreleased "altune/api/search/internal/shell/unreleased"
)

var listener = ids.NewUserId(ids.Real())

type readRig struct {
	now    time.Time
	builds *memory.UnreleasedBuilds
	owned  memory.OwnedSongs
	reader *shellunreleased.Reader
}

func newReadRig(t *testing.T, owned memory.OwnedSongs) *readRig {
	t.Helper()
	rig := &readRig{now: buildStart, builds: memory.NewUnreleasedBuilds(), owned: owned}
	reader, err := shellunreleased.NewReader(shellunreleased.ReaderDeps{Builds: rig.builds, Owned: owned, Now: func() time.Time { return rig.now }, Logger: quietLogger()})
	if err != nil {
		t.Fatalf("NewReader: %v", err)
	}
	rig.reader = reader
	return rig
}

func (rig *readRig) built(t *testing.T, at time.Time, songs ...unreleased.Song) {
	t.Helper()
	if err := rig.builds.Want(t.Context(), radiohead, at); err != nil {
		t.Fatal(err)
	}
	if err := rig.builds.SaveBuild(t.Context(), radiohead, unreleased.Wanted(at).Built("Radiohead", true, at), songs); err != nil {
		t.Fatal(err)
	}
}

func itemTitles(items []unreleased.Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Song.Title
	}
	return out
}

func TestReader_AnArtistNeverAskedForIsQueuedAndPendingWithNoSongs(t *testing.T) {
	rig := newReadRig(t, memory.OwnedSongs{})

	view, err := rig.reader.Artist(t.Context(), unreleased.Request{Channel: radiohead, Limit: unreleased.AllSongs, Listener: listener})
	if err != nil {
		t.Fatalf("Artist: %v", err)
	}

	if !view.Pending || len(view.Items) != 0 || view.Count != 0 {
		t.Errorf("view = %+v, want pending with no songs", view)
	}
	if b, found, err := rig.builds.Build(t.Context(), radiohead); err != nil || !found || b.State != unreleased.StateWanted {
		t.Errorf("build = %+v found %v, %v; want the artist queued", b, found, err)
	}
}

func TestReader_ABuiltArtistShowsItsSongsFilteredAndLimitedWithTheirCount(t *testing.T) {
	rig := newReadRig(t, memory.OwnedSongs{})
	rig.built(t, rig.now, unreleased.Song{Title: "Lift"}, unreleased.Song{Title: "Lift [Live]"}, unreleased.Song{Title: "Big Boots"})
	one, _ := unreleased.NewLimit(1)

	view, err := rig.reader.Artist(t.Context(), unreleased.Request{Channel: radiohead, Q: "lift", Limit: one, Listener: listener})
	if err != nil {
		t.Fatalf("Artist: %v", err)
	}

	if !slices.Equal(itemTitles(view.Items), []string{"Lift"}) || view.Count != 2 || view.Pending {
		t.Errorf("view = %v count %d pending %v, want Lift of 2 matches and not pending", itemTitles(view.Items), view.Count, view.Pending)
	}
	if view.Items[0].Artist != "Radiohead" {
		t.Errorf("artist = %q, want the build's name", view.Items[0].Artist)
	}
}

func TestReader_AStaleBuildShowsItsLastSongsAsPendingAndIsAskedAgain(t *testing.T) {
	rig := newReadRig(t, memory.OwnedSongs{})
	rig.built(t, rig.now, unreleased.Song{Title: "Lift"})
	rig.now = rig.now.Add(31 * 24 * time.Hour)

	view, err := rig.reader.Artist(t.Context(), unreleased.Request{Channel: radiohead, Limit: unreleased.AllSongs, Listener: listener})
	if err != nil {
		t.Fatalf("Artist: %v", err)
	}

	if !view.Pending || !slices.Equal(itemTitles(view.Items), []string{"Lift"}) {
		t.Errorf("view = %v pending %v, want the last songs, pending", itemTitles(view.Items), view.Pending)
	}
	if b, _, _ := rig.builds.Build(t.Context(), radiohead); !b.RequestedAt.Equal(rig.now) || !b.Due(rig.now) {
		t.Errorf("build = %+v, want asked again now and due", b)
	}
}

func TestReader_MarksTheSongsTheListenerSavedUnderTheirBestVersionAndArtist(t *testing.T) {
	saved := album.Owned{Track: ids.NewTrackId(), Status: music.AcquisitionReady}
	lift := unreleased.Song{Title: "Lift", Versions: []unreleased.Version{{Title: "Lift [V2]", Quality: "CD Quality"}}}
	rig := newReadRig(t, memory.OwnedSongs{Songs: map[ids.UserId]map[string]album.Owned{listener: {unreleased.OwnershipKey(lift, "Radiohead"): saved}}})
	rig.built(t, rig.now, lift, unreleased.Song{Title: "Big Boots"})

	view, err := rig.reader.Artist(t.Context(), unreleased.Request{Channel: radiohead, Limit: unreleased.AllSongs, Listener: listener})
	if err != nil {
		t.Fatalf("Artist: %v", err)
	}

	if len(view.Items) != 2 || !view.Items[0].Owns || view.Items[0].Owned != saved || view.Items[1].Owns {
		t.Errorf("items = %+v, want only Lift marked as saved", view.Items)
	}
}

func TestReader_AFailedOwnershipReadLeavesTheSongsUnmarked(t *testing.T) {
	rig := newReadRig(t, memory.OwnedSongs{Failed: true})
	rig.built(t, rig.now, unreleased.Song{Title: "Lift"})

	view, err := rig.reader.Artist(t.Context(), unreleased.Request{Channel: radiohead, Limit: unreleased.AllSongs, Listener: listener})

	if err != nil || len(view.Items) != 1 || view.Items[0].Owns {
		t.Errorf("view = %+v, %v; want the song, unmarked", view, err)
	}
}

func TestReader_AFailedStoreReadIsAStoreError(t *testing.T) {
	rig := newReadRig(t, memory.OwnedSongs{})
	rig.builds.Err = errors.New("connection refused")

	if _, err := rig.reader.Artist(t.Context(), unreleased.Request{Channel: radiohead, Limit: unreleased.AllSongs}); !errors.Is(err, unreleased.ErrStoreFailed) {
		t.Errorf("artist: err = %v, want a store failure", err)
	}
	if _, err := rig.reader.Search(t.Context(), unreleased.SearchRequest{Q: "lift"}); !errors.Is(err, unreleased.ErrStoreFailed) {
		t.Errorf("search: err = %v, want a store failure", err)
	}
}

func TestReader_SearchFindsStoredSongsWithTheirArtistAndOwnership(t *testing.T) {
	lift := unreleased.Song{Title: "Lift"}
	saved := album.Owned{Track: ids.NewTrackId(), Status: music.AcquisitionPending}
	rig := newReadRig(t, memory.OwnedSongs{Songs: map[ids.UserId]map[string]album.Owned{listener: {unreleased.OwnershipKey(lift, "Radiohead"): saved}}})
	rig.built(t, rig.now, lift, unreleased.Song{Title: "Big Boots"})

	items, err := rig.reader.Search(t.Context(), unreleased.SearchRequest{Q: "lif", Listener: listener})
	if err != nil {
		t.Fatalf("Search: %v", err)
	}

	if len(items) != 1 || items[0].Song.Title != "Lift" || items[0].Artist != "Radiohead" || !items[0].Owns {
		t.Errorf("items = %+v, want Lift by Radiohead, saved", items)
	}
	if short, err := rig.reader.Search(t.Context(), unreleased.SearchRequest{Q: " l "}); err != nil || len(short) != 0 {
		t.Errorf("one letter: Search = %v, %v; want nothing", short, err)
	}
}
