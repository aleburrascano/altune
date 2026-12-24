package album

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/shared/music"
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
	page := known.Page
	result, fact := store.EnrichOne(resultOf(page), recalledOf(page, known.Stored), known.At)
	about := About{
		ID: page.ID, Title: page.Header.Title, Artists: page.Header.Artists, Year: result.Year, Release: releaseOf(result.Release, fact),
		Explicit: page.Header.Explicit, Image: result.Image, Genres: []string{}, Source: page.Source,
		IdentityKey: music.AlbumIdentityKey(page.Header.Title, leadArtist(page.Header.Artists)), Stored: result.Stored,
	}
	if result.Stored && fact.MusicBrainz != "" {
		about = withStored(about, known.Stored)
	}
	rows := make([]Row, len(page.Tracks))
	for i, track := range page.Tracks {
		owned, owns := known.Owned[OwnershipKey(track)]
		rows[i] = Row{Track: track, Owned: owned, Owns: owns}
	}
	return View{Album: about, Tracks: rows}
}

func resultOf(page Page) find.Result {
	h := page.Header
	return find.Result{
		Kind: find.KindAlbum, Title: h.Title, Artists: h.Artists, Year: h.Year, Release: h.Release, Explicit: h.Explicit, Image: h.Image,
		Sources: []core.ProviderLink{{Provider: core.ProviderYouTube, ExternalID: page.ID.ExternalID()}},
	}
}

func recalledOf(page Page, facts store.AlbumFacts) map[store.Key]store.Recalled {
	if !facts.Found {
		return nil
	}
	recalled := store.Recalled{Link: facts.Link}
	if facts.MusicBrainz != "" {
		recalled.Members = []store.Member{{MusicBrainz: facts.MusicBrainz, Year: facts.Year, Release: facts.Release, Live: facts.Live, Cover: facts.Cover}}
	}
	return map[store.Key]store.Recalled{{Kind: find.KindAlbum, YouTube: page.ID.ExternalID()}: recalled}
}

func withStored(about About, facts store.AlbumFacts) About {
	about.Label, about.Rating, about.Copyright = facts.Label, facts.Rating, facts.Copyright
	if len(facts.Genres) > 0 {
		about.Genres = facts.Genres
	}
	return about
}

func releaseOf(release core.RecordType, fact store.Fact) Release {
	if fact.Live {
		return ReleaseLive
	}
	switch release {
	case core.RecordTypeAlbum:
		return ReleaseAlbum
	case core.RecordTypeEP:
		return ReleaseEP
	case core.RecordTypeSingle:
		return ReleaseSingle
	case core.RecordTypeCompilation:
		return ReleaseCompilation
	case core.RecordTypeUnknown:
		return ReleaseUnknown
	}
	return ReleaseUnknown
}

func leadArtist(artists []string) string {
	if len(artists) == 0 {
		return ""
	}
	return artists[0]
}

func WantedOf(view View) []store.Wanted {
	a := view.Album
	if a.Stored || a.Title == "" {
		return nil
	}
	return []store.Wanted{{Key: store.Key{Kind: find.KindAlbum, YouTube: a.ID.ExternalID()}, Title: a.Title, Artist: leadArtist(a.Artists), Release: recordTypeOf(a.Release)}}
}

func recordTypeOf(release Release) core.RecordType {
	switch release {
	case ReleaseAlbum:
		return core.RecordTypeAlbum
	case ReleaseEP:
		return core.RecordTypeEP
	case ReleaseSingle:
		return core.RecordTypeSingle
	case ReleaseCompilation:
		return core.RecordTypeCompilation
	case ReleaseUnknown, ReleaseLive:
		return core.RecordTypeUnknown
	}
	return core.RecordTypeUnknown
}
