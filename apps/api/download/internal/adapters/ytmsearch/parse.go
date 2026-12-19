package ytmsearch

import (
	"altune/api/download/internal/core"
	"altune/api/platform/outbound"
	"altune/api/shared/music"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

type VideoType string

const (
	VideoTypeAudioOnly     VideoType = "MUSIC_VIDEO_TYPE_ATV"
	VideoTypeOfficialVideo VideoType = "MUSIC_VIDEO_TYPE_OMV"
	VideoTypeUserUpload    VideoType = "MUSIC_VIDEO_TYPE_UGC"
)

const (
	artistPageType         = "MUSIC_PAGE_TYPE_ARTIST"
	albumPageType          = "MUSIC_PAGE_TYPE_ALBUM"
	userChannelPageType    = "MUSIC_PAGE_TYPE_USER_CHANNEL"
	bylineSeparatorRunText = " • "
)

var clockDuration = regexp.MustCompile(`^\d+(:\d{2}){1,2}$`)

var (
	ErrNoWatchTrack    = errors.New("ytmsearch: next response has no track")
	ErrUnexpectedShape = errors.New("ytmsearch: response is not a JSON object")
)

type Watch struct {
	VideoID  core.YouTubeVideoID
	Title    string
	Artists  []string
	Type     VideoType
	Explicit bool
}

type Song struct {
	VideoID  core.YouTubeVideoID
	Title    string
	Artists  []string
	Album    string
	Duration music.TrackLength
	Type     VideoType
	Explicit bool
}

type OEmbed struct {
	Title  string
	Author string
}

type node struct{ value any }

func (n node) at(path ...any) node {
	cur := n.value
	for _, step := range path {
		switch key := step.(type) {
		case string:
			object, ok := cur.(map[string]any)
			if !ok {
				return node{}
			}
			cur = object[key]
		case int:
			array, ok := cur.([]any)
			if !ok || key >= len(array) {
				return node{}
			}
			cur = array[key]
		}
	}
	return node{cur}
}

func (n node) text() string {
	s, _ := n.value.(string)
	return s
}

func (n node) items() []node {
	array, _ := n.value.([]any)
	nodes := make([]node, len(array))
	for i, v := range array {
		nodes[i] = node{v}
	}
	return nodes
}

func decodeObject(raw []byte) (node, error) {
	var page any
	if err := json.Unmarshal(raw, &page); err != nil {
		return node{}, fmt.Errorf("ytmsearch: decode: %w", err)
	}
	if _, ok := page.(map[string]any); !ok {
		return node{}, ErrUnexpectedShape
	}
	return node{page}, nil
}

func ParseWatch(raw []byte) (Watch, error) {
	page, err := decodeObject(raw)
	if err != nil {
		return Watch{}, err
	}
	panel := page.at("contents", "singleColumnMusicWatchNextResultsRenderer", "tabbedRenderer",
		"watchNextTabbedResultsRenderer", "tabs", 0, "tabRenderer", "content", "musicQueueRenderer",
		"content", "playlistPanelRenderer", "contents")
	for _, entry := range panel.items() {
		if video := entry.at("playlistPanelVideoRenderer"); video.at("videoId").text() != "" {
			return watchFromPanelVideo(video), nil
		}
	}
	return Watch{}, ErrNoWatchTrack
}

func watchFromPanelVideo(video node) Watch {
	return Watch{
		VideoID:  core.YouTubeVideoID(video.at("videoId").text()),
		Title:    joinedRuns(video.at("title", "runs")),
		Artists:  bylineArtists(video.at("longBylineText", "runs").items()),
		Type:     VideoType(video.at("navigationEndpoint", "watchEndpoint", "watchEndpointMusicSupportedConfigs", "watchEndpointMusicConfig", "musicVideoType").text()),
		Explicit: outbound.YouTubeMusicHasExplicitBadge(video.at("badges").value),
	}
}

func ParseSongs(raw []byte) ([]Song, error) {
	page, err := decodeObject(raw)
	if err != nil {
		return nil, err
	}
	sections := page.at("contents", "tabbedSearchResultsRenderer", "tabs", 0, "tabRenderer",
		"content", "sectionListRenderer", "contents").items()
	songs := []Song{}
	for _, section := range sections {
		for _, entry := range section.at("musicShelfRenderer", "contents").items() {
			if song, ok := songFromListItem(entry.at("musicResponsiveListItemRenderer")); ok {
				songs = append(songs, song)
			}
		}
	}
	return songs, nil
}

func songFromListItem(item node) (Song, bool) {
	play := item.at("overlay", "musicItemThumbnailOverlayRenderer", "content", "musicPlayButtonRenderer",
		"playNavigationEndpoint", "watchEndpoint")
	videoID := core.YouTubeVideoID(play.at("videoId").text())
	if videoID == "" {
		return Song{}, false
	}
	byline := item.at("flexColumns", 1, "musicResponsiveListItemFlexColumnRenderer", "text", "runs").items()
	return Song{
		VideoID:  videoID,
		Title:    joinedRuns(item.at("flexColumns", 0, "musicResponsiveListItemFlexColumnRenderer", "text", "runs")),
		Artists:  bylineArtists(byline),
		Album:    bylineAlbum(byline),
		Duration: bylineDuration(byline),
		Type:     VideoType(play.at("watchEndpointMusicSupportedConfigs", "watchEndpointMusicConfig", "musicVideoType").text()),
		Explicit: outbound.YouTubeMusicHasExplicitBadge(item.at("badges").value),
	}, true
}

func ParseOEmbed(raw []byte) (OEmbed, error) {
	var body struct {
		Title  string `json:"title"`
		Author string `json:"author_name"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return OEmbed{}, fmt.Errorf("ytmsearch: decode oembed: %w", err)
	}
	return OEmbed{Title: body.Title, Author: body.Author}, nil
}

func joinedRuns(runs node) string {
	var b strings.Builder
	for _, run := range runs.items() {
		b.WriteString(run.at("text").text())
	}
	return b.String()
}

func runPageType(run node) string {
	return run.at("navigationEndpoint", "browseEndpoint", "browseEndpointContextSupportedConfigs",
		"browseEndpointContextMusicConfig", "pageType").text()
}

func bylineArtists(runs []node) []string {
	var artists []string
	for _, run := range runs {
		pageType := runPageType(run)
		if pageType == artistPageType || pageType == userChannelPageType {
			artists = append(artists, run.at("text").text())
		}
	}
	if len(artists) > 0 || len(runs) == 0 {
		return artists
	}
	if first := runs[0].at("text").text(); first != "" && first != bylineSeparatorRunText {
		return []string{first}
	}
	return artists
}

func bylineAlbum(runs []node) string {
	for _, run := range runs {
		if runPageType(run) == albumPageType {
			return run.at("text").text()
		}
	}
	return ""
}

const secondsPerClockUnit = 60

func bylineDuration(runs []node) music.TrackLength {
	if len(runs) == 0 {
		return music.TrackLength{}
	}
	match := clockDuration.FindStringSubmatch(runs[len(runs)-1].at("text").text())
	if match == nil {
		return music.TrackLength{}
	}
	seconds := 0
	for _, part := range strings.Split(match[0], ":") {
		n, _ := strconv.Atoi(part)
		seconds = seconds*secondsPerClockUnit + n
	}
	return music.KnownTrackLength(float64(seconds))
}
