package domain

import (
	"altune/api/shared/music"
	"strings"
	"time"
)

type LibrarySort int

const (
	SortRecent LibrarySort = iota
	SortAlphabetical
	SortYear
)

var librarySortNames = map[LibrarySort]string{
	SortRecent:       "recent",
	SortAlphabetical: "az",
	SortYear:         "year",
}

func (s LibrarySort) String() string {
	return librarySortNames[s]
}

func ParseLibrarySort(s string) (LibrarySort, error) {
	switch strings.TrimSpace(s) {
	case "", "recent":
		return SortRecent, nil
	case "az":
		return SortAlphabetical, nil
	case "year":
		return SortYear, nil
	}
	return SortRecent, NewValidationError("unknown sort: " + s)
}

const MaxLibraryPageSize = 2000

const MaxTracksPerUser = 50_000

const MaxLibrarySearchLength = maxTrackTextLength

const defaultCatalogPageSize = 50

func clampPageSize(limit int) int {
	if limit <= 0 {
		return defaultCatalogPageSize
	}
	if limit > MaxLibraryPageSize {
		return MaxLibraryPageSize
	}
	return limit
}

func NormalizePage(limit, offset int) (int, error) {
	if offset < 0 {
		return 0, NewValidationError("offset must not be negative")
	}
	return clampPageSize(limit), nil
}

func NormalizeLibraryPage(query LibraryQuery) (LibraryQuery, error) {
	limit, err := NormalizePage(query.Limit, query.Offset)
	if err != nil {
		return LibraryQuery{}, err
	}
	query.Limit = limit
	return query, nil
}

type LibraryQuery struct {
	Search    string
	AlbumKey  string
	ArtistKey string
	Sort      LibrarySort
	Limit     int
	Offset    int
}

func (q LibraryQuery) MatchesIdentity(album, albumArtist, artist string) bool {
	if q.ArtistKey != "" && music.ArtistIdentityKey(artist) != q.ArtistKey {
		return false
	}
	return q.AlbumKey == "" || music.AlbumKeyMatches(q.AlbumKey, album, albumArtist, artist)
}

func (q LibraryQuery) MatchesAlbumOwner(albumArtist, artist string) bool {
	owner := albumArtist
	if owner == "" {
		owner = artist
	}
	return q.ArtistKey == "" || music.ArtistIdentityKey(owner) == q.ArtistKey
}

func (q LibraryQuery) HasIdentityKey() bool {
	return q.AlbumKey != "" || q.ArtistKey != ""
}

type AlbumGroup struct {
	Key               string
	Album             string
	Artist            string
	ArtworkURL        *string
	Year              *int
	TrackCount        int
	MostRecentAddedAt time.Time
}

type ArtistGroup struct {
	Key               string
	Artist            string
	ArtworkURL        *string
	TrackCount        int
	MostRecentAddedAt time.Time
}

type OwnedTrackRef struct {
	ID             TrackId
	Title          string
	Artist         string
	DownloadStatus string
	TrackNumber    *int
	ISRC           string
	Album          string
	AlbumArtist    string
}
