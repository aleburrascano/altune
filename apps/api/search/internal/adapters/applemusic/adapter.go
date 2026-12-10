package applemusic

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/itunes"
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/domain"
	"altune/api/shared/clock"
	"altune/api/shared/music"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type AppleMusicAdapter struct {
	client      *http.Client
	resolver    *appleMusicTokenResolver
	searchURL   string
	catalogBase string
}

const (
	appleMusicStorefront    = "us"
	appleMusicSearchTimeout = 4 * time.Second
	appleMusicOrigin        = "https://music.apple.com"
	appleMusicUserAgent     = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	appleMusicArtworkSize   = 1000
)

func NewAppleMusicAdapter(client *http.Client, now clock.Func) *AppleMusicAdapter {
	if now == nil {
		panic("applemusic.NewAppleMusicAdapter: a clock is required")
	}
	base := fmt.Sprintf("https://api.music.apple.com/v1/catalog/%s", appleMusicStorefront)
	return &AppleMusicAdapter{
		client:      client,
		resolver:    newAppleMusicTokenResolver(client, now),
		searchURL:   base + "/search",
		catalogBase: base,
	}
}

func (a *AppleMusicAdapter) Name() domain.Provider { return domain.ProviderAppleMusic }

func (a *AppleMusicAdapter) SupportedKinds() map[domain.ResultKind]bool {
	return providers.AllSearchKinds()
}

func (a *AppleMusicAdapter) SearchTimeout() time.Duration { return appleMusicSearchTimeout }

func (a *AppleMusicAdapter) Search(ctx context.Context, query string, kinds map[domain.ResultKind]bool) ([]domain.SearchResult, error) {
	types := appleMusicTypesParam(kinds)
	if types == "" {
		return nil, nil
	}

	return providers.WithAuthRetry(ctx, a.resolver.CachedResolver,
		func(ctx context.Context, token string) ([]domain.SearchResult, int, error) {
			return a.doSearch(ctx, token, query, types)
		})
}

func appleMusicTypesParam(kinds map[domain.ResultKind]bool) string {
	var types []string
	if kinds[domain.ResultKindTrack] {
		types = append(types, "songs")
	}
	if kinds[domain.ResultKindAlbum] {
		types = append(types, "albums")
	}
	if kinds[domain.ResultKindArtist] {
		types = append(types, "artists")
	}
	return strings.Join(types, ",")
}

func (a *AppleMusicAdapter) doSearch(ctx context.Context, token, query, types string) ([]domain.SearchResult, int, error) {
	u := fmt.Sprintf("%s?term=%s&types=%s&limit=25", a.searchURL, url.QueryEscape(query), types)

	var body appleMusicSearchResponse
	status, err := a.getCatalogJSON(ctx, token, u, &body, "catalog search response")
	if err != nil {
		return nil, status, err
	}

	results := make([]domain.SearchResult, 0, len(body.Results.Songs.Data)+len(body.Results.Albums.Data)+len(body.Results.Artists.Data))
	for _, s := range body.Results.Songs.Data {
		results = append(results, mapAppleMusicSong(s))
	}
	for _, al := range body.Results.Albums.Data {
		results = append(results, mapAppleMusicAlbum(al))
	}
	for _, ar := range body.Results.Artists.Data {
		results = append(results, mapAppleMusicArtist(ar))
	}
	return results, status, nil
}

func (a *AppleMusicAdapter) GetAlbumTracks(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	songs, err := providers.WithAuthRetry(ctx, a.resolver.CachedResolver,
		func(ctx context.Context, token string) ([]appleMusicSong, int, error) {
			return a.fetchAlbumTracks(ctx, token, externalID)
		})
	if err != nil {
		return nil, err
	}
	out := make([]domain.SearchResult, 0, len(songs))
	for _, s := range songs {
		out = append(out, mapAppleMusicSong(s))
	}
	return out, nil
}

func (a *AppleMusicAdapter) fetchAlbumTracks(ctx context.Context, token, albumID string) ([]appleMusicSong, int, error) {
	u := fmt.Sprintf("%s/albums/%s/tracks?limit=100", a.catalogBase, url.PathEscape(albumID))
	var body appleMusicResultGroup[appleMusicSong]
	status, err := a.getCatalogJSON(ctx, token, u, &body, "album tracks response")
	if err != nil {
		return nil, status, err
	}
	return body.Data, status, nil
}

func (a *AppleMusicAdapter) getCatalogJSON(ctx context.Context, token, u string, dst any, what string) (int, error) {
	status, err := outbound.GetJSONWithStatus(ctx, a.client, u, dst,
		outbound.WithHeader("Authorization", "Bearer "+token),
		outbound.WithHeader("Origin", appleMusicOrigin),
		outbound.WithHeader("User-Agent", appleMusicUserAgent))
	if err != nil && status == http.StatusOK {
		return status, fmt.Errorf("decode %s: %w", what, err)
	}
	return status, err
}

type appleMusicSearchResponse struct {
	Results struct {
		Songs   appleMusicResultGroup[appleMusicSong]   `json:"songs"`
		Albums  appleMusicResultGroup[appleMusicAlbum]  `json:"albums"`
		Artists appleMusicResultGroup[appleMusicArtist] `json:"artists"`
	} `json:"results"`
}

type appleMusicResultGroup[T any] struct {
	Data []T `json:"data"`
}

type appleMusicArtwork struct {
	URL string `json:"url"`
}

type appleMusicSong struct {
	ID         string `json:"id"`
	Attributes struct {
		Name                 string            `json:"name"`
		ArtistName           string            `json:"artistName"`
		AlbumName            string            `json:"albumName"`
		Artwork              appleMusicArtwork `json:"artwork"`
		ComposerName         string            `json:"composerName"`
		GenreNames           []string          `json:"genreNames"`
		DurationInMillis     int64             `json:"durationInMillis"`
		DiscNumber           int               `json:"discNumber"`
		TrackNumber          int               `json:"trackNumber"`
		HasLyrics            bool              `json:"hasLyrics"`
		IsAppleDigitalMaster bool              `json:"isAppleDigitalMaster"`
		ISRC                 string            `json:"isrc"`
		ContentRating        string            `json:"contentRating"`
		Previews             []struct {
			URL string `json:"url"`
		} `json:"previews"`
		ReleaseDate string `json:"releaseDate"`
		URL         string `json:"url"`
	} `json:"attributes"`
}

type appleMusicAlbum struct {
	ID         string `json:"id"`
	Attributes struct {
		Name          string            `json:"name"`
		ArtistName    string            `json:"artistName"`
		Artwork       appleMusicArtwork `json:"artwork"`
		ContentRating string            `json:"contentRating"`
		Copyright     string            `json:"copyright"`
		GenreNames    []string          `json:"genreNames"`
		IsSingle      bool              `json:"isSingle"`
		RecordLabel   string            `json:"recordLabel"`
		ReleaseDate   string            `json:"releaseDate"`
		TrackCount    int               `json:"trackCount"`
		UPC           string            `json:"upc"`
		URL           string            `json:"url"`
	} `json:"attributes"`
}

type appleMusicArtist struct {
	ID         string `json:"id"`
	Attributes struct {
		Name           string            `json:"name"`
		Artwork        appleMusicArtwork `json:"artwork"`
		GenreNames     []string          `json:"genreNames"`
		EditorialNotes struct {
			Short string `json:"short"`
		} `json:"editorialNotes"`
		URL string `json:"url"`
	} `json:"attributes"`
}

func appleMusicArtworkURL(templateURL string, size int) string {
	if templateURL == "" {
		return ""
	}
	dim := strconv.Itoa(size)
	return strings.NewReplacer("{w}", dim, "{h}", dim).Replace(templateURL)
}

func mapAppleMusicSong(s appleMusicSong) domain.SearchResult {
	a := s.Attributes
	extras := domain.Extras{
		Composer:           a.ComposerName,
		Genre:              firstGenre(a.GenreNames),
		HasLyrics:          a.HasLyrics,
		AppleDigitalMaster: a.IsAppleDigitalMaster,
	}
	if len(a.Previews) > 0 {
		extras.PreviewURL = a.Previews[0].URL
	}

	r := domain.NewProviderResult(domain.ResultKindTrack, a.Name, a.ArtistName,
		appleMusicArtworkURL(a.Artwork.URL, appleMusicArtworkSize),
		domain.ProviderLink{Provider: domain.ProviderAppleMusic, ExternalID: domain.ProviderExternalID(s.ID), URL: a.URL},
		extras)
	r.ISRC = a.ISRC
	r.Album = a.AlbumName
	r.ReleaseDate = a.ReleaseDate
	r.TrackPosition = domain.TrackPosition{Disc: a.DiscNumber, Track: a.TrackNumber}
	if a.ContentRating == "explicit" {
		r.Explicit = domain.BoolPtr(true)
	}
	if a.DurationInMillis > 0 {
		r.Duration = music.TrackLengthFromMillis(a.DurationInMillis)
	}
	return r
}

func firstGenre(names []string) string {
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

func mapAppleMusicAlbum(al appleMusicAlbum) domain.SearchResult {
	a := al.Attributes
	extras := domain.Extras{Genre: firstGenre(a.GenreNames), Copyright: a.Copyright, RecordLabel: a.RecordLabel}

	r := domain.NewProviderResult(domain.ResultKindAlbum, itunes.StripAlbumTypeSuffix(a.Name), a.ArtistName,
		appleMusicArtworkURL(a.Artwork.URL, appleMusicArtworkSize),
		domain.ProviderLink{Provider: domain.ProviderAppleMusic, ExternalID: domain.ProviderExternalID(al.ID), URL: a.URL},
		extras)
	r.RecordType = domain.RecordTypeAlbum
	if a.IsSingle {
		r.RecordType = domain.RecordTypeSingle
	}
	r.ReleaseDate = a.ReleaseDate
	r.TrackCount = a.TrackCount
	r.UPC = a.UPC
	if a.ContentRating == "explicit" {
		r.Explicit = domain.BoolPtr(true)
	}
	return r
}

func mapAppleMusicArtist(ar appleMusicArtist) domain.SearchResult {
	a := ar.Attributes
	extras := domain.Extras{Genre: firstGenre(a.GenreNames), Bio: a.EditorialNotes.Short}

	return domain.NewProviderResult(domain.ResultKindArtist, a.Name, "",
		appleMusicArtworkURL(a.Artwork.URL, appleMusicArtworkSize),
		domain.ProviderLink{Provider: domain.ProviderAppleMusic, ExternalID: domain.ProviderExternalID(ar.ID), URL: a.URL},
		extras)
}

func (*AppleMusicAdapter) ArtworkSource() domain.Provider { return domain.ProviderAppleMusic }

const appleMusicContentLimit = 25

func (a *AppleMusicAdapter) GetArtistAlbums(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	u := fmt.Sprintf("%s/artists/%s/albums?limit=%d", a.catalogBase, url.PathEscape(externalID), appleMusicContentLimit)
	var body appleMusicResultGroup[appleMusicAlbum]
	if err := a.fetchCatalog(ctx, u, &body); err != nil {
		return nil, err
	}
	out := make([]domain.SearchResult, 0, len(body.Data))
	for _, al := range body.Data {
		out = append(out, mapAppleMusicAlbum(al))
	}
	return out, nil
}

func (a *AppleMusicAdapter) GetArtistTopTracks(ctx context.Context, _ domain.Provider, externalID string) ([]domain.SearchResult, error) {
	u := fmt.Sprintf("%s/artists/%s/view/top-songs?limit=%d", a.catalogBase, url.PathEscape(externalID), appleMusicContentLimit)
	var body appleMusicResultGroup[appleMusicSong]
	if err := a.fetchCatalog(ctx, u, &body); err != nil {
		return nil, err
	}
	out := make([]domain.SearchResult, 0, len(body.Data))
	for _, s := range body.Data {
		out = append(out, mapAppleMusicSong(s))
	}
	return out, nil
}

func (a *AppleMusicAdapter) SongsByISRC(ctx context.Context, isrc string) ([]domain.SearchResult, error) {
	u := fmt.Sprintf("%s/songs?filter[isrc]=%s", a.catalogBase, url.QueryEscape(isrc))
	var body appleMusicResultGroup[appleMusicSong]
	if err := a.fetchCatalog(ctx, u, &body); err != nil {
		return nil, err
	}
	out := make([]domain.SearchResult, 0, len(body.Data))
	for _, s := range body.Data {
		out = append(out, mapAppleMusicSong(s))
	}
	return out, nil
}

func (a *AppleMusicAdapter) fetchCatalog(ctx context.Context, u string, out any) error {
	_, err := providers.WithAuthRetry(ctx, a.resolver.CachedResolver,
		func(ctx context.Context, token string) (struct{}, int, error) {
			status, err := a.getCatalogJSON(ctx, token, u, out, "catalog response")
			return struct{}{}, status, err
		})
	return err
}
