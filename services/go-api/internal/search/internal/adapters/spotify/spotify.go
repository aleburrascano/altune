package spotify

import (
	"altune/go-api/internal/platform/outbound"
	"altune/go-api/internal/search/internal/adapters/providers"
	"altune/go-api/internal/search/internal/domain"
	"altune/go-api/internal/shared/clock"
	"altune/go-api/internal/shared/music"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type SpotifyAdapter struct {
	client   *http.Client
	resolver *spotifyTokenResolver
}

const (
	spotifyUserAgent         = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	spotifyWebPlayerClientID = "d8a5ed958d274c2e8ee717e6a4b0971d"
	spotifyClientVersion     = "1.2.95.397.gd60c55ec"
	spotifySearchTimeout     = 5 * time.Second
	spotifyPathfinderURL     = "https://api-partner.spotify.com/pathfinder/v2/query"
	spotifySearchQueryHash   = "db61238974d27839a136c9dc02bfdbe3fab7635f21cf85976ebff9a1ee281345"
)

func NewSpotifyAdapter(client *http.Client, now clock.Func) *SpotifyAdapter {
	return &SpotifyAdapter{client: client, resolver: newSpotifyTokenResolver(client, now)}
}

func (a *SpotifyAdapter) Name() domain.ProviderName { return domain.ProviderSpotify }

func (a *SpotifyAdapter) SupportedKinds() map[domain.ResultKind]bool {
	return providers.AllSearchKinds()
}

func (a *SpotifyAdapter) SearchTimeout() time.Duration { return spotifySearchTimeout }

func (a *SpotifyAdapter) Search(ctx context.Context, query string, kinds map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	results, err := providers.WithAuthRetry(ctx, a.resolver.CachedResolver,
		func(ctx context.Context, sess *spotifySession) ([]domain.SearchResult, int, error) {
			return a.doSearch(ctx, sess, query)
		})
	if err != nil {
		return nil, err
	}

	out := make([]domain.SearchResult, 0, len(results))
	for _, r := range results {
		if kinds[r.Kind] {
			out = append(out, r)
		}
	}
	return out, nil
}

func (a *SpotifyAdapter) doSearch(ctx context.Context, sess *spotifySession, query string) ([]domain.SearchResult, int, error) {
	payload, err := json.Marshal(spotifySearchRequest{
		Variables: spotifySearchVariables{
			SearchTerm:                     query,
			Limit:                          10,
			NumberOfTopResults:             topResultsRequested,
			IncludeAudiobooks:              false,
			IncludeArtistHasConcertsField:  false,
			IncludePreReleases:             false,
			IncludeAlbumPreReleases:        false,
			IncludeAuthors:                 false,
			IncludeEpisodeContentRatingsV2: false,
			SectionFilters:                 []string{"GENERIC"},
		},
		OperationName: "searchDesktop",
		Extensions: spotifyExtensions{
			PersistedQuery: spotifyPersistedQuery{Version: 1, Sha256Hash: spotifySearchQueryHash},
		},
	})
	if err != nil {
		return nil, 0, fmt.Errorf("encode the spotify search request: %w", err)
	}

	var body spotifySearchResponse
	status, err := outbound.PostJSON(ctx, a.client, spotifyPathfinderURL, payload, &body, spotifyPathfinderHeaders(sess)...)
	if err != nil {
		return nil, status, err
	}

	if len(body.Errors) > 0 {
		return nil, status, fmt.Errorf("spotify graphql error: %s", body.Errors[0].Message)
	}

	sv2 := body.Data.SearchV2
	results := make([]domain.SearchResult, 0, len(sv2.TracksV2.Items)+len(sv2.AlbumsV2.Items)+len(sv2.Artists.Items))
	for _, t := range sv2.TracksV2.Items {
		if r, ok := mapSpotifyTrack(t.Item.Data); ok {
			results = append(results, r)
		}
	}
	for _, al := range sv2.AlbumsV2.Items {
		if r, ok := mapSpotifyAlbum(al.Data); ok {
			results = append(results, r)
		}
	}
	for _, ar := range sv2.Artists.Items {
		if r, ok := mapSpotifyArtist(ar.Data); ok {
			results = append(results, r)
		}
	}
	for _, top := range sv2.TopResultsV2.ItemsV2 {
		if markSpotifyTopPick(results, top.Item.Data.URI) {
			break
		}
	}
	return results, status, nil
}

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

func spotifyPathfinderHeaders(sess *spotifySession) []outbound.ReqOption {
	return []outbound.ReqOption{
		outbound.WithHeader("Content-Type", "application/json;charset=UTF-8"),
		outbound.WithHeader("Accept", "application/json"),
		outbound.WithHeader("Authorization", "Bearer "+sess.accessToken),
		outbound.WithHeader("client-token", sess.clientToken),
		outbound.WithHeader("app-platform", "WebPlayer"),
		outbound.WithHeader("User-Agent", spotifyUserAgent),
	}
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

func (*SpotifyAdapter) ArtworkSource() domain.ProviderKey { return domain.ProviderKeySpotify }
