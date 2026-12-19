package soundcloud

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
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

func mapSoundCloudAPITrack(t scAPITrack) (core.SearchResult, bool) {
	if t.ID == 0 || strings.TrimSpace(t.Title) == "" {
		return core.SearchResult{}, false
	}
	if t.Kind != "" && t.Kind != "track" {
		return core.SearchResult{}, false
	}

	extras := core.Extras{
		PlaybackCount: max(t.PlaybackCount, 0),
		LikesCount:    max(t.LikesCount, 0),
		RepostsCount:  max(t.RepostsCount, 0),
		Genre:         strings.TrimSpace(t.Genre),
		Album:         strings.TrimSpace(t.PublisherMetadata.AlbumTitle),
	}

	r := core.NewProviderResult(core.ResultKindTrack, t.Title, t.User.Username, upgradeArtworkResolution(t.ArtworkURL),
		core.ProviderLink{Provider: core.ProviderSoundCloud, ExternalID: core.ProviderExternalID(strconv.FormatInt(t.ID, 10)), URL: t.PermalinkURL},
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

func mapSoundCloudAPIAlbum(a scAPIAlbum) (core.SearchResult, bool) {
	if a.ID == 0 || strings.TrimSpace(a.Title) == "" {
		return core.SearchResult{}, false
	}

	extras := core.Extras{Genre: strings.TrimSpace(a.Genre)}

	r := core.NewProviderResult(core.ResultKindAlbum, a.Title, a.User.Username, upgradeArtworkResolution(a.ArtworkURL),
		core.ProviderLink{Provider: core.ProviderSoundCloud, ExternalID: core.ProviderExternalID(strconv.FormatInt(a.ID, 10)), URL: a.PermalinkURL},
		extras)
	r.RecordType = core.RecordType(strings.TrimSpace(a.SetType))
	r.TrackCount = a.TrackCount
	r.ReleaseDate = scBestReleaseDate(a.ReleaseDate, a.DisplayDate, a.CreatedAt)
	return r, true
}

func mapSoundCloudStandaloneSingle(t scAPITrack) (core.SearchResult, bool) {
	if t.ID == 0 || strings.TrimSpace(t.Title) == "" {
		return core.SearchResult{}, false
	}
	if t.Kind != "" && t.Kind != "track" {
		return core.SearchResult{}, false
	}
	extras := core.Extras{Genre: strings.TrimSpace(t.Genre)}
	r := core.NewProviderResult(core.ResultKindAlbum, t.Title, t.User.Username, upgradeArtworkResolution(t.ArtworkURL),
		core.ProviderLink{Provider: core.ProviderSoundCloud, ExternalID: core.ProviderExternalID(strconv.FormatInt(t.ID, 10)), URL: t.PermalinkURL},
		extras)
	r.RecordType = core.RecordTypeSingle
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

func mapSoundCloudAPIUser(u scAPIUser) (core.SearchResult, bool) {
	if u.ID == 0 || strings.TrimSpace(u.Username) == "" {
		return core.SearchResult{}, false
	}

	return core.NewProviderResult(core.ResultKindArtist, u.Username, "", upgradeArtworkResolution(u.AvatarURL),
		core.ProviderLink{Provider: core.ProviderSoundCloud, ExternalID: core.ProviderExternalID(strconv.FormatInt(u.ID, 10)), URL: u.PermalinkURL},
		core.Extras{}), true
}

func upgradeArtworkResolution(artworkURL string) string {
	if artworkURL == "" {
		return ""
	}
	return strings.Replace(artworkURL, "-large.", "-t500x500.", 1)
}
