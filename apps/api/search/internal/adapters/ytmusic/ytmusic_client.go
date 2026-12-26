package ytmusic

import (
	"altune/api/platform/outbound"
	"altune/api/shared/resilience"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
)

var (
	errYTMUnexpectedShape = errors.New("ytmusic: response is not a JSON object")
	errYTMNoSearchResults = errors.New("ytmusic: the page holds no search results")
)

var ytmSearchSections = ytmPath{
	"contents", "tabbedSearchResultsRenderer", "tabs", 0, "tabRenderer",
	"content", "sectionListRenderer", "contents",
}

const (
	ytmResponseBodyCap = 16 << 20

	clockUnitSeconds = 60
)

type ytmFilter string

const (
	ytmNoFilter     ytmFilter = ""
	ytmAlbumFilter  ytmFilter = "EgWKAQIYAWoMEA4QChADEAQQCRAF"
	ytmArtistFilter ytmFilter = "EgWKAQIgAWoMEA4QChADEAQQCRAF"
)

type ytmThumbnail struct {
	URL    string
	Width  int
	Height int
}

type ytmArtistRef struct {
	Name string
	ID   string
}

type ytmAlbumRef struct {
	Name string
	ID   string
}

type ytmTrack struct {
	VideoID    string
	Title      string
	Artists    []ytmArtistRef
	Album      ytmAlbumRef
	Duration   int
	IsExplicit bool
	Thumbnails []ytmThumbnail
}

type ytmVideo struct {
	VideoID    string
	Title      string
	Artists    []ytmArtistRef
	Duration   int
	Thumbnails []ytmThumbnail
}

type ytmAlbum struct {
	BrowseID   string
	Title      string
	Type       string
	Artists    []ytmArtistRef
	Names      []string
	Year       string
	IsExplicit bool
	Thumbnails []ytmThumbnail
}

type ytmArtistItem struct {
	BrowseID   string
	Artist     string
	Thumbnails []ytmThumbnail
}

type ytmResult struct {
	Searched bool
	Tracks   []*ytmTrack
	Videos   []*ytmVideo
	Albums   []*ytmAlbum
	Artists  []*ytmArtistItem
}

func ytmSearch(ctx context.Context, client *http.Client, query string, filter ytmFilter) (*ytmResult, error) {
	fields := map[string]any{"query": query}
	if filter != ytmNoFilter {
		fields["params"] = string(filter)
	}
	body := outbound.YouTubeMusicBody(fields)

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("ytmusic marshal: %w", err)
	}

	_, raw, err := outbound.PostBytesCappedOK(resilience.MarkRetrySafe(ctx), client, outbound.YouTubeMusicEndpointURL(outbound.YouTubeMusicBaseURL, "search"), bytes.NewReader(payload), ytmResponseBodyCap,
		outbound.WithHeader("Content-Type", "application/json; charset=utf-8"),
		outbound.WithHeader("Referer", "https://music.youtube.com/search"),
		outbound.WithHeader("User-Agent", outbound.YouTubeMusicUserAgent))
	if err != nil {
		return nil, fmt.Errorf("ytmusic do: %w", err)
	}

	var page any
	if err := json.Unmarshal(raw, &page); err != nil {
		return nil, fmt.Errorf("ytmusic decode: %w", err)
	}
	if _, ok := page.(map[string]any); !ok {
		return nil, errYTMUnexpectedShape
	}

	return parseYTMSearch(page), nil
}

func ytmPost(ctx context.Context, client *http.Client, endpoint string, fields map[string]any) (any, error) {
	payload, err := json.Marshal(outbound.YouTubeMusicBody(fields))
	if err != nil {
		return nil, fmt.Errorf("ytmusic %s marshal: %w", endpoint, err)
	}
	_, raw, err := outbound.PostBytesCappedOK(resilience.MarkRetrySafe(ctx), client, outbound.YouTubeMusicEndpointURL(outbound.YouTubeMusicBaseURL, endpoint), bytes.NewReader(payload), ytmResponseBodyCap,
		outbound.WithHeader("Content-Type", "application/json; charset=utf-8"),
		outbound.WithHeader("Referer", "https://music.youtube.com/search"),
		outbound.WithHeader("User-Agent", outbound.YouTubeMusicUserAgent))
	if err != nil {
		return nil, fmt.Errorf("ytmusic %s do: %w", endpoint, err)
	}
	var page any
	if err := json.Unmarshal(raw, &page); err != nil {
		return nil, fmt.Errorf("ytmusic %s decode: %w", endpoint, err)
	}
	if _, ok := page.(map[string]any); !ok {
		return nil, errYTMUnexpectedShape
	}
	return page, nil
}

func ytmBrowse(ctx context.Context, client *http.Client, endpoint ytmBrowseEndpoint) (any, error) {
	fields := map[string]any{"browseId": endpoint.BrowseID}
	if endpoint.Params != "" {
		fields["params"] = endpoint.Params
	}
	return ytmPost(ctx, client, "browse", fields)
}

func ytmQueueLengths(ctx context.Context, client *http.Client, videoIDs []string) (map[string]int, error) {
	page, err := ytmPost(ctx, client, "music/get_queue", map[string]any{"videoIds": videoIDs})
	if err != nil {
		return nil, err
	}
	lengths := map[string]int{}
	for _, entry := range ytmList(ytmGet(page, ytmPath{"queueDatas"})) {
		content := ytmGet(entry, ytmPath{"content"})
		if wrapped := ytmGet(content, ytmPath{"playlistPanelVideoWrapperRenderer", "primaryRenderer"}); wrapped != nil {
			content = wrapped
		}
		video := ytmGet(content, ytmPath{"playlistPanelVideoRenderer"})
		id := ytmStr(video, ytmPath{"videoId"})
		if seconds := ytmDurationToSeconds(ytmStr(video, ytmPath{"lengthText", "runs", 0, "text"})); id != "" && seconds > 0 {
			lengths[id] = seconds
		}
	}
	return lengths, nil
}

type ytmPath []any

func ytmGet(source any, path ytmPath) any {
	cur := source
	for _, step := range path {
		switch key := step.(type) {
		case string:
			m, ok := cur.(map[string]any)
			if !ok {
				return nil
			}
			cur = m[key]
		case int:
			items, ok := cur.([]any)
			if !ok || key >= len(items) {
				return nil
			}
			cur = items[key]
		}
		if cur == nil {
			return nil
		}
	}
	return cur
}

func ytmStr(source any, path ytmPath) string {
	if s, ok := ytmGet(source, path).(string); ok {
		return s
	}
	return ""
}

func ytmList(v any) []any {
	if items, ok := v.([]any); ok {
		return items
	}
	return nil
}

func parseYTMSearch(page any) *ytmResult {
	found := ytmGet(page, ytmSearchSections)
	res := &ytmResult{Searched: found != nil}
	sections := ytmList(found)

	for _, sec := range sections {
		if card := ytmGet(sec, ytmPath{"musicCardShelfRenderer"}); card != nil {
			res.addCardHeader(card)
			for _, it := range ytmList(ytmGet(card, ytmPath{"contents"})) {
				res.addItem(it)
			}
			continue
		}
		var items any
		switch {
		case ytmGet(sec, ytmPath{"musicShelfRenderer", "contents"}) != nil:
			items = ytmGet(sec, ytmPath{"musicShelfRenderer", "contents"})
		case ytmGet(sec, ytmPath{"itemSectionRenderer", "contents"}) != nil:
			items = ytmGet(sec, ytmPath{"itemSectionRenderer", "contents"})
		}
		for _, it := range ytmList(items) {
			res.addItem(it)
		}
	}
	return res
}

func (r *ytmResult) addCardHeader(card any) {
	pageType := ytmStr(card, ytmPath{"title", "runs", 0, "navigationEndpoint", "browseEndpoint", "browseEndpointContextSupportedConfigs", "browseEndpointContextMusicConfig", "pageType"})
	title := ytmStr(card, ytmPath{"title", "runs", 0, "text"})
	browseID := ytmStr(card, ytmPath{"title", "runs", 0, "navigationEndpoint", "browseEndpoint", "browseId"})
	thumbs := parseYTMThumbnails(ytmGet(card, ytmPath{"thumbnail", "musicThumbnailRenderer", "thumbnail", "thumbnails"}))
	switch pageType {
	case "MUSIC_PAGE_TYPE_ARTIST":
		r.Artists = append(r.Artists, &ytmArtistItem{BrowseID: browseID, Artist: title, Thumbnails: thumbs})
	case "MUSIC_PAGE_TYPE_ALBUM":
		r.Albums = append(r.Albums, &ytmAlbum{BrowseID: browseID, Title: title, Thumbnails: thumbs})
	}
}

func (r *ytmResult) addItem(item any) {
	mr := ytmGet(item, ytmPath{"musicResponsiveListItemRenderer"})
	if mr == nil {
		return
	}
	if pageType := ytmStr(mr, ytmPath{"navigationEndpoint", "browseEndpoint", "browseEndpointContextSupportedConfigs", "browseEndpointContextMusicConfig", "pageType"}); pageType != "" {
		switch pageType {
		case "MUSIC_PAGE_TYPE_ARTIST":
			r.Artists = append(r.Artists, parseYTMArtist(mr))
		case "MUSIC_PAGE_TYPE_ALBUM":
			r.Albums = append(r.Albums, parseYTMAlbum(mr))
		}
		return
	}
	switch ytmStr(mr, ytmPath{"overlay", "musicItemThumbnailOverlayRenderer", "content", "musicPlayButtonRenderer", "playNavigationEndpoint", "watchEndpoint", "watchEndpointMusicSupportedConfigs", "watchEndpointMusicConfig", "musicVideoType"}) {
	case "MUSIC_VIDEO_TYPE_ATV":
		r.Tracks = append(r.Tracks, parseYTMTrack(mr))
	case "MUSIC_VIDEO_TYPE_OMV", "MUSIC_VIDEO_TYPE_UGC":
		r.Videos = append(r.Videos, parseYTMVideo(mr))
	}
}

func parseYTMTrack(mr any) *ytmTrack {
	t := &ytmTrack{}
	info1 := ytmGet(mr, ytmPath{"flexColumns", 0, "musicResponsiveListItemFlexColumnRenderer", "text", "runs", 0})
	t.Title = ytmStr(info1, ytmPath{"text"})
	t.VideoID = ytmStr(info1, ytmPath{"navigationEndpoint", "watchEndpoint", "videoId"})

	info2 := ytmList(ytmGet(mr, ytmPath{"flexColumns", 1, "musicResponsiveListItemFlexColumnRenderer", "text", "runs"}))
	t.Artists, t.Album = parseYTMByline(info2)
	t.Duration = parseYTMTrailingDuration(info2)
	if len(t.Artists) == 0 {
		t.Artists = fallbackByline(info2)
	}
	t.IsExplicit = outbound.YouTubeMusicHasExplicitBadge(ytmGet(mr, ytmPath{"badges"}))
	t.Thumbnails = parseYTMThumbnails(ytmGet(mr, ytmPath{"thumbnail", "musicThumbnailRenderer", "thumbnail", "thumbnails"}))
	return t
}

func parseYTMVideo(mr any) *ytmVideo {
	v := &ytmVideo{}
	info1 := ytmGet(mr, ytmPath{"flexColumns", 0, "musicResponsiveListItemFlexColumnRenderer", "text", "runs", 0})
	v.Title = ytmStr(info1, ytmPath{"text"})
	v.VideoID = ytmStr(info1, ytmPath{"navigationEndpoint", "watchEndpoint", "videoId"})

	info2 := ytmList(ytmGet(mr, ytmPath{"flexColumns", 1, "musicResponsiveListItemFlexColumnRenderer", "text", "runs"}))
	v.Artists, _ = parseYTMByline(info2)
	v.Duration = parseYTMTrailingDuration(info2)
	v.Thumbnails = parseYTMThumbnails(ytmGet(mr, ytmPath{"thumbnail", "musicThumbnailRenderer", "thumbnail", "thumbnails"}))
	return v
}

func parseYTMAlbum(mr any) *ytmAlbum {
	a := &ytmAlbum{}
	a.Title = ytmStr(mr, ytmPath{"flexColumns", 0, "musicResponsiveListItemFlexColumnRenderer", "text", "runs", 0, "text"})
	a.BrowseID = ytmStr(mr, ytmPath{"navigationEndpoint", "browseEndpoint", "browseId"})

	runs := ytmList(ytmGet(mr, ytmPath{"flexColumns", 1, "musicResponsiveListItemFlexColumnRenderer", "text", "runs"}))
	if len(runs) > 0 {
		a.Type = ytmStr(runs[0], ytmPath{"text"})
		a.Artists = ytmAlbumArtists(runs)
		a.Year = ytmStr(runs[len(runs)-1], ytmPath{"text"})
		a.Names = ytmArtistNames(ytmAlbumByline(runs, a.Year))
	}
	a.IsExplicit = outbound.YouTubeMusicHasExplicitBadge(ytmGet(mr, ytmPath{"badges"}))
	a.Thumbnails = parseYTMThumbnails(ytmGet(mr, ytmPath{"thumbnail", "musicThumbnailRenderer", "thumbnail", "thumbnails"}))
	return a
}

func ytmAlbumByline(runs []any, yearText string) []any {
	byline := runs[1:]
	if len(byline) > 0 && year(yearText) > 0 {
		byline = byline[:len(byline)-1]
	}
	return byline
}

func ytmAlbumArtists(runs []any) []ytmArtistRef {
	artists, _ := parseYTMByline(runs)
	if len(artists) > 0 || len(runs) <= 2 {
		return artists
	}
	if name := ytmStr(runs[2], ytmPath{"text"}); name != "" {
		return []ytmArtistRef{{Name: name}}
	}
	return artists
}

func parseYTMArtist(mr any) *ytmArtistItem {
	return &ytmArtistItem{
		BrowseID:   ytmStr(mr, ytmPath{"navigationEndpoint", "browseEndpoint", "browseId"}),
		Artist:     ytmStr(mr, ytmPath{"flexColumns", 0, "musicResponsiveListItemFlexColumnRenderer", "text", "runs", 0, "text"}),
		Thumbnails: parseYTMThumbnails(ytmGet(mr, ytmPath{"thumbnail", "musicThumbnailRenderer", "thumbnail", "thumbnails"})),
	}
}

func parseYTMByline(runs []any) ([]ytmArtistRef, ytmAlbumRef) {
	var artists []ytmArtistRef
	var album ytmAlbumRef
	for _, run := range runs {
		pageType := ytmStr(run, ytmPath{"navigationEndpoint", "browseEndpoint", "browseEndpointContextSupportedConfigs", "browseEndpointContextMusicConfig", "pageType"})
		switch pageType {
		case "MUSIC_PAGE_TYPE_ARTIST":
			artists = append(artists, ytmArtistRef{
				Name: ytmStr(run, ytmPath{"text"}),
				ID:   ytmStr(run, ytmPath{"navigationEndpoint", "browseEndpoint", "browseId"}),
			})
		case "MUSIC_PAGE_TYPE_ALBUM":
			album = ytmAlbumRef{
				Name: ytmStr(run, ytmPath{"text"}),
				ID:   ytmStr(run, ytmPath{"navigationEndpoint", "browseEndpoint", "browseId"}),
			}
		}
	}
	return artists, album
}

func fallbackByline(runs []any) []ytmArtistRef {
	if len(runs) <= 2 {
		return nil
	}
	name := ytmStr(runs[2], ytmPath{"text"})
	if name == "" || name == " • " || ytmDurationToSeconds(name) > 0 {
		return nil
	}
	return []ytmArtistRef{{Name: name}}
}

func parseYTMTrailingDuration(runs []any) int {
	if len(runs) == 0 {
		return 0
	}
	return ytmDurationToSeconds(ytmStr(runs[len(runs)-1], ytmPath{"text"}))
}

func parseYTMThumbnails(v any) []ytmThumbnail {
	raw := ytmList(v)
	if len(raw) == 0 {
		return nil
	}
	thumbs := make([]ytmThumbnail, 0, len(raw))
	for _, t := range raw {
		thumb := ytmThumbnail{URL: ytmStr(t, ytmPath{"url"})}
		if w, ok := ytmGet(t, ytmPath{"width"}).(float64); ok {
			thumb.Width = int(w)
		}
		if h, ok := ytmGet(t, ytmPath{"height"}).(float64); ok {
			thumb.Height = int(h)
		}
		thumbs = append(thumbs, thumb)
	}
	return thumbs
}

func ytmDurationToSeconds(duration string) int {
	if duration == "" || !strings.Contains(duration, ":") {
		return 0
	}
	parts := strings.Split(duration, ":")
	total := 0
	for i, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return 0
		}
		total += n * int(math.Pow(clockUnitSeconds, float64(len(parts)-i-1)))
	}
	return total
}
