package contracttest

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"context"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"
)

const (
	seedSchema      catalog.Sequence = 31
	seedReplication catalog.Sequence = 191282

	primaryAlbum      int64 = 1
	primarySingle     int64 = 2
	primaryEP         int64 = 3
	secondaryCompiled int64 = 1
	secondaryLive     int64 = 6
)

var seedSourceAt = time.Date(2026, 12, 16, 0, 28, 10, 0, time.UTC)

type MirrorSeeded struct {
	ports.StoreFacts
	mirror ports.CatalogMirror
	t      *testing.T
	next   catalog.Sequence
	ids    map[string]int64
	links  map[int64][]int64
}

func (s *MirrorSeeded) DropReleaseGroup(id core.MusicBrainzID) error {
	return s.apply(s.t.Context(), []catalog.Write{remove(s.t, "release_group", s.idOf("release group", string(id)))})
}

func (s *MirrorSeeded) DropGenre(name string) error {
	return s.apply(s.t.Context(), []catalog.Write{remove(s.t, "genre", s.idOf("genre", name))})
}

func NewMirrorSeeded(t *testing.T, facts ports.StoreFacts, mirror ports.CatalogMirror) *MirrorSeeded {
	t.Helper()
	s := &MirrorSeeded{StoreFacts: facts, mirror: mirror, t: t, next: seedReplication, ids: map[string]int64{}, links: map[int64][]int64{}}
	types := []catalog.KeptRow{
		cellsOf(t, "release_group_primary_type", primaryAlbum, "Album"),
		cellsOf(t, "release_group_primary_type", primarySingle, "Single"),
		cellsOf(t, "release_group_primary_type", primaryEP, "EP"),
		cellsOf(t, "release_group_secondary_type", secondaryCompiled, "Compilation"),
		cellsOf(t, "release_group_secondary_type", secondaryLive, "Live"),
	}
	origin := catalog.Origin{Schema: seedSchema, Replication: seedReplication, SourceAt: seedSourceAt}
	err := mirror.Load(t.Context(), func(put func(catalog.KeptRow) error) (catalog.Origin, error) {
		for _, row := range types {
			if err := put(row); err != nil {
				return catalog.Origin{}, err
			}
		}
		return origin, nil
	}, storeNow)
	if err != nil {
		t.Fatalf("load the seed mirror: %v", err)
	}
	return s
}

func (s *MirrorSeeded) idOf(kind, key string) int64 {
	name := kind + "/" + key
	if id, ok := s.ids[name]; ok {
		return id
	}
	id := int64(len(s.ids) + 1)
	s.ids[name] = id
	return id
}

func cellsOf(t *testing.T, table string, values ...any) catalog.KeptRow {
	t.Helper()
	kept, ok := catalog.TableNamed(table)
	if !ok || len(kept.Columns) != len(values) {
		t.Fatalf("seed row of %s: %d values for its columns", table, len(values))
	}
	cells := make([]catalog.Cell, len(values))
	for i, v := range values {
		cell := catalog.Cell{Kind: kept.Columns[i].Kind}
		switch x := v.(type) {
		case nil:
			cell.Null = true
		case int64:
			cell.Int = x
		case int:
			cell.Int = int64(x)
		case string:
			cell.Text = x
		case core.MusicBrainzID:
			cell.Text = string(x)
		default:
			t.Fatalf("seed row of %s: value %v of an unknown kind", table, v)
		}
		cells[i] = cell
	}
	return catalog.KeptRow{Table: table, Cells: cells}
}

func upsert(t *testing.T, table string, values ...any) catalog.Write {
	t.Helper()
	return catalog.Write{Kind: catalog.WriteUpsert, Table: table, Row: cellsOf(t, table, values...)}
}

func remove(t *testing.T, table string, key ...any) catalog.Write {
	t.Helper()
	row := cellsOf(t, table, append(key, make([]any, keyless(t, table, len(key)))...)...)
	return catalog.Write{Kind: catalog.WriteDelete, Table: table, Key: row.Cells[:len(key)]}
}

func keyless(t *testing.T, table string, keys int) int {
	t.Helper()
	kept, _ := catalog.TableNamed(table)
	return len(kept.Columns) - keys
}

func (s *MirrorSeeded) apply(ctx context.Context, writes []catalog.Write) error {
	s.next++
	applied := catalog.Applied{Origin: catalog.Origin{Schema: seedSchema, Replication: s.next, SourceAt: seedSourceAt}, Writes: writes}
	if err := s.mirror.Apply(ctx, applied, storeNow); err != nil {
		return fmt.Errorf("seed the mirror: %w", err)
	}
	return nil
}

func ratingCells(r store.Rating) (any, any) {
	if !r.Known {
		return nil, nil
	}
	return int64(math.Round(r.Value * 20)), int64(r.Votes)
}

func (s *MirrorSeeded) tagWrites(t *testing.T, table string, entity int64, tags []store.Tag) []catalog.Write {
	var writes []catalog.Write
	for _, tag := range tags {
		id := s.idOf("tag", tag.Name)
		if tag.Genre {
			writes = append(writes, upsert(t, "genre", s.idOf("genre", tag.Name), tag.Name))
		}
		writes = append(writes, upsert(t, "tag", id, tag.Name), upsert(t, table, entity, id, int64(tag.Votes)))
	}
	return writes
}

func (s *MirrorSeeded) urlWrites(t *testing.T, artist int64, a store.Artist) []catalog.Write {
	var urls []string
	if a.Apple != "" {
		urls = append(urls, "https://music.apple.com/us/artist/"+string(a.Apple))
	}
	if a.Genius != "" {
		urls = append(urls, "https://genius.com/artists/"+string(a.Genius))
	}
	if a.Wikidata != "" {
		urls = append(urls, "https://www.wikidata.org/wiki/"+string(a.Wikidata))
	}
	var writes []catalog.Write
	var linked []int64
	for _, u := range urls {
		id := s.idOf("url", u)
		link := s.idOf("link", fmt.Sprint(artist, u))
		linked = append(linked, link)
		writes = append(writes, upsert(t, "url", id, u), upsert(t, "l_artist_url", link, artist, id))
	}
	for _, old := range s.links[artist] {
		if !slices.Contains(linked, old) {
			writes = append(writes, remove(t, "l_artist_url", old))
		}
	}
	s.links[artist] = linked
	return writes
}

func (s *MirrorSeeded) SaveArtist(ctx context.Context, a store.Artist, _ time.Time) error {
	t := s.t
	id := s.idOf("artist", string(a.MusicBrainz))
	var area any
	var writes []catalog.Write
	if a.Area != "" {
		areaID := s.idOf("area", a.Area)
		area = areaID
		writes = append(writes, upsert(t, "area", areaID, a.Area))
	}
	rating, votes := ratingCells(a.Rating)
	writes = append(writes, upsert(t, "artist", id, a.MusicBrainz, a.Name, area), upsert(t, "artist_meta", id, rating, votes))
	writes = append(writes, s.tagWrites(t, "artist_tag", id, a.Tags)...)
	return s.apply(ctx, append(writes, s.urlWrites(t, id, a)...))
}

func primaryOf(release core.RecordType) any {
	switch release {
	case core.RecordTypeAlbum, core.RecordTypeCompilation:
		return primaryAlbum
	case core.RecordTypeSingle:
		return primarySingle
	case core.RecordTypeEP:
		return primaryEP
	case core.RecordTypeUnknown:
		return nil
	}
	return nil
}

func (s *MirrorSeeded) SaveReleaseGroup(ctx context.Context, g store.ReleaseGroup, _ time.Time) error {
	t := s.t
	id := s.idOf("release group", string(g.MusicBrainz))
	credit := s.idOf("credit", string(g.MusicBrainz))
	writes := []catalog.Write{
		upsert(t, "release_group", id, g.MusicBrainz, g.Title, credit, primaryOf(g.Release)),
		remove(t, "release_group_secondary_type_join", id, secondaryCompiled),
		remove(t, "release_group_secondary_type_join", id, secondaryLive),
	}
	if g.Release == core.RecordTypeCompilation {
		writes = append(writes, upsert(t, "release_group_secondary_type_join", id, secondaryCompiled))
	}
	if g.Live {
		writes = append(writes, upsert(t, "release_group_secondary_type_join", id, secondaryLive))
	}
	for i, c := range g.Credits {
		writes = append(writes, upsert(t, "artist_credit_name", credit, i, s.idOf("artist", string(c.Artist)), c.Name))
	}
	var year any
	if g.Year > 0 {
		year = int64(g.Year)
	}
	rating, votes := ratingCells(g.Rating)
	writes = append(writes, upsert(t, "release_group_meta", id, year, rating, votes))
	return s.apply(ctx, append(writes, s.tagWrites(t, "release_group_tag", id, g.Tags)...))
}
