package ytmusic

import (
	"altune/api/platform/outbound"
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"altune/api/search/internal/core/find"
	"altune/api/shared/music"
	"errors"
	"strconv"
	"strings"
)

var errYTMNoAlbumTitle = errors.New("ytmusic: the album page has content but no header title")

var (
	ytmAlbumHeader  = ytmPath{"contents", "twoColumnBrowseResultsRenderer", "tabs", 0, "tabRenderer", "content", "sectionListRenderer", "contents", 0, "musicResponsiveHeaderRenderer"}
	ytmAlbumShelves = ytmPath{"contents", "twoColumnBrowseResultsRenderer", "secondaryContents", "sectionListRenderer", "contents"}
)

func parseYTMAlbumPage(page any, id album.ID) (album.Page, error) {
	if ytmGet(page, ytmPath{"contents"}) == nil {
		return album.Page{}, album.ErrUnknownAlbum
	}
	header := ytmGet(page, ytmAlbumHeader)
	title := ytmRunsText(ytmGet(header, ytmPath{"title"}))
	if title == "" {
		return album.Page{}, &find.SourceError{Reason: find.SourceFailed, Err: errYTMNoAlbumTitle}
	}
	parsed := album.Page{
		ID:     id,
		Source: link(string(id.ExternalID()), ytmBrowseURL),
		Header: album.Header{
			Title:    title,
			Artists:  ytmArtistNames(ytmList(ytmGet(header, ytmPath{"straplineTextOne", "runs"}))),
			Explicit: outbound.YouTubeMusicHasExplicitBadge(ytmGet(header, ytmPath{"subtitleBadge"})),
			Image:    largestYTThumbnail(parseYTMThumbnails(ytmGet(header, ytmPath{"thumbnail", "musicThumbnailRenderer", "thumbnail", "thumbnails"}))),
		},
	}
	parsed.Header.Release, parsed.Header.Year = ytmAlbumSubtitle(ytmList(ytmGet(header, ytmPath{"subtitle", "runs"})))
	for _, section := range ytmList(ytmGet(page, ytmAlbumShelves)) {
		for _, item := range ytmList(ytmGet(section, ytmPath{"musicShelfRenderer", "contents"})) {
			if mr := ytmGet(item, ytmPath{"musicResponsiveListItemRenderer"}); mr != nil && ytmStr(mr, ytmPath{"playlistItemData", "videoId"}) != "" {
				parsed.Tracks = append(parsed.Tracks, ytmAlbumTrack(mr, len(parsed.Tracks)+1, parsed.Header.Artists))
			}
		}
	}
	return parsed, nil
}

func ytmAlbumSubtitle(runs []any) (core.RecordType, int) {
	release, found := core.RecordTypeUnknown, 0
	for i, run := range runs {
		text := strings.TrimSpace(ytmStr(run, ytmPath{"text"}))
		if i == 0 {
			release = core.ParseRecordType(strings.ToLower(text))
		}
		if n := year(text); n >= 1000 && n <= 9999 {
			found = n
		}
	}
	return release, found
}

func ytmAlbumTrack(mr any, position int, albumArtists []string) album.Track {
	artists := ytmArtistNames(ytmList(ytmGet(mr, ytmPath{"flexColumns", 1, "musicResponsiveListItemFlexColumnRenderer", "text", "runs"})))
	if len(artists) == 0 {
		artists = albumArtists
	}
	number, err := strconv.Atoi(strings.TrimSpace(ytmRunsText(ytmGet(mr, ytmPath{"index"}))))
	if err != nil || number <= 0 {
		number = position
	}
	duration := ytmRunsText(ytmGet(mr, ytmPath{"fixedColumns", 0, "musicResponsiveListItemFixedColumnRenderer", "text"}))
	return album.Track{
		Title:    ytmRunsText(ytmGet(mr, ytmPath{"flexColumns", 0, "musicResponsiveListItemFlexColumnRenderer", "text"})),
		Artists:  artists,
		Length:   music.KnownTrackLength(float64(ytmDurationToSeconds(duration))),
		Number:   number,
		Explicit: outbound.YouTubeMusicHasExplicitBadge(ytmGet(mr, ytmPath{"badges"})),
		Source:   link(ytmStr(mr, ytmPath{"playlistItemData", "videoId"}), ytmWatchURL),
	}
}

func ytmArtistNames(runs []any) []string {
	names := []string{}
	for _, run := range runs {
		text := strings.TrimSpace(ytmStr(run, ytmPath{"text"}))
		switch text {
		case "", "&", ",", "•":
			continue
		}
		names = append(names, text)
	}
	return names
}
