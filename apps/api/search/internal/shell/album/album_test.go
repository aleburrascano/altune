package album_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	albumcore "altune/api/search/internal/core/album"
	shellalbum "altune/api/search/internal/shell/album"
	shellstore "altune/api/search/internal/shell/store"
)

const lowWaterGroup core.MusicBrainzID = "c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e07"

var recallAt = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

type labelMemory struct {
	recalled   []albumcore.Known
	remembered []albumcore.View
}

func (m *labelMemory) RecallAlbum(_ context.Context, known albumcore.Known) (albumcore.Known, error) {
	m.recalled = append(m.recalled, known)
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{lowWaterGroup})
	if err != nil {
		return albumcore.Known{}, err
	}
	known.At = recallAt
	known.Stored = store.AlbumFacts{
		Link: store.StoredLink{Link: link, Version: store.RuleVersion, At: recallAt}, Found: true, MusicBrainz: lowWaterGroup,
		Release: core.RecordTypeEP, Label: "Harbour Records",
	}
	return known, nil
}

func (m *labelMemory) RememberAlbum(_ context.Context, view albumcore.View) (albumcore.View, error) {
	m.remembered = append(m.remembered, view)
	return view, nil
}

func TestNew_RefusesAMissingCatalogMemoryOrShelf(t *testing.T) {
	shelf := libraryLoggingTo(t, io.Discard, nil)
	_, noCatalog := shellalbum.New(nil, shellstore.NoMemory{}, shelf)
	_, noMemory := shellalbum.New(&memory.AlbumCatalog{}, nil, shelf)
	_, noShelf := shellalbum.New(&memory.AlbumCatalog{}, shellstore.NoMemory{}, nil)

	if !errors.Is(noCatalog, shellalbum.ErrCatalogRequired) || !errors.Is(noMemory, shellalbum.ErrMemoryRequired) || !errors.Is(noShelf, shellalbum.ErrLibraryRequired) {
		t.Errorf("errors = %v, %v, %v; want a catalog, a memory and a library required", noCatalog, noMemory, noShelf)
	}
}

func TestView_TheStoreAndTheLibraryFillThePageBeforeTheViewIsRemembered(t *testing.T) {
	known := lowWaterKnown(t)
	catalog := &memory.AlbumCatalog{Pages: map[albumcore.ID]albumcore.Page{known.Page.ID: known.Page}}
	song := ids.NewTrackId()
	shelf := libraryLoggingTo(t, io.Discard, &shelfRows{tracks: []ports.OwnedTrack{{TrackID: song.String(), Title: "Harbour Song 1", Artist: "Maple Sails", AcquisitionStatus: "ready"}}})
	mem := &labelMemory{}
	viewer, err := shellalbum.New(catalog, mem, shelf)
	if err != nil {
		t.Fatal(err)
	}

	view, err := viewer.View(t.Context(), albumcore.Request{Album: known.Page.ID, Listener: known.Listener})
	if err != nil {
		t.Fatalf("View: %v", err)
	}

	if view.Album.Title != "Low Water" || view.Album.Label != "Harbour Records" || view.Album.Release != albumcore.ReleaseEP {
		t.Errorf("album = %+v, want Low Water, an EP on Harbour Records from the store", view.Album)
	}
	if len(view.Tracks) != 3 || !view.Tracks[0].Owns || view.Tracks[0].Owned.Track != song || view.Tracks[1].Owns {
		t.Errorf("tracks = %+v, want only Harbour Song 1 owned as %s", view.Tracks, song)
	}
	if len(mem.recalled) != 1 || mem.recalled[0].Listener != known.Listener || len(mem.remembered) != 1 {
		t.Errorf("recalled %d, remembered %d; want the listener's page recalled and the view remembered once", len(mem.recalled), len(mem.remembered))
	}
}

func TestView_AnUnknownAlbumIsTheUnknownAlbumErrorAndNothingIsRemembered(t *testing.T) {
	mem := &labelMemory{}
	viewer, err := shellalbum.New(&memory.AlbumCatalog{}, mem, libraryLoggingTo(t, io.Discard, nil))
	if err != nil {
		t.Fatal(err)
	}

	_, err = viewer.View(t.Context(), albumcore.Request{Album: lowWaterKnown(t).Page.ID, Listener: ids.NewUserId(ids.Real())})

	if !errors.Is(err, albumcore.ErrUnknownAlbum) || len(mem.remembered) != 0 {
		t.Errorf("View = %v, remembered %d; want the unknown album error and nothing remembered", err, len(mem.remembered))
	}
}
