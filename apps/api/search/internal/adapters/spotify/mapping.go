package spotify

import (
	"altune/api/search/internal/domain"
	"altune/api/shared/music"
	"strings"
)

func markSpotifyTopPick(results []domain.SearchResult, uri string) bool {
	kind, ok := spotifyKindFromURI(uri)
	if !ok {
		return false
	}
	id := spotifyIDFromURI(uri)
	for i := range results {
		if results[i].Kind == kind && results[i].Sources[0].ExternalID == domain.ProviderExternalID(id) {
			results[i].Extras.TopPick = true
			return true
		}
	}
	return false
}

func spotifyKindFromURI(uri string) (domain.ResultKind, bool) {
	switch {
	case strings.HasPrefix(uri, "spotify:artist:"):
		return domain.ResultKindArtist, true
	case strings.HasPrefix(uri, "spotify:album:"):
		return domain.ResultKindAlbum, true
	case strings.HasPrefix(uri, "spotify:track:"):
		return domain.ResultKindTrack, true
	}
	return domain.ResultKindUnknown, false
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

var spotifyRecordTypes = domain.RecordTypeVocabulary{
	"album":       domain.RecordTypeAlbum,
	"single":      domain.RecordTypeSingle,
	"ep":          domain.RecordTypeEP,
	"compilation": domain.RecordTypeCompilation,
}

const (
	spotifyExplicitLabel = "EXPLICIT"
	topResultsRequested  = 5
)

func spotifyExplicit(label string) *bool {
	if label == spotifyExplicitLabel {
		return domain.BoolPtr(true)
	}
	return nil
}

func spotifyContributors(artists []spotifyArtistRef) []domain.Contributor {
	var out []domain.Contributor
	for _, a := range artists {
		name := strings.TrimSpace(a.Profile.Name)
		if name == "" {
			continue
		}
		id := spotifyIDFromURI(a.URI)
		if a.URI == "" {
			id = ""
		}
		role := domain.ContributorFeatured
		if len(out) == 0 {
			role = domain.ContributorMain
		}
		out = append(out, domain.Contributor{ProviderID: domain.ProviderExternalID(id), Name: name, Role: role})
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

func mapSpotifyTrack(t spotifyTrackData) (domain.SearchResult, bool) {
	if strings.TrimSpace(t.Name) == "" {
		return domain.SearchResult{}, false
	}
	id := t.ID
	if id == "" {
		id = spotifyIDFromURI(t.URI)
	}
	artist := ""
	if len(t.Artists.Items) > 0 {
		artist = t.Artists.Items[0].Profile.Name
	}

	r := domain.NewProviderResult(domain.ResultKindTrack, t.Name, artist,
		spotifyBestImage(t.AlbumOfTrack.CoverArt.Sources),
		domain.ProviderLink{Provider: domain.ProviderSpotify, ExternalID: domain.ProviderExternalID(id), URL: "https://open.spotify.com/track/" + id},
		domain.Extras{})
	r.Album = t.AlbumOfTrack.Name
	r.Explicit = spotifyExplicit(t.ContentRating.Label)
	r.Contributors = spotifyContributors(t.Artists.Items)
	if t.Duration.TotalMilliseconds > 0 {
		r.Duration = music.TrackLengthFromMillis(t.Duration.TotalMilliseconds)
	}
	return r, true
}

func mapSpotifyAlbum(al spotifyAlbumData) (domain.SearchResult, bool) {
	if strings.TrimSpace(al.Name) == "" {
		return domain.SearchResult{}, false
	}
	id := al.ID
	if id == "" {
		id = spotifyIDFromURI(al.URI)
	}
	artist := ""
	if len(al.Artists.Items) > 0 {
		artist = al.Artists.Items[0].Profile.Name
	}
	r := domain.NewProviderResult(domain.ResultKindAlbum, al.Name, artist,
		spotifyBestImage(al.CoverArt.Sources),
		domain.ProviderLink{Provider: domain.ProviderSpotify, ExternalID: domain.ProviderExternalID(id), URL: "https://open.spotify.com/album/" + id},
		domain.Extras{})
	r.RecordType = spotifyRecordTypes.Parse(al.Type)
	if al.Date.Year > 0 {
		r.Year = al.Date.Year
	}
	return r, true
}

func mapSpotifyArtist(ar spotifyArtistData) (domain.SearchResult, bool) {
	if strings.TrimSpace(ar.Profile.Name) == "" {
		return domain.SearchResult{}, false
	}
	id := ar.ID
	if id == "" {
		id = spotifyIDFromURI(ar.URI)
	}
	return domain.NewProviderResult(domain.ResultKindArtist, ar.Profile.Name, "",
		spotifyBestImage(ar.Visuals.AvatarImage.Sources),
		domain.ProviderLink{Provider: domain.ProviderSpotify, ExternalID: domain.ProviderExternalID(id), URL: "https://open.spotify.com/artist/" + id},
		domain.Extras{}), true
}
