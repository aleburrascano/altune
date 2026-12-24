package fansheets

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/core"
	"altune/api/search/internal/ports"
	"altune/api/shared/logging"
	"altune/api/shared/music"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	unreleasedcore "altune/api/search/internal/core/unreleased"
)

const (
	sheetsBaseURL  = "https://sheets.googleapis.com/v4/spreadsheets/"
	fieldsMask     = "sheets.data.rowData.values(formattedValue,hyperlink,textFormatRuns.format.link.uri)"
	hubRange       = "Artists!A:A"
	maxSheetBytes  = 16 << 20
	hubIndexTTL    = 24 * time.Hour
	requestTimeout = 30 * time.Second
	apiKeyHeader   = "X-Goog-Api-Key"
)

var (
	_ ports.TrackerSongs = (*Client)(nil)
	_ ports.FanSheets    = (*Client)(nil)
)

type Client struct {
	http    *http.Client
	baseURL string
	apiKey  string
	hubID   string
	index   ports.TrackerIndexCache
}

type NoIndexCache struct{}

func (NoIndexCache) Get(context.Context) (map[string]string, bool) { return nil, false }

func (NoIndexCache) Set(context.Context, map[string]string, time.Duration) error { return nil }

func NewClient(liveClient *http.Client, apiKey, hubSheetID string, index ports.TrackerIndexCache) (*Client, error) {
	if liveClient == nil || index == nil {
		return nil, core.ErrTrackerSheetCollaboratorRequired
	}
	own := *liveClient
	own.Timeout = requestTimeout
	return &Client{http: &own, baseURL: sheetsBaseURL, apiKey: apiKey, hubID: hubSheetID, index: index}, nil
}

func (c *Client) ArtistSongs(ctx context.Context, artistName string) ([]core.UnreleasedSong, error) {
	index, err := c.hubIndex(ctx)
	if err != nil {
		return nil, fmt.Errorf("tracker hub: %w", err)
	}
	sheetID, ok := index[music.ArtistIdentityKey(artistName)]
	if !ok {
		return []core.UnreleasedSong{}, nil
	}
	rows, err := c.artistRows(ctx, sheetID)
	if err != nil && !errors.Is(err, core.ErrTrackerPartial) {
		return nil, fmt.Errorf("tracker sheet: %w", err)
	}
	return songsFromRows(artistName, rows), err
}

func (c *Client) SheetSongs(ctx context.Context, artistName string) ([]unreleasedcore.Song, bool, error) {
	found, err := c.ArtistSongs(ctx, artistName)
	partial := errors.Is(err, core.ErrTrackerPartial)
	if err != nil && !partial {
		return nil, false, err
	}
	songs := make([]unreleasedcore.Song, len(found))
	for i, s := range found {
		songs[i] = sheetSong(s)
	}
	return songs, !partial, nil
}

func sheetSong(s core.UnreleasedSong) unreleasedcore.Song {
	song := unreleasedcore.Song{
		Title: s.Title, Quality: s.Quality, OffStreaming: s.OffStreaming, OpenURL: s.OpenURL, OpenHost: s.OpenHost,
		AudioLinks: s.AudioLinks, HasMedia: len(s.AudioLinks) > 0 || s.HasMedia != nil && *s.HasMedia, Sheet: true,
	}
	for _, v := range s.Versions {
		song.Versions = append(song.Versions, unreleasedcore.Version{
			Title: v.Title, Label: v.Label, Quality: v.Quality, OpenURL: v.OpenURL, OpenHost: v.OpenHost, AudioLinks: v.AudioLinks,
		})
	}
	return song
}

func (c *Client) Artists(ctx context.Context) ([]string, error) {
	index, err := c.hubIndex(ctx)
	if err != nil {
		return nil, fmt.Errorf("tracker hub: %w", err)
	}
	names := make([]string, 0, len(index))
	for name := range index {
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

func (c *Client) hubIndex(ctx context.Context) (map[string]string, error) {
	if cached, ok := c.index.Get(ctx); ok {
		return cached, nil
	}
	body, err := c.fetch(ctx, c.hubID, gridQuery(hubRange))
	if err != nil {
		return nil, err
	}
	index, err := parseHub(body)
	if err != nil {
		return nil, outbound.BadPayloadError{Cause: err}
	}
	c.storeIndex(ctx, index)
	return index, nil
}

func (c *Client) storeIndex(ctx context.Context, index map[string]string) {
	if len(index) == 0 {
		return
	}
	if err := c.index.Set(ctx, index, hubIndexTTL); err != nil {
		slog.WarnContext(ctx, "trackers.index_cache_set_failed", logging.KeyError, err)
	}
}

func (c *Client) artistRows(ctx context.Context, sheetID string) ([]trackerRow, error) {
	tabs, err := c.findTabs(ctx, sheetID)
	if err != nil {
		return nil, err
	}
	unreleased, err := c.tabRows(ctx, sheetID, tabs.unreleased, parseSheet)
	if err != nil {
		return nil, err
	}
	released, err := c.tabRows(ctx, sheetID, tabs.released, parseReleased)
	if err != nil {
		return unreleased, fmt.Errorf("%w: released tab of sheet %s: %w", core.ErrTrackerPartial, sheetID, err)
	}
	return append(unreleased, released...), nil
}

type tabParser func(body []byte) (rows []trackerRow, mapped bool, err error)

func (c *Client) tabRows(ctx context.Context, sheetID, tab string, parse tabParser) ([]trackerRow, error) {
	if tab == "" {
		return nil, nil
	}
	body, err := c.fetch(ctx, sheetID, gridQuery(tabRange(tab)))
	if err != nil {
		return nil, err
	}
	rows, mapped, err := parse(body)
	if err != nil {
		return nil, outbound.BadPayloadError{Cause: err}
	}
	if !mapped {
		slog.WarnContext(ctx, "trackers.unmapped_sheet", "sheet_id", sheetID, "tab", tab)
	}
	return rows, nil
}

func (c *Client) findTabs(ctx context.Context, sheetID string) (sheetTabs, error) {
	body, err := c.fetch(ctx, sheetID, url.Values{"fields": {tabsMask}})
	if err != nil {
		return sheetTabs{}, err
	}
	tabs, err := pickTabs(body)
	if err != nil {
		return sheetTabs{}, outbound.BadPayloadError{Cause: err}
	}
	if tabs.unreleased == "" {
		slog.WarnContext(ctx, "trackers.unmapped_sheet", "sheet_id", sheetID, "reason", "no unreleased tab")
	}
	return tabs, nil
}

func gridQuery(sheetRange string) url.Values {
	return url.Values{"ranges": {sheetRange}, "fields": {fieldsMask}}
}

func (c *Client) fetch(ctx context.Context, sheetID string, query url.Values) ([]byte, error) {
	query.Set("prettyPrint", "false")
	target := c.baseURL + url.PathEscape(strings.TrimSpace(sheetID)) + "?" + query.Encode()
	_, body, err := outbound.GetBytesCapped(ctx, c.http, target, maxSheetBytes, outbound.WithHeader(apiKeyHeader, c.apiKey))
	return body, err
}
