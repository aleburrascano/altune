package spotify

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"strings"
)

func markSpotifyTopPick(results []core.SearchResult, uri string) bool {
	kind, ok := spotifyKindFromURI(uri)
	if !ok {
		return false
	}
	id := spotifyIDFromURI(uri)
	for i := range results {
		if results[i].Kind == kind && results[i].Sources[0].ExternalID == core.ProviderExternalID(id) {
			results[i].Extras.TopPick = true
			return true
		}
	}
	return false
}

func spotifyKindFromURI(uri string) (core.ResultKind, bool) {
	switch {
	case strings.HasPrefix(uri, "spotify:artist:"):
		return core.ResultKindArtist, true
	case strings.HasPrefix(uri, "spotify:album:"):
		return core.ResultKindAlbum, true
	case strings.HasPrefix(uri, "spotify:track:"):
		return core.ResultKindTrack, true
	}
	return core.ResultKindUnknown, false
}

type spotifySearchRequest struct {
	Variables     spotifySearchVariables `json:"variables"`
	OperationName string                 `json:"operationName"`
	Extensions    spotifyExtensions      `json:"extensions"`
}

type spotifySearchVariables struct {
	SearchTerm                     string   `json:"searchTerm"`
	Offset                         int      `json:"offset"`
	Limit                          int      `json:"limit"`
	NumberOfTopResults             int      `json:"numberOfTopResults"`
	IncludeAudiobooks              bool     `json:"includeAudiobooks"`
	IncludeArtistHasConcertsField  bool     `json:"includeArtistHasConcertsField"`
	IncludePreReleases             bool     `json:"includePreReleases"`
	IncludeAlbumPreReleases        bool     `json:"includeAlbumPreReleases"`
	IncludeAuthors                 bool     `json:"includeAuthors"`
	IncludeEpisodeContentRatingsV2 bool     `json:"includeEpisodeContentRatingsV2"`
	SectionFilters                 []string `json:"sectionFilters"`
}

type spotifyExtensions struct {
	PersistedQuery spotifyPersistedQuery `json:"persistedQuery"`
}

type spotifyPersistedQuery struct {
	Version    int    `json:"version"`
	Sha256Hash string `json:"sha256Hash"`
}

type spotifyImage struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type spotifySearchResponse struct {
	Data struct {
		SearchV2 struct {
			TopResultsV2 struct {
				ItemsV2 []struct {
					Item struct {
						Data struct {
							URI string `json:"uri"`
						} `json:"data"`
					} `json:"item"`
				} `json:"itemsV2"`
			} `json:"topResultsV2"`
			TracksV2 struct {
				Items []struct {
					Item struct {
						Data spotifyTrackData `json:"data"`
					} `json:"item"`
				} `json:"items"`
			} `json:"tracksV2"`
			AlbumsV2 struct {
				Items []struct {
					Data spotifyAlbumData `json:"data"`
				} `json:"items"`
			} `json:"albumsV2"`
			Artists struct {
				Items []struct {
					Data spotifyArtistData `json:"data"`
				} `json:"items"`
			} `json:"artists"`
		} `json:"searchV2"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

type spotifyTrackData struct {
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
		ID       string `json:"id"`
		Name     string `json:"name"`
		URI      string `json:"uri"`
		CoverArt struct {
			Sources []spotifyImage `json:"sources"`
		} `json:"coverArt"`
	} `json:"albumOfTrack"`
	Artists struct {
		Items []spotifyArtistRef `json:"items"`
	} `json:"artists"`
}

type spotifyAlbumData struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	URI      string `json:"uri"`
	Type     string `json:"type"`
	CoverArt struct {
		Sources []spotifyImage `json:"sources"`
	} `json:"coverArt"`
	Artists struct {
		Items []spotifyArtistRef `json:"items"`
	} `json:"artists"`
	Date struct {
		Year int `json:"year"`
	} `json:"date"`
}

type spotifyArtistData struct {
	ID      string `json:"id"`
	URI     string `json:"uri"`
	Profile struct {
		Name string `json:"name"`
	} `json:"profile"`
	Visuals struct {
		AvatarImage struct {
			Sources []spotifyImage `json:"sources"`
		} `json:"avatarImage"`
	} `json:"visuals"`
}

type spotifyArtistRef struct {
	Profile struct {
		Name string `json:"name"`
	} `json:"profile"`
	URI string `json:"uri"`
}

var spotifyRecordTypes = core.RecordTypeVocabulary{
	"album":       core.RecordTypeAlbum,
	"single":      core.RecordTypeSingle,
	"ep":          core.RecordTypeEP,
	"compilation": core.RecordTypeCompilation,
}

const (
	spotifyExplicitLabel = "EXPLICIT"
	topResultsRequested  = 5
)

func spotifyExplicit(label string) *bool {
	if label == spotifyExplicitLabel {
		return core.BoolPtr(true)
	}
	return nil
}

func spotifyContributors(artists []spotifyArtistRef) []core.Contributor {
	var out []core.Contributor
	for _, a := range artists {
		name := strings.TrimSpace(a.Profile.Name)
		if name == "" {
			continue
		}
		id := spotifyIDFromURI(a.URI)
		if a.URI == "" {
			id = ""
		}
		role := core.ContributorFeatured
		if len(out) == 0 {
			role = core.ContributorMain
		}
		out = append(out, core.Contributor{ProviderID: core.ProviderExternalID(id), Name: name, Role: role})
	}
	return out
}

func spotifyBestImage(sources []spotifyImage) string {
	best, bestWidth := "", -1
	for _, s := range sources {
		if s.Width > bestWidth {
			bestWidth, best = s.Width, s.URL
		}
	}
	return best
}

func spotifyIDFromURI(uri string) string {
	i := strings.LastIndex(uri, ":")
	if i < 0 {
		return uri
	}
	return uri[i+1:]
}

func mapSpotifyTrack(t spotifyTrackData) (core.SearchResult, bool) {
	if strings.TrimSpace(t.Name) == "" {
		return core.SearchResult{}, false
	}
	id := t.ID
	if id == "" {
		id = spotifyIDFromURI(t.URI)
	}
	artist := ""
	if len(t.Artists.Items) > 0 {
		artist = t.Artists.Items[0].Profile.Name
	}

	r := core.NewProviderResult(core.ResultKindTrack, t.Name, artist,
		spotifyBestImage(t.AlbumOfTrack.CoverArt.Sources),
		core.ProviderLink{Provider: core.ProviderSpotify, ExternalID: core.ProviderExternalID(id), URL: "https://open.spotify.com/track/" + id},
		core.Extras{})
	r.Album = t.AlbumOfTrack.Name
	r.Explicit = spotifyExplicit(t.ContentRating.Label)
	r.Contributors = spotifyContributors(t.Artists.Items)
	if t.Duration.TotalMilliseconds > 0 {
		r.Duration = music.TrackLengthFromMillis(t.Duration.TotalMilliseconds)
	}
	return r, true
}

func mapSpotifyAlbum(al spotifyAlbumData) (core.SearchResult, bool) {
	if strings.TrimSpace(al.Name) == "" {
		return core.SearchResult{}, false
	}
	id := al.ID
	if id == "" {
		id = spotifyIDFromURI(al.URI)
	}
	artist := ""
	if len(al.Artists.Items) > 0 {
		artist = al.Artists.Items[0].Profile.Name
	}
	r := core.NewProviderResult(core.ResultKindAlbum, al.Name, artist,
		spotifyBestImage(al.CoverArt.Sources),
		core.ProviderLink{Provider: core.ProviderSpotify, ExternalID: core.ProviderExternalID(id), URL: "https://open.spotify.com/album/" + id},
		core.Extras{})
	r.RecordType = spotifyRecordTypes.Parse(al.Type)
	if al.Date.Year > 0 {
		r.Year = al.Date.Year
	}
	return r, true
}

func mapSpotifyArtist(ar spotifyArtistData) (core.SearchResult, bool) {
	if strings.TrimSpace(ar.Profile.Name) == "" {
		return core.SearchResult{}, false
	}
	id := ar.ID
	if id == "" {
		id = spotifyIDFromURI(ar.URI)
	}
	return core.NewProviderResult(core.ResultKindArtist, ar.Profile.Name, "",
		spotifyBestImage(ar.Visuals.AvatarImage.Sources),
		core.ProviderLink{Provider: core.ProviderSpotify, ExternalID: core.ProviderExternalID(id), URL: "https://open.spotify.com/artist/" + id},
		core.Extras{}), true
}
