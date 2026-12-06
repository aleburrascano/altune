package memory

import (
	"altune/api/library/internal/domain"
	sharedids "altune/api/shared/ids"
	"cmp"
	"context"
	"slices"
	"strings"
	"time"
)

func (r *TrackRepo) ListFilteredForUser(_ context.Context, userId sharedids.UserId, query domain.LibraryQuery) ([]*domain.Track, int, error) {
	if r.ErrOnList != nil {
		return nil, 0, r.ErrOnList
	}
	needle := strings.ToLower(query.Search)
	matched := r.userTracks(userId, func(t *domain.Track) bool {
		searched := containsFold(t.Title(), needle) || containsFold(t.Artist(), needle) || containsFold(t.Album(), needle)
		return searched && query.MatchesIdentity(t.Album(), derefText(t.AlbumArtist()), t.Artist())
	})
	slices.SortFunc(matched, trackOrder(query.Sort))
	start := min(query.Offset, len(matched))
	end := max(start, min(start+query.Limit, len(matched)))
	return matched[start:end], len(matched), nil
}

func (r *TrackRepo) userTracks(userId sharedids.UserId, keep func(*domain.Track) bool) []*domain.Track {
	var out []*domain.Track
	for _, t := range r.Tracks {
		if t.UserId() == userId && keep(t) {
			out = append(out, t)
		}
	}
	return out
}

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

func (r *TrackRepo) ListAlbumsForUser(_ context.Context, userId sharedids.UserId, query domain.LibraryQuery) ([]domain.AlbumGroup, error) {
	r.LastAlbumsQuery = query
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}
	needle := strings.ToLower(query.Search)
	tracks := r.userTracks(userId, func(t *domain.Track) bool {
		return t.Album() != "" &&
			(containsFold(t.Album(), needle) || containsFold(t.Artist(), needle) || containsFold(albumArtistOrNil(t), needle)) &&
			query.MatchesAlbumOwner(albumArtistOrNil(t), t.Artist())
	})
	groups := groupTracks(tracks, func(t *domain.Track) (string, string, string) {
		artist := albumArtist(t)
		return strings.ToLower(t.Album()) + "|||" + strings.ToLower(artist), t.Album(), artist
	})
	slices.SortFunc(groups, albumGroupOrder(query.Sort))
	out := make([]domain.AlbumGroup, 0, len(groups))
	for _, g := range pageGroups(groups, query) {
		out = append(out, domain.AlbumGroup{
			Key: g.key, Album: g.album, Artist: g.artist, ArtworkURL: g.artwork, Year: g.year,
			TrackCount: g.count, MostRecentAddedAt: g.latest,
		})
	}
	return out, nil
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

func (r *TrackRepo) ListArtistsForUser(_ context.Context, userId sharedids.UserId, query domain.LibraryQuery) ([]domain.ArtistGroup, error) {
	r.LastArtistsQuery = query
	if r.ErrOnList != nil {
		return nil, r.ErrOnList
	}
	needle := strings.ToLower(query.Search)
	tracks := r.userTracks(userId, func(t *domain.Track) bool { return containsFold(t.Artist(), needle) })
	groups := groupTracks(tracks, func(t *domain.Track) (string, string, string) {
		return strings.ToLower(t.Artist()), "", t.Artist()
	})
	slices.SortFunc(groups, artistGroupOrder(query.Sort))
	out := make([]domain.ArtistGroup, 0, len(groups))
	for _, g := range pageGroups(groups, query) {
		out = append(out, domain.ArtistGroup{
			Key: g.key, Artist: g.artist, ArtworkURL: g.artwork, TrackCount: g.count, MostRecentAddedAt: g.latest,
		})
	}
	return out, nil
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
