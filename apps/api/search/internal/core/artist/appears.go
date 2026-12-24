package artist

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
)

const AppearsOnShown = 20

type AlbumHit struct {
	ID       album.ID
	URL      string
	Title    string
	Artists  []string
	Release  core.RecordType
	Year     int
	Image    string
	Explicit bool
}

type AppearanceOutcome int

const (
	AppearancePending AppearanceOutcome = iota + 1
	AppearanceLinked
	AppearanceNone
	AppearanceAmbiguous
)

type AppearanceLink struct {
	outcome AppearanceOutcome
	album   AlbumHit
}

func NewAppearanceLink(outcome AppearanceOutcome, hit AlbumHit) (AppearanceLink, error) {
	return AppearanceLink{}, nil
}

func (l AppearanceLink) Outcome() AppearanceOutcome { return l.outcome }

func (l AppearanceLink) Album() AlbumHit { return l.album }

func DecideAppearance(candidate store.AppearanceCandidate, hits []AlbumHit) AppearanceLink {
	return AppearanceLink{}
}

func QueryOf(candidate store.AppearanceCandidate) string {
	return ""
}

type Appearances struct {
	Checked store.Fetched
	Linked  []AlbumHit
}

func appearsOn(page Page, linked []AlbumHit) []find.Result {
	return nil
}
