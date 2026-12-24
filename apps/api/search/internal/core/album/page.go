package album

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"strings"
	"time"
)

type Header struct {
	Title    string
	Artists  []string
	Year     int
	Release  core.RecordType
	Explicit bool
	Image    string
}

type Track struct {
	Title    string
	Artists  []string
	Length   music.TrackLength
	Number   int
	Explicit bool
	Source   core.ProviderLink
}

type Page struct {
	ID     ID
	Source core.ProviderLink
	Header Header
	Tracks []Track
}

type Request struct {
	Album    ID
	Listener ids.UserId
}

type Owned struct {
	Track  ids.TrackId
	Status music.AcquisitionStatus
}

type Known struct {
	Listener ids.UserId
	Page     Page
	Stored   store.AlbumFacts
	At       time.Time
	Owned    map[string]Owned
}

func OwnershipKey(track Track) string {
	return music.TrackIdentityKey(track.Title, strings.Join(track.Artists, ", "))
}
