package itunes

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const itunesAPIBaseURL = "https://itunes.apple.com"

type ITunesAdapter struct {
	client *http.Client
}

func NewITunesAdapter(client *http.Client) *ITunesAdapter {
	return &ITunesAdapter{client: client}
}

const itunesUserAgent = "Altune/1.0 (music manager; self-hosted)"

func (a *ITunesAdapter) Name() core.Provider { return core.ProviderITunes }

func itunesEntity(kind core.ResultKind) string {
	switch kind {
	case core.ResultKindTrack:
		return "song"
	case core.ResultKindAlbum:
		return "album"
	case core.ResultKindArtist:
		return "musicArtist"
	case core.ResultKindUnknown, core.ResultKindPlaylist:
		return "song"
	}
	return "song"
}

func mapITunesResult(item itunesItem, kind core.ResultKind) core.SearchResult {
	artworkURL := upscaleArtwork(item.ArtworkURL100, iTunesListArtworkSize)

	extras := core.Extras{Genre: item.PrimaryGenreName}

	var title, subtitle string
	switch kind {
	case core.ResultKindTrack:
		title = item.TrackName
		subtitle = item.ArtistName
		extras.Album = item.CollectionName
		extras.PreviewURL = item.PreviewURL
	case core.ResultKindAlbum:
		title = StripAlbumTypeSuffix(item.CollectionName)
		subtitle = item.ArtistName
		extras.Copyright = item.Copyright
	case core.ResultKindArtist:
		title = item.ArtistName
	case core.ResultKindUnknown, core.ResultKindPlaylist:
	}

	externalID, sourceURL := itunesSourceRef(item, kind)
	r := core.NewProviderResult(kind, title, subtitle, artworkURL,
		core.ProviderLink{Provider: core.ProviderITunes, ExternalID: core.ProviderExternalID(externalID), URL: sourceURL},
		extras)
	switch kind {
	case core.ResultKindAlbum:
		r.RecordType = iTunesRecordType(item.CollectionName)
		r.TrackCount = item.TrackCount
		r.ReleaseDate = item.ReleaseDate
	case core.ResultKindTrack:
		r.Album = item.CollectionName
		r.ReleaseDate = item.ReleaseDate
		r.TrackPosition = core.TrackPosition{Disc: item.DiscNumber, Track: item.TrackNumber}
		if item.TrackExplicitness == "explicit" {
			r.Explicit = core.BoolPtr(true)
		}
		if item.TrackTimeMillis > 0 {
			r.Duration = music.TrackLengthFromMillis(item.TrackTimeMillis)
		}
	case core.ResultKindUnknown, core.ResultKindArtist, core.ResultKindPlaylist:
	}
	return r
}

func itunesSourceRef(item itunesItem, kind core.ResultKind) (id, sourceURL string) {
	switch kind {
	case core.ResultKindAlbum:
		return fmt.Sprintf("%d", item.CollectionID), item.CollectionViewURL
	case core.ResultKindArtist:
		return fmt.Sprintf("%d", item.ArtistID), item.ArtistViewURL
	case core.ResultKindUnknown, core.ResultKindTrack, core.ResultKindPlaylist:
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

func (a *ITunesAdapter) Resolve(ctx context.Context, kind core.ResultKind, title, subtitle, mbid string) (string, error) {
	query := title
	if subtitle != "" {
		query = subtitle + " " + title
	}
	entity := itunesEntity(kind)

	u := fmt.Sprintf(itunesAPIBaseURL+"/search?term=%s&entity=%s&country=US&limit=1", url.QueryEscape(query), entity)
	var body itunesResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return providers.ArtworkFailure(core.ProviderITunes, err)
	}
	for _, item := range body.Results {
		art := upscaleArtwork(item.ArtworkURL100, iTunesHeroArtworkSize)
		if art != "" {
			return art, nil
		}
	}
	return "", nil
}

func (*ITunesAdapter) ArtworkSource() core.Provider { return core.ProviderITunes }

func (a *ITunesAdapter) GetAlbumTracks(ctx context.Context, _ core.Provider, externalID string) ([]core.SearchResult, error) {
	return a.lookupContent(ctx, externalID, "song")
}

func (a *ITunesAdapter) GetArtistTopTracks(ctx context.Context, _ core.Provider, externalID string) ([]core.SearchResult, error) {
	return a.lookupContent(ctx, externalID, "song")
}

func (a *ITunesAdapter) GetArtistAlbums(ctx context.Context, _ core.Provider, externalID string) ([]core.SearchResult, error) {
	return a.lookupContent(ctx, externalID, "album")
}

func (a *ITunesAdapter) lookupContent(ctx context.Context, id, entity string) ([]core.SearchResult, error) {
	u := fmt.Sprintf(
		itunesAPIBaseURL+"/lookup?id=%s&entity=%s&country=US&limit=50",
		url.QueryEscape(id), entity,
	)
	var body itunesResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return nil, err
	}

	targetWrapper, kind := itunesContentTarget(entity)
	results := make([]core.SearchResult, 0, len(body.Results))
	for _, item := range body.Results {
		if item.WrapperType != targetWrapper {
			continue
		}
		results = append(results, mapITunesResult(item, kind))
	}
	return results, nil
}

func itunesContentTarget(entity string) (wrapperType string, kind core.ResultKind) {
	if entity == "album" {
		return "collection", core.ResultKindAlbum
	}
	return "track", core.ResultKindTrack
}
