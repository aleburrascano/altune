package memory

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/core/store"
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const mirrorCandidateCap = 2000

type mirrorTables map[string]map[string][]catalog.Cell

type CatalogMirror struct {
	mu     sync.Mutex
	tables mirrorTables
	state  catalog.State
	Err    error
}

func NewCatalogMirror() *CatalogMirror {
	return &CatalogMirror{tables: mirrorTables{}}
}

func keyText(cells []catalog.Cell) string {
	parts := make([]string, len(cells))
	for i, c := range cells {
		switch {
		case c.Null:
			parts[i] = "\x00"
		case c.Kind == catalog.ColumnInt:
			parts[i] = strconv.FormatInt(c.Int, 10)
		default:
			parts[i] = c.Text
		}
	}
	return strings.Join(parts, "\x1f")
}

func checkedTable(name string, cells int) (catalog.Table, error) {
	table, ok := catalog.TableNamed(name)
	if !ok {
		return catalog.Table{}, fmt.Errorf("memory catalog mirror: %s is no kept table", name)
	}
	if cells != len(table.Columns) {
		return catalog.Table{}, fmt.Errorf("memory catalog mirror: a row of %s has %d cells for %d columns", name, cells, len(table.Columns))
	}
	return table, nil
}

func (t mirrorTables) put(row catalog.KeptRow) error {
	table, err := checkedTable(row.Table, len(row.Cells))
	if err != nil {
		return err
	}
	if t[row.Table] == nil {
		t[row.Table] = map[string][]catalog.Cell{}
	}
	t[row.Table][keyText(row.Cells[:len(table.Key)])] = slices.Clone(row.Cells)
	return nil
}

func (t mirrorTables) remove(name string, key []catalog.Cell) error {
	table, ok := catalog.TableNamed(name)
	if !ok {
		return fmt.Errorf("memory catalog mirror: %s is no kept table", name)
	}
	if len(key) != len(table.Key) {
		return fmt.Errorf("memory catalog mirror: a key of %s has %d cells for %d key columns", name, len(key), len(table.Key))
	}
	delete(t[name], keyText(key))
	return nil
}

func (t mirrorTables) clone() mirrorTables {
	out := mirrorTables{}
	for name, rows := range t {
		out[name] = maps.Clone(rows)
	}
	return out
}

func (t mirrorTables) prune() {
	urls := t["url"]
	maps.DeleteFunc(t["l_artist_url"], func(_ string, link []catalog.Cell) bool {
		_, ok := urls[keyText(link[2:3])]
		return !ok
	})
	genres := map[string]bool{}
	for _, g := range t["genre"] {
		genres[g[1].Text] = true
	}
	maps.DeleteFunc(t["tag"], func(_ string, tag []catalog.Cell) bool { return !genres[tag[1].Text] })
	tags := t["tag"]
	for _, name := range []string{"artist_tag", "release_group_tag"} {
		maps.DeleteFunc(t[name], func(_ string, row []catalog.Cell) bool {
			_, ok := tags[keyText(row[1:2])]
			return !ok
		})
	}
}

func (m *CatalogMirror) Load(ctx context.Context, fill func(put func(catalog.KeptRow) error) (catalog.Origin, error), now time.Time) error {
	if err := m.refusal(ctx); err != nil {
		return err
	}
	shadow := mirrorTables{}
	origin, err := fill(shadow.put)
	if err != nil {
		return fmt.Errorf("memory catalog mirror: fill the load: %w", err)
	}
	shadow.prune()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.tables = shadow
	m.state = catalog.State{Loaded: true, Origin: origin, AppliedAt: now}
	return nil
}

func (m *CatalogMirror) Apply(ctx context.Context, applied catalog.Applied, now time.Time) error {
	if err := m.refusal(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	switch {
	case !m.state.Loaded:
		return catalog.ErrNotLoaded
	case applied.Origin.Replication == m.state.Origin.Replication:
		return nil
	case applied.Origin.Schema != m.state.Origin.Schema:
		return fmt.Errorf("%w: packet %d, mirror %d", catalog.ErrSchemaChanged, applied.Origin.Schema, m.state.Origin.Schema)
	case applied.Origin.Replication != m.state.Origin.Replication+1:
		return fmt.Errorf("%w: packet %d after %d", catalog.ErrOutOfOrder, applied.Origin.Replication, m.state.Origin.Replication)
	}
	next := m.tables.clone()
	for _, w := range applied.Writes {
		if err := applyWrite(next, w); err != nil {
			return err
		}
	}
	m.tables = next
	m.state = catalog.State{Loaded: true, Origin: applied.Origin, AppliedAt: now}
	return nil
}

func applyWrite(t mirrorTables, w catalog.Write) error {
	switch w.Kind {
	case catalog.WriteDelete:
		return t.remove(w.Table, w.Key)
	case catalog.WriteUpsert:
		if w.Row.Table != w.Table {
			return fmt.Errorf("memory catalog mirror: a write to %s carries a row of %s", w.Table, w.Row.Table)
		}
		if !t.admits(w.Row) {
			return nil
		}
		return t.put(w.Row)
	}
	return fmt.Errorf("memory catalog mirror: a write to %s of no kind", w.Table)
}

func (t mirrorTables) admits(row catalog.KeptRow) bool {
	switch row.Table {
	case "tag":
		return len(row.Cells) > 1 && slices.ContainsFunc(slices.Collect(maps.Values(t["genre"])), func(g []catalog.Cell) bool { return g[1].Text == row.Cells[1].Text })
	case "artist_tag", "release_group_tag":
		return len(row.Cells) > 1 && t.holds("tag", row.Cells[1:2])
	case "l_artist_url":
		return len(row.Cells) > 2 && t.holds("url", row.Cells[2:3])
	}
	return true
}

func (t mirrorTables) holds(table string, key []catalog.Cell) bool {
	_, ok := t[table][keyText(key)]
	return ok
}

func (m *CatalogMirror) State(ctx context.Context) (catalog.State, error) {
	if err := m.refusal(ctx); err != nil {
		return catalog.State{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state, nil
}

func compareCells(a, b []catalog.Cell) int {
	for i := range min(len(a), len(b)) {
		x, y := a[i], b[i]
		if c := cmp.Or(compareNull(x.Null, y.Null), cmp.Compare(x.Int, y.Int), cmp.Compare(x.Text, y.Text)); c != 0 {
			return c
		}
	}
	return cmp.Compare(len(a), len(b))
}

func compareNull(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	}
	return -1
}

func (m *CatalogMirror) Rows(table string) [][]catalog.Cell {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sortedRows(table)
}

func (m *CatalogMirror) sortedRows(table string) [][]catalog.Cell {
	rows := slices.Collect(maps.Values(m.tables[table]))
	slices.SortFunc(rows, compareCells)
	out := make([][]catalog.Cell, len(rows))
	for i, r := range rows {
		out[i] = slices.Clone(r)
	}
	return out
}

func (m *CatalogMirror) ArtistOfChannel(ctx context.Context, channel core.ProviderExternalID) (store.Channel, error) {
	if err := m.refusal(ctx); err != nil {
		return store.NoChannel, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.state.Loaded {
		return store.NoChannel, catalog.ErrNotLoaded
	}
	addresses := catalog.ChannelURLs(channel)
	urls := map[int64]bool{}
	for _, u := range m.tables["url"] {
		if catalog.KindOfURL(u[1].Text) == catalog.URLYouTubeChannel && slices.Contains(addresses, u[1].Text) {
			urls[u[0].Int] = true
		}
	}
	artists := map[int64]bool{}
	for _, link := range m.tables["l_artist_url"] {
		if urls[link[2].Int] {
			artists[link[1].Int] = true
		}
	}
	var found []core.MusicBrainzID
	for id := range artists {
		if a, ok := m.tables["artist"][strconv.FormatInt(id, 10)]; ok {
			found = append(found, core.MusicBrainzID(a[1].Text))
		}
	}
	if len(found) != 1 {
		return store.NoChannel, nil
	}
	return store.ChannelOf(found[0]), nil
}

func (m *CatalogMirror) ArtistsNamed(ctx context.Context, name string) ([]store.Candidate, error) {
	if err := m.refusal(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.state.Loaded {
		return nil, catalog.ErrNotLoaded
	}
	var out []store.Candidate
	for _, a := range m.sortedRows("artist") {
		if strings.EqualFold(a[2].Text, name) && len(out) < mirrorCandidateCap {
			out = append(out, store.Candidate{MusicBrainz: core.MusicBrainzID(a[1].Text), Title: a[2].Text})
		}
	}
	return out, nil
}

func (m *CatalogMirror) AlbumCandidates(ctx context.Context, wanted store.Wanted) ([]store.Candidate, error) {
	if err := m.refusal(ctx); err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.state.Loaded {
		return nil, catalog.ErrNotLoaded
	}
	leads := map[int64]string{}
	for _, c := range m.tables["artist_credit_name"] {
		if c[1].Int == 0 && strings.EqualFold(c[3].Text, wanted.Artist) {
			leads[c[0].Int] = c[3].Text
		}
	}
	var out []store.Candidate
	for _, g := range m.sortedRows("release_group") {
		lead, ok := leads[g[3].Int]
		if !ok || len(out) >= mirrorCandidateCap {
			continue
		}
		out = append(out, store.Candidate{MusicBrainz: core.MusicBrainzID(g[1].Text), Title: g[2].Text, Artist: lead, Release: m.releaseOf(g)})
	}
	return out, nil
}

func (m *CatalogMirror) releaseOf(group []catalog.Cell) core.RecordType {
	var primary string
	if p, ok := m.tables["release_group_primary_type"][keyText(group[4:5])]; ok {
		primary = p[1].Text
	}
	return catalog.ReleaseTypeOf(primary, m.secondaryOf(group[0].Int))
}

func (m *CatalogMirror) secondaryOf(group int64) []string {
	var names []string
	for _, j := range m.tables["release_group_secondary_type_join"] {
		if j[0].Int != group {
			continue
		}
		if s, ok := m.tables["release_group_secondary_type"][strconv.FormatInt(j[1].Int, 10)]; ok {
			names = append(names, s[1].Text)
		}
	}
	return names
}

func (m *CatalogMirror) refusal(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("memory catalog mirror: %w", err)
	}
	return m.Err
}
