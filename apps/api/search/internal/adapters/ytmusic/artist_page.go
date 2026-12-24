package ytmusic

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"errors"
	"strconv"
	"strings"
)

var (
	errYTMNoReleaseGrid = errors.New("ytmusic: the release list holds no grid")
	errYTMNoArtistName  = errors.New("ytmusic: the artist page has content but no header name")
)

var (
	ytmBrowseSections = ytmPath{"contents", "singleColumnBrowseResultsRenderer", "tabs", 0, "tabRenderer", "content", "sectionListRenderer", "contents"}
	ytmPageType       = ytmPath{"browseEndpointContextSupportedConfigs", "browseEndpointContextMusicConfig", "pageType"}
)

const (
	ytmAlbumsShelf   = "Albums"
	ytmSinglesShelf  = "Singles & EPs"
	ytmSinglesOnly   = "Singles"
	ytmFansShelf     = "Fans might also like"
	ytmAudienceWords = "monthly audience"
	ytmViewsWord     = "views"
)

type ytmBrowseEndpoint struct {
	BrowseID string
	Params   string
}

type ytmReleaseShelf struct {
	Items []find.Item
	More  ytmBrowseEndpoint
}

type ytmArtistPage struct {
	Header   artist.Header
	TopSongs []*ytmTrack
	AllSongs ytmBrowseEndpoint
	Albums   ytmReleaseShelf
	Singles  ytmReleaseShelf
	Fans     []find.Item
}

func parseYTMArtistPage(page any) (ytmArtistPage, error) {
	if ytmGet(page, ytmPath{"header"}) == nil && ytmGet(page, ytmPath{"contents"}) == nil {
		return ytmArtistPage{}, artist.ErrUnknownArtist
	}
	header := ytmGet(page, ytmPath{"header", "musicImmersiveHeaderRenderer"})
	if header == nil {
		header = ytmGet(page, ytmPath{"header", "musicVisualHeaderRenderer"})
	}
	name := ytmRunsText(ytmGet(header, ytmPath{"title"}))
	if name == "" {
		return ytmArtistPage{}, &find.SourceError{Reason: find.SourceFailed, Err: errYTMNoArtistName}
	}
	parsed := ytmArtistPage{Header: artist.Header{
		Name:  name,
		Image: largestYTThumbnail(parseYTMThumbnails(ytmGet(header, ytmPath{"thumbnail", "musicThumbnailRenderer", "thumbnail", "thumbnails"}))),
	}}
	if audience := ytmRunsText(ytmGet(header, ytmPath{"monthlyListenerCount"})); strings.Contains(audience, ytmAudienceWords) {
		parsed.Header.Audience = audience
	}
	for _, section := range ytmList(ytmGet(page, ytmBrowseSections)) {
		parsed.addSection(section)
	}
	return parsed, nil
}

func (p *ytmArtistPage) addSection(section any) {
	if shelf := ytmGet(section, ytmPath{"musicShelfRenderer"}); shelf != nil && p.TopSongs == nil {
		p.addTopSongs(shelf)
		return
	}
	if about := ytmGet(section, ytmPath{"musicDescriptionShelfRenderer"}); about != nil {
		p.Header.Description = ytmRunsText(ytmGet(about, ytmPath{"description"}))
		p.Header.Views = ytmViews(ytmRunsText(ytmGet(about, ytmPath{"subheader"})))
		return
	}
	carousel := ytmGet(section, ytmPath{"musicCarouselShelfRenderer"})
	header := ytmGet(carousel, ytmPath{"header", "musicCarouselShelfBasicHeaderRenderer"})
	items := ytmList(ytmGet(carousel, ytmPath{"contents"}))
	more := ytmBrowseEndpoint{
		BrowseID: ytmStr(header, ytmPath{"moreContentButton", "buttonRenderer", "navigationEndpoint", "browseEndpoint", "browseId"}),
		Params:   ytmStr(header, ytmPath{"moreContentButton", "buttonRenderer", "navigationEndpoint", "browseEndpoint", "params"}),
	}
	switch ytmRunsText(ytmGet(header, ytmPath{"title"})) {
	case ytmAlbumsShelf:
		p.Albums = ytmReleaseShelf{Items: ytmReleases(items, core.RecordTypeAlbum, p.Header.Name), More: more}
	case ytmSinglesShelf, ytmSinglesOnly:
		p.Singles = ytmReleaseShelf{Items: ytmReleases(items, core.RecordTypeSingle, p.Header.Name), More: more}
	case ytmFansShelf:
		p.Fans = ytmFans(items)
	}
}

func (p *ytmArtistPage) addTopSongs(shelf any) {
	p.AllSongs = ytmBrowseEndpoint{
		BrowseID: ytmStr(shelf, ytmPath{"bottomEndpoint", "browseEndpoint", "browseId"}),
		Params:   ytmStr(shelf, ytmPath{"bottomEndpoint", "browseEndpoint", "params"}),
	}
	for _, item := range ytmList(ytmGet(shelf, ytmPath{"contents"})) {
		if mr := ytmGet(item, ytmPath{"musicResponsiveListItemRenderer"}); mr != nil {
			p.TopSongs = append(p.TopSongs, parseYTMArtistSong(mr, p.Header.Name))
		}
	}
}

func parseYTMArtistSong(mr any, artistName string) *ytmTrack {
	first := ytmGet(mr, ytmPath{"flexColumns", 0, "musicResponsiveListItemFlexColumnRenderer", "text", "runs", 0})
	var byline []any
	for i, column := range ytmList(ytmGet(mr, ytmPath{"flexColumns"})) {
		if i > 0 {
			byline = append(byline, ytmList(ytmGet(column, ytmPath{"musicResponsiveListItemFlexColumnRenderer", "text", "runs"}))...)
		}
	}
	t := &ytmTrack{
		Title:      ytmStr(first, ytmPath{"text"}),
		VideoID:    ytmStr(first, ytmPath{"navigationEndpoint", "watchEndpoint", "videoId"}),
		IsExplicit: outbound.YouTubeMusicHasExplicitBadge(ytmGet(mr, ytmPath{"badges"})),
		Thumbnails: parseYTMThumbnails(ytmGet(mr, ytmPath{"thumbnail", "musicThumbnailRenderer", "thumbnail", "thumbnails"})),
	}
	if t.VideoID == "" {
		t.VideoID = ytmStr(mr, ytmPath{"playlistItemData", "videoId"})
	}
	t.Artists, t.Album = parseYTMByline(byline)
	if len(t.Artists) == 0 {
		t.Artists = []ytmArtistRef{{Name: artistName}}
	}
	return t
}

func ytmReleases(items []any, kind core.RecordType, artistName string) []find.Item {
	out := make([]find.Item, 0, len(items))
	for _, item := range items {
		two := ytmGet(item, ytmPath{"musicTwoRowItemRenderer"})
		id := ytmStr(two, ytmPath{"navigationEndpoint", "browseEndpoint", "browseId"})
		title := ytmRunsText(ytmGet(two, ytmPath{"title"}))
		if id == "" || title == "" {
			continue
		}
		release, released := kind, 0
		for _, run := range ytmList(ytmGet(two, ytmPath{"subtitle", "runs"})) {
			text := strings.TrimSpace(ytmStr(run, ytmPath{"text"}))
			if y := year(text); y > 0 {
				released = y
				continue
			}
			if t := core.ParseRecordType(strings.ToLower(text)); t != core.RecordTypeUnknown {
				release = t
			}
		}
		out = append(out, find.Item{
			Kind: find.KindAlbum, Title: title, Artists: []string{artistName}, Year: released, Release: release,
			Explicit: outbound.YouTubeMusicHasExplicitBadge(ytmGet(two, ytmPath{"subtitleBadges"})),
			Image:    ytmTwoRowImage(two), Source: link(id, ytmBrowseURL),
		})
	}
	return out
}

func ytmFans(items []any) []find.Item {
	out := make([]find.Item, 0, len(items))
	for _, item := range items {
		two := ytmGet(item, ytmPath{"musicTwoRowItemRenderer"})
		endpoint := ytmGet(two, ytmPath{"navigationEndpoint", "browseEndpoint"})
		id, title := ytmStr(endpoint, ytmPath{"browseId"}), ytmRunsText(ytmGet(two, ytmPath{"title"}))
		if ytmStr(endpoint, ytmPageType) != "MUSIC_PAGE_TYPE_ARTIST" || id == "" || title == "" {
			continue
		}
		out = append(out, find.Item{Kind: find.KindArtist, Title: title, Image: ytmTwoRowImage(two), Source: link(id, ytmArtistURL)})
	}
	return out
}

func parseYTMReleaseGrid(page any, kind core.RecordType, artistName string) ([]find.Item, error) {
	for _, section := range ytmList(ytmGet(page, ytmBrowseSections)) {
		if items := ytmGet(section, ytmPath{"gridRenderer", "items"}); items != nil {
			return ytmReleases(ytmList(items), kind, artistName), nil
		}
	}
	return nil, errYTMNoReleaseGrid
}

func ytmTwoRowImage(two any) string {
	return largestYTThumbnail(parseYTMThumbnails(ytmGet(two, ytmPath{"thumbnailRenderer", "musicThumbnailRenderer", "thumbnail", "thumbnails"})))
}

func ytmRunsText(v any) string {
	var b strings.Builder
	for _, run := range ytmList(ytmGet(v, ytmPath{"runs"})) {
		b.WriteString(ytmStr(run, ytmPath{"text"}))
	}
	return b.String()
}

func ytmViews(text string) int64 {
	digits, ok := strings.CutSuffix(strings.TrimSpace(text), " "+ytmViewsWord)
	if !ok {
		return 0
	}
	n, err := strconv.ParseInt(strings.ReplaceAll(digits, ",", ""), 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}
