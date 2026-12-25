package contracttest

import (
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"errors"
	"slices"
	"testing"
	"time"
)

type MirrorRig struct {
	Mirror ports.CatalogMirror
	Local  ports.LocalCatalog
	Rows   func(t *testing.T, table string) [][]catalog.Cell
}

const (
	mirrorDaftPunk = "056e4f3e-d505-4dad-8ec1-d04f521cbb56"
	mirrorDrake    = "9fff2f8a-21e6-47de-a2b8-7f449929d43f"
	mirrorChannel  = "https://www.youtube.com/channel/UC_kRDKYrUlrbtrSiyu5Tflg"
)

var (
	mirrorOrigin  = catalog.Origin{Schema: 31, Replication: 191282, SourceAt: time.Date(2026, 12, 16, 0, 28, 10, 0, time.UTC)}
	mirrorLaterAt = storeNow.Add(time.Hour)
	errDumpBroke  = errors.New("the dump stream broke")
)

func CatalogMirrorContract(t *testing.T, newRig func(t *testing.T) MirrorRig) {
	t.Helper()
	contracts := map[string]func(*testing.T, MirrorRig){
		"a mirror never loaded is not loaded and takes no packet":          contractMirrorNotLoaded,
		"a load keeps every row it is given and the dump's sequences":      contractMirrorLoad,
		"a load that fails leaves the mirror and its state as they were":   contractMirrorFailedLoad,
		"a second load replaces the first":                                 contractMirrorReload,
		"a load drops links to urls it lacks and tags that are not genres": contractMirrorPrune,
		"a packet applies its writes in order and moves the sequence":      contractMirrorApply,
		"the same packet applied twice gives one result":                   contractMirrorApplyTwice,
		"a packet of another schema applies nothing":                       contractMirrorOtherSchema,
		"a packet that skips one applies nothing":                          contractMirrorSkipped,
		"a delete of a url that left the kept hosts removes it":            contractMirrorURLLeaves,
		"a packet with a write the mirror cannot make applies none of it":  contractMirrorAtomic,
		"a mirror never loaded answers each local read not loaded":         contractMirrorLocalNotLoaded,
		"a packet keeps only the tags that are genres, as a load does":     contractMirrorPacketGenres,
		"a packet keeps no link to a url the mirror does not hold":         contractMirrorPacketLinks,
	}
	for name, contract := range contracts {
		t.Run(name, func(t *testing.T) { contract(t, newRig(t)) })
	}
}

func mirrorRows(t *testing.T) []catalog.KeptRow {
	t.Helper()
	return []catalog.KeptRow{
		cellsOf(t, "artist", 1, mirrorDaftPunk, "Daft Punk", nil),
		cellsOf(t, "artist", 2, mirrorDrake, "Drake", 7),
		cellsOf(t, "area", 7, "Canada"),
		cellsOf(t, "url", 10, mirrorChannel),
		cellsOf(t, "l_artist_url", 20, 1, 10),
	}
}

func mustLoad(t *testing.T, m ports.CatalogMirror, rows []catalog.KeptRow, origin catalog.Origin, now time.Time) {
	t.Helper()
	if err := m.Load(t.Context(), feedRows(rows, origin, nil), now); err != nil {
		t.Fatalf("Load: %v", err)
	}
}

func feedRows(rows []catalog.KeptRow, origin catalog.Origin, fail error) func(func(catalog.KeptRow) error) (catalog.Origin, error) {
	return func(put func(catalog.KeptRow) error) (catalog.Origin, error) {
		for _, r := range rows {
			if err := put(r); err != nil {
				return catalog.Origin{}, err
			}
		}
		if fail != nil {
			return catalog.Origin{}, fail
		}
		return origin, nil
	}
}

func mustState(t *testing.T, m ports.CatalogMirror) catalog.State {
	t.Helper()
	state, err := m.State(t.Context())
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	return state
}

func cellsOfRows(rows ...catalog.KeptRow) [][]catalog.Cell {
	out := make([][]catalog.Cell, len(rows))
	for i, r := range rows {
		out[i] = r.Cells
	}
	return out
}

func sameRows(got, want [][]catalog.Cell) bool {
	return slices.EqualFunc(got, want, slices.Equal[[]catalog.Cell])
}

func next(origin catalog.Origin) catalog.Origin {
	origin.Replication++
	origin.SourceAt = origin.SourceAt.Add(time.Hour)
	return origin
}

func contractMirrorNotLoaded(t *testing.T, r MirrorRig) {
	if state := mustState(t, r.Mirror); state.Loaded {
		t.Errorf("State = %+v, want not loaded", state)
	}
	err := r.Mirror.Apply(t.Context(), catalog.Applied{Origin: next(mirrorOrigin)}, storeNow)
	if !errors.Is(err, catalog.ErrNotLoaded) {
		t.Errorf("Apply = %v, want ErrNotLoaded", err)
	}
}

func contractMirrorLoad(t *testing.T, r MirrorRig) {
	rows := mirrorRows(t)
	mustLoad(t, r.Mirror, rows, mirrorOrigin, storeNow)

	state := mustState(t, r.Mirror)

	if !state.Loaded || state.Origin.Schema != 31 || state.Origin.Replication != 191282 || !state.Origin.SourceAt.Equal(mirrorOrigin.SourceAt) || !state.AppliedAt.Equal(storeNow) {
		t.Errorf("State = %+v, want loaded at schema 31, packet 191282 of 2026-12-16, at the load time", state)
	}
	if got := r.Rows(t, "artist"); !sameRows(got, cellsOfRows(rows[0], rows[1])) {
		t.Errorf("artists = %+v, want Daft Punk and Drake as given", got)
	}
	if got := r.Rows(t, "l_artist_url"); !sameRows(got, cellsOfRows(rows[4])) {
		t.Errorf("links = %+v, want the channel link", got)
	}
}

func contractMirrorFailedLoad(t *testing.T, r MirrorRig) {
	rows := mirrorRows(t)
	mustLoad(t, r.Mirror, rows, mirrorOrigin, storeNow)

	other := []catalog.KeptRow{cellsOf(t, "artist", 3, "f27ec8db-af05-4f36-916e-3d57f91ecf5e", "Coldplay", nil)}
	err := r.Mirror.Load(t.Context(), feedRows(other, next(mirrorOrigin), errDumpBroke), mirrorLaterAt)

	if !errors.Is(err, errDumpBroke) {
		t.Errorf("Load = %v, want the dump's error", err)
	}
	if got := r.Rows(t, "artist"); !sameRows(got, cellsOfRows(rows[0], rows[1])) {
		t.Errorf("artists = %+v, want the first load's two, untouched", got)
	}
	if state := mustState(t, r.Mirror); state.Origin != mirrorOrigin || !state.AppliedAt.Equal(storeNow) {
		t.Errorf("State = %+v, want the first load's state", state)
	}
}

func contractMirrorReload(t *testing.T, r MirrorRig) {
	mustLoad(t, r.Mirror, mirrorRows(t), mirrorOrigin, storeNow)
	coldplay := cellsOf(t, "artist", 3, "f27ec8db-af05-4f36-916e-3d57f91ecf5e", "Coldplay", nil)

	mustLoad(t, r.Mirror, []catalog.KeptRow{coldplay}, next(mirrorOrigin), mirrorLaterAt)

	if got := r.Rows(t, "artist"); !sameRows(got, cellsOfRows(coldplay)) {
		t.Errorf("artists = %+v, want only the second load's", got)
	}
	if got := r.Rows(t, "url"); len(got) != 0 {
		t.Errorf("urls = %+v, want none left from the first load", got)
	}
	if state := mustState(t, r.Mirror); state.Origin.Replication != 191283 || !state.AppliedAt.Equal(mirrorLaterAt) {
		t.Errorf("State = %+v, want the second load's packet and time", state)
	}
}

func contractMirrorPrune(t *testing.T, r MirrorRig) {
	kept := cellsOf(t, "l_artist_url", 20, 1, 10)
	rock := cellsOf(t, "tag", 30, "rock")
	artistRock := cellsOf(t, "artist_tag", 1, 30, 4)
	groupRock := cellsOf(t, "release_group_tag", 5, 30, 2)
	rows := []catalog.KeptRow{
		cellsOf(t, "l_artist_url", 21, 1, 11), kept,
		cellsOf(t, "artist_tag", 1, 31, 9), artistRock, cellsOf(t, "release_group_tag", 5, 31, 1), groupRock,
		cellsOf(t, "url", 10, mirrorChannel),
		rock, cellsOf(t, "tag", 31, "seen live"),
		cellsOf(t, "genre", 40, "rock"),
	}

	mustLoad(t, r.Mirror, rows, mirrorOrigin, storeNow)

	if got := r.Rows(t, "l_artist_url"); !sameRows(got, cellsOfRows(kept)) {
		t.Errorf("links = %+v, want only the link to a url the mirror holds", got)
	}
	if got := r.Rows(t, "tag"); !sameRows(got, cellsOfRows(rock)) {
		t.Errorf("tags = %+v, want only the genre rock", got)
	}
	if got, groups := r.Rows(t, "artist_tag"), r.Rows(t, "release_group_tag"); !sameRows(got, cellsOfRows(artistRock)) || !sameRows(groups, cellsOfRows(groupRock)) {
		t.Errorf("artist tags = %+v and group tags = %+v, want only the rock ones", got, groups)
	}
}

func contractMirrorLocalNotLoaded(t *testing.T, r MirrorRig) {
	_, channelErr := r.Local.ArtistOfChannel(t.Context(), "UC_kRDKYrUlrbtrSiyu5Tflg")
	_, namedErr := r.Local.ArtistsNamed(t.Context(), "Daft Punk")
	_, albumErr := r.Local.AlbumCandidates(t.Context(), store.Wanted{Key: store.Key{Kind: find.KindAlbum, YouTube: "MPREb_Va0lfSWvZTo"}, Title: "Discovery", Artist: "Daft Punk"})

	for name, err := range map[string]error{"ArtistOfChannel": channelErr, "ArtistsNamed": namedErr, "AlbumCandidates": albumErr} {
		if !errors.Is(err, catalog.ErrNotLoaded) {
			t.Errorf("%s = %v, want ErrNotLoaded before the first load, so no task reads an empty mirror as none", name, err)
		}
	}
}

func contractMirrorPacketGenres(t *testing.T, r MirrorRig) {
	mustLoad(t, r.Mirror, []catalog.KeptRow{cellsOf(t, "genre", 40, "rock")}, mirrorOrigin, storeNow)

	mustApply(t, r.Mirror, catalog.Applied{Origin: next(mirrorOrigin), Writes: []catalog.Write{
		upsert(t, "tag", 30, "rock"), upsert(t, "tag", 31, "seen live"),
		upsert(t, "artist_tag", 1, 30, 4), upsert(t, "artist_tag", 1, 31, 9),
		upsert(t, "release_group_tag", 5, 30, 2), upsert(t, "release_group_tag", 5, 31, 1),
	}}, mirrorLaterAt)

	if got := r.Rows(t, "tag"); !sameRows(got, cellsOfRows(cellsOf(t, "tag", 30, "rock"))) {
		t.Errorf("tags = %+v, want only the genre rock", got)
	}
	artists, groups := r.Rows(t, "artist_tag"), r.Rows(t, "release_group_tag")
	if !sameRows(artists, cellsOfRows(cellsOf(t, "artist_tag", 1, 30, 4))) || !sameRows(groups, cellsOfRows(cellsOf(t, "release_group_tag", 5, 30, 2))) {
		t.Errorf("artist tags = %+v and group tags = %+v, want only the rock ones", artists, groups)
	}
}

func contractMirrorPacketLinks(t *testing.T, r MirrorRig) {
	mustLoad(t, r.Mirror, mirrorRows(t), mirrorOrigin, storeNow)
	apple := "https://music.apple.com/us/artist/daft-punk/5468295"

	mustApply(t, r.Mirror, catalog.Applied{Origin: next(mirrorOrigin), Writes: []catalog.Write{
		upsert(t, "l_artist_url", 21, 2, 10),
		upsert(t, "l_artist_url", 22, 2, 99),
		upsert(t, "url", 11, apple), upsert(t, "l_artist_url", 23, 1, 11),
	}}, mirrorLaterAt)

	want := cellsOfRows(cellsOf(t, "l_artist_url", 20, 1, 10), cellsOf(t, "l_artist_url", 21, 2, 10), cellsOf(t, "l_artist_url", 23, 1, 11))
	if got := r.Rows(t, "l_artist_url"); !sameRows(got, want) {
		t.Errorf("links = %+v, want the links to urls 10 and 11 and none to url 99, which the mirror does not hold", got)
	}
}

func mustApply(t *testing.T, m ports.CatalogMirror, applied catalog.Applied, now time.Time) {
	t.Helper()
	if err := m.Apply(t.Context(), applied, now); err != nil {
		t.Fatalf("Apply: %v", err)
	}
}

func renameDrake(t *testing.T) catalog.Applied {
	t.Helper()
	return catalog.Applied{Origin: next(mirrorOrigin), Writes: []catalog.Write{
		remove(t, "artist", 2),
		upsert(t, "artist", 2, mirrorDrake, "Drizzy", 7),
		upsert(t, "artist", 1, mirrorDaftPunk, "Daft Punk", 7),
	}}
}

func contractMirrorApply(t *testing.T, r MirrorRig) {
	mustLoad(t, r.Mirror, mirrorRows(t), mirrorOrigin, storeNow)

	mustApply(t, r.Mirror, renameDrake(t), mirrorLaterAt)

	want := cellsOfRows(cellsOf(t, "artist", 1, mirrorDaftPunk, "Daft Punk", 7), cellsOf(t, "artist", 2, mirrorDrake, "Drizzy", 7))
	if got := r.Rows(t, "artist"); !sameRows(got, want) {
		t.Errorf("artists = %+v, want Drake deleted then written back as Drizzy, and Daft Punk replaced", got)
	}
	if state := mustState(t, r.Mirror); state.Origin != next(mirrorOrigin) || !state.AppliedAt.Equal(mirrorLaterAt) {
		t.Errorf("State = %+v, want packet 191283 applied at the apply time", state)
	}
}

func contractMirrorApplyTwice(t *testing.T, r MirrorRig) {
	mustLoad(t, r.Mirror, mirrorRows(t), mirrorOrigin, storeNow)
	mustApply(t, r.Mirror, renameDrake(t), mirrorLaterAt)
	before := r.Rows(t, "artist")

	mustApply(t, r.Mirror, renameDrake(t), mirrorLaterAt.Add(time.Hour))

	if got := r.Rows(t, "artist"); !sameRows(got, before) || len(got) != 2 {
		t.Errorf("artists = %+v, want the result of one apply", got)
	}
	if state := mustState(t, r.Mirror); state.Origin.Replication != 191283 || !state.AppliedAt.Equal(mirrorLaterAt) {
		t.Errorf("State = %+v, want packet 191283 as first applied", state)
	}
}

func checkNothingApplied(t *testing.T, r MirrorRig, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("Apply = %v, want %v", err, want)
	}
	if got := r.Rows(t, "artist"); !sameRows(got, cellsOfRows(mirrorRows(t)[0], mirrorRows(t)[1])) {
		t.Errorf("artists = %+v, want the loaded two, untouched", got)
	}
	if state := mustState(t, r.Mirror); state.Origin != mirrorOrigin || !state.AppliedAt.Equal(storeNow) {
		t.Errorf("State = %+v, want the load's state", state)
	}
}

func contractMirrorOtherSchema(t *testing.T, r MirrorRig) {
	mustLoad(t, r.Mirror, mirrorRows(t), mirrorOrigin, storeNow)
	applied := renameDrake(t)
	applied.Origin.Schema = 32

	checkNothingApplied(t, r, r.Mirror.Apply(t.Context(), applied, mirrorLaterAt), catalog.ErrSchemaChanged)
}

func contractMirrorSkipped(t *testing.T, r MirrorRig) {
	mustLoad(t, r.Mirror, mirrorRows(t), mirrorOrigin, storeNow)
	applied := renameDrake(t)
	applied.Origin = next(applied.Origin)

	checkNothingApplied(t, r, r.Mirror.Apply(t.Context(), applied, mirrorLaterAt), catalog.ErrOutOfOrder)
}

func contractMirrorURLLeaves(t *testing.T, r MirrorRig) {
	mustLoad(t, r.Mirror, mirrorRows(t), mirrorOrigin, storeNow)

	mustApply(t, r.Mirror, catalog.Applied{Origin: next(mirrorOrigin), Writes: []catalog.Write{remove(t, "url", 10)}}, mirrorLaterAt)

	if got := r.Rows(t, "url"); len(got) != 0 {
		t.Errorf("urls = %+v, want the channel url gone", got)
	}
}

func contractMirrorAtomic(t *testing.T, r MirrorRig) {
	mustLoad(t, r.Mirror, mirrorRows(t), mirrorOrigin, storeNow)
	applied := renameDrake(t)
	applied.Writes = append(applied.Writes, catalog.Write{Kind: catalog.WriteUpsert, Table: "recording", Row: catalog.KeptRow{Table: "recording", Cells: []catalog.Cell{{Kind: catalog.ColumnInt, Int: 1}}}})

	err := r.Mirror.Apply(t.Context(), applied, mirrorLaterAt)

	if err == nil {
		t.Error("Apply of a write to a table the mirror does not keep = nil, want an error")
	}
	checkNothingApplied(t, r, nil, nil)
}
