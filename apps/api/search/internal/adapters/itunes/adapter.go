package itunes

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/domain"
	"altune/api/shared/music"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const itunesAPIBaseURL = "https://itunes.apple.com"

type ITunesAdapter struct {
	client *http.Client
}

func NewITunesAdapter(client *http.Client) *ITunesAdapter {
	return &ITunesAdapter{client: client}
}

const itunesSearchTimeout = 4 * time.Second

const itunesUserAgent = "Altune/1.0 (music manager; self-hosted)"

func (a *ITunesAdapter) SearchTimeout() time.Duration { return itunesSearchTimeout }

func (a *ITunesAdapter) Name() domain.Provider { return domain.ProviderITunes }

func (a *ITunesAdapter) SupportedKinds() map[domain.ResultKind]bool {
	return providers.AllSearchKinds()
}

func (a *ITunesAdapter) Search(ctx context.Context, query string, kinds map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	return providers.SearchAcrossKinds(ctx, a.Name().String(), query, kinds, a.SupportedKinds(),
		func(ctx context.Context, kind domain.ResultKind) ([]domain.SearchResult, error) {
			return a.searchKind(ctx, query, kind)
		})
}

func (a *ITunesAdapter) searchKind(ctx context.Context, query string, kind domain.ResultKind) ([]domain.SearchResult, error) {
	entity := itunesEntity(kind)
	u := fmt.Sprintf(itunesAPIBaseURL+"/search?term=%s&entity=%s&country=US&limit=200", url.QueryEscape(query), entity)

	var body itunesResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return nil, err
	}

	var results []domain.SearchResult
	for _, item := range body.Results {
		results = append(results, mapITunesResult(item, kind))
	}
	return results, nil
}

func itunesEntity(kind domain.ResultKind) string {
	switch kind {
	case domain.ResultKindTrack:
		return "song"
	case domain.ResultKindAlbum:
		return "album"
	case domain.ResultKindArtist:
		return "musicArtist"
	case domain.ResultKindUnknown, domain.ResultKindPlaylist:
		return "song"
	}
	return "song"
}

func mapITunesResult(item itunesItem, kind domain.ResultKind) domain.SearchResult {
	artworkURL := upscaleArtwork(item.ArtworkURL100, iTunesListArtworkSize)

	extras := domain.Extras{Genre: item.PrimaryGenreName}

	var title, subtitle string
	switch kind {
	case domain.ResultKindTrack:
		title = item.TrackName
		subtitle = item.ArtistName
		extras.Album = item.CollectionName
		extras.PreviewURL = item.PreviewURL
	case domain.ResultKindAlbum:
		title = StripAlbumTypeSuffix(item.CollectionName)
		subtitle = item.ArtistName
		extras.Copyright = item.Copyright
	case domain.ResultKindArtist:
		title = item.ArtistName
	case domain.ResultKindUnknown, domain.ResultKindPlaylist:
	}

	externalID, sourceURL := itunesSourceRef(item, kind)
	r := domain.NewProviderResult(kind, title, subtitle, artworkURL,
		domain.ProviderLink{Provider: domain.ProviderITunes, ExternalID: domain.ProviderExternalID(externalID), URL: sourceURL},
		extras)
	switch kind {
	case domain.ResultKindAlbum:
		r.RecordType = iTunesRecordType(item.CollectionName)
		r.TrackCount = item.TrackCount
		r.ReleaseDate = item.ReleaseDate
	case domain.ResultKindTrack:
		r.Album = item.CollectionName
		r.ReleaseDate = item.ReleaseDate
		r.TrackPosition = domain.TrackPosition{Disc: item.DiscNumber, Track: item.TrackNumber}
		if item.TrackExplicitness == "explicit" {
			r.Explicit = domain.BoolPtr(true)
		}
		if item.TrackTimeMillis > 0 {
			r.Duration = music.TrackLengthFromMillis(item.TrackTimeMillis)
		}
	case domain.ResultKindUnknown, domain.ResultKindArtist, domain.ResultKindPlaylist:
	}
	return r
}

func itunesSourceRef(item itunesItem, kind domain.ResultKind) (id, sourceURL string) {
	switch kind {
	case domain.ResultKindAlbum:
		return fmt.Sprintf("%d", item.CollectionID), item.CollectionViewURL
	case domain.ResultKindArtist:
		return fmt.Sprintf("%d", item.ArtistID), item.ArtistViewURL
	case domain.ResultKindUnknown, domain.ResultKindTrack, domain.ResultKindPlaylist:
		return fmt.Sprintf("%d", item.TrackID), item.TrackViewURL
	}
	return fmt.Sprintf("%d", item.TrackID), item.TrackViewURL
}

type itunesResponse struct {
	Results []itunesItem `json:"results"`
}

type itunesItem struct {
	WrapperType       string `json:"wrapperType"`
	TrackID           int64  `json:"trackId"`
	TrackName         string `json:"trackName"`
	ArtistID          int64  `json:"artistId"`
	ArtistName        string `json:"artistName"`
	CollectionID      int64  `json:"collectionId"`
	CollectionName    string `json:"collectionName"`
	TrackViewURL      string `json:"trackViewUrl"`
	CollectionViewURL string `json:"collectionViewUrl"`
	ArtistViewURL     string `json:"artistViewUrl"`
	ArtworkURL100     string `json:"artworkUrl100"`
	PreviewURL        string `json:"previewUrl"`
	TrackTimeMillis   int64  `json:"trackTimeMillis"`
	TrackCount        int    `json:"trackCount"`
	TrackNumber       int    `json:"trackNumber"`
	DiscNumber        int    `json:"discNumber"`
	ReleaseDate       string `json:"releaseDate"`
	PrimaryGenreName  string `json:"primaryGenreName"`
	Copyright         string `json:"copyright"`
	TrackExplicitness string `json:"trackExplicitness"`
}

func (a *ITunesAdapter) getJSON(ctx context.Context, u string, dst any) error {
	return outbound.GetJSON(ctx, a.client, u, dst, outbound.WithHeader("User-Agent", itunesUserAgent))
}

func upscaleArtwork(rawURL string, size int) string {
	return strings.Replace(rawURL, "100x100", fmt.Sprintf("%dx%d", size, size), 1)
}

const iTunesListArtworkSize = 600

const iTunesHeroArtworkSize = 1500

func (a *ITunesAdapter) Resolve(ctx context.Context, kind domain.ResultKind, title, subtitle, mbid string) (string, error) {
	query := title
	if subtitle != "" {
		query = subtitle + " " + title
	}
	entity := itunesEntity(kind)

	u := fmt.Sprintf(itunesAPIBaseURL+"/search?term=%s&entity=%s&country=US&limit=1", url.QueryEscape(query), entity)
	var body itunesResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return providers.ArtworkFailure(domain.ProviderITunes, err)
	}
	for _, item := range body.Results {
		art := upscaleArtwork(item.ArtworkURL100, iTunesHeroArtworkSize)
		if art != "" {
			return art, nil
		}
	}
	return "", nil
}

func (*ITunesAdapter) ArtworkSource() domain.Provider { return domain.ProviderITunes }

func (a *ITunesAdapter) GetAlbumTracks(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	return a.lookupContent(ctx, externalID, "song")
}

func (a *ITunesAdapter) GetArtistTopTracks(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	return a.lookupContent(ctx, externalID, "song")
}

func (a *ITunesAdapter) GetArtistAlbums(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	return a.lookupContent(ctx, externalID, "album")
}

func (a *ITunesAdapter) lookupContent(ctx context.Context, id, entity string) ([]domain.SearchResult, error) {
	u := fmt.Sprintf(
		itunesAPIBaseURL+"/lookup?id=%s&entity=%s&country=US&limit=50",
		url.QueryEscape(id), entity,
	)
	var body itunesResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return nil, err
	}

	targetWrapper, kind := itunesContentTarget(entity)
	results := make([]domain.SearchResult, 0, len(body.Results))
	for _, item := range body.Results {
		if item.WrapperType != targetWrapper {
			continue
		}
		results = append(results, mapITunesResult(item, kind))
	}
	return results, nil
}

func itunesContentTarget(entity string) (wrapperType string, kind domain.ResultKind) {
	if entity == "album" {
		return "collection", domain.ResultKindAlbum
	}
	return "track", domain.ResultKindTrack
}
