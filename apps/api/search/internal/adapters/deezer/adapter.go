package deezer

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/adapters/providers"
	"altune/api/search/internal/core"
	"altune/api/shared/logging"
	"altune/api/shared/redact"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strings"
)

const deezerAPIBaseURL = "https://api.deezer.com"

type DeezerAdapter struct {
	client *http.Client
}

func NewDeezerAdapter(client *http.Client) *DeezerAdapter {
	return &DeezerAdapter{client: client}
}

func (a *DeezerAdapter) Name() core.Provider { return core.ProviderDeezer }

func (a *DeezerAdapter) SupportedKinds() map[core.ResultKind]bool {
	return providers.AllSearchKinds()
}

func (a *DeezerAdapter) Search(ctx context.Context, query string, kinds map[core.ResultKind]bool) ([]core.SearchResult, error) {
	return providers.SearchAcrossKinds(ctx, a.Name().String(), query, kinds, a.SupportedKinds(),
		func(ctx context.Context, kind core.ResultKind) ([]core.SearchResult, error) {
			return a.searchKind(ctx, query, kind)
		})
}

func (a *DeezerAdapter) SearchStructured(ctx context.Context, artist, track string, kinds map[core.ResultKind]bool) ([]core.SearchResult, error) {
	var results []core.SearchResult
	for kind := range kinds {
		if !a.SupportedKinds()[kind] {
			continue
		}
		q := deezerStructuredQuery(artist, track, kind)
		items, err := a.searchKind(ctx, q, kind)
		if err != nil {
			continue
		}
		results = append(results, items...)
	}
	return results, nil
}

func deezerStripQuotes(s string) string {
	return strings.ReplaceAll(s, `"`, "")
}

func deezerStructuredQuery(artist, track string, kind core.ResultKind) string {
	switch kind {
	case core.ResultKindTrack:
		return "artist:" + providers.DslQuote(deezerStripQuotes(artist)) + " track:" + providers.DslQuote(deezerStripQuotes(track))
	case core.ResultKindAlbum:
		return "artist:" + providers.DslQuote(deezerStripQuotes(artist)) + " album:" + providers.DslQuote(deezerStripQuotes(track))
	case core.ResultKindArtist:
		return artist
	case core.ResultKindUnknown, core.ResultKindPlaylist:
		return artist + " " + track
	}
	return artist + " " + track
}

func (a *DeezerAdapter) searchKind(ctx context.Context, query string, kind core.ResultKind) ([]core.SearchResult, error) {
	endpoint := deezerSearchEndpoint(kind)
	if endpoint == "" {
		return nil, fmt.Errorf("unsupported kind")
	}

	u := fmt.Sprintf(deezerAPIBaseURL+"/search/%s?q=%s&limit=15&order=RANKING", endpoint, url.QueryEscape(query))

	var body deezerSearchResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return nil, err
	}

	var results []core.SearchResult
	for _, item := range body.Data {
		results = append(results, mapDeezerResult(item, kind))
	}
	return results, nil
}

func deezerSearchEndpoint(kind core.ResultKind) string {
	switch kind {
	case core.ResultKindTrack:
		return "track"
	case core.ResultKindAlbum:
		return "album"
	case core.ResultKindArtist:
		return "artist"
	case core.ResultKindUnknown, core.ResultKindPlaylist:
		return ""
	}
	return ""
}

type deezerAPIError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func (e *deezerAPIError) Error() string {
	return fmt.Sprintf("deezer api error %d (%s): %s", e.Code, e.Type, e.Message)
}

const deezerQuotaErrorCode = 4

func (e *deezerAPIError) RateLimited() bool { return e.Code == deezerQuotaErrorCode }

func (e *deezerAPIError) UpstreamStatus() int {
	if e.RateLimited() {
		return http.StatusTooManyRequests
	}
	return 0
}

func (a *DeezerAdapter) Resolve(ctx context.Context, kind core.ResultKind, title, subtitle, mbid string) (string, error) {
	query := title
	if subtitle != "" {
		query = subtitle + " " + title
	}
	endpoint := deezerSearchEndpoint(kind)
	if endpoint == "" {
		endpoint = "track"
	}

	u := fmt.Sprintf(deezerAPIBaseURL+"/search/%s?q=%s&limit=1", endpoint, url.QueryEscape(query))
	var body deezerSearchResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return providers.ArtworkFailure(core.ProviderDeezer, err)
	}
	for _, item := range body.Data {
		var img string
		switch {
		case item.Album != nil && item.Album.CoverXL != "":
			img = item.Album.CoverXL
		case item.Album != nil && item.Album.CoverBig != "":
			img = item.Album.CoverBig
		case item.CoverXL != "":
			img = item.CoverXL
		case item.CoverBig != "":
			img = item.CoverBig
		case item.PictureXL != "":
			img = item.PictureXL
		case item.PictureBig != "":
			img = item.PictureBig
		}
		if img != "" && !isDeezerPlaceholder(img) {
			return img, nil
		}
	}
	return "", nil
}

func (*DeezerAdapter) ArtworkSource() core.Provider { return core.ProviderDeezer }

func (a *DeezerAdapter) FetchCharts(ctx context.Context, limit int) ([]core.SpellingHintsEntry, error) {
	var entries []core.SpellingHintsEntry
	for _, kind := range []string{"tracks", "artists", "albums"} {
		items, err := a.fetchChartKind(ctx, kind, limit)
		if err != nil {
			continue
		}
		entries = append(entries, items...)
	}
	return entries, nil
}

func (a *DeezerAdapter) fetchChartKind(
	ctx context.Context,
	kind string,
	limit int,
) ([]core.SpellingHintsEntry, error) {
	u := fmt.Sprintf(
		deezerAPIBaseURL+"/chart/0/%s?limit=%d",
		kind, limit,
	)
	return a.fetchChartEntries(ctx, u, kind)
}

func (a *DeezerAdapter) fetchChartEntries(
	ctx context.Context,
	u string,
	kind string,
) ([]core.SpellingHintsEntry, error) {
	var body deezerSearchResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return nil, err
	}
	return mapDeezerChartItems(body.Data, kind), nil
}

func (a *DeezerAdapter) GetAlbumTracks(ctx context.Context, _ core.Provider, externalID string) ([]core.SearchResult, error) {
	return a.fetchAllPages(ctx, "/album/%s/tracks", externalID, core.ResultKindTrack, deezerMaxAlbumTrackPages, "deezer.album_tracks_page_failed")
}

func (a *DeezerAdapter) GetArtistTopTracks(ctx context.Context, _ core.Provider, externalID string) ([]core.SearchResult, error) {
	u := fmt.Sprintf(deezerAPIBaseURL+"/artist/%s/top?limit=10", url.PathEscape(externalID))
	return a.fetchList(ctx, u, func(item deezerItem) core.SearchResult {
		return mapDeezerResult(item, core.ResultKindTrack)
	})
}

func (a *DeezerAdapter) GetArtistAlbums(ctx context.Context, _ core.Provider, externalID string) ([]core.SearchResult, error) {
	return a.fetchAllPages(ctx, "/artist/%s/albums", externalID, core.ResultKindAlbum, deezerMaxDiscographyPages, "deezer.artist_albums_page_failed")
}

func (a *DeezerAdapter) fetchAllPages(ctx context.Context, pathFormat, externalID string, kind core.ResultKind, maxPages int, failedEvent string) ([]core.SearchResult, error) {
	return providers.FetchPaged(maxPages,
		func(page int) ([]core.SearchResult, bool, error) {
			u := fmt.Sprintf(deezerAPIBaseURL+pathFormat+"?limit=%d&index=%d",
				url.PathEscape(externalID), deezerPageSize, page*deezerPageSize)
			var body deezerSearchResponse
			if err := a.getJSON(ctx, u, &body); err != nil {
				return nil, false, err
			}
			items := make([]core.SearchResult, 0, len(body.Data))
			for _, item := range body.Data {
				items = append(items, mapDeezerResult(item, kind))
			}
			return items, body.NextPageURL != "", nil
		},
		func(page int, err error) {
			slog.WarnContext(ctx, failedEvent,
				"provider", core.ProviderDeezer.String(), "id", externalID, "page", page, logging.KeyError, redact.Secrets(err.Error()))
		})
}

func (a *DeezerAdapter) fetchList(ctx context.Context, u string, mapper func(deezerItem) core.SearchResult) ([]core.SearchResult, error) {
	var body deezerSearchResponse
	if err := a.getJSON(ctx, u, &body); err != nil {
		return nil, err
	}

	var results []core.SearchResult
	for _, item := range body.Data {
		results = append(results, mapper(item))
	}
	return results, nil
}

func (a *DeezerAdapter) ResolveID(
	ctx context.Context,
	kind core.ResultKind,
	artist, title string,
) (string, error) {
	if kind != core.ResultKindTrack && kind != core.ResultKindAlbum {
		return "", nil
	}
	if strings.TrimSpace(title) == "" {
		return "", nil
	}
	results, err := a.searchKind(ctx, deezerStructuredQuery(artist, title, kind), kind)
	if err != nil {
		return "", err
	}
	for _, r := range results {
		if len(r.Sources) > 0 && r.Sources[0].ExternalID != "" {
			return string(r.Sources[0].ExternalID), nil
		}
	}
	return "", nil
}

func (a *DeezerAdapter) Lookup(
	ctx context.Context,
	kind core.ResultKind,
	id string,
) (core.DeezerEnrichment, error) {
	switch kind {
	case core.ResultKindTrack:
		return a.lookupTrackDetail(ctx, id)
	case core.ResultKindAlbum:
		return a.lookupAlbumDetail(ctx, id)
	case core.ResultKindUnknown, core.ResultKindArtist, core.ResultKindPlaylist:
		return core.EmptyDeezerEnrichment(), nil
	}
	return core.EmptyDeezerEnrichment(), nil
}

func (a *DeezerAdapter) lookupTrackDetail(ctx context.Context, id string) (core.DeezerEnrichment, error) {
	var detail struct {
		BPM          float64             `json:"bpm"`
		Gain         float64             `json:"gain"`
		Explicit     bool                `json:"explicit_lyrics"`
		Contributors []deezerContributor `json:"contributors"`
	}
	u := fmt.Sprintf(deezerAPIBaseURL+"/track/%s", url.PathEscape(id))
	if err := a.getJSON(ctx, u, &detail); err != nil {
		return core.EmptyDeezerEnrichment(), err
	}
	e := core.EmptyDeezerEnrichment()
	e.BPM = int(math.Round(detail.BPM))
	e.Gain = detail.Gain
	e.Explicit = detail.Explicit
	e.Featured = extractDeezerFeatured(detail.Contributors)
	return e, nil
}

func (a *DeezerAdapter) lookupAlbumDetail(ctx context.Context, id string) (core.DeezerEnrichment, error) {
	var detail struct {
		UPC        string `json:"upc"`
		Label      string `json:"label"`
		RecordType string `json:"record_type"`
		Genres     struct {
			Data []struct {
				Name string `json:"name"`
			} `json:"data"`
		} `json:"genres"`
		Contributors []deezerContributor `json:"contributors"`
	}
	u := fmt.Sprintf(deezerAPIBaseURL+"/album/%s", url.PathEscape(id))
	if err := a.getJSON(ctx, u, &detail); err != nil {
		return core.EmptyDeezerEnrichment(), err
	}
	e := core.EmptyDeezerEnrichment()
	e.UPC = strings.TrimSpace(detail.UPC)
	e.Label = strings.TrimSpace(detail.Label)
	e.RecordType = core.RecordType(strings.TrimSpace(detail.RecordType))
	e.Genres = dedupeDeezerGenres(detail.Genres.Data)
	e.Featured = extractDeezerFeatured(detail.Contributors)
	return e, nil
}

func (a *DeezerAdapter) getJSON(ctx context.Context, u string, dst any) error {
	ctx, refusals := outbound.TrackRefusals(ctx)
	var raw json.RawMessage
	if err := outbound.GetJSON(ctx, a.client, u, &raw); err != nil {
		return err
	}
	apiErr := deezerEnvelopeError(raw)
	if apiErr != nil && apiErr.RateLimited() {
		refusals.Report()
	}
	if apiErr != nil {
		return apiErr
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("decode deezer response: %w", err)
	}
	return nil
}

func deezerEnvelopeError(raw json.RawMessage) *deezerAPIError {
	var envelope struct {
		Error *deezerAPIError `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		envelope.Error = nil
	}
	return envelope.Error
}

func (a *DeezerAdapter) LookupTrackFeatured(ctx context.Context, trackID string) ([]core.FeaturedArtist, error) {
	var detail struct {
		Contributors []deezerContributor `json:"contributors"`
	}
	u := fmt.Sprintf(deezerAPIBaseURL+"/track/%s", url.PathEscape(trackID))
	if err := a.getJSON(ctx, u, &detail); err != nil {
		return nil, err
	}
	return extractDeezerFeatured(detail.Contributors), nil
}

const deezerMaxAlbumTrackPages = 5

const (
	deezerMaxDiscographyPages = 5
	deezerPageSize            = 100
)
