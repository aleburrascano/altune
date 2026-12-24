package album

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/store"
)

type Release int

const (
	ReleaseUnknown Release = iota
	ReleaseAlbum
	ReleaseEP
	ReleaseSingle
	ReleaseLive
	ReleaseCompilation
)

type About struct {
	ID          ID
	Title       string
	Artists     []string
	Year        int
	Release     Release
	Explicit    bool
	Image       string
	Label       string
	Genres      []string
	Rating      store.Rating
	Copyright   string
	Source      core.ProviderLink
	IdentityKey string
	Stored      bool
}

type Row struct {
	Track Track
	Owned Owned
	Owns  bool
}

type View struct {
	Album  About
	Tracks []Row
}

func ViewOf(known Known) View {
	return View{}
}

func WantedOf(view View) []store.Wanted {
	return nil
}
