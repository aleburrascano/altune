package musicbrainz_test

import (
	"altune/api/search/internal/adapters/musicbrainz"
	"altune/api/search/internal/core/catalog"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

const dumpLatest = "20261216-002810"

func archive(t *testing.T, name string) []byte {
	t.Helper()
	text, err := os.ReadFile("testdata/" + name + ".tar.bz2.b64")
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(string(text), "\n", ""))
	if err != nil {
		t.Fatalf("decode fixture %s: %v", name, err)
	}
	return raw
}

type dumpServer struct {
	mu   sync.Mutex
	asks []string
}

func (s *dumpServer) asked() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.asks)
}

func dumpAt(t *testing.T, files map[string][]byte) (*musicbrainz.Dump, *dumpServer) {
	t.Helper()
	served := &dumpServer{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served.mu.Lock()
		served.asks = append(served.asks, r.URL.Path)
		served.mu.Unlock()
		body, ok := files[r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write(body)
	}))
	t.Cleanup(srv.Close)
	dump, err := musicbrainz.NewDump(srv.Client(), srv.URL+"/fullexport/")
	if err != nil {
		t.Fatalf("NewDump: %v", err)
	}
	return dump, served
}

func dumpFiles(t *testing.T, core, derived string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{"/fullexport/LATEST": []byte(dumpLatest + "\n")}
	if core != "" {
		files["/fullexport/"+dumpLatest+"/mbdump.tar.bz2"] = archive(t, core)
	}
	if derived != "" {
		files["/fullexport/"+dumpLatest+"/mbdump-derived.tar.bz2"] = archive(t, derived)
	}
	return files
}

type seenRow struct {
	table string
	row   catalog.Row
}

func value(row catalog.Row, column string) catalog.Value {
	v, _ := row.Value(column)
	return v
}

func TestNewDump_RefusesAMissingClientOrBase(t *testing.T) {
	_, noClient := musicbrainz.NewDump(nil, musicbrainz.DumpBase)
	_, noBase := musicbrainz.NewDump(&http.Client{}, "")

	if !errors.Is(noClient, musicbrainz.ErrDumpClientRequired) || !errors.Is(noBase, musicbrainz.ErrDumpBaseRequired) {
		t.Errorf("errors = %v, %v; want a client and a base required", noClient, noBase)
	}
}

func TestDump_StreamsEveryKeptTableOfTheLatestDumpAndGivesItsSequences(t *testing.T) {
	dump, served := dumpAt(t, dumpFiles(t, "dump_core", "dump_derived"))
	var seen []seenRow

	origin, err := dump.Stream(t.Context(), func(table string, row catalog.Row) error {
		seen = append(seen, seenRow{table, row})
		return nil
	})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}

	want := catalog.Origin{Schema: 31, Replication: 191282, SourceAt: time.Date(2026, 12, 16, 0, 28, 10, 123456000, time.UTC)}
	if origin.Schema != want.Schema || origin.Replication != want.Replication || !origin.SourceAt.Equal(want.SourceAt) {
		t.Errorf("origin = %+v, want %+v", origin, want)
	}
	if got := served.asked(); !slices.Equal(got, []string{"/fullexport/LATEST", "/fullexport/" + dumpLatest + "/mbdump.tar.bz2", "/fullexport/" + dumpLatest + "/mbdump-derived.tar.bz2"}) {
		t.Errorf("requests = %v, want LATEST, then the core and the derived archive of that dump", got)
	}
	var tables []string
	for _, s := range seen {
		if !slices.Contains(tables, s.table) {
			tables = append(tables, s.table)
		}
	}
	var kept []string
	for _, table := range catalog.Tables() {
		kept = append(kept, table.Name)
	}
	slices.Sort(tables)
	slices.Sort(kept)
	if !slices.Equal(tables, kept) {
		t.Errorf("tables visited = %v, want every kept table and none other: %v", tables, kept)
	}
}

func TestDump_EachRowIsReadByItsMusicBrainzColumnNameWithNullsAndEscapes(t *testing.T) {
	dump, _ := dumpAt(t, dumpFiles(t, "dump_core", "dump_derived"))
	var artists, metas []catalog.Row

	_, err := dump.Stream(t.Context(), func(table string, row catalog.Row) error {
		switch table {
		case "artist":
			artists = append(artists, row)
		case "release_group_meta":
			metas = append(metas, row)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Stream: %v", err)
	}

	if len(artists) != 2 {
		t.Fatalf("artists = %d rows, want 2", len(artists))
	}
	if value(artists[0], "id") != catalog.Text("7") || value(artists[0], "gid") != catalog.Text(storeSombrArtist) || value(artists[0], "name") != catalog.Text("sombr") ||
		value(artists[0], "area") != catalog.Text("222") || value(artists[0], "sort_name") != catalog.Text("sombr") || value(artists[0], "end_area") != catalog.Null {
		t.Errorf("artist 7 = id %v gid %v name %v area %v sort %v end_area %v; want sombr of area 222 with no end area",
			value(artists[0], "id"), value(artists[0], "gid"), value(artists[0], "name"), value(artists[0], "area"), value(artists[0], "sort_name"), value(artists[0], "end_area"))
	}
	if value(artists[1], "name") != catalog.Text("Tab\there\\and a slash") || value(artists[1], "area") != catalog.Null {
		t.Errorf("artist 8 = name %q area %v, want the escaped tab and backslash read and no area", value(artists[1], "name").Text, value(artists[1], "area"))
	}
	if _, ok := artists[0].Value("no_such_column"); ok {
		t.Error("a column MusicBrainz's artist table lacks was found")
	}
	if len(metas) != 1 || value(metas[0], "first_release_date_year") != catalog.Text("2025") || value(metas[0], "rating") != catalog.Null || value(metas[0], "rating_count") != catalog.Text("0") {
		t.Errorf("release group meta = %v, want first year 2025, no rating and a count of 0", metas)
	}
}

func TestDump_ALineWithTheWrongNumberOfColumnsStopsNamingItsTableAndLine(t *testing.T) {
	dump, _ := dumpAt(t, dumpFiles(t, "dump_core_bad_line", "dump_derived"))

	_, err := dump.Stream(t.Context(), func(string, catalog.Row) error { return nil })

	if !errors.Is(err, musicbrainz.ErrDumpBadLine) || !strings.Contains(err.Error(), "artist") || !strings.Contains(err.Error(), "line 1") {
		t.Errorf("err = %v, want a bad line of the artist table at line 1", err)
	}
}

func TestDump_ArchivesWithMissingOrDisagreeingSequencesAreIncomplete(t *testing.T) {
	for name, files := range map[string][2]string{
		"no replication sequence":   {"dump_core_no_sequence", "dump_derived"},
		"the derived dump is newer": {"dump_core", "dump_derived_other_sequence"},
	} {
		t.Run(name, func(t *testing.T) {
			dump, _ := dumpAt(t, dumpFiles(t, files[0], files[1]))

			_, err := dump.Stream(t.Context(), func(string, catalog.Row) error { return nil })

			if !errors.Is(err, musicbrainz.ErrDumpIncomplete) {
				t.Errorf("err = %v, want an incomplete dump", err)
			}
		})
	}
}

func TestDump_AnArchiveThatIsNotServedIsAnErrorNamingItsAddress(t *testing.T) {
	dump, _ := dumpAt(t, dumpFiles(t, "dump_core", ""))

	_, err := dump.Stream(t.Context(), func(string, catalog.Row) error { return nil })

	if err == nil || !strings.Contains(err.Error(), dumpLatest+"/mbdump-derived.tar.bz2") || !strings.Contains(err.Error(), "404") {
		t.Errorf("err = %v, want an error naming the derived archive's address and its 404", err)
	}
}

func TestDump_AVisitThatFailsStopsTheStreamWithItsError(t *testing.T) {
	dump, _ := dumpAt(t, dumpFiles(t, "dump_core", "dump_derived"))
	boom := errors.New("disk full")
	visits := 0

	_, err := dump.Stream(t.Context(), func(string, catalog.Row) error {
		visits++
		return boom
	})

	if !errors.Is(err, boom) || visits != 1 {
		t.Errorf("err = %v after %d visits, want the visit's error after the first row", err, visits)
	}
}
