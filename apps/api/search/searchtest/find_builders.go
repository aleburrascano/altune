package searchtest

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/background"
	"altune/api/shared/errtest"
	"altune/api/shared/ids"
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	findcore "altune/api/search/internal/core/find"
	shellfind "altune/api/search/internal/shell/find"
)

var FindSearchID = uuid.MustParse("5ea2c41d-0000-4000-8000-000000000001")

func FindNow() time.Time { return time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC) }

type FoundTrack struct {
	Title       string
	Artists     []string
	YouTube     string
	MusicBrainz string
	ISRCs       []string
	Credits     []FoundCredit
}

type FoundCredit struct {
	Name        string
	MusicBrainz string
}

type linkedMemory struct {
	found map[core.ProviderExternalID]FoundTrack
}

func (m linkedMemory) Recall(_ context.Context, copies findcore.Copies) (findcore.Copies, error) {
	for i, result := range copies.Results {
		if len(result.Sources) == 0 {
			continue
		}
		song, ok := m.found[result.Sources[0].ExternalID]
		if !ok {
			continue
		}
		copies.Results[i].MusicBrainz, copies.Results[i].ISRCs = core.MusicBrainzID(song.MusicBrainz), song.ISRCs
		for _, c := range song.Credits {
			copies.Results[i].Credits = append(copies.Results[i].Credits, findcore.Credit{Name: c.Name, MusicBrainz: core.MusicBrainzID(c.MusicBrainz)})
		}
	}
	return copies, nil
}

func (m linkedMemory) Remember(_ context.Context, slate findcore.Slate) (findcore.Slate, error) {
	return slate, nil
}

type countedCatalog struct {
	catalog *memory.LiveCatalog
	asked   *atomic.Int32
}

func (c countedCatalog) Search(ctx context.Context, query findcore.Query) (findcore.Answer, error) {
	c.asked.Add(1)
	return errtest.SurfaceValue(c.catalog.Search(ctx, query))
}

func NewTracks(t memory.TB, songs ...FoundTrack) *shellfind.Tracks {
	t.Helper()
	tracks, _ := NewCountedTracks(t, songs...)
	return tracks
}

func NewCountedTracks(t memory.TB, songs ...FoundTrack) (*shellfind.Tracks, func() int) {
	t.Helper()
	catalog := &memory.LiveCatalog{}
	linked := linkedMemory{found: map[core.ProviderExternalID]FoundTrack{}}
	for _, song := range songs {
		id := core.ProviderExternalID(song.YouTube)
		catalog.Items = append(catalog.Items, findcore.Item{
			Kind: findcore.KindTrack, Title: song.Title, Artists: song.Artists,
			Source: core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: id},
		})
		linked.found[id] = song
	}
	asked := &atomic.Int32{}
	return tracksOver(t, countedCatalog{catalog: catalog, asked: asked}, linked), func() int { return int(asked.Load()) }
}

func NewFailingTracks(t memory.TB, err error) *shellfind.Tracks {
	t.Helper()
	return tracksOver(t, &memory.LiveCatalog{Err: err}, linkedMemory{})
}

func tracksOver(t memory.TB, catalog ports.LiveCatalog, mem shellfind.Memory) *shellfind.Tracks {
	t.Helper()
	finder, err := shellfind.New(FindDeps(t, memory.NewTracker(t), catalog, mem, &memory.FakeEventStore{}))
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	tracks, err := shellfind.NewTracks(finder)
	if err != nil {
		t.Fatalf("find tracks: %v", err)
	}
	return tracks
}

func NewRecordingFind(t memory.TB, bg *background.Tracker, events ports.EventStore) func(ctx context.Context, user ids.UserId, text string) error {
	t.Helper()
	finder, err := shellfind.New(FindDeps(t, bg, &memory.LiveCatalog{}, linkedMemory{}, events))
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	return func(ctx context.Context, user ids.UserId, text string) error {
		query, err := findcore.NewQuery(text)
		if err != nil {
			return fmt.Errorf("find query: %w", err)
		}
		_, err = finder.Find(ctx, user, query)
		return errtest.Surface(err)
	}
}

func FindDeps(t memory.TB, bg *background.Tracker, catalog ports.LiveCatalog, mem shellfind.Memory, events ports.EventStore) shellfind.Deps {
	t.Helper()
	return shellfind.Deps{
		Catalog: catalog, Memory: mem, Events: events, Owned: memory.OwnedSongs{}, Launcher: bg,
		IDs: ids.Source(func() uuid.UUID { return FindSearchID }), Now: FindNow,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}
