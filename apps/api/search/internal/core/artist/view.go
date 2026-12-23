package artist

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
)

type SectionKind int

const (
	SectionTopSongs SectionKind = iota + 1
	SectionAlbums
	SectionEPs
	SectionSingles
	SectionLive
	SectionCompilations
	SectionFansAlsoLike
)

type Section struct {
	Kind    SectionKind
	Results []find.Result
	HasMore bool
}

type About struct {
	Channel     Channel
	Name        string
	Image       string
	Description string
	Audience    string
	Views       int64
	Source      core.ProviderLink
	MusicBrainz core.MusicBrainzID
	Area        string
	Genres      []string
	Rating      store.Rating
	Stored      bool
}

type View struct {
	Artist   About
	Sections []Section
	Partial  []SectionKind
}

func ViewOf(known Known) View {
	return View{}
}

func WantedOf(view View) []store.Wanted {
	return nil
}
