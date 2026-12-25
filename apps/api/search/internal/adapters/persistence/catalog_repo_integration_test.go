package persistence_test

import (
	"altune/api/search/internal/adapters/persistence"
	"altune/api/search/internal/contracttest"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/shared/dbtest"
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	mirrorNow    = time.Date(2026, time.December, 24, 9, 0, 0, 0, time.UTC)
	mirrorOrigin = catalog.Origin{Schema: 31, Replication: 191282, SourceAt: time.Date(2026, time.December, 16, 0, 28, 10, 0, time.UTC)}
)

func mirrorTableRows(t *testing.T, pool *pgxpool.Pool, table string) [][]catalog.Cell {
	t.Helper()
	kept, ok := catalog.TableNamed(table)
	if !ok {
		t.Fatalf("no kept table %s", table)
	}
	columns := make([]string, len(kept.Columns))
	for i, c := range kept.Columns {
		columns[i] = c.Name + "::text"
	}
	rows, err := pool.Query(t.Context(), "SELECT "+strings.Join(columns, ", ")+" FROM mb_"+table+" ORDER BY "+strings.Join(kept.Key, ", "))
	if err != nil {
		t.Fatalf("read mb_%s: %v", table, err)
	}
	defer rows.Close()
	var out [][]catalog.Cell
	for rows.Next() {
		texts := make([]*string, len(columns))
		targets := make([]any, len(columns))
		for i := range texts {
			targets[i] = &texts[i]
		}
		if err := rows.Scan(targets...); err != nil {
			t.Fatalf("scan mb_%s: %v", table, err)
		}
		out = append(out, cellsFromTexts(t, kept, texts))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read mb_%s: %v", table, err)
	}
	return out
}

func cellsFromTexts(t *testing.T, kept catalog.Table, texts []*string) []catalog.Cell {
	t.Helper()
	cells := make([]catalog.Cell, len(texts))
	for i, text := range texts {
		cell := catalog.Cell{Kind: kept.Columns[i].Kind}
		switch {
		case text == nil:
			cell.Null = true
		case cell.Kind == catalog.ColumnInt:
			n, err := strconv.ParseInt(*text, 10, 64)
			if err != nil {
				t.Fatalf("parse %s: %v", *text, err)
			}
			cell.Int = n
		default:
			cell.Text = *text
		}
		cells[i] = cell
	}
	return cells
}

func TestPostgresCatalogMirror_KeepsTheCatalogMirrorContract(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)

	contracttest.CatalogMirrorContract(t, func(t *testing.T) contracttest.MirrorRig {
		emptyStoreTables(t, pool)
		mirror := persistence.NewPostgresCatalogMirror(pool)
		return contracttest.MirrorRig{
			Mirror: mirror,
			Local:  mirror,
			Rows:   func(t *testing.T, table string) [][]catalog.Cell { return mirrorTableRows(t, pool, table) },
		}
	})
	emptyStoreTables(t, pool)
}

func row(table string, cells ...catalog.Cell) catalog.KeptRow {
	return catalog.KeptRow{Table: table, Cells: cells}
}

func n(v int64) catalog.Cell    { return catalog.Cell{Kind: catalog.ColumnInt, Int: v} }
func txt(v string) catalog.Cell { return catalog.Cell{Kind: catalog.ColumnText, Text: v} }
func gid(v string) catalog.Cell { return catalog.Cell{Kind: catalog.ColumnUUID, Text: v} }
func null(k catalog.ColumnKind) catalog.Cell {
	return catalog.Cell{Kind: k, Null: true}
}

const (
	daftPunk     = "056e4f3e-d505-4dad-8ec1-d04f521cbb56"
	drakeOne     = "9fff2f8a-21e6-47de-a2b8-7f449929d43f"
	drakeTwo     = "1a2b3c4d-21e6-47de-a2b8-7f449929d43f"
	pharrell     = "149f91ef-1287-46fd-9f26-4d3c4d5bdf4d"
	discovery    = "48117b82-8b52-3b0a-a2b2-8e6b0b1a4a1e"
	alive2007    = "3a5d1b5e-0b65-3b6c-9d79-9b3d5b0a3e2f"
	getLucky     = "a1b2c3d4-0b65-3b6c-9d79-9b3d5b0a3e2f"
	playingAtMy  = "b1b2c3d4-0b65-3b6c-9d79-9b3d5b0a3e2f"
	musique      = "c1b2c3d4-0b65-3b6c-9d79-9b3d5b0a3e2f"
	daftChannel  = "UC_kRDKYrUlrbtrSiyu5Tflg"
	drakeChannel = "UCByOQJjav0CUDwxCk-jVNRQ"
)

func localRows() []catalog.KeptRow {
	noArea := null(catalog.ColumnInt)
	return []catalog.KeptRow{
		row("artist", n(1), gid(daftPunk), txt("Daft Punk"), noArea),
		row("artist", n(2), gid(drakeOne), txt("Drake"), noArea),
		row("artist", n(3), gid(drakeTwo), txt("DRAKE"), noArea),
		row("artist", n(4), gid("2c3d4e5f-21e6-47de-a2b8-7f449929d43f"), txt("Drake Bell"), noArea),
		row("artist", n(5), gid(pharrell), txt("Pharrell Williams"), noArea),
		row("url", n(10), txt("https://www.youtube.com/channel/"+daftChannel)),
		row("url", n(11), txt("https://www.youtube.com/channel/"+drakeChannel)),
		row("url", n(12), txt("https://music.youtube.com/channel/"+drakeChannel)),
		row("l_artist_url", n(20), n(1), n(10)),
		row("l_artist_url", n(21), n(2), n(11)),
		row("l_artist_url", n(22), n(3), n(12)),
		row("artist_credit_name", n(100), n(0), n(1), txt("Daft Punk")),
		row("artist_credit_name", n(101), n(0), n(1), txt("Daft Punk")),
		row("artist_credit_name", n(101), n(1), n(5), txt("Pharrell Williams")),
		row("artist_credit_name", n(102), n(0), n(5), txt("Pharrell Williams")),
		row("artist_credit_name", n(102), n(1), n(1), txt("Daft Punk")),
		row("release_group_primary_type", n(1), txt("Album")),
		row("release_group_primary_type", n(2), txt("Single")),
		row("release_group_secondary_type", n(1), txt("Compilation")),
		row("release_group_secondary_type", n(6), txt("Live")),
		row("release_group", n(200), gid(discovery), txt("Discovery"), n(100), n(1)),
		row("release_group", n(201), gid(alive2007), txt("Alive 2007"), n(100), n(1)),
		row("release_group", n(202), gid(getLucky), txt("Get Lucky"), n(101), n(2)),
		row("release_group", n(203), gid(playingAtMy), txt("Daft Punk Is Playing"), n(102), n(2)),
		row("release_group", n(204), gid(musique), txt("Musique Vol. 1"), n(100), n(1)),
		row("release_group_secondary_type_join", n(201), n(6)),
		row("release_group_secondary_type_join", n(204), n(1)),
	}
}

func loadedMirror(t *testing.T, pool *pgxpool.Pool, rows []catalog.KeptRow) *persistence.PostgresCatalogMirror {
	t.Helper()
	emptyStoreTables(t, pool)
	mirror := persistence.NewPostgresCatalogMirror(pool)
	err := mirror.Load(t.Context(), func(put func(catalog.KeptRow) error) (catalog.Origin, error) {
		for _, r := range rows {
			if err := put(r); err != nil {
				return catalog.Origin{}, err
			}
		}
		return mirrorOrigin, nil
	}, mirrorNow)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return mirror
}

func TestPostgresCatalogMirror_AChannelNamedByOneArtistLinksIt(t *testing.T) {
	dbtest.RequireIntegration(t)
	mirror := loadedMirror(t, dbtest.Pool(t), localRows())

	channel, err := mirror.ArtistOfChannel(t.Context(), daftChannel)

	if err != nil || channel != store.ChannelOf(daftPunk) {
		t.Errorf("ArtistOfChannel = %+v, %v; want Daft Punk", channel, err)
	}
}

func TestPostgresCatalogMirror_AChannelNamedByTwoArtistsUnderItsTwoAddressesLinksNone(t *testing.T) {
	dbtest.RequireIntegration(t)
	mirror := loadedMirror(t, dbtest.Pool(t), localRows())

	channel, err := mirror.ArtistOfChannel(t.Context(), drakeChannel)

	if err != nil || channel != store.NoChannel {
		t.Errorf("ArtistOfChannel = %+v, %v; want no channel for a url two artists name", channel, err)
	}
}

func TestPostgresCatalogMirror_AChannelNoArtistNamesIsNoChannel(t *testing.T) {
	dbtest.RequireIntegration(t)
	mirror := loadedMirror(t, dbtest.Pool(t), localRows())

	channel, err := mirror.ArtistOfChannel(t.Context(), "UCyI0V6RmULLsRxegMTCmkWQ")

	if err != nil || channel != store.NoChannel {
		t.Errorf("ArtistOfChannel = %+v, %v; want no channel", channel, err)
	}
}

func byID(candidates []store.Candidate) []store.Candidate {
	out := slices.Clone(candidates)
	slices.SortFunc(out, func(a, b store.Candidate) int { return cmp.Compare(a.MusicBrainz, b.MusicBrainz) })
	return out
}

func TestPostgresCatalogMirror_TheArtistsNamedAreEveryArtistOfThatNameInAnyCase(t *testing.T) {
	dbtest.RequireIntegration(t)
	mirror := loadedMirror(t, dbtest.Pool(t), localRows())

	got, err := mirror.ArtistsNamed(t.Context(), "drake")

	want := byID([]store.Candidate{{MusicBrainz: drakeOne, Title: "Drake"}, {MusicBrainz: drakeTwo, Title: "DRAKE"}})
	if err != nil || !slices.Equal(byID(got), want) {
		t.Errorf("ArtistsNamed = %+v, %v; want both Drakes and not Drake Bell", got, err)
	}
}

func TestPostgresCatalogMirror_AnAlbumsCandidatesAreTheGroupsItsArtistLeadsWithTheirTypes(t *testing.T) {
	dbtest.RequireIntegration(t)
	mirror := loadedMirror(t, dbtest.Pool(t), localRows())
	wanted := store.Wanted{Key: store.Key{Kind: find.KindAlbum, YouTube: "MPREb_Va0lfSWvZTo"}, Title: "Discovery", Artist: "daft punk", Release: core.RecordTypeAlbum}

	got, err := mirror.AlbumCandidates(t.Context(), wanted)

	want := byID([]store.Candidate{
		{MusicBrainz: discovery, Title: "Discovery", Artist: "Daft Punk", Release: core.RecordTypeAlbum},
		{MusicBrainz: alive2007, Title: "Alive 2007", Artist: "Daft Punk", Release: core.RecordTypeAlbum},
		{MusicBrainz: getLucky, Title: "Get Lucky", Artist: "Daft Punk", Release: core.RecordTypeSingle},
		{MusicBrainz: musique, Title: "Musique Vol. 1", Artist: "Daft Punk", Release: core.RecordTypeCompilation},
	})
	if err != nil || !slices.Equal(byID(got), want) {
		t.Errorf("AlbumCandidates = %+v, %v; want the four groups Daft Punk leads, not the one Pharrell leads", got, err)
	}
}

func TestPostgresCatalogMirror_ALoadKilledHalfwayLeavesNoShadowThatStopsTheNextLoad(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	mirror := loadedMirror(t, pool, localRows())
	broken := mirror.Load(t.Context(), func(put func(catalog.KeptRow) error) (catalog.Origin, error) {
		if err := put(row("artist", n(9), gid(pharrell), txt("Half"), null(catalog.ColumnInt))); err != nil {
			return catalog.Origin{}, err
		}
		return catalog.Origin{}, errors.New("the dump stream broke")
	}, mirrorNow)
	if broken == nil {
		t.Fatal("a load whose dump broke returned no error")
	}

	again := loadedMirror(t, pool, localRows()[:1])

	var shadows int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM pg_tables WHERE schemaname = current_schema() AND tablename LIKE 'mb\_%\_load'`).Scan(&shadows); err != nil {
		t.Fatalf("count shadows: %v", err)
	}
	if got := mirrorTableRows(t, pool, "artist"); shadows != 0 || len(got) != 1 || again == nil {
		t.Errorf("after a broken load and a new one: %d shadow tables, artists %+v; want none and the new load's one artist", shadows, got)
	}
}

func shadowTables(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	var shadows int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM pg_tables WHERE schemaname = current_schema() AND tablename LIKE 'mb\_%\_load'`).Scan(&shadows); err != nil {
		t.Fatalf("count shadows: %v", err)
	}
	return shadows
}

func TestPostgresCatalogMirror_ALoadOfMoreRowsThanOneBatchKeepsEachRowOnce(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	const genres = 5003
	want := make([]catalog.KeptRow, genres)
	for i := range want {
		want[i] = row("genre", n(int64(i+1)), txt("genre "+strconv.Itoa(i+1)))
	}

	loadedMirror(t, pool, want)

	got := mirrorTableRows(t, pool, "genre")
	if len(got) != genres {
		t.Fatalf("mb_genre holds %d rows, want %d: the full batches and the last part each copied once", len(got), genres)
	}
	slices.SortFunc(got, func(a, b []catalog.Cell) int { return cmp.Compare(a[0].Int, b[0].Int) })
	for i, cells := range got {
		if !slices.Equal(cells, want[i].Cells) {
			t.Fatalf("mb_genre row %d = %+v, want %+v", i, cells, want[i].Cells)
		}
	}
}

func TestPostgresCatalogMirror_ALoadCancelledHalfwayDropsItsShadowTables(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	loadedMirror(t, pool, localRows())
	ctx, cancel := context.WithCancel(t.Context())

	err := persistence.NewPostgresCatalogMirror(pool).Load(ctx, func(put func(catalog.KeptRow) error) (catalog.Origin, error) {
		if err := put(row("artist", n(9), gid(pharrell), txt("Half"), null(catalog.ColumnInt))); err != nil {
			return catalog.Origin{}, err
		}
		cancel()
		return catalog.Origin{}, ctx.Err()
	}, mirrorNow)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Load = %v, want the cancel", err)
	}
	if shadows := shadowTables(t, pool); shadows != 0 {
		t.Errorf("after a cancelled load: %d shadow tables, want none left to fill the disk", shadows)
	}
}

func TestPostgresCatalogMirror_ASwapThatCannotLockTheLiveTablesSoonFailsAndKeepsTheLiveMirror(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	loadedMirror(t, pool, localRows())
	before := mirrorTableRows(t, pool, "artist")
	reader := dbtest.TxOn(t.Context(), t, pool)
	if _, err := reader.Exec(t.Context(), "LOCK TABLE mb_artist IN ACCESS SHARE MODE"); err != nil {
		t.Fatalf("lock mb_artist: %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()

	err := persistence.NewPostgresCatalogMirror(pool).Load(ctx, func(put func(catalog.KeptRow) error) (catalog.Origin, error) {
		return mirrorOrigin, put(row("artist", n(9), gid(pharrell), txt("Pharrell"), null(catalog.ColumnInt)))
	}, mirrorNow)

	if err == nil || ctx.Err() != nil {
		t.Errorf("Load = %v with the deadline %v, want the swap to give up on its lock timeout well before 20 s", err, ctx.Err())
	}
	if err := reader.Rollback(t.Context()); err != nil {
		t.Fatalf("release the reader: %v", err)
	}
	if got := mirrorTableRows(t, pool, "artist"); !slices.EqualFunc(got, before, slices.Equal[[]catalog.Cell]) || shadowTables(t, pool) != 0 {
		t.Errorf("artists = %+v with %d shadows, want the live mirror as it was and no shadow left", got, shadowTables(t, pool))
	}
}

func TestPostgresCatalogMirror_ASwappedMirrorKeepsItsIndexesAndRowSecurity(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	loadedMirror(t, pool, localRows())

	var indexes, unsecured int
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM pg_indexes WHERE schemaname = current_schema() AND indexname IN
		('mb_artist_name_idx', 'mb_artist_credit_name_lead_idx', 'mb_l_artist_url_entity0_idx', 'mb_release_group_artist_credit_idx')`).Scan(&indexes); err != nil {
		t.Fatalf("count indexes: %v", err)
	}
	if err := pool.QueryRow(t.Context(), `SELECT count(*) FROM pg_class c JOIN pg_namespace s ON s.oid = c.relnamespace
		WHERE s.nspname = current_schema() AND c.relkind = 'r' AND c.relname LIKE 'mb\_%' AND NOT c.relrowsecurity`).Scan(&unsecured); err != nil {
		t.Fatalf("count tables without row security: %v", err)
	}
	if indexes != 4 || unsecured != 0 {
		t.Errorf("after a load: %d of 4 named indexes, %d mirror tables without row security; want all 4 and none", indexes, unsecured)
	}
}

func sampleRow(kept catalog.Table) catalog.KeptRow {
	cells := make([]catalog.Cell, len(kept.Columns))
	for i, c := range kept.Columns {
		switch c.Kind {
		case catalog.ColumnInt:
			cells[i] = n(int64(i + 1))
		case catalog.ColumnUUID:
			cells[i] = gid(daftPunk)
		case catalog.ColumnText:
			cells[i] = txt("https://genius.com/artists/Daft-punk")
		}
	}
	return row(kept.Name, cells...)
}

func heldBy(sample catalog.KeptRow) []catalog.KeptRow {
	switch sample.Table {
	case "tag":
		return []catalog.KeptRow{row("genre", n(90), sample.Cells[1])}
	case "artist_tag", "release_group_tag":
		return []catalog.KeptRow{row("genre", n(90), txt("rock")), row("tag", sample.Cells[1], txt("rock"))}
	case "l_artist_url":
		return []catalog.KeptRow{row("url", sample.Cells[2], txt("https://genius.com/artists/Daft-punk"))}
	}
	return nil
}

func upserts(rows []catalog.KeptRow) []catalog.Write {
	out := make([]catalog.Write, 0, len(rows))
	for _, r := range rows {
		out = append(out, catalog.Write{Kind: catalog.WriteUpsert, Table: r.Table, Row: r})
	}
	return out
}

func deletes(rows []catalog.KeptRow) []catalog.Write {
	out := make([]catalog.Write, 0, len(rows))
	for _, r := range rows {
		out = append(out, catalog.Write{Kind: catalog.WriteDelete, Table: r.Table, Key: r.Cells[:1]})
	}
	return out
}

func TestPostgresCatalogMirror_EveryKeptTableTakesAnUpsertThenADeleteByItsKey(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	mirror := loadedMirror(t, pool, nil)
	origin := mirrorOrigin
	for _, kept := range catalog.Tables() {
		sample := sampleRow(kept)
		held := heldBy(sample)
		origin.Replication++
		upserted := catalog.Applied{Origin: origin, Writes: append(upserts(held), catalog.Write{Kind: catalog.WriteUpsert, Table: kept.Name, Row: sample})}
		if err := mirror.Apply(t.Context(), upserted, mirrorNow); err != nil {
			t.Fatalf("upsert into %s: %v", kept.Name, err)
		}
		if got := mirrorTableRows(t, pool, kept.Name); len(got) != 1 || !slices.Equal(got[0], sample.Cells) {
			t.Errorf("%s = %+v after an upsert, want the one sample row", kept.Name, got)
		}
		origin.Replication++
		deleted := catalog.Applied{Origin: origin, Writes: append([]catalog.Write{{Kind: catalog.WriteDelete, Table: kept.Name, Key: sample.Cells[:len(kept.Key)]}}, deletes(held)...)}
		if err := mirror.Apply(t.Context(), deleted, mirrorNow); err != nil {
			t.Fatalf("delete from %s: %v", kept.Name, err)
		}
		if got := mirrorTableRows(t, pool, kept.Name); len(got) != 0 {
			t.Errorf("%s = %+v after a delete by its key, want it empty", kept.Name, got)
		}
	}
}

func TestPostgresStoreFacts_AnAlbumWhoseGroupAPacketDeletesIsMissingAndLinksAgain(t *testing.T) {
	dbtest.RequireIntegration(t)
	pool := dbtest.Pool(t)
	mirror := loadedMirror(t, pool, localRows())
	facts := persistence.NewPostgresStoreFacts(pool)
	key := store.Key{Kind: find.KindAlbum, YouTube: "MPREb_Va0lfSWvZTo"}
	link, err := store.NewLink(store.OutcomeLinked, []core.MusicBrainzID{discovery})
	if err != nil {
		t.Fatalf("NewLink: %v", err)
	}
	if err := facts.SaveLink(t.Context(), key, link, mirrorNow); err != nil {
		t.Fatalf("SaveLink: %v", err)
	}
	merged := catalog.Applied{
		Origin: catalog.Origin{Schema: 31, Replication: 191283, SourceAt: mirrorOrigin.SourceAt.Add(time.Hour)},
		Writes: []catalog.Write{{Kind: catalog.WriteDelete, Table: "release_group", Key: []catalog.Cell{n(200)}}},
	}
	before, err := facts.Stored(t.Context(), key)
	if err != nil {
		t.Fatalf("Stored: %v", err)
	}
	if err := mirror.Apply(t.Context(), merged, mirrorNow); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	after, err := facts.Stored(t.Context(), key)

	if err != nil || before.Missing || !after.Missing {
		t.Errorf("Missing before = %v, after = %v (%v); want held before the packet and missing after it", before.Missing, after.Missing, err)
	}
}
