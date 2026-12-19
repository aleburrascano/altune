package spotify

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"strconv"
	"strings"
)

const (
	spotifyDiscographyAllHash = "5e07d323febb57b4a56a42abbf781490e58764aa45feb6e3dc0591564fc56599"
	spotifyArtistOverviewHash = "ae0e2958a4ab645b35ca19ac04d0495ae12d9c5d7b7286217674801a9aab281a"
	spotifyAlbumTracksHash    = "b9bfabef66ed756e5e13f68a942deb60bd4125ec1f1be8cc42769dc0259b4b10"
)

const spotifyContentLimit = 50

const spotifyMaxContentPages = 10

type spotifyPFRequest struct {
	Variables     map[string]any    `json:"variables"`
	OperationName string            `json:"operationName"`
	Extensions    spotifyExtensions `json:"extensions"`
}

type spotifyDiscographyResponse struct {
	Data struct {
		ArtistUnion struct {
			Discography struct {
				All struct {
					TotalCount int `json:"totalCount"`
					Items      []struct {
						Releases struct {
							Items []spotifyPFRelease `json:"items"`
						} `json:"releases"`
					} `json:"items"`
				} `json:"all"`
			} `json:"discography"`
		} `json:"artistUnion"`
	} `json:"data"`
}

type spotifyPFRelease struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	URI      string `json:"uri"`
	CoverArt struct {
		Sources []spotifyImage `json:"sources"`
	} `json:"coverArt"`
	Date struct {
		ISOString string `json:"isoString"`
		Year      int    `json:"year"`
	} `json:"date"`
	Tracks struct {
		TotalCount int `json:"totalCount"`
	} `json:"tracks"`
	SharingInfo struct {
		ShareURL string `json:"shareUrl"`
	} `json:"sharingInfo"`
}

type spotifyOverviewResponse struct {
	Data struct {
		ArtistUnion struct {
			Discography struct {
				TopTracks struct {
					Items []struct {
						Track spotifyPFTrack `json:"track"`
					} `json:"items"`
				} `json:"topTracks"`
			} `json:"discography"`
		} `json:"artistUnion"`
	} `json:"data"`
}

type spotifyPFTrack struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URI      string `json:"uri"`
	Duration struct {
		TotalMilliseconds int64 `json:"totalMilliseconds"`
	} `json:"duration"`
	ContentRating struct {
		Label string `json:"label"`
	} `json:"contentRating"`
	AlbumOfTrack struct {
		CoverArt struct {
			Sources []spotifyImage `json:"sources"`
		} `json:"coverArt"`
	} `json:"albumOfTrack"`
	Artists struct {
		Items []spotifyArtistRef `json:"items"`
	} `json:"artists"`
}

type spotifyAlbumTracksResponse struct {
	Data struct {
		AlbumUnion struct {
			TracksV2 struct {
				TotalCount int `json:"totalCount"`
				Items      []struct {
					Track spotifyAlbumTrack `json:"track"`
				} `json:"items"`
			} `json:"tracksV2"`
		} `json:"albumUnion"`
	} `json:"data"`
}

type spotifyAlbumTrack struct {
	Name        string `json:"name"`
	URI         string `json:"uri"`
	TrackNumber int    `json:"trackNumber"`
	DiscNumber  int    `json:"discNumber"`
	Duration    struct {
		TotalMilliseconds int64 `json:"totalMilliseconds"`
	} `json:"duration"`
	ContentRating struct {
		Label string `json:"label"`
	} `json:"contentRating"`
	Artists struct {
		Items []spotifyArtistRef `json:"items"`
	} `json:"artists"`
}

func mapSpotifyRelease(rel spotifyPFRelease) (core.SearchResult, bool) {
	if rel.Name == "" || rel.ID == "" {
		return core.SearchResult{}, false
	}
	r := core.NewProviderResult(core.ResultKindAlbum, rel.Name, "",
		spotifyBestImage(rel.CoverArt.Sources),
		core.ProviderLink{Provider: core.ProviderSpotify, ExternalID: core.ProviderExternalID(rel.ID), URL: spotifyReleaseURL(rel.SharingInfo.ShareURL, rel.ID)},
		core.Extras{})
	r.RecordType = spotifyRecordTypes.Parse(rel.Type)
	r.ReleaseDate = spotifyReleaseDate(rel.Date.ISOString, rel.Date.Year)
	r.TrackCount = rel.Tracks.TotalCount
	return r, true
}

func mapSpotifyOverviewTrack(t spotifyPFTrack) (core.SearchResult, bool) {
	if t.Name == "" || t.ID == "" {
		return core.SearchResult{}, false
	}
	artist := ""
	if len(t.Artists.Items) > 0 {
		artist = t.Artists.Items[0].Profile.Name
	}
	r := core.NewProviderResult(core.ResultKindTrack, t.Name, artist,
		spotifyBestImage(t.AlbumOfTrack.CoverArt.Sources),
		core.ProviderLink{Provider: core.ProviderSpotify, ExternalID: core.ProviderExternalID(t.ID), URL: "https://open.spotify.com/track/" + t.ID},
		core.Extras{})
	r.Explicit = spotifyExplicit(t.ContentRating.Label)
	r.Contributors = spotifyContributors(t.Artists.Items)
	if t.Duration.TotalMilliseconds > 0 {
		r.Duration = music.TrackLengthFromMillis(t.Duration.TotalMilliseconds)
	}
	return r, true
}

func mapSpotifyAlbumTrack(t spotifyAlbumTrack) (core.SearchResult, bool) {
	id := spotifyIDFromURI(t.URI)
	if t.Name == "" || id == "" {
		return core.SearchResult{}, false
	}
	artist := ""
	if len(t.Artists.Items) > 0 {
		artist = t.Artists.Items[0].Profile.Name
	}
	extras := core.Extras{FeaturedArtists: spotifyFeaturedArtists(t)}
	r := core.NewProviderResult(core.ResultKindTrack, t.Name, artist, "",
		core.ProviderLink{Provider: core.ProviderSpotify, ExternalID: core.ProviderExternalID(id), URL: "https://open.spotify.com/track/" + id},
		extras)
	r.TrackPosition = core.TrackPosition{Disc: t.DiscNumber, Track: t.TrackNumber}
	r.Explicit = spotifyExplicit(t.ContentRating.Label)
	r.Contributors = spotifyContributors(t.Artists.Items)
	if t.Duration.TotalMilliseconds > 0 {
		r.Duration = music.TrackLengthFromMillis(t.Duration.TotalMilliseconds)
	}
	return r, true
}

func spotifyFeaturedArtists(t spotifyAlbumTrack) []core.FeaturedArtist {
	var feats []core.FeaturedArtist
	for _, c := range spotifyContributors(t.Artists.Items) {
		if c.Role == core.ContributorFeatured {
			feats = append(feats, core.FeaturedArtist{Name: c.Name, Role: core.RoleFeatured})
		}
	}
	return feats
}

func spotifyReleaseURL(shareURL, id string) string {
	if shareURL == "" {
		return "https://open.spotify.com/album/" + id
	}
	withoutQuery, _, _ := strings.Cut(shareURL, "?")
	return withoutQuery
}

func spotifyReleaseDate(iso string, year int) string {
	if len(iso) >= 10 {
		return iso[:10]
	}
	if year > 0 {
		return strconv.Itoa(year)
	}
	return ""
}
