package soundcloud

import (
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/shared/music"
	"strconv"
	"strings"
)

type scSearchResponse struct {
	Collection []scAPITrack `json:"collection"`
	NextHref   string       `json:"next_href"`
}

type scAPITrack struct {
	ID                int64  `json:"id"`
	Kind              string `json:"kind"`
	Title             string `json:"title"`
	PermalinkURL      string `json:"permalink_url"`
	DurationMs        int64  `json:"duration"`
	Genre             string `json:"genre"`
	ArtworkURL        string `json:"artwork_url"`
	PlaybackCount     int64  `json:"playback_count"`
	LikesCount        int64  `json:"likes_count"`
	RepostsCount      int64  `json:"reposts_count"`
	ReleaseDate       string `json:"release_date"`
	DisplayDate       string `json:"display_date"`
	CreatedAt         string `json:"created_at"`
	PublisherMetadata struct {
		ISRC       string `json:"isrc"`
		AlbumTitle string `json:"album_title"`
	} `json:"publisher_metadata"`
	User struct {
		Username string `json:"username"`
	} `json:"user"`
}

func mapSoundCloudAPITrack(t scAPITrack) (domain.SearchResult, bool) {
	if t.ID == 0 || strings.TrimSpace(t.Title) == "" {
		return domain.SearchResult{}, false
	}
	if t.Kind != "" && t.Kind != "track" {
		return domain.SearchResult{}, false
	}

	extras := domain.Extras{
		PlaybackCount: max(t.PlaybackCount, 0),
		LikesCount:    max(t.LikesCount, 0),
		RepostsCount:  max(t.RepostsCount, 0),
		Genre:         strings.TrimSpace(t.Genre),
		Album:         strings.TrimSpace(t.PublisherMetadata.AlbumTitle),
	}

	r := domain.NewProviderResult(domain.ResultKindTrack, t.Title, t.User.Username, upgradeArtworkResolution(t.ArtworkURL),
		domain.ProviderLink{Provider: domain.ProviderSoundCloud, ExternalID: domain.ProviderExternalID(strconv.FormatInt(t.ID, 10)), URL: t.PermalinkURL},
		extras)
	r.ISRC = strings.TrimSpace(t.PublisherMetadata.ISRC)
	r.Album = strings.TrimSpace(t.PublisherMetadata.AlbumTitle)
	r.ReleaseDate = scBestReleaseDate(t.ReleaseDate, t.DisplayDate, t.CreatedAt)
	if t.DurationMs > 0 {
		r.Duration = music.TrackLengthFromMillis(t.DurationMs)
	}
	return r, true
}

type scAPIAlbum struct {
	ID           int64  `json:"id"`
	Kind         string `json:"kind"`
	Title        string `json:"title"`
	PermalinkURL string `json:"permalink_url"`
	ArtworkURL   string `json:"artwork_url"`
	SetType      string `json:"set_type"`
	Genre        string `json:"genre"`
	TrackCount   int    `json:"track_count"`
	ReleaseDate  string `json:"release_date"`
	DisplayDate  string `json:"display_date"`
	CreatedAt    string `json:"created_at"`
	User         struct {
		Username string `json:"username"`
	} `json:"user"`
	Tracks []scPlaylistTrackRef `json:"tracks"`
}

type scPlaylistTrackRef struct {
	ID int64 `json:"id"`
}

func scBestReleaseDate(releaseDate, displayDate, createdAt string) string {
	for _, d := range []string{releaseDate, displayDate, createdAt} {
		if s := strings.TrimSpace(d); s != "" {
			return s
		}
	}
	return ""
}

func mapSoundCloudAPIAlbum(a scAPIAlbum) (domain.SearchResult, bool) {
	if a.ID == 0 || strings.TrimSpace(a.Title) == "" {
		return domain.SearchResult{}, false
	}

	extras := domain.Extras{Genre: strings.TrimSpace(a.Genre)}

	r := domain.NewProviderResult(domain.ResultKindAlbum, a.Title, a.User.Username, upgradeArtworkResolution(a.ArtworkURL),
		domain.ProviderLink{Provider: domain.ProviderSoundCloud, ExternalID: domain.ProviderExternalID(strconv.FormatInt(a.ID, 10)), URL: a.PermalinkURL},
		extras)
	r.RecordType = domain.RecordType(strings.TrimSpace(a.SetType))
	r.TrackCount = a.TrackCount
	r.ReleaseDate = scBestReleaseDate(a.ReleaseDate, a.DisplayDate, a.CreatedAt)
	return r, true
}

func mapSoundCloudStandaloneSingle(t scAPITrack) (domain.SearchResult, bool) {
	if t.ID == 0 || strings.TrimSpace(t.Title) == "" {
		return domain.SearchResult{}, false
	}
	if t.Kind != "" && t.Kind != "track" {
		return domain.SearchResult{}, false
	}
	extras := domain.Extras{Genre: strings.TrimSpace(t.Genre)}
	r := domain.NewProviderResult(domain.ResultKindAlbum, t.Title, t.User.Username, upgradeArtworkResolution(t.ArtworkURL),
		domain.ProviderLink{Provider: domain.ProviderSoundCloud, ExternalID: domain.ProviderExternalID(strconv.FormatInt(t.ID, 10)), URL: t.PermalinkURL},
		extras)
	r.RecordType = domain.RecordTypeSingle
	r.TrackCount = 1
	r.ReleaseDate = scBestReleaseDate(t.ReleaseDate, t.DisplayDate, t.CreatedAt)
	return r, true
}

type scAPIUser struct {
	ID           int64  `json:"id"`
	Kind         string `json:"kind"`
	Username     string `json:"username"`
	PermalinkURL string `json:"permalink_url"`
	AvatarURL    string `json:"avatar_url"`
}

func mapSoundCloudAPIUser(u scAPIUser) (domain.SearchResult, bool) {
	if u.ID == 0 || strings.TrimSpace(u.Username) == "" {
		return domain.SearchResult{}, false
	}

	return domain.NewProviderResult(domain.ResultKindArtist, u.Username, "", upgradeArtworkResolution(u.AvatarURL),
		domain.ProviderLink{Provider: domain.ProviderSoundCloud, ExternalID: domain.ProviderExternalID(strconv.FormatInt(u.ID, 10)), URL: u.PermalinkURL},
		domain.Extras{}), true
}

func upgradeArtworkResolution(artworkURL string) string {
	if artworkURL == "" {
		return ""
	}
	return strings.Replace(artworkURL, "-large.", "-t500x500.", 1)
}
