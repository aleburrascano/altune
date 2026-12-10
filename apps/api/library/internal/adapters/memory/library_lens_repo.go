package memory

import (
	"altune/api/library/internal/domain"
	"cmp"
	"strings"
	"time"
)

func derefText(text *string) string {
	if text == nil {
		return ""
	}
	return *text
}

func containsFold(text, loweredNeedle string) bool {
	return strings.Contains(strings.ToLower(text), loweredNeedle)
}

func trackOrder(sort domain.LibrarySort) func(a, b *domain.Track) int {
	return func(a, b *domain.Track) int {
		primary := b.AddedAt().Compare(a.AddedAt())
		switch sort {
		case domain.SortAlphabetical:
			primary = cmp.Compare(strings.ToLower(a.Title()), strings.ToLower(b.Title()))
		case domain.SortYear:
			primary = yearsDescendingUnknownLast(a.Year(), b.Year())
		case domain.SortRecent:
		}
		return cmp.Or(primary, cmp.Compare(b.ID().String(), a.ID().String()))
	}
}

func yearsDescendingUnknownLast(a, b *int) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	}
	return cmp.Compare(*b, *a)
}

type lensGroup struct {
	key       string
	album     string
	artist    string
	count     int
	latest    time.Time
	artwork   *string
	artworkAt time.Time
	year      *int
	yearAt    time.Time
}

func (g *lensGroup) add(t *domain.Track, album, artist string) {
	g.album = min(g.album, album)
	g.artist = min(g.artist, artist)
	g.count++
	if t.AddedAt().After(g.latest) {
		g.latest = t.AddedAt()
	}
	if t.ArtworkURL() != nil && (g.artwork == nil || t.AddedAt().After(g.artworkAt)) {
		g.artwork, g.artworkAt = t.ArtworkURL(), t.AddedAt()
	}
	if t.Year() != nil && (g.year == nil || t.AddedAt().After(g.yearAt)) {
		g.year, g.yearAt = t.Year(), t.AddedAt()
	}
}

func groupTracks(tracks []*domain.Track, identify func(*domain.Track) (key, album, artist string)) []*lensGroup {
	byKey := map[string]*lensGroup{}
	var groups []*lensGroup
	for _, t := range tracks {
		key, album, artist := identify(t)
		g, ok := byKey[key]
		if !ok {
			g = &lensGroup{key: key, album: album, artist: artist}
			byKey[key] = g
			groups = append(groups, g)
		}
		g.add(t, album, artist)
	}
	return groups
}

func pageGroups[G any](groups []G, query domain.LibraryQuery) []G {
	start := min(max(query.Offset, 0), len(groups))
	groups = groups[start:]
	if query.Limit > 0 && query.Limit < len(groups) {
		groups = groups[:query.Limit]
	}
	return groups
}

func albumGroupOrder(sort domain.LibrarySort) func(a, b *lensGroup) int {
	return func(a, b *lensGroup) int {
		primary := b.latest.Compare(a.latest)
		switch sort {
		case domain.SortAlphabetical:
			primary = cmp.Compare(a.album, b.album)
		case domain.SortYear:
			primary = yearsDescendingUnknownLast(a.year, b.year)
		case domain.SortRecent:
		}
		return cmp.Or(primary, cmp.Compare(a.key, b.key))
	}
}

func albumArtist(t *domain.Track) string {
	if t.AlbumArtist() != nil {
		return *t.AlbumArtist()
	}
	return t.Artist()
}

func albumArtistOrNil(t *domain.Track) string {
	if t.AlbumArtist() != nil {
		return *t.AlbumArtist()
	}
	return ""
}

func artistGroupOrder(sort domain.LibrarySort) func(a, b *lensGroup) int {
	return func(a, b *lensGroup) int {
		primary := b.latest.Compare(a.latest)
		if sort == domain.SortAlphabetical {
			primary = cmp.Compare(a.artist, b.artist)
		}
		return cmp.Or(primary, cmp.Compare(a.key, b.key))
	}
}
