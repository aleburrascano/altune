package artist_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	shellartist "altune/api/search/internal/shell/artist"
	shellstore "altune/api/search/internal/shell/store"
	"context"
	"errors"
	"testing"
	"time"

	artistcore "altune/api/search/internal/core/artist"
)

func TestNew_RefusesAMissingCatalogOrMemory(t *testing.T) {
	_, noCatalog := shellartist.New(nil, shellstore.NoMemory{}, memory.OwnedSongs{})
	_, noMemory := shellartist.New(&memory.ArtistCatalog{}, nil, memory.OwnedSongs{})
	_, noOwned := shellartist.New(&memory.ArtistCatalog{}, shellstore.NoMemory{}, nil)

	if !errors.Is(noCatalog, shellartist.ErrCatalogRequired) || !errors.Is(noMemory, shellartist.ErrMemoryRequired) || !errors.Is(noOwned, shellartist.ErrOwnedRequired) {
		t.Errorf("errors = %v, %v, %v; want a catalog, a memory and the owned songs required", noCatalog, noMemory, noOwned)
	}
}

const pierGroup core.MusicBrainzID = "c1d2e3f4-a5b6-4c7d-8e9f-0a1b2c3d4e01"

type liveMemory struct {
	remembered []artistcore.View
}

func (m *liveMemory) RecallArtist(_ context.Context, page artistcore.Page) (artistcore.Known, error) {
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{pierGroup})
	if err != nil {
		return artistcore.Known{}, err
	}
	at := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	key := store.Key{Kind: find.KindAlbum, YouTube: "MPREb_pier"}
	recalled := store.Recalled{Link: store.StoredLink{Link: link, Version: store.RuleVersion, At: at}, Members: []store.Member{{MusicBrainz: pierGroup, Live: true}}}
	return artistcore.Known{Page: page, Stored: artistcore.Stored{At: at, Releases: map[store.Key]store.Recalled{key: recalled}}}, nil
}

func (m *liveMemory) RememberArtist(_ context.Context, view artistcore.View) (artistcore.View, error) {
	m.remembered = append(m.remembered, view)
	return view, nil
}

func channel(t *testing.T) artistcore.Channel {
	t.Helper()
	c, err := artistcore.NewChannel("UCmapleSailsChannel00001")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestView_TheStoreSortsThePagesReleasesBeforeTheViewIsRemembered(t *testing.T) {
	pier := find.Item{Kind: find.KindAlbum, Title: "Live at the Pier", Release: core.RecordTypeAlbum, Source: core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "MPREb_pier"}}
	catalog := &memory.ArtistCatalog{Pages: map[artistcore.Channel]artistcore.Page{channel(t): {Channel: channel(t), Header: artistcore.Header{Name: "Maple Sails"}, Albums: artistcore.Releases{Items: []find.Item{pier}}}}}
	mem := &liveMemory{}
	viewer, err := shellartist.New(catalog, mem, memory.OwnedSongs{})
	if err != nil {
		t.Fatal(err)
	}

	view, err := viewer.View(t.Context(), artistcore.Request{Channel: channel(t)})

	if err != nil || len(view.Sections) != 1 || view.Sections[0].Kind != artistcore.SectionLive || view.Artist.Name != "Maple Sails" {
		t.Fatalf("View = %+v, %v; want Maple Sails with Live at the Pier under live", view, err)
	}
	if len(mem.remembered) != 1 || len(mem.remembered[0].Sections) != 1 {
		t.Errorf("remembered = %+v, want the view remembered once", mem.remembered)
	}
}

func TestView_AnUnknownArtistIsTheUnknownArtistErrorAndNothingIsRemembered(t *testing.T) {
	mem := &liveMemory{}
	viewer, err := shellartist.New(&memory.ArtistCatalog{}, mem, memory.OwnedSongs{})
	if err != nil {
		t.Fatal(err)
	}

	_, err = viewer.View(t.Context(), artistcore.Request{Channel: channel(t)})

	if !errors.Is(err, artistcore.ErrUnknownArtist) || len(mem.remembered) != 0 {
		t.Errorf("View = %v, remembered %d; want the unknown artist error and nothing remembered", err, len(mem.remembered))
	}
}
