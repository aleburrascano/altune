package catalog_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core/catalog"
	shellcatalog "altune/api/search/internal/shell/catalog"
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"time"
)

const daftPunk = "056e4f3e-d505-4dad-8ec1-d04f521cbb56"

var (
	loadStart = time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	dumpedAt  = time.Date(2026, 12, 16, 0, 28, 10, 0, time.UTC)
	origin    = catalog.Origin{Schema: 31, Replication: 191282, SourceAt: dumpedAt}
)

type logged struct {
	level slog.Level
	msg   string
	attrs map[string]slog.Value
}

type logBook struct {
	mu      sync.Mutex
	records []logged
}

func (b *logBook) Enabled(context.Context, slog.Level) bool { return true }

func (b *logBook) Handle(_ context.Context, r slog.Record) error {
	attrs := map[string]slog.Value{}
	r.Attrs(func(a slog.Attr) bool {
		attrs[a.Key] = a.Value
		return true
	})
	b.mu.Lock()
	defer b.mu.Unlock()
	b.records = append(b.records, logged{level: r.Level, msg: r.Message, attrs: attrs})
	return nil
}

func (b *logBook) WithAttrs([]slog.Attr) slog.Handler { return b }

func (b *logBook) WithGroup(string) slog.Handler { return b }

func (b *logBook) named(msg string) []logged {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []logged
	for _, r := range b.records {
		if r.msg == msg {
			out = append(out, r)
		}
	}
	return out
}

func artistRow(id, gid, name string) memory.DumpedRow {
	return memory.DumpedRow{Table: "artist", Row: catalog.Fields{
		"id": catalog.Text(id), "gid": catalog.Text(gid), "name": catalog.Text(name), "sort_name": catalog.Text(name), "area": catalog.Null,
	}}
}

func urlRow(id, url string) memory.DumpedRow {
	return memory.DumpedRow{Table: "url", Row: catalog.Fields{"id": catalog.Text(id), "gid": catalog.Text(daftPunk), "url": catalog.Text(url)}}
}

func sampleDump() *memory.CatalogDump {
	return &memory.CatalogDump{Origin: origin, Rows: []memory.DumpedRow{
		artistRow("1", daftPunk, "Daft Punk"),
		{Table: "recording", Row: catalog.Fields{"id": catalog.Text("5"), "name": catalog.Text("One More Time")}},
		urlRow("9", "https://www.youtube.com/channel/UCxT2xdKl8a8KOCUb7DqJO1Q"),
		urlRow("10", "https://www.discogs.com/artist/1289"),
		urlRow("11", "https://music.apple.com/us/artist/daft-punk/5468295"),
	}}
}

func newLoader(t *testing.T, dump *memory.CatalogDump, mirror *memory.CatalogMirror, book *logBook) *shellcatalog.Loader {
	t.Helper()
	loader, err := shellcatalog.NewLoader(shellcatalog.LoaderDeps{Dump: dump, Mirror: mirror, Now: func() time.Time { return loadStart }, Logger: slog.New(book)})
	if err != nil {
		t.Fatalf("NewLoader: %v", err)
	}
	return loader
}

func state(t *testing.T, mirror *memory.CatalogMirror) catalog.State {
	t.Helper()
	got, err := mirror.State(t.Context())
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	return got
}

func ids(rows [][]catalog.Cell) []int64 {
	out := make([]int64, 0, len(rows))
	for _, r := range rows {
		out = append(out, r[0].Int)
	}
	slices.Sort(out)
	return out
}

func TestNewLoader_RefusesEachMissingCollaborator(t *testing.T) {
	full := shellcatalog.LoaderDeps{Dump: sampleDump(), Mirror: memory.NewCatalogMirror(), Now: func() time.Time { return loadStart }, Logger: slog.New(&logBook{})}
	cases := map[error]func(*shellcatalog.LoaderDeps){
		shellcatalog.ErrDumpRequired:   func(d *shellcatalog.LoaderDeps) { d.Dump = nil },
		shellcatalog.ErrMirrorRequired: func(d *shellcatalog.LoaderDeps) { d.Mirror = nil },
		shellcatalog.ErrClockRequired:  func(d *shellcatalog.LoaderDeps) { d.Now = nil },
		shellcatalog.ErrLoggerRequired: func(d *shellcatalog.LoaderDeps) { d.Logger = nil },
	}
	for want, drop := range cases {
		deps := full
		drop(&deps)
		if _, err := shellcatalog.NewLoader(deps); !errors.Is(err, want) {
			t.Errorf("NewLoader error = %v, want %v", err, want)
		}
	}
}

func TestLoader_LoadsTheKeptRowsOfTheDumpWithItsSequencesAndSkipsTheRest(t *testing.T) {
	mirror := memory.NewCatalogMirror()

	err := newLoader(t, sampleDump(), mirror, &logBook{}).Load(t.Context())

	got := state(t, mirror)
	if err != nil || !got.Loaded || got.Origin != origin || !got.AppliedAt.Equal(loadStart) {
		t.Errorf("Load = %v, state = %+v; want loaded at the dump's sequences", err, got)
	}
	if artists, urls := ids(mirror.Rows("artist")), ids(mirror.Rows("url")); !slices.Equal(artists, []int64{1}) || !slices.Equal(urls, []int64{9, 11}) {
		t.Errorf("artists = %v, urls = %v; want artist 1 and the channel and Apple urls only", artists, urls)
	}
	if recordings := mirror.Rows("recording"); len(recordings) != 0 {
		t.Errorf("recordings = %v, want none kept", recordings)
	}
}

func TestLoader_ADumpThatFailsHalfwayLeavesTheLiveMirrorAsItWas(t *testing.T) {
	mirror := memory.NewCatalogMirror()
	if err := newLoader(t, sampleDump(), mirror, &logBook{}).Load(t.Context()); err != nil {
		t.Fatal(err)
	}
	broken := &memory.CatalogDump{
		Origin: catalog.Origin{Schema: 31, Replication: 191400, SourceAt: dumpedAt.Add(96 * time.Hour)},
		Rows:   []memory.DumpedRow{artistRow("2", "f2e2c6c6-fb0b-4a95-9b6f-2f5c4f0e1a11", "Justice")},
		Err:    errors.New("unexpected EOF"),
	}

	err := newLoader(t, broken, mirror, &logBook{}).Load(t.Context())

	if err == nil {
		t.Fatal("Load of a broken dump returned no error")
	}
	if got := state(t, mirror); got.Origin != origin || !slices.Equal(ids(mirror.Rows("artist")), []int64{1}) {
		t.Errorf("state = %+v, artists = %v; want the first load untouched", got, ids(mirror.Rows("artist")))
	}
}

func TestLoader_AKeptRowThatLacksAKeptColumnStopsTheLoad(t *testing.T) {
	mirror := memory.NewCatalogMirror()
	dump := &memory.CatalogDump{Origin: origin, Rows: []memory.DumpedRow{{Table: "artist", Row: catalog.Fields{"id": catalog.Text("1"), "name": catalog.Text("Daft Punk")}}}}

	err := newLoader(t, dump, mirror, &logBook{}).Load(t.Context())

	if !errors.Is(err, catalog.ErrMissingColumn) || state(t, mirror).Loaded {
		t.Errorf("Load = %v, loaded = %v; want ErrMissingColumn and nothing loaded", err, state(t, mirror).Loaded)
	}
}

func TestLoader_LogsTheRowsKeptPerTableAndTheURLsOfEachKind(t *testing.T) {
	book := &logBook{}

	if err := newLoader(t, sampleDump(), memory.NewCatalogMirror(), book).Load(t.Context()); err != nil {
		t.Fatal(err)
	}

	done := book.named("search.catalog.loaded")
	if len(done) != 1 {
		t.Fatalf("loaded logs = %d, want one", len(done))
	}
	attrs := done[0].attrs
	for key, want := range map[string]int64{"artist": 1, "url": 2, "youtube_channel": 1, "apple_artist": 1, "genius_artist": 0, "wikidata_item": 0, "skipped_urls": 1, "replication": 191282} {
		if got, ok := attrs[key]; !ok || got.Int64() != want {
			t.Errorf("logged %s = %v, want %d", key, got, want)
		}
	}
}
