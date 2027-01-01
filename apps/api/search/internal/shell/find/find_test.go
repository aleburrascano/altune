package find_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	shellfind "altune/api/search/internal/shell/find"
	shellstore "altune/api/search/internal/shell/store"
	"altune/api/search/searchtest"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"context"
	"encoding/json"
	"errors"
	"testing"

	eventcore "altune/api/search/internal/core/event"
	findcore "altune/api/search/internal/core/find"

	"github.com/google/uuid"
)

func TestNew_RefusesAMissingCatalogOrMemory(t *testing.T) {
	deps := searchtest.FindDeps(t, memory.NewTracker(t), &memory.LiveCatalog{}, shellstore.NoMemory{}, &memory.FakeEventStore{})
	withoutCatalog, withoutMemory := deps, deps
	withoutCatalog.Catalog, withoutMemory.Memory = nil, nil
	_, noCatalog := shellfind.New(withoutCatalog)
	_, noMemory := shellfind.New(withoutMemory)

	if !errors.Is(noCatalog, shellfind.ErrCatalogRequired) || !errors.Is(noMemory, shellfind.ErrMemoryRequired) {
		t.Errorf("errors = %v, %v; want a catalog and a memory required", noCatalog, noMemory)
	}
}

type markingMemory struct {
	remembered int
}

func (m *markingMemory) Recall(_ context.Context, copies findcore.Copies) (findcore.Copies, error) {
	for i := range copies.Results {
		copies.Results[i].Year = 2025
	}
	return copies, nil
}

func (m *markingMemory) Remember(_ context.Context, slate findcore.Slate) (findcore.Slate, error) {
	if slate.Top != nil {
		m.remembered++
	}
	return slate, nil
}

func TestFind_TheStoreFillsTheCopiesBeforeRankingAndRemembersTheSlate(t *testing.T) {
	catalog := &memory.LiveCatalog{Items: []findcore.Item{{
		Kind: findcore.KindAlbum, Title: "I Barely Know Her", Artists: []string{"sombr"}, Release: core.RecordTypeAlbum,
		Source: core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "MPREb_Va0lfSWvZTo"},
	}}}
	mem := &markingMemory{}
	finder, err := shellfind.New(searchtest.FindDeps(t, memory.NewTracker(t), catalog, mem, &memory.FakeEventStore{}))
	if err != nil {
		t.Fatal(err)
	}
	query, err := findcore.NewQuery("i barely know her")
	if err != nil {
		t.Fatal(err)
	}

	slate, err := finder.Find(t.Context(), ids.SystemUserId(), query)

	if err != nil || slate.Top == nil || slate.Top.Year != 2025 || mem.remembered != 1 {
		t.Errorf("Find = %+v, %v, remembered %d; want the recalled year on the top result and the slate remembered once", slate, err, mem.remembered)
	}
}

var listener = ids.NewUserId(uuid.MustParse("bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"))

func queen() *memory.LiveCatalog {
	return &memory.LiveCatalog{Items: []findcore.Item{
		{Kind: findcore.KindTrack, Title: "Bohemian Rhapsody", Artists: []string{"Queen"}, Source: core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "fJ9rUzIMcZQ"}},
		{Kind: findcore.KindTrack, Title: "Bohemian Rhapsody", Artists: []string{"Panic! At The Disco"}, Source: core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "bVeIm2PCSaM"}},
		{Kind: findcore.KindArtist, Title: "Queen", Source: core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "UCiMhD4jzUqG-IgPzUmmytRQ"}},
		{Kind: findcore.KindAlbum, Title: "A Night at the Opera", Artists: []string{"Queen"}, Source: core.ProviderLink{Provider: core.ProviderYouTube, ExternalID: "MPREb_2Hk4VaxB5Vt"}},
	}}
}

func findAs(t *testing.T, user ids.UserId, catalog *memory.LiveCatalog, events *memory.FakeEventStore, text string) findcore.Slate {
	t.Helper()
	bg := memory.NewTracker(t)
	finder, err := shellfind.New(searchtest.FindDeps(t, bg, catalog, shellstore.NoMemory{}, events))
	if err != nil {
		t.Fatal(err)
	}
	query, err := findcore.NewQuery(text)
	if err != nil {
		t.Fatal(err)
	}
	slate, err := finder.Find(t.Context(), user, query)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	bg.Wait()
	return slate
}

func foundSongs(slate findcore.Slate) []findcore.Result {
	var songs []findcore.Result
	if slate.Top != nil && slate.Top.Kind == findcore.KindTrack {
		songs = append(songs, *slate.Top)
	}
	for _, section := range slate.Sections {
		if section.Kind == findcore.KindTrack {
			songs = append(songs, section.Results...)
		}
	}
	return songs
}

func TestFind_MarksTheSongsTheListenerSaved(t *testing.T) {
	listener := ids.NewUserId(ids.Real())
	saved := findcore.Owned{Track: ids.NewTrackId(), Status: music.AcquisitionReady}
	d := searchtest.FindDeps(t, memory.NewTracker(t), queen(), shellstore.NoMemory{}, &memory.FakeEventStore{})
	d.Owned = memory.OwnedSongs{Songs: map[ids.UserId]map[string]findcore.Owned{
		listener: {music.TrackIdentityKey("Bohemian Rhapsody", "Queen"): saved},
	}}
	finder, err := shellfind.New(d)
	if err != nil {
		t.Fatal(err)
	}
	query, err := findcore.NewQuery("bohemian rhapsody")
	if err != nil {
		t.Fatal(err)
	}

	slate, err := finder.Find(t.Context(), listener, query)
	if err != nil {
		t.Fatalf("Find: %v", err)
	}
	songs := foundSongs(slate)
	if len(songs) != 2 {
		t.Fatalf("found songs %+v, want the two Bohemian Rhapsody songs", songs)
	}
	for _, song := range songs {
		queens := song.Artists[0] == "Queen"
		if song.Owns != queens || (queens && song.Owned != saved) {
			t.Errorf("%s by %v = owns %v %+v, want only the Queen song marked with the saved track", song.Title, song.Artists, song.Owns, song.Owned)
		}
	}
}

func payloadValue(t *testing.T, event eventcore.InteractionEvent, key string) any {
	t.Helper()
	raw, ok := event.Payload[key]
	if !ok {
		return nil
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("payload %s = %s: %v", key, raw, err)
	}
	return value
}

func TestFind_ASearchRecordsOneSearchPerformedWithTheIDItReturns(t *testing.T) {
	events := &memory.FakeEventStore{}

	slate := findAs(t, listener, queen(), events, "Bohemian Rhapsody")

	stored := events.Snapshot()
	if slate.ID != eventcore.SearchID(searchtest.FindSearchID.String()) {
		t.Errorf("slate id = %q, want %s", slate.ID, searchtest.FindSearchID)
	}
	if len(stored) != 1 {
		t.Fatalf("stored %d events, want one search_performed", len(stored))
	}
	got := stored[0]
	if got.Type != eventcore.InteractionTypeSearchPerformed || got.SearchId != slate.ID || got.UserId != listener ||
		got.QueryNorm != "bohemian rhapsody" || !got.OccurredAt.Equal(searchtest.FindNow()) {
		t.Errorf("stored %+v, want the listener's search_performed for bohemian rhapsody under the returned id at the find time", got)
	}
	if count, zero := payloadValue(t, got, "result_count"), payloadValue(t, got, eventcore.PayloadKeyZeroResult); count != float64(2) || zero != false {
		t.Errorf("result_count %v, zero_result %v; want 2 (the top song and the other song with both words) and false", count, zero)
	}
}

func TestFind_ASearchThatFindsNothingIsRecordedAsZeroResult(t *testing.T) {
	events := &memory.FakeEventStore{}

	findAs(t, listener, &memory.LiveCatalog{}, events, "no such song anywhere")

	stored := events.Snapshot()
	if len(stored) != 1 {
		t.Fatalf("stored %d events, want one", len(stored))
	}
	if count, zero := payloadValue(t, stored[0], "result_count"), payloadValue(t, stored[0], eventcore.PayloadKeyZeroResult); count != float64(0) || zero != true {
		t.Errorf("result_count %v, zero_result %v; want 0 and true", count, zero)
	}
}

func TestFind_TheSystemUserRecordsNoSearch(t *testing.T) {
	events := &memory.FakeEventStore{}

	slate := findAs(t, ids.SystemUserId(), queen(), events, "Bohemian Rhapsody")

	if stored := events.Snapshot(); len(stored) != 0 {
		t.Errorf("stored %+v, want nothing for the system user", stored)
	}
	if slate.Top == nil {
		t.Errorf("slate = %+v, want the search answered", slate)
	}
}

func TestFind_AFailedRecordStillAnswersTheSearch(t *testing.T) {
	events := &memory.FakeEventStore{Err: errors.New("events store down")}

	slate := findAs(t, listener, queen(), events, "Bohemian Rhapsody")

	if slate.Top == nil || slate.ID == "" {
		t.Errorf("slate = %+v, want the answer and its id though the record failed", slate)
	}
}

func TestNew_RefusesAMissingEventStoreLauncherIDsClockOrLogger(t *testing.T) {
	base := searchtest.FindDeps(t, memory.NewTracker(t), queen(), shellstore.NoMemory{}, &memory.FakeEventStore{})
	for _, tc := range []struct {
		name  string
		strip func(*shellfind.Deps)
		want  error
	}{
		{"events", func(d *shellfind.Deps) { d.Events = nil }, shellfind.ErrEventsRequired},
		{"owned", func(d *shellfind.Deps) { d.Owned = nil }, shellfind.ErrOwnedRequired},
		{"launcher", func(d *shellfind.Deps) { d.Launcher = nil }, shellfind.ErrLauncherRequired},
		{"ids", func(d *shellfind.Deps) { d.IDs = nil }, shellfind.ErrIDsRequired},
		{"clock", func(d *shellfind.Deps) { d.Now = nil }, shellfind.ErrClockRequired},
		{"logger", func(d *shellfind.Deps) { d.Logger = nil }, shellfind.ErrLoggerRequired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := base
			tc.strip(&d)
			if _, err := shellfind.New(d); !errors.Is(err, tc.want) {
				t.Errorf("New = %v, want %v", err, tc.want)
			}
		})
	}
}
