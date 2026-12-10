package deezer

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/music"
	"fmt"
	"strconv"
	"strings"
)

func preferURL(hi, lo string) string {
	if hi != "" {
		return hi
	}
	return lo
}

func mapDeezerResult(item deezerItem, kind domain.ResultKind) domain.SearchResult {
	var title, subtitle, imageURL string
	var extras domain.Extras

	switch kind {
	case domain.ResultKindTrack:
		title = item.Title
		if item.Artist != nil {
			subtitle = item.Artist.Name
		}
		if item.Album != nil {
			imageURL = preferURL(item.Album.CoverXL, item.Album.CoverBig)
			extras.Album = item.Album.Title
		}
		extras.PreviewURL = item.Preview
	case domain.ResultKindAlbum:
		title = item.Title
		if item.Artist != nil {
			subtitle = item.Artist.Name
		}
		imageURL = preferURL(item.CoverXL, item.CoverBig)
		extras.GenreID = domain.DeezerGenreID(max(item.GenreID, 0))
	case domain.ResultKindArtist:
		title = item.Name
		imageURL = preferURL(item.PictureXL, item.PictureBig)
	case domain.ResultKindUnknown, domain.ResultKindPlaylist:
	}

	r := domain.NewProviderResult(kind, title, subtitle, imageURL,
		domain.ProviderLink{Provider: domain.ProviderDeezer, ExternalID: domain.ProviderExternalID(fmt.Sprintf("%d", item.ID)), URL: item.Link},
		extras)
	switch kind {
	case domain.ResultKindTrack:
		r.ISRC = domain.ValidISRC(item.ISRC)
		r.TrackPosition = domain.TrackPosition{Disc: item.DiskNumber, Track: item.TrackPosition}
		r.ProviderRank = item.Rank
		if item.Album != nil {
			r.Album = item.Album.Title
			r.DeezerAlbumID = domain.DeezerAlbumID(fmt.Sprintf("%d", item.Album.ID))
		}
		r.Duration = music.KnownTrackLength(float64(item.Duration))
	case domain.ResultKindAlbum:
		r.RecordType = deezerRecordTypes.Parse(item.RecordType)
		r.UPC = strings.TrimSpace(item.UPC)
		r.ReleaseDate = item.ReleaseDate
		r.TrackCount = item.NbTracks
	case domain.ResultKindUnknown, domain.ResultKindArtist, domain.ResultKindPlaylist:
	}
	if kind != domain.ResultKindArtist {
		r.Explicit = item.ExplicitLyrics
		r.Contributors = deezerContributors(item)
	}
	r.FanCount = item.NbFan
	return r
}

var deezerRecordTypes = domain.RecordTypeVocabulary{
	"album":       domain.RecordTypeAlbum,
	"single":      domain.RecordTypeSingle,
	"ep":          domain.RecordTypeEP,
	"compilation": domain.RecordTypeCompilation,
}

var deezerContributorRoles = map[string]domain.ContributorRole{
	"main":     domain.ContributorMain,
	"featured": domain.ContributorFeatured,
}

type contributorList struct {
	entries []domain.Contributor
	byID    map[domain.ProviderExternalID]int
}

func (l *contributorList) add(c domain.Contributor) {
	i, seen := l.byID[c.ProviderID]
	switch {
	case !seen:
		l.byID[c.ProviderID] = len(l.entries)
		l.entries = append(l.entries, c)
	case c.Role == domain.ContributorFeatured:
		l.entries[i].Role = domain.ContributorFeatured
	}
}

func deezerContributors(item deezerItem) []domain.Contributor {
	list := contributorList{byID: map[domain.ProviderExternalID]int{}}
	for _, c := range item.Contributors {
		role, known := deezerContributorRoles[strings.ToLower(strings.TrimSpace(c.Role))]
		name := strings.TrimSpace(c.Name)
		if known && c.ID != 0 && name != "" {
			list.add(domain.Contributor{ProviderID: domain.ProviderExternalID(strconv.FormatInt(c.ID, 10)), Name: name, Role: role})
		}
	}
	if len(list.entries) == 0 && item.Artist != nil && item.Artist.ID != 0 && strings.TrimSpace(item.Artist.Name) != "" {
		list.add(domain.Contributor{ProviderID: domain.ProviderExternalID(strconv.FormatInt(item.Artist.ID, 10)), Name: strings.TrimSpace(item.Artist.Name), Role: domain.ContributorMain})
	}
	return list.entries
}

type deezerSearchResponse struct {
	Data        []deezerItem `json:"data"`
	NextPageURL string       `json:"next"`
}

type deezerItem struct {
	ID             int64               `json:"id"`
	Title          string              `json:"title"`
	Name           string              `json:"name"`
	Link           string              `json:"link"`
	Preview        string              `json:"preview"`
	Duration       int                 `json:"duration"`
	ISRC           string              `json:"isrc"`
	TrackPosition  int                 `json:"track_position"`
	DiskNumber     int                 `json:"disk_number"`
	CoverBig       string              `json:"cover_big"`
	CoverXL        string              `json:"cover_xl"`
	PictureBig     string              `json:"picture_big"`
	PictureXL      string              `json:"picture_xl"`
	Artist         *deezerRef          `json:"artist"`
	Album          *deezerAlbum        `json:"album"`
	ExplicitLyrics *bool               `json:"explicit_lyrics"`
	UPC            string              `json:"upc"`
	Contributors   []deezerContributor `json:"contributors"`
	RecordType     string              `json:"record_type"`
	ReleaseDate    string              `json:"release_date"`
	NbTracks       int                 `json:"nb_tracks"`
	Rank           int64               `json:"rank"`
	NbFan          int64               `json:"nb_fan"`
	GenreID        int                 `json:"genre_id"`
}

type deezerRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type deezerAlbum struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	CoverBig string `json:"cover_big"`
	CoverXL  string `json:"cover_xl"`
}
